package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

const (
	etcdEndpoint = "127.0.0.1:2379"
	serviceName  = "user-service"
)

var httpClient = &http.Client{
	Timeout: 2 * time.Second,
}

func main() {
	resolver, err := NewResolver([]string{etcdEndpoint}, serviceName)
	if err != nil {
		log.Fatal(err)
	}
	defer resolver.Close()
	// 每 2s 调用一次服务
	for {
		addr, err := resolver.Next()
		if err != nil {
			log.Println("get service addr failed:", err)
			time.Sleep(2 * time.Second)
			continue
		}
		err = callService(addr)
		if err != nil {
			log.Println("call", addr, "failed:", err)
			// 调用失败，将该实例临时标记为 unhealthy
			resolver.MarkUnhealthy(addr, err)

		}
		time.Sleep(2 * time.Second)

	}

}

func callService(addr string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	url := "http://" + addr + "/hello"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err

	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	log.Println("call:", addr, "response:", string(body))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("bad status: %d, body=%s", resp.StatusCode, string(body))
	}
	return nil
}

// 服务状态实例
type Instance struct {
	Addr      string
	Healthy   bool
	FailCount int
	LastErr   string
}

type Resolver struct {
	// etcd客户端
	cli *clientv3.Client
	// 服务名称
	serviceName string
	// key 前缀
	prefix string
	// 锁
	mu sync.RWMutex
	// 切片存储发现的服务地址，用于轮询
	addrs []string
	// 服务地址状态实例，用于判断服务是否可以正常访问
	instance map[string]*Instance
	// 获取地址的索引，用于获取order的一个服务地址进行返回给服务客户端使用
	index int
	// 控制 Resolver 的生命周期，比如 Resolver 关闭时通知 Watch 停止监听
	ctx    context.Context
	cancel context.CancelFunc
}

func NewResolver(endpoints []string, serviceName string) (*Resolver, error) {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 3 * time.Second,
	})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	r := &Resolver{
		cli:         cli,
		serviceName: serviceName,
		prefix:      fmt.Sprintf("/services/%s/", serviceName),
		instance:    make(map[string]*Instance),
		ctx:         ctx,
		cancel:      cancel,
	}

	// 1. 初始化获取已有服务实例，并拿到当前版本 Revision
	//
	// 因为在这个客户端之前的已经注册的实例 watch 监听时获取不到，
	// 所以需要提前将已注册的服务 Get 到本客户端的 addrs 里面
	//
	// 由于 Get 和 Watch 之间并发原子性的，所以存在 Get 和 Watch 的间隔注册/注销了新的服务，
	// 这个间隔中的服务变更不会被 Watch
	// 因此 需要从 revision + 1 开始 Watch，就可以避免泄露事件
	revision, err := r.loadInitial()
	if err != nil {
		cli.Close()
		cancel()
		return nil, err
	}
	// 2. 后台 Watch 服务变化
	go r.watch(revision + 1)
	// 3. 后台健康检查 unhealthy 实例
	go r.healthCheckLoop()
	return r, nil

}

func (r *Resolver) loadInitial() (int64, error) {
	resp, err := r.cli.Get(
		r.ctx,
		r.prefix,
		clientv3.WithPrefix(),
	)
	if err != nil {
		return 0, err
	}
	r.mu.Lock()
	r.addrs = nil
	r.instance = make(map[string]*Instance)
	for _, kv := range resp.Kvs {
		r.addLocked(string(kv.Value), true)
	}

	revision := resp.Header.Revision
	log.Println("initial revision:", revision)
	log.Println("initial healthy list:", r.healthyListLocked())
	r.mu.Unlock()
	return revision, nil
}

func (r *Resolver) watch(startRevision int64) {
	log.Println("start watch prefix:", r.prefix)
	log.Println("watch from revision:", startRevision)
	// 向 etcd 服务端请求监听服务
	watchChan := r.cli.Watch(
		r.ctx,
		r.prefix,
		clientv3.WithPrefix(),
		clientv3.WithRev(startRevision),
	)
	// watchChan 是一个 channel ，用于存储 etcd 对每一次监听的响应
	for watchResp := range watchChan {
		// 某一次监听出现错误，打印错误，继续获取下一次监听的响应
		if watchResp.Err() != nil {
			log.Println("watch error:", watchResp.Err())
			continue
		}
		// 监听没有出现错误，判断监听响应给出的变化的事件（put/delete）
		for _, event := range watchResp.Events {
			key := string(event.Kv.Key)
			addr := string(event.Kv.Value)
			switch event.Type {
			case clientv3.EventTypePut:
				if addr == "" {
					addr = r.extractAddrFromKey(key)
				}
				log.Println("service online:", key, addr)
				r.add(addr)
			case clientv3.EventTypeDelete:
				addr := r.extractAddrFromKey(key)
				log.Println("service offine:", key)
				r.remove(addr)

			}
		}
	}
	log.Println("watch channel closed")
}

func (r *Resolver) Next() (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	total := len(r.addrs)
	if total == 0 {
		return "", fmt.Errorf("no available service instances")
	}

	// 最多尝试 total 次，只选择健康实例
	for i := 0; i < total; i++ {
		if r.index >= total {
			r.index = 0
		}
		addr := r.addrs[r.index]
		r.index = (r.index + 1) % total
		inst, ok := r.instance[addr]
		if !ok {
			continue
		}
		if inst.Healthy {
			return addr, nil
		}
	}

	return "", fmt.Errorf("no healthy service instances, total registered=%d", total)
}

func (r *Resolver) add(addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.addLocked(addr, true)
	log.Println("current healthy service list:", r.healthyListLocked())
	log.Println("current unhealthy service list:", r.unhealthyListLocked())
}

// 内部无锁操作
func (r *Resolver) addLocked(addr string, healthy bool) {
	if addr == "" {
		return
	}
	if inst, ok := r.instance[addr]; ok {
		// 如果服务重复 put， 就认为重新上线， 恢复为 healthy 状态
		inst.Healthy = healthy
		if healthy {
			inst.FailCount = 0
			inst.LastErr = ""
		}
		return
	}
	// 新 put 的实例，加入到本地缓存
	r.instance[addr] = &Instance{
		Addr:    addr,
		Healthy: healthy,
	}
	r.addrs = append(r.addrs, addr)

}
func (r *Resolver) remove(addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.instance, addr)
	newAddrs := make([]string, 0, len(r.addrs))
	for _, existing := range r.addrs {
		if existing != addr {
			newAddrs = append(newAddrs, existing)
		}
	}
	r.addrs = newAddrs
	if r.index >= len(r.addrs) {
		r.index = 0
	}
	log.Println("healthy list:", r.healthyListLocked())
	log.Println("unhealthy list:", r.unhealthyListLocked())

}

func (r *Resolver) healthCheckLoop() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.ctx.Done():
			return
		case <-ticker.C:
			unhealthyAddrs := r.unhealthySnapshot()
			if len(unhealthyAddrs) == 0 {
				continue
			}
			log.Println("health check unhealthy instances:", unhealthyAddrs)
			for _, addr := range unhealthyAddrs {
				ok := r.checkHealth(addr)
				if ok {
					r.markHealthy(addr)
				} else {
					log.Println("health check failed:", addr)
				}

			}
		}
	}
}

func (r *Resolver) unhealthySnapshot() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	unhealthyAddrs := make([]string, 0)
	for _, addr := range r.addrs {
		inst, ok := r.instance[addr]
		if !ok {
			continue
		}
		if !inst.Healthy {
			unhealthyAddrs = append(unhealthyAddrs, addr)
		}
	}
	return unhealthyAddrs
}

func (r *Resolver) checkHealth(addr string) bool {
	ctx, cancel := context.WithTimeout(r.ctx, 1*time.Second)
	defer cancel()
	url := "http://" + addr + "/health"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

func (r *Resolver) MarkUnhealthy(addr string, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	inst, ok := r.instance[addr]
	if !ok {
		return
	}
	inst.Healthy = false
	inst.FailCount++
	if err != nil {
		inst.LastErr = err.Error()
	}
	log.Println("instance status chanaged unhealthy:", addr)
	log.Println("healthy list:", r.healthyListLocked())
	log.Println("unhealthy list:", r.unhealthyListLocked())

}

func (r *Resolver) markHealthy(addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	inst, ok := r.instance[addr]
	if !ok {
		return
	}
	if !inst.Healthy {
		log.Println("instance status chanaged healthy:", addr)
	}
	inst.Healthy = true
	inst.FailCount = 0
	inst.LastErr = ""
	log.Println("healthy list:", r.healthyListLocked())
	log.Println("unhealthy list:", r.unhealthyListLocked())

}

func (r *Resolver) unhealthyListLocked() []string {
	unhealthyAddrs := make([]string, 0)
	for _, addr := range r.addrs {
		inst, ok := r.instance[addr]
		if !ok {
			continue
		}
		if !inst.Healthy {
			unhealthyAddrs = append(unhealthyAddrs, addr)
		}
	}
	return unhealthyAddrs
}

func (r *Resolver) healthyListLocked() []string {
	healthyAddrs := make([]string, 0)
	for _, addr := range r.addrs {
		inst, ok := r.instance[addr]
		if !ok {
			continue
		}
		if inst.Healthy {
			healthyAddrs = append(healthyAddrs, addr)
		}
	}
	return healthyAddrs
}

func (r *Resolver) extractAddrFromKey(key string) string {
	// key 形如： /services/user-service/127.0.0.1:8001
	//
	// 最小实现，直接取最后一段
	for i := len(key) - 1; i >= 0; i-- {
		if key[i] == '/' {
			return key[i+1:]
		}

	}
	return key
}

func (r *Resolver) Close() {
	r.cancel()
	r.cli.Close()
}
