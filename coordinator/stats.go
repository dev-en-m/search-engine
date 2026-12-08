package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

// shardSearches counts requests that went to the shards.
var shardSearches atomic.Int64

func init() {
	http.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, shardSearches.Load())
	})
}
