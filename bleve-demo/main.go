package main

import (
	"fmt"
	"os"

	"github.com/blevesearch/bleve/v2"
)

var docs = map[string]string{
	"1": "The cat sat on the mat",
	"2": "Dogs chase the ball in the park",
	"3": "A black cat and a white dog",
	"4": "The park has a big tree",
	"5": "Birds sing in the tree",
}

func main() {
	os.RemoveAll("demo.bleve") // start fresh at each run
	index, err := bleve.New("demo.bleve", bleve.NewIndexMapping())
	if err != nil {
		panic(err)
	}
	for id, text := range docs {
		if err := index.Index(id, map[string]string{"body": text}); err != nil {
			panic(err)
		}
	}

	req := bleve.NewSearchRequest(bleve.NewMatchQuery("cat"))
	res, err := index.Search(req)
	if err != nil {
		panic(err)
	}
	for _, hit := range res.Hits {
		fmt.Println(hit.ID, hit.Score)
	}
}
