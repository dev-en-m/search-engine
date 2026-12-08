package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

const target = 10000
const url = "https://en.wikipedia.org/w/api.php?action=query&format=json" +
	"&generator=random&grnnamespace=0&grnlimit=20" +
	"&prop=extracts&exintro=1&explaintext=1&exlimit=20"

type apiResp struct {
	Query struct {
		Pages map[string]struct {
			PageID  int    `json:"pageid"`
			Title   string `json:"title"`
			Extract string `json:"extract"`
		} `json:"pages"`
	} `json:"query"`
}

func main() {
	contact := os.Getenv("WIKI_CONTACT")
	if contact == "" {
		fmt.Fprintln(os.Stderr, "Set WIKI_CONTACT to your email or a web page. Wikimedia requires contact info.")
		os.Exit(1)
	}
	out, _ := os.Create("articles.jsonl")
	defer out.Close()
	w := bufio.NewWriter(out)
	enc := json.NewEncoder(w)
	client := &http.Client{Timeout: 30 * time.Second}
	seen := map[int]bool{}
	fails := 0

	for len(seen) < target && fails < 10 {
		req, _ := http.NewRequest("GET", url, nil)
		req.Header.Set("User-Agent", "gosearch-learning/0.1 (contact: "+contact+")")
		resp, err := client.Do(req)
		if err != nil || resp.StatusCode != 200 {
			fails++
			fmt.Println("\nproblem, will retry:", err)
			time.Sleep(5 * time.Second)
			continue
		}
		var r apiResp
		err = json.NewDecoder(resp.Body).Decode(&r)
		resp.Body.Close()
		if err != nil {
			fails++
			continue
		}
		fails = 0
		for _, p := range r.Query.Pages {
			if p.Extract == "" || seen[p.PageID] {
				continue // skip empty and repeated articles
			}
			seen[p.PageID] = true
			enc.Encode(map[string]any{"id": p.PageID, "title": p.Title, "body": p.Extract})
		}
		w.Flush() // save after each batch, so Ctrl+C loses nothing
		fmt.Printf("\r%d / %d", len(seen), target)
		time.Sleep(300 * time.Millisecond)
	}
	fmt.Println("\ndone")
}
