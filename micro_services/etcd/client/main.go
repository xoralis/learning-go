package main

import (
	"context"
	"encoding/json"
	"flag"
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

type ServiceInfo struct {
	Name     string `json:"name"`
	Addr     string `json:"addr"`
	Protocol string `json:"protocol"`
	Version  string `json:"version"`
	Weight   int    `json:"weight"`
}

var (
	wantVersion  string
	wantProtocol string
)

func main() {
	flag.StringVar(&wantVersion, "version", "v1", "wanted service version, empty means all versions")
	flag.StringVar(&wantProtocol, "protocol", "http", "wanted service protocol")
	flag.Parse()
	resolver, err := NewResolver([]string{etcdEndpoint},
		serviceName,
		wantVersion,
		wantProtocol,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer resolver.Close()
	// 每 2s 调用一次服务
	for {
		info, err := resolver.Next()
		if err != nil {
			log.Println("get service addr failed:", err)
			time.Sleep(2 * time.Second)
			continue
		}
		err = callService(info)
		if err != nil {
			log.Println("call", info.Addr, "failed:", err)
			// 调用失败，将该实例临时标记为 unhealthy
			resolver.MarkUnhealthy(info.Addr, err)

		}
		time.Sleep(2 * time.Second)

	}

}

func callService(info ServiceInfo) error {
	if info.Protocol != "http" {
		return fmt.Errorf("unsupported protocol: %s", info.Protocol)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	url := "http://" + info.Addr + "/hello"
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
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("bad status: %d, body=%s", resp.StatusCode, string(body))
	}
	log.Printf("call add=%s version=%s weight=%d response=%s\n",
		info.Addr,
		info.Version,
		info.Weight,
		string(body),
	)
	return nil
}

// 服务状态实例
type Instance struct {
	Info      ServiceInfo
	Healthy   bool
	FailCount int
	LastErr   string
	// 加权轮询使用
	CurrentWeight int
}

type Resolver struct {
	// etcd客户端
	cli *clientv3.Client
	// 服务名称
	serviceName string
	// 服务版本
	wantVersion string
	// 服务通信协议
	wantProtocol string
	// 服务前缀
	prefix string
	// 锁
	mu sync.RWMutex
	// 切片存储发现的服务地址，用于轮询
	addrs []string
	// 服务地址状态实例，用于判断服务是否可以正常访问
	instance map[string]*Instance
	// 获取地址的索引，用于获取order的一个服务地址进行返回给服务客户端使用
	// index int
	// 控制 Resolver 的生命周期，比如 Resolver 关闭时通知 Watch 停止监听
	ctx    context.Context
	cancel context.CancelFunc
}

func NewResolver(endpoints []string, serviceName string, wantVersion string, wantProtocol string) (*Resolver, error) {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 3 * time.Second,
	})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	r := &Resolver{
		cli:          cli,
		serviceName:  serviceName,
		wantVersion:  wantVersion,
		wantProtocol: wantProtocol,
		prefix:       fmt.Sprintf("/services/%s/", serviceName),
		instance:     make(map[string]*Instance),
		ctx:          ctx,
		cancel:       cancel,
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
		info, err := r.parseServiceInfo(kv.Value, r.serviceName)
		if err != nil {
			log.Println("parse service info failed:", err)
			continue
		}
		if !r.match(info) {
			continue
		}
		r.addOrUpdateLocked(info, true)
	}

	revision := resp.Header.Revision
	log.Println("initial revision:", revision)
	log.Println("initial version:", r.wantVersion)
	log.Println("initial protocol:", r.wantProtocol)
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
			switch event.Type {
			case clientv3.EventTypePut:
				info, err := r.parseServiceInfo(event.Kv.Value, r.serviceName)
				if err != nil {
					log.Println("parse service info failed:", err)
					continue
				}
				if r.match(info) {
					log.Println("service online:", info)
					r.add(info)
				} else {
					// 如果同一个 addr 的服务元数据变了，比如从 v1 变成 v2
					// 当前客户端不再匹配， 就从本地缓存移除
					log.Println("service not match, ingore:", info)
					r.remove(info.Addr)
				}
			case clientv3.EventTypeDelete:
				addr := r.extractAddrFromKey(key)
				log.Println("service offine:", key)
				r.remove(addr)

			}
		}
	}
	log.Println("watch channel closed")
}

// 加权轮询获得服务端请求地址
func (r *Resolver) Next() (ServiceInfo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.instance) == 0 {
		return ServiceInfo{}, fmt.Errorf("no available service instances")
	}
	var best *Instance
	totalWeight := 0
	for _, addr := range r.addrs {
		inst, ok := r.instance[addr]
		if !ok {
			continue
		}
		if !inst.Healthy {
			continue
		}
		weight := inst.Info.Weight
		if weight <= 0 {
			weight = 1
		}
		inst.CurrentWeight += weight
		totalWeight += weight
		if best == nil || inst.CurrentWeight > best.CurrentWeight {
			best = inst
		}
	}
	if best == nil {
		return ServiceInfo{}, fmt.Errorf("no healthy service instances")
	}
	best.CurrentWeight -= totalWeight
	return best.Info, nil

}

// 判断服务端配置元数据是否与当前客户端匹配
func (r *Resolver) match(info ServiceInfo) bool {
	if info.Name != r.serviceName {
		return false
	}
	if r.wantVersion != "" && info.Version != r.wantVersion {
		return false
	}
	if wantProtocol != "" && info.Protocol != r.wantProtocol {
		return false
	}
	return true
}

func (r *Resolver) add(info ServiceInfo) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.addOrUpdateLocked(info, true)
	log.Println("current healthy service list:", r.healthyListLocked())
	log.Println("current unhealthy service list:", r.unhealthyListLocked())
}

// 内部无锁操作
func (r *Resolver) addOrUpdateLocked(info ServiceInfo, healthy bool) {
	r.setDefaultServiceInfo(&info, r.serviceName)
	if info.Addr == "" {
		return
	}
	if inst, ok := r.instance[info.Addr]; ok {
		inst.Info = info
		// 如果服务重复 put， 就认为重新上线， 恢复为 healthy 状态
		inst.Healthy = healthy
		if healthy {
			inst.FailCount = 0
			inst.LastErr = ""
		}
		return
	}
	// 新 put 的实例，加入到本地缓存
	r.instance[info.Addr] = &Instance{
		Info:    info,
		Healthy: healthy,
	}
	r.addrs = append(r.addrs, info.Addr)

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
	// if r.index >= len(r.addrs) {
	// 	r.index = 0
	// }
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
			unhealthyInfos := r.unhealthySnapshot()
			if len(unhealthyInfos) == 0 {
				continue
			}
			log.Println("health check unhealthy instances:", unhealthyInfos)
			for _, info := range unhealthyInfos {
				ok := r.checkHealth(info)
				if ok {
					r.markHealthy(info.Addr)
				} else {
					log.Println("health check failed:", info.Addr)
				}

			}
		}
	}
}

func (r *Resolver) unhealthySnapshot() []ServiceInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	unhealthyInfos := make([]ServiceInfo, 0)
	for _, addr := range r.addrs {
		inst, ok := r.instance[addr]
		if !ok {
			continue
		}
		if !inst.Healthy {
			unhealthyInfos = append(unhealthyInfos, inst.Info)
		}
	}
	return unhealthyInfos
}

func (r *Resolver) checkHealth(info ServiceInfo) bool {
	if info.Protocol != "http" {
		return false
	}
	ctx, cancel := context.WithTimeout(r.ctx, 1*time.Second)
	defer cancel()
	url := "http://" + info.Addr + "/health"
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

func (r *Resolver) parseServiceInfo(value []byte, defaultName string) (ServiceInfo, error) {
	var info ServiceInfo
	err := json.Unmarshal(value, &info)
	if err == nil && info.Addr != "" {
		r.setDefaultServiceInfo(&info, defaultName)
	}
	return info, nil
	//
}

// 缺失项设置为默认值
func (r *Resolver) setDefaultServiceInfo(info *ServiceInfo, defaultName string) {
	if info.Name == "" {
		info.Name = defaultName
	}
	if info.Protocol == "" {
		info.Protocol = "http"
	}
	if info.Version == "" {
		info.Version = "v1"
	}
	if info.Weight <= 0 {
		info.Weight = 1
	}
}

func (r *Resolver) Close() {
	r.cancel()
	r.cli.Close()
}
