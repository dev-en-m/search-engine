package main

import "testing"

func TestCacheKey(t *testing.T) {
	a := cacheKey("Volcano")
	b := cacheKey("  volcano ")
	c := cacheKey("lava")
	if a != b {
		t.Fatal("same query, different key")
	}
	if a == c {
		t.Fatal("different queries, same key")
	}
	t.Log("key for volcano:", a, "length:", len(a))
}
