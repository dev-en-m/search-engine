package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/blevesearch/bleve/v2"
)

func main() {
	index, err := bleve.Open("wiki.bleve")
	if err != nil {
		panic(err)
	}
	q := strings.Join(os.Args[1:], " ")

	req := bleve.NewSearchRequest(bleve.NewMatchQuery(q))
	req.Size = 10
	req.Fields = []string{"title"}

	start := time.Now()
	res, err := index.Search(req)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d matches in %v\n", res.Total, time.Since(start))
	for i, h := range res.Hits {
		fmt.Printf("%2d  %.3f  %v\n", i+1, h.Score, h.Fields["title"])
	}
}
