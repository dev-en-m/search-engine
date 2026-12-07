package main

import (
	"context"
	"testing"
)

func needRedis(t *testing.T) {
	t.Helper()
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		t.Skip("Redis is not running on localhost:6379. Run: make up")
	}
}
