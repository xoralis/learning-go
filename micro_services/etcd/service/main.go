package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

const (
	etcdEndpoint = "127.0.0.1:2379"
	serviceName  = "user-service"
	ttl          = 5
)

var serviceAddr string

func main() {
	flag.StringVar(&serviceAddr, "addr", "127.0.0.1:8001", "service address")
	flag.Parse()

	// 1. 启动http服务
	go startHTTPService()
	// 2. 注册服务到etcd
	err := registerService()
	if err != nil {
		log.Fatal(err)
	}
	select {}
}

func startHTTPService() {
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		msg := fmt.Sprintf("hello from user-service, addr= %s", serviceAddr)
		w.Write([]byte(msg))
	})
	log.Println("HTTP service listening on", serviceAddr)

	err := http.ListenAndServe(serviceAddr, nil)
	if err != nil {
		log.Fatal(err)
	}

}

func registerService() error {
	// 1. 创建etcd客户端
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{etcdEndpoint},
		DialTimeout: 3 * time.Second,
	})
	if err != nil {
		return err
	}
	// 2. 创建租约,得到一个响应
	leaseResp, err := cli.Grant(context.Background(), ttl)
	if err != nil {
		return err
	}
	// 3. 注册服务key
	//
	// key 类似 ： /service/user/service/127.0.0.1：8001
	//
	// value 类似 : 127.0.0.1:8001
	key := fmt.Sprintf("/services/%s/%s", serviceName, serviceAddr)
	value := serviceAddr
	_, err = cli.Put(
		context.Background(),
		key,
		value,
		clientv3.WithLease(leaseResp.ID),
	)
	if err != nil {
		return err
	}
	log.Println("register service success")
	log.Println("key:", key)
	log.Println("value:", value)
	// 4. 自动续租
	keepAliveChan, err := cli.KeepAlive(context.Background(), leaseResp.ID)
	if err != nil {
		return err
	}
	go func() {
		for resp := range keepAliveChan {
			if resp == nil {
				log.Println("keep alive channel closed")
				return
			}
			log.Println("keep alive success, lease id:", resp.ID)
		}

	}()
	return nil

}
