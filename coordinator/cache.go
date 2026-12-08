package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"time"

	"github.com/redis/go-redis/v9"
)

const cacheTTL = 5 * time.Minute

// Short timeouts: a slow Redis must not make search slow.
var rdb = redis.NewClient(&redis.Options{
	Addr:          "localhost:6379",
	DialTimeout:   100 * time.Millisecond,
	ReadTimeout:   100 * time.Millisecond,
	WriteTimeout:  100 * time.Millisecond,
	MaxRetries:    -1, // no retries: a cache must fail fast
	DialerRetries: 1,  // one dial attempt, no waiting
})

func cacheGet(ctx context.Context, key string) ([]byte, bool) {
	zipped, err := rdb.Get(ctx, key).Bytes()
	if err != nil {
		return nil, false // miss, or Redis is down
	}
	zr, err := gzip.NewReader(bytes.NewReader(zipped))
	if err != nil {
		return nil, false
	}
	defer zr.Close()
	data, err := io.ReadAll(zr)
	return data, err == nil
}

const partialTTL = 2 * time.Second

func cachePut(ctx context.Context, key string, data []byte) {
	cachePutFor(ctx, key, data, cacheTTL)
}

func cachePutFor(ctx context.Context, key string, data []byte, ttl time.Duration) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Write(data)
	zw.Close()
	rdb.Set(ctx, key, buf.Bytes(), ttl)
}
