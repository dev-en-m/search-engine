package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"gosearch/embed"
)

type article struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func main() {
	in, err := os.Open("articles.jsonl")
	if err != nil {
		panic(err)
	}
	defer in.Close()
	embed.Client.Timeout = 5 * time.Minute

	out, err := os.Create("vectors.bin")
	if err != nil {
		panic(err)
	}
	defer out.Close()
	w := bufio.NewWriter(out)
	defer w.Flush()

	var batch []article
	done, start := 0, time.Now()
	flush := func() {
		if len(batch) == 0 {
			return
		}
		texts := make([]string, len(batch))
		for i, a := range batch {
			r := []rune(a.Body)
			if len(r) > 1000 {
				r = r[:1000]
			}
			texts[i] = a.Title + ". " + string(r)
		}
		vecs, err := embed.Texts(texts)
		if err != nil || len(vecs) != len(batch) {
			panic(fmt.Sprint("embed failed: ", err))
		}
		for i, a := range batch {
			if len(vecs[i]) != 384 {
				panic("bad vector length")
			}
			binary.Write(w, binary.LittleEndian, a.ID)
			binary.Write(w, binary.LittleEndian, vecs[i])
		}
		done += len(batch)
		batch = batch[:0]
		if done%160 == 0 {
			fmt.Println(done, "done,", time.Since(start).Round(time.Second))
		}
	}
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var a article
		if json.Unmarshal(sc.Bytes(), &a) != nil {
			continue
		}
		batch = append(batch, a)
		if len(batch) == 16 {
			flush()
		}
	}
	if sc.Err() != nil {
		panic(sc.Err())
	}
	flush()
	fmt.Println("total:", done, "time:", time.Since(start).Round(time.Second))
}
