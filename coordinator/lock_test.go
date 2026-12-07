package main

import (
	"context"
	"testing"
)

func TestLock(t *testing.T) {
	ctx := context.Background()
	needRedis(t)
	rdb.Del(ctx, "lock:testkey")
	tok1, got1, _ := tryLock(ctx, "testkey")
	_, got2, _ := tryLock(ctx, "testkey")
	if !got1 || got2 {
		t.Fatal("first must win, second must lose:", got1, got2)
	}
	unlock(ctx, "testkey", "wrong-token")
	if _, got, _ := tryLock(ctx, "testkey"); got {
		t.Fatal("a wrong token must not release the lock")
	}
	unlock(ctx, "testkey", tok1)
	if _, got, _ := tryLock(ctx, "testkey"); !got {
		t.Fatal("the right token must release the lock")
	}
	rdb.Del(ctx, "lock:testkey")
}
