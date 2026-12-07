package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/blevesearch/bleve/v2"
)

type Hit struct {
	ID    string  `json:"id"`
	Title string  `json:"title"`
	Score float64 `json:"score"`
}

func main() {
	id := flag.Int("shard", 0, "shard number, 0 to 7")
	port := flag.Int("port", 8080, "port to listen on")
	dir := flag.String("dir", "shards", "folder with the shard indexes")
	flag.Parse()

	index, err := bleve.Open(fmt.Sprintf("%s/shard-%d.bleve", *dir, *id))
	if err != nil {
		log.Fatal(err)
	}

	register(*id)

	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		req := bleve.NewSearchRequest(bleve.NewMatchQuery(r.URL.Query().Get("q")))
		size := 10
		if s, err := strconv.Atoi(r.URL.Query().Get("size")); err == nil && s > 0 && s <= 100 {
			size = s
		}
		req.Size = size
		req.Fields = []string{"title"}
		res, err := index.Search(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		hits := []Hit{}
		for _, h := range res.Hits {
			t, _ := h.Fields["title"].(string)
			hits = append(hits, Hit{h.ID, t, h.Score})
		}
		json.NewEncoder(w).Encode(map[string]any{"shard": *id, "total": res.Total, "hits": hits})
	})

	http.HandleFunc("/count", func(w http.ResponseWriter, r *http.Request) {
		n, _ := index.DocCount()
		json.NewEncoder(w).Encode(map[string]any{"shard": *id, "docs": n})
	})

	fmt.Printf("shard %d listening on :%d\n", *id, *port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), nil))
}
