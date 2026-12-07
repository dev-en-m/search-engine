package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"time"
)

// capture copies what the handler writes, so we can save it.
type capture struct {
	http.ResponseWriter
	buf    bytes.Buffer
	status int
}

func (c *capture) WriteHeader(code int) {
	c.status = code
	c.ResponseWriter.WriteHeader(code)
}

func (c *capture) Write(b []byte) (int, error) {
	c.buf.Write(b)
	return c.ResponseWriter.Write(b)
}

const waitMax = 300 * time.Millisecond

func withCache(next http.HandlerFunc) http.HandlerFunc {
	if os.Getenv("NOCACHE") != "" {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		q := r.URL.Query().Get("q")
		key := cacheKey(q)
		if data, ok := cacheGet(ctx, key); ok {
			serve(w, data, "hit")
			return
		}
		token, got, err := tryLock(ctx, key)
		if err == nil && !got { // someone else is working: wait
			if data, ok := waitForCache(ctx, key); ok {
				serve(w, data, "wait-hit")
				return
			}
		}
		if got {
			defer unlock(context.Background(), key, token)
			if data, ok := cacheGet(ctx, key); ok {
				serve(w, data, "hit")
				return
			}
		}
		w.Header().Set("X-Cache", "miss")
		shardSearches.Add(1)
		c := &capture{ResponseWriter: w, status: 200}
		next(c, r)
		if c.status == 200 {
			saveAnswer(ctx, key, q, c.buf.Bytes())
		}
	}
}

func serve(w http.ResponseWriter, data []byte, how string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Cache", how)
	w.Write(data)
}

// waitForCache checks the cache every 10 ms, up to waitMax.
func waitForCache(ctx context.Context, key string) ([]byte, bool) {
	deadline := time.Now().Add(waitMax)
	for time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		if data, ok := cacheGet(ctx, key); ok {
			return data, true
		}
	}
	return nil, false
}

// saveAnswer: full answers live 5 min. Partial answers, and answers
// that fell back to keyword ranking, live 2 s. A stampede still
// collapses to one search, and a recovered service shows in 2 s.
func saveAnswer(ctx context.Context, key string, q string, body []byte) {
	var v struct {
		Answered int    `json:"shards_answered"`
		Ranking  string `json:"ranking"`
	}
	if json.Unmarshal(body, &v) != nil || v.Answered == 0 {
		return // nothing useful to save
	}

	full := v.Answered == len(route(q, currentShards()))
	fallback := v.Ranking == "keyword" && os.Getenv("NOHYBRID") == ""
	if full && !fallback {
		cachePut(ctx, key, body)
	} else {
		cachePutFor(ctx, key, body, partialTTL)
	}
}
