package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

const (
	etcdEndpoint = "127.0.0.1:2379"
	serviceName  = "user-service"
	ttl          = 5
)

type ServiceInfo struct {
	Name     string `json:"name"`
	Addr     string `json:"addr"`
	Protocol string `json:"protocol"`
	Version  string `json:"version"`
	Weight   int    `json:"weight"`
}

var (
	serviceAddr string
	version     string
	protocol    string
	weight      int
)

func main() {
	flag.StringVar(&serviceAddr, "addr", "127.0.0.1:8001", "service address")
	flag.StringVar(&version, "version", "v1", "service version")
	flag.StringVar(&protocol, "protocol", "http", "service protocol")
	flag.IntVar(&weight, "weight", 1, "service weight")
	flag.Parse()
	if weight <= 0 {
		weight = 1
	}

	// 服务配置信息
	info := ServiceInfo{
		Name:     serviceName,
		Addr:     serviceAddr,
		Protocol: protocol,
		Version:  version,
		Weight:   weight,
	}

	// 1. 启动http服务
	httpServer := startHTTPService(info)
	// 2. 创建服务注册器
	registrar, err := NewRegistrar(
		[]string{etcdEndpoint},
		info,
		ttl,
	)
	if err != nil {
		log.Fatal(err)
	}
	// 3. 后台注册服务，并启动续租
	registrar.Start()
	// 4. 监听退出信号
	sigCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()
	<-sigCtx.Done()
	log.Println()
	log.Println("shutting down...")
	// 5. 主动注销 etcd 注册信息
	registrar.Close()
	// 6. 优雅关闭 HTTP 服务
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Println("http server shutdown failed:", err)
	}
	log.Println("server exited")

}

func startHTTPService(info ServiceInfo) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		msg := fmt.Sprintf("hello from %s, addr=%s, version=%s, weight=%d",
			info.Name,
			info.Addr,
			info.Version,
			info.Weight,
		)
		_, _ = w.Write([]byte(msg))
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	server := &http.Server{
		Addr:    info.Addr,
		Handler: mux,
	}
	go func() {
		log.Println("HTTP service listening on", info.Addr)
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}

	}()
	return server

}

type Registrar struct {
	cli     *clientv3.Client
	key     string
	value   string
	ttl     int64
	ctx     context.Context
	cancel  context.CancelFunc
	mu      sync.Mutex
	leaseID clientv3.LeaseID
}

func NewRegistrar(endpoints []string, info ServiceInfo, ttl int64) (*Registrar, error) {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 3 * time.Second,
	})
	if err != nil {
		return nil, err
	}

	b, err := json.Marshal(info)
	if err != nil {
		_ = cli.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	key := fmt.Sprintf("/services/%s/%s", info.Name, info.Addr)
	r := &Registrar{
		cli:    cli,
		key:    key,
		value:  string(b),
		ttl:    ttl,
		ctx:    ctx,
		cancel: cancel,
	}
	return r, nil
}
func (r *Registrar) Start() {
	go r.registerLoop()
}

func (r *Registrar) registerLoop() {
	retryInterval := 2 * time.Second
	for {
		select {
		case <-r.ctx.Done():
			return
		default:
		}

		keepAliveChan, leaseID, err := r.registerOnce()
		if err != nil {
			log.Println("register failed:", err)
			// 注册服务失败，等待 2s 再重新注册，如果等待期间 服务停止了，直接 return， 不再重新注册
			if !r.sleep(retryInterval) {
				return
			}
			continue
		}
		r.setLeaseID(leaseID)
		log.Println("register service success")
		log.Println("key:", r.key)
		log.Println("value:", r.value)
		log.Println("lease id:", leaseID)
		// 阻塞在这里，由 r.keepAliveLoop 内部循环判断租约状态
		ok := r.keepAliveLoop(keepAliveChan)
		// ok == true 说明是主动关闭
		if ok {
			return
		}
		// ok == false 说明 keepAlive 异常，需要重新注册
		log.Println("keep alive broken, will re-register after", retryInterval)
		r.clearLeaseIDIfSame(leaseID)
		// 尝试清理旧租约
		// 如果 etcd 已经不可用，这里可能会失败，就租约到期自动失效
		r.revokeLease(leaseID)
		// 续租异常，等待 2s 再重新注册，如果等待期间 服务停止了，直接 return， 不再重新注册
		if !r.sleep(retryInterval) {
			return
		}
	}
}

// 进行一次服务注册
func (r *Registrar) registerOnce() (<-chan *clientv3.LeaseKeepAliveResponse, clientv3.LeaseID, error) {
	// 1. 创建租约
	grantCtx, grantCancel := context.WithTimeout(r.ctx, 3*time.Second)
	defer grantCancel()
	leaseResp, err := r.cli.Grant(grantCtx, r.ttl)
	if err != nil {
		return nil, 0, fmt.Errorf("grant lease failed: %w", err)
	}
	// 2. 把服务信息写入 etcd，并绑定租约
	putCtx, putCancel := context.WithTimeout(r.ctx, 3*time.Second)
	defer putCancel()
	_, err = r.cli.Put(
		putCtx,
		r.key,
		r.value,
		clientv3.WithLease(leaseResp.ID),
	)
	// put 注册服务出现问题，手动注销这一次的服务（依据租约）
	if err != nil {
		r.revokeLease(leaseResp.ID)
		return nil, 0, fmt.Errorf("put service key failed: %w", err)
	}
	// 3. 启动 KeepAlive
	keepAliveChan, err := r.cli.KeepAlive(r.ctx, leaseResp.ID)
	// keepAlive 保活出现问题，手动注销这一次的服务（依据租约）
	if err != nil {
		r.revokeLease(leaseResp.ID)
		return nil, 0, fmt.Errorf("keep alive failed: %w", err)
	}
	return keepAliveChan, leaseResp.ID, nil

}

// 循环监视租约情况
func (r *Registrar) keepAliveLoop(keepAliveChan <-chan *clientv3.LeaseKeepAliveResponse) bool {
	// 如果长时间收不到 KeepAlive 响应， 就认为续租异常
	timeout := time.Duration(2*r.ttl) * time.Second
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	// 当 timer 和 keepalive 同时到来时，如果进入 case resp, ok := <-keepAliveChan:分支
	// 先将之前的 timer.c里面的东西清掉，再重置 timer
	// 不然就会出现 两者同一时刻到来，先处理的 keepalivechan 分支， 然后立马进入下一个循环，
	// 此时由于 timer.c里面由上一轮定时到达的东西，导致直接进入 timer.c 分支，然后判断 keepalive 超时
	resetTimer := func() {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(timeout)
	}

	for {
		select {
		case <-r.ctx.Done():
			return true
		case resp, ok := <-keepAliveChan:
			if !ok {
				log.Println("keep alive channel closed")
				return false
			}
			if resp == nil {
				log.Println("keep alive response is nil")
				return false
			}
			log.Println("keep alive success, lease id:", resp.ID, "ttl:", resp.TTL)
			resetTimer()
		case <-timer.C:
			log.Println("keep alive timeout")
			return false
		}
	}
}

func (r *Registrar) Close() {
	r.cancel()
	r.mu.Lock()
	leaseID := r.leaseID
	if leaseID != 0 {
		log.Println("revoke lease:", leaseID)
		r.revokeLease(leaseID)
	}
	r.cli.Close()
}

// 手动注销服务
func (r *Registrar) revokeLease(leaseID clientv3.LeaseID) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := r.cli.Revoke(ctx, leaseID)
	if err != nil {
		log.Println("revoke lease failed:", err)
	}
}

func (r *Registrar) setLeaseID(leaseID clientv3.LeaseID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.leaseID = leaseID
}

// v3没有暴漏租约id，所以创建租约时不能指定租约id
// 所以需要在重新注册时 清理掉旧的租约
func (r *Registrar) clearLeaseIDIfSame(leaseID clientv3.LeaseID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.leaseID == leaseID {
		r.leaseID = 0
	}
}

// 等待 time.Duration 的时间后进行重试 使用
//
// 区别于 time.Sleep(d)
// time.Sleep(d) 即使服务发送了 关闭信号， 也必须要等待时间 d，才能继续往下处理
// 而这里监控服务的关闭信号， 如果服务发送了关闭信号，那么立即停止等待，往下处理
func (r *Registrar) sleep(d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-r.ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
