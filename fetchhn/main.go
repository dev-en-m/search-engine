package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

const target = 10000
const api = "https://hn.algolia.com/api/v1/search_by_date"

type resp struct {
	Hits []struct {
		ID        string `json:"objectID"`
		Title     string `json:"title"`
		URL       string `json:"url"`
		Text      string `json:"story_text"`
		CreatedAt int64  `json:"created_at_i"`
	} `json:"hits"`
}

func fetch(c *http.Client, base string, want int, w io.Writer) (int, error) {
	enc := json.NewEncoder(w)
	n := 0
	before := ""
	seen := map[string]bool{}
	for n < want {
		start := n
		q := url.Values{"tags": {"story"}, "hitsPerPage": {"1000"}}
		if before != "" {
			q.Set("numericFilters", "created_at_i<="+before)
		}
		res, err := c.Get(base + "?" + q.Encode())
		if err != nil {
			return n, err
		}
		var r resp
		if res.StatusCode != 200 {
			res.Body.Close()
			return n, fmt.Errorf("status %d", res.StatusCode)
		}
		err = json.NewDecoder(res.Body).Decode(&r)
		res.Body.Close()
		if err != nil {
			return n, err
		}
		for _, h := range r.Hits {
			before = strconv.FormatInt(h.CreatedAt, 10)
			id, _ := strconv.Atoi(h.ID)
			body := h.Text
			if body == "" {
				body = h.URL
			}
			if h.Title == "" || n >= want || seen[h.ID] {
				continue
			}
			seen[h.ID] = true
			enc.Encode(map[string]any{"id": id, "title": h.Title, "body": body})
			n++
		}
		if n == start {
			break
		}
	}
	return n, nil
}

func run(base string, want int, path string) error {
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()
	w := bufio.NewWriter(out)
	n, err := fetch(&http.Client{Timeout: 30 * time.Second}, base, want, w)
	w.Flush()
	fmt.Println("wrote", n, "posts to", path)
	return err
}

func main() {
	if err := run(api, target, "articles.jsonl"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
