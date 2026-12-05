package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"gosearch/shard"

	"github.com/blevesearch/bleve/v2"
)

const nShards = 8
const batchSize = 500

type Article struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func main() {
	os.RemoveAll("shards")
	os.MkdirAll("shards", 0o755)

	indexes := make([]bleve.Index, nShards)
	batches := make([]*bleve.Batch, nShards)
	pending := make([]int, nShards)
	for i := range indexes {
		idx, err := bleve.New(fmt.Sprintf("shards/shard-%d.bleve", i), bleve.NewIndexMapping())
		if err != nil {
			panic(err)
		}
		indexes[i] = idx
		batches[i] = idx.NewBatch()
	}

	f, _ := os.Open("articles.jsonl")
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)

	start := time.Now()
	for sc.Scan() {
		var a Article
		if json.Unmarshal(sc.Bytes(), &a) != nil {
			continue
		}
		s := shard.Of(a.ID, nShards) // the SAME rule as in step 1
		if err := batches[s].Index(fmt.Sprint(a.ID), a); err != nil {
			panic(err)
		}
		pending[s]++
		if pending[s] >= batchSize {
			if err := indexes[s].Batch(batches[s]); err != nil {
				panic(err)
			}
			batches[s] = indexes[s].NewBatch()
			pending[s] = 0
		}
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	for i := range indexes {
		if err := indexes[i].Batch(batches[i]); err != nil {
			panic(err)
		}
		n, _ := indexes[i].DocCount()
		fmt.Printf("shard %d: %d docs\n", i, n)
		indexes[i].Close()
	}
	fmt.Println("done in", time.Since(start))
}
