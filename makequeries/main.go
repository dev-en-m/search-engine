package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"unicode"
)

func main() {
	f, _ := os.Open("articles.jsonl")
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20) // the fix from the bug hunt

	var words []string
	for sc.Scan() {
		var a struct {
			Title string `json:"title"`
		}
		if json.Unmarshal(sc.Bytes(), &a) != nil {
			continue
		}
		for _, w := range strings.Fields(strings.ToLower(a.Title)) {
			onlyLetters := strings.IndexFunc(w, func(r rune) bool { return !unicode.IsLetter(r) }) < 0
			if len(w) >= 4 && onlyLetters {
				words = append(words, w)
			}
		}
	}
	if err := sc.Err(); err != nil { // and the second fix
		panic(err)
	}

	out, _ := os.Create("queries.txt")
	defer out.Close()
	for i := 0; i < 200; i++ {
		q := words[rand.Intn(len(words))]
		if rand.Intn(10) < 3 {
			q += " " + words[rand.Intn(len(words))]
		}
		fmt.Fprintln(out, q)
	}
	fmt.Println("wrote 200 queries from", len(words), "title words")
}
