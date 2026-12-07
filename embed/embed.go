package embed

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

var (
	BaseURL = "http://localhost:11434"
	Client  = &http.Client{Timeout: 30 * time.Second}
)

// Texts turns texts into vectors, one vector for each text.
func Texts(texts []string) ([][]float32, error) {
	return TextsCtx(context.Background(), texts)
}

// TextsCtx is the same, but it stops when ctx ends.
func TextsCtx(ctx context.Context, texts []string) ([][]float32, error) {
	body, _ := json.Marshal(map[string]any{"model": "all-minilm", "input": texts})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		BaseURL+"/api/embed", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("ollama status %d", resp.StatusCode)
	}
	var r struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	return r.Embeddings, nil
}

// Dot is the closeness of two unit vectors (their cosine).
func Dot(a, b []float32) float32 {
	var s float32
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}
