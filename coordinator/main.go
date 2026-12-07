package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sort"
	"time"
)

type result struct {
	reply shardReply
	err   error
	base  string
}

func main() {

	go discover("localhost:2379")

	http.Handle("/", http.FileServer(http.Dir("ui")))
	http.HandleFunc("/search", withCache(withAsked(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		start := time.Now()

		// A shard that needs more than 200 ms is cut off.
		ctx, cancel := context.WithTimeout(r.Context(), 200*time.Millisecond)
		defer cancel()

		urls := route(r.URL.Query().Get("q"), currentShards())

		results := make(chan result, len(urls))
		for _, base := range urls {
			go func(base string) {
				reply, err := askShard(ctx, base, q)
				results <- result{reply, err, base}
			}(base)
		}

		all := []Hit{}
		total, answered := 0, 0
		for range urls {
			res := <-results
			if res.err != nil {
				log.Println("shard error:", res.base, res.err)
				continue
			}
			all = append(all, res.reply.Hits...)
			total += res.reply.Total
			answered++
		}

		sort.Slice(all, func(i, j int) bool { return all[i].Score > all[j].Score })
		ranking := "keyword"
		if os.Getenv("NOHYBRID") == "" {
			if ranked, ok := rerank(r.Context(), q, all); ok {
				all, ranking = ranked, "hybrid"
			}
		}
		if len(all) > 10 {
			all = all[:10]
		}
		json.NewEncoder(w).Encode(map[string]any{
			"query": q, "total": total, "hits": all, "ranking": ranking,
			"shards_answered": answered, "took": time.Since(start).String(),
		})
	})))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
