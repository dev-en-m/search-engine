package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// withAsked adds a header with the number of shards this query will ask.
func withAsked(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n := len(route(r.URL.Query().Get("q"), currentShards()))
		w.Header().Set("X-Shards-Asked", strconv.Itoa(n))
		next(w, r)
	}
}

// hotmap: word -> shard numbers that have it. A missing word = ask all.
var hotmap = loadHotmap("hotmap.json")

func loadHotmap(path string) map[string][]int {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	m := map[string][]int{}
	json.Unmarshal(data, &m)
	return m
}

// shardNum reads the shard number from a URL like http://localhost:9003.
func shardNum(u string) int {
	p, err := url.Parse(u)
	if err != nil {
		return -1
	}
	port, _ := strconv.Atoi(p.Port())
	return port - 9000
}

// route picks the shard URLs for a query.
func route(q string, live []string) []string {
	words := strings.Fields(strings.ToLower(q))
	if hotmap == nil || len(words) == 0 || os.Getenv("NOROUTE") != "" {
		return live
	}
	want := map[int]bool{}
	for _, w := range words {
		shards, ok := hotmap[w]
		if !ok {
			return live // unknown word: ask everyone
		}
		for _, s := range shards {
			want[s] = true
		}
	}
	var out []string
	for _, u := range live {
		if want[shardNum(u)] {
			out = append(out, u)
		}
	}
	if len(out) == 0 {
		return live
	}
	return out
}
