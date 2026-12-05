package main

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestStoppedRedis(t *testing.T) {
	for _, addr := range []string{"localhost:6379", "127.0.0.1:6379"} {
		c := redis.NewClient(&redis.Options{
			Addr:         addr,
			DialTimeout:  100 * time.Millisecond,
			ReadTimeout:  100 * time.Millisecond,
			WriteTimeout: 100 * time.Millisecond,
			MaxRetries:   -1,
		})
		for i := 0; i < 3; i++ {
			start := time.Now()
			err := c.Get(context.Background(), "x").Err()
			t.Log(addr, time.Since(start), err)
		}
	}
}
