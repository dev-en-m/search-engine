package main

import (
	"context"
	"log"
	"sync"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

var (
	mu       sync.RWMutex
	liveURLs []string
)

// currentShards returns a copy of the live list.
func currentShards() []string {
	mu.RLock()
	defer mu.RUnlock()
	return append([]string(nil), liveURLs...)
}

func discover(addr string) {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints: []string{addr}, DialTimeout: 3 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}
	for {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		resp, err := cli.Get(ctx, "/shards/", clientv3.WithPrefix())
		cancel()
		if err != nil {
			log.Println("etcd error, keeping old list:", err)
		} else {
			urls := []string{}
			for _, kv := range resp.Kvs {
				urls = append(urls, string(kv.Value))
			}
			mu.Lock()
			liveURLs = urls
			mu.Unlock()
		}
		time.Sleep(time.Second)
	}
}
