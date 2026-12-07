package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
)

func main() {
	f, err := os.Open("queries.txt")
	if err != nil {
		panic(err)
	}
	var qs []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if q := strings.TrimSpace(sc.Text()); q != "" {
			qs = append(qs, q)
		}
	}
	rng := rand.New(rand.NewSource(1))
	out, _ := os.Create("queries_mix.txt")
	defer out.Close()
	for i := 0; i < 20000; i++ {
		var q string
		switch r := rng.Float64(); {
		case r < 0.5:
			q = qs[rng.Intn(20)] // hot: 20 queries
		case r < 0.8:
			q = qs[rng.Intn(len(qs))] // medium: all 200
		default: // new: two words, mostly never seen
			q = qs[rng.Intn(len(qs))] + " " + qs[rng.Intn(len(qs))]
		}
		fmt.Fprintln(out, q)
	}
}
