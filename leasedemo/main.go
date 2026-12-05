package main

import (
	"context"
	"fmt"
	"log"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

func main() {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"localhost:2379"},
		DialTimeout: 3 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer cli.Close()

	ctx := context.Background()
	lease, err := cli.Grant(ctx, 5) // 5 second timer
	if err != nil {
		log.Fatal(err)
	}
	_, err = cli.Put(ctx, "/shards/demo", "hello",
		clientv3.WithLease(lease.ID))
	if err != nil {
		log.Fatal(err)
	}
	ka, err := cli.KeepAlive(ctx, lease.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("key written. Press Ctrl+C to stop me.")
	for r := range ka { // each line = one renewal
		fmt.Println("renewed, ttl =", r.TTL)
	}
}
