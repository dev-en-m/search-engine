package main

import (
	"context"
	"testing"
)

func TestCacheRoundTrip(t *testing.T) {
	ctx := context.Background()
	needRedis(t)
	key := cacheKey("test-roundtrip")
	cachePut(ctx, key, []byte(`{"hello":"world"}`))
	got, ok := cacheGet(ctx, key)
	if !ok || string(got) != `{"hello":"world"}` {
		t.Fatal("round trip failed:", ok, string(got))
	}
	ttl := rdb.TTL(ctx, key).Val()
	t.Log("ttl:", ttl)
	if ttl <= 0 {
		t.Fatal("key has no TTL")
	}
}
