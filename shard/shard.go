package shard

import (
	"hash/fnv"
	"strconv"
)

// Of tells which shard (0 .. n-1) owns the document with this ID.
func Of(id int, n int) int {
	h := fnv.New32a()
	h.Write([]byte(strconv.Itoa(id)))
	return int(h.Sum32() % uint32(n))
}
