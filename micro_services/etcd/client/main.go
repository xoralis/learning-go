package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

const (
	etcdEndpoint = "127.0.0.1:2379"
	serviceName  = "user-service"
)

func main() {
	// 1. 从etcd获取地址
	addr, err := discoverService(serviceName)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("discover service addr:", addr)
	// 2. 调用服务
	url := "http://" + addr + "/hello"
	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)

	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("response:", string(body))

}

func discoverService(serviceName string) (string, error) {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{etcdEndpoint},
		DialTimeout: 3 * time.Second,
	})
	if err != nil {
		return "", err
	}
	defer cli.Close()

	prefix := fmt.Sprintf("/services/%s/", serviceName)
	resp, err := cli.Get(
		context.Background(),
		prefix,
		clientv3.WithPrefix(),
	)
	if err != nil {
		return "", err
	}
	if len(resp.Kvs) == 0 {
		return "", fmt.Errorf("service not found: %s", serviceName)
	}
	// 最小实现：直接取第一个
	addr := string(resp.Kvs[0].Value)
	return addr, nil
}
