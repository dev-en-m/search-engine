package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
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

func withCache(next http.HandlerFunc) http.HandlerFunc {
	if os.Getenv("NOCACHE") != "" {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		key := cacheKey(r.URL.Query().Get("q"))
		if data, ok := cacheGet(r.Context(), key); ok {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Cache", "hit")
			w.Write(data)
			return
		}
		w.Header().Set("X-Cache", "miss")
		c := &capture{ResponseWriter: w, status: 200}
		next(c, r)
		if c.status == 200 && complete(c.buf.Bytes()) {
			cachePut(r.Context(), key, c.buf.Bytes())
		}
	}
}

// complete: true only if every shard we asked did answer.
func complete(body []byte) bool {
	var v struct {
		Answered int `json:"shards_answered"`
	}
	return json.Unmarshal(body, &v) == nil &&
		v.Answered > 0 && v.Answered == len(currentShards())
}
