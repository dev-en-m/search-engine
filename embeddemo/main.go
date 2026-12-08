package main

import (
	"fmt"

	"gosearch/embed"
)

func main() {
	words := []string{"automobile", "car", "banana", "volcano"}
	v, err := embed.Texts(words)
	if err != nil {
		panic(err)
	}
	fmt.Println("vector length:", len(v[0]))
	pairs := [][2]int{{0, 1}, {0, 2}, {0, 3}, {2, 3}}
	for _, p := range pairs {
		fmt.Printf("%-10s %-10s %.3f\n", words[p[0]], words[p[1]], embed.Dot(v[p[0]], v[p[1]]))
	}
}
