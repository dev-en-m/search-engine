package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

func main() {
	const n = 200
	url := "http://localhost:8080/search?q=" + os.Args[1]
	client := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: n}}
	gate := make(chan struct{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	counts := map[string]int{}
	var slowest time.Duration
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-gate
			t := time.Now()
			resp, err := client.Get(url)
			key := "error"
			if err == nil {
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				key = resp.Header.Get("X-Cache")
			}
			mu.Lock()
			counts[key]++
			if d := time.Since(t); d > slowest {
				slowest = d
			}
			mu.Unlock()
		}()
	}
	close(gate)
	wg.Wait()
	fmt.Println("answers:", counts, "slowest:", slowest)
}
