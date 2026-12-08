package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"sync"
)

var simple = regexp.MustCompile(`^[a-z0-9]+$`)

func main() {
	f, err := os.Open("queries.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	hot := map[string][]int{} // word -> shards that have it
	sum, n := 0, 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		q := sc.Text()
		var wg sync.WaitGroup
		var mu sync.Mutex
		var got []int
		for s := 0; s < 8; s++ {
			wg.Add(1)
			go func(s int) {
				defer wg.Done()
				u := fmt.Sprintf("http://localhost:900%d/search?q=%s", s, url.QueryEscape(q))
				resp, err := http.Get(u)
				if err != nil {
					return
				}
				defer resp.Body.Close()
				var r struct {
					Total int `json:"total"`
				}
				json.NewDecoder(resp.Body).Decode(&r)
				if r.Total > 0 {
					mu.Lock()
					got = append(got, s)
					mu.Unlock()
				}
			}(s)
		}
		wg.Wait()
		sort.Ints(got)
		if len(got) < 8 && simple.MatchString(q) {
			hot[q] = got
		}
		sum += len(got)
		n++
	}
	fmt.Printf("queries: %d, average shards with hits: %.2f\n", n, float64(sum)/float64(n))
	data, _ := json.MarshalIndent(hot, "", " ")
	os.WriteFile("hotmap.json", data, 0o644)
	fmt.Println("hotmap.json entries:", len(hot))
}
