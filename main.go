package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
)

// Our tiny "Wikipedia": 5 hard-coded documents.
var docs = map[int]string{
	1: "The cat sat on the mat",
	2: "Dogs chase the ball in the park",
	3: "A black cat and a white dog",
	4: "The park has a big tree",
	5: "Birds sing in the tree",
}

// tokenize turns "The Cat sat" into ["the", "cat", "sat"].
func tokenize(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

// buildIndex makes the "back of the book" index: word -> doc IDs.
func buildIndex(docs map[int]string) map[string][]int {
	// Visit docs in ID order, so each ID list is sorted.
	ids := make([]int, 0, len(docs))
	for id := range docs {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	index := make(map[string][]int)
	for _, id := range ids {
		seen := make(map[string]bool) // "the" two times in a doc = one entry
		for _, word := range tokenize(docs[id]) {
			if !seen[word] {
				index[word] = append(index[word], id)
				seen[word] = true
			}
		}
	}
	return index
}

func main() {
	index := buildIndex(docs)
	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		q := strings.ToLower(r.URL.Query().Get("q"))
		hits := index[q] // the fast part: one map lookup

		if hits == nil {
			hits = []int{} // return empty slice instead of null
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"query": q,
			"hits":  hits,
		})
	})

	fmt.Println("listening on :8080")
	http.ListenAndServe(":8080", nil)
}
