package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Hit struct {
	ID    string  `json:"id"`
	Title string  `json:"title"`
	Score float64 `json:"score"`
}

type shardReply struct {
	Shard int   `json:"shard"`
	Total int   `json:"total"`
	Hits  []Hit `json:"hits"`
}

var client = &http.Client{
	Timeout: 2 * time.Second,
	Transport: &http.Transport{
		MaxIdleConnsPerHost: 100, // keep up to 100 open connections for each shard
		IdleConnTimeout:     90 * time.Second,
	},
}

// Each shard returns this many candidates (8 shards x 25 = 200).
const candidatesPerShard = 25

func askShard(ctx context.Context, base, q string) (shardReply, error) {
	var r shardReply
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		base+"/search?q="+url.QueryEscape(q)+"&size="+strconv.Itoa(candidatesPerShard), nil)
	if err != nil {
		return r, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return r, err
	}
	defer resp.Body.Close()
	err = json.NewDecoder(resp.Body).Decode(&r)
	return r, err
}
