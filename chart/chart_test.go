package main

import (
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderIsValidSVGWithEveryLabel(t *testing.T) {
	out := render(runs)
	d := xml.NewDecoder(strings.NewReader(out))
	for {
		if _, err := d.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal("bad SVG:", err)
		}
	}
	for _, r := range runs {
		if !strings.Contains(out, r.Label) {
			t.Fatal("missing label:", r.Label)
		}
	}
	if strings.Contains(strings.ToLower(out), "8,000") || strings.Contains(out, "28 ms") {
		t.Fatal("the article claim must not be drawn")
	}
}

func TestLogScaleKeepsOrder(t *testing.T) {
	if !(logPos(10, 1, 100, 0, 100) < logPos(50, 1, 100, 0, 100)) {
		t.Fatal("scale must grow with the value")
	}
	if got := logPos(10, 1, 100, 0, 100); got < 49.9 || got > 50.1 {
		t.Fatal("10 is the middle of 1..100 on a log scale, got", got)
	}
}

func TestRunWritesFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "c.svg")
	if err := run(p); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); !strings.HasPrefix(string(b), "<svg") {
		t.Fatal("file is not an SVG")
	}
	if err := run(filepath.Join(t.TempDir(), "x", "\x00bad")); err == nil {
		t.Fatal("expected an error for a bad path")
	}
}
