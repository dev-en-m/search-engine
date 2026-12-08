package main

import (
	"context"
	"log"
	"os"
	"sort"
	"strconv"
	"time"

	"gosearch/embed"
	"gosearch/vectors"
)

const (
	embedTimeout = 150 * time.Millisecond // if Ollama is slower, skip it
)

var alpha = envFloat("ALPHA", 0.3)

func envFloat(name string, def float64) float64 {
	s := os.Getenv(name)
	if s == "" {
		return def
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return def
	}
	return f
}

var docVecs map[int64][]float32 // nil if vectors.bin is missing

func init() {
	m, err := vectors.Load("vectors.bin")
	if err != nil {
		log.Println("no vectors, keyword only:", err)
		return
	}
	docVecs = m
	go func() {
		warmUp()
		for range time.Tick(2 * time.Minute) {
			warmUp()
		}
	}()
	log.Println("vectors loaded:", len(m))
}

// rerank blends keyword and meaning scores. ok=false: keep keyword order.
func rerank(ctx context.Context, q string, hits []Hit) ([]Hit, bool) {
	if docVecs == nil || len(hits) == 0 || hits[0].Score <= 0 {
		return hits, false
	}
	ctx, cancel := context.WithTimeout(ctx, embedTimeout)
	defer cancel()
	qv, err := embed.TextsCtx(ctx, []string{q})
	if err != nil || len(qv) != 1 || len(qv[0]) != vectors.Dim {
		log.Println("embed failed, keyword only:", err)
		return hits, false
	}
	top := hits[0].Score // hits come sorted, best first
	out := make([]Hit, len(hits))
	for i, h := range hits {
		id, _ := strconv.ParseInt(h.ID, 10, 64)
		meaning := 0.0
		if v, ok := docVecs[id]; ok {
			meaning = float64(embed.Dot(qv[0], v))
		}
		h.Score = alpha*(h.Score/top) + (1-alpha)*meaning
		out[i] = h
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out, true
}

func warmUp() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := embed.TextsCtx(ctx, []string{"warm up"}); err != nil {
		log.Println("warm-up failed:", err)
	}
}
