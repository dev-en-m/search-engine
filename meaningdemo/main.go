package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"gosearch/embed"
	"gosearch/vectors"
)

func main() {
	vecs, err := vectors.Load("vectors.bin")
	if err != nil {
		panic(err)
	}
	fmt.Println("vectors loaded:", len(vecs))
	titles := map[int64]string{}
	f, _ := os.Open("articles.jsonl")
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var a struct {
			ID    int64  `json:"id"`
			Title string `json:"title"`
		}
		if json.Unmarshal(sc.Bytes(), &a) == nil {
			titles[a.ID] = a.Title
		}
	}
	qv, err := embed.Texts([]string{os.Args[1]})
	if err != nil {
		panic(err)
	}
	type hit struct {
		id    int64
		score float32
	}
	var hits []hit
	for id, v := range vecs {
		hits = append(hits, hit{id, embed.Dot(qv[0], v)})
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	for _, h := range hits[:10] {
		fmt.Printf("%.3f  %s\n", h.score, titles[h.id])
	}
}
