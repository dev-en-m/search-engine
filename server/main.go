package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/blevesearch/bleve/v2"
)

func main() {
	index, err := bleve.Open("wiki.bleve") // open ONE time, at startup
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		req := bleve.NewSearchRequest(bleve.NewMatchQuery(q))
		req.Size = 10
		req.Fields = []string{"title"}

		res, err := index.Search(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		titles := []string{}
		for _, h := range res.Hits {
			t, _ := h.Fields["title"].(string)
			titles = append(titles, t)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"query": q, "total": res.Total, "titles": titles,
		})
	})

	fmt.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
