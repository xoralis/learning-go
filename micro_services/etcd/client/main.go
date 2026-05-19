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
		callService(addr)
		time.Sleep(2 * time.Second)

	}

}

func callService(addr string) {
	url := "http://" + addr + "/hello"
	resp, err := http.Get(url)
	if err != nil {
		log.Println("call failed:", err)
		return

	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("read body failed:", err)
		return
	}
	log.Println("call:", addr, "response:", string(body))
}

type Resolver struct {
	// etcd客户端
	cli *clientv3.Client
	// 服务名称
	serviceName string
	// key 前缀
	prefix string
	// addrs锁
	mu sync.RWMutex
	// 服务地址
	addrs []string
	// 获取地址的索引，用于获取addrs的一个服务地址进行返回给服务客户端使用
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
	var addrs []string
	for _, kv := range resp.Kvs {
		addrs = append(addrs, string(kv.Value))
	}
	r.mu.Lock()
	r.addrs = addrs
	r.index = 0
	r.mu.Unlock()
	revision := resp.Header.Revision
	log.Println("initial service list:", addrs)
	log.Println("initial revision:", revision)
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
			value := string(event.Kv.Value)
			switch event.Type {
			case clientv3.EventTypePut:
				log.Println("service online:", key, value)
				r.add(value)
			case clientv3.EventTypeDelete:
				log.Println("service offine:", key)
				addr := r.extractAddrFromKey(key)
				r.remove(addr)

			}
		}
	}
	log.Println("watch channel closed")
}

func (r *Resolver) Next() (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.addrs) == 0 {
		return "", fmt.Errorf("no available service instances")
	}
	addr := r.addrs[r.index%len(r.addrs)]
	r.index++
	return addr, nil
}

func (r *Resolver) add(addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	// 避免重复添加
	for _, existing := range r.addrs {
		if existing == addr {
			return
		}
	}
	r.addrs = append(r.addrs, addr)
	log.Println("current service list:", r.addrs)
}

func (r *Resolver) remove(addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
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
	log.Println("current service list:", r.addrs)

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
