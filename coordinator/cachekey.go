package main

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// cacheKey turns a query into a short, safe Redis key.
func cacheKey(q string) string {
	// "Volcano " and "volcano" must share one entry.
	norm := strings.ToLower(strings.Join(strings.Fields(q), " "))
	// "v1" lets us throw away all old entries if ranking changes.
	sum := sha256.Sum256([]byte("search:v1:" + norm))
	return hex.EncodeToString(sum[:])
}
