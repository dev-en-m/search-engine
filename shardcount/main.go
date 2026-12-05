package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	"gosearch/shard"
)

func main() {
	f, _ := os.Open("articles.jsonl")
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)

	counts := make([]int, 8)
	total := 0
	for sc.Scan() {
		var a struct {
			ID int `json:"id"`
		}
		if json.Unmarshal(sc.Bytes(), &a) != nil {
			continue
		}
		counts[shard.Of(a.ID, 8)]++
		total++
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	for i, c := range counts {
		fmt.Printf("shard %d: %d\n", i, c)
	}
	fmt.Println("total:", total)
}
