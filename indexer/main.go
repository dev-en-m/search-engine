package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/blevesearch/bleve/v2"
)

type Article struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func main() {
	os.RemoveAll("wiki.bleve")
	index, err := bleve.New("wiki.bleve", bleve.NewIndexMapping())
	if err != nil {
		panic(err)
	}
	f, _ := os.Open("articles.jsonl")
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20) // allow long lines

	start := time.Now()
	batch := index.NewBatch()
	n := 0
	for sc.Scan() {
		var a Article
		if json.Unmarshal(sc.Bytes(), &a) != nil {
			continue
		}
		batch.Index(fmt.Sprint(a.ID), a)
		n++
		if n%500 == 0 { // send 500 docs at one time: faster
			if err := index.Batch(batch); err != nil {
				panic(err)
			}
			batch = index.NewBatch()
		}
	}
	if err := index.Batch(batch); err != nil {
		panic(err)
	}
	count, _ := index.DocCount()
	fmt.Println("indexed", count, "docs in", time.Since(start))
}
