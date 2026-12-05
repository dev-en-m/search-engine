package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

func register(shardID int) {
	addr := os.Getenv("ETCD_ADDR")
	if addr == "" {
		return
	}
	cli, err := clientv3.New(clientv3.Config{
		Endpoints: []string{addr}, DialTimeout: 3 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}
	key := fmt.Sprintf("/shards/%d", shardID)
	url := fmt.Sprintf("http://localhost:%d", 9000+shardID)
	go func() {
		for { // try again and again
			if err := registerOnce(cli, key, url); err != nil {
				log.Println("register failed, will retry:", err)
			}
			time.Sleep(time.Second)
		}
	}()
}

// registerOnce returns when the lease is lost or an error happens.
func registerOnce(cli *clientv3.Client, key, url string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	lease, err := cli.Grant(ctx, 5)
	if err != nil {
		return err
	}
	if _, err = cli.Put(ctx, key, url, clientv3.WithLease(lease.ID)); err != nil {
		return err
	}
	ka, err := cli.KeepAlive(context.Background(), lease.ID)
	if err != nil {
		return err
	}
	log.Printf("registered %s -> %s", key, url)
	for range ka {
	}
	log.Println("lease lost")
	return nil
}
