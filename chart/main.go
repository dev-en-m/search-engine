package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
)

type Run struct {
	Label string
	QPS   float64
	P99   float64
	Color string
	Left  bool
	Below bool
}

var runs = []Run{
	{"C3: one index, no cache", 27000, 2.7, "#6b7280", false, false},
	{"C5: 8 shards, no cache", 1047, 209, "#2563eb", true, false},
	{"C11: keywords, cache off", 2800, 200, "#2563eb", false, false},
	{"C11: meaning on, cache off", 168, 154, "#dc2626", false, true},
	{"C11: meaning on, cache on (84% hits)", 1232, 122, "#dc2626", false, false},
	{"C11: keywords, cache on (98.7% hits)", 31205, 4.5, "#16a34a", false, false},
}

const (
	w, h                  = 900.0, 520.0
	left, right, top, bot = 80.0, 40.0, 50.0, 70.0
	qpsMin, qpsMax        = 100.0, 100000.0
	p99Min, p99Max        = 1.0, 1000.0
)

func logPos(v, lo, hi, from, to float64) float64 {
	return from + (math.Log10(v)-math.Log10(lo))/(math.Log10(hi)-math.Log10(lo))*(to-from)
}

func render(rs []Run) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %g %g" width="%g" height="%g" font-family="sans-serif" font-size="13">`, w, h, w, h)
	fmt.Fprintf(&b, `<rect width="%g" height="%g" fill="white"/>`, w, h)
	fmt.Fprintf(&b, `<text x="%g" y="28" font-size="18" font-weight="bold">Throughput and p99 latency (log scales, higher QPS and lower p99 are better)</text>`, left)
	for q := qpsMin; q <= qpsMax; q *= 10 {
		x := logPos(q, qpsMin, qpsMax, left, w-right)
		fmt.Fprintf(&b, `<line x1="%g" y1="%g" x2="%g" y2="%g" stroke="#e5e7eb"/><text x="%g" y="%g" text-anchor="middle">%s</text>`, x, top, x, h-bot, x, h-bot+20, commas(q))
	}
	for p := p99Min; p <= p99Max; p *= 10 {
		y := logPos(p, p99Min, p99Max, h-bot, top)
		fmt.Fprintf(&b, `<line x1="%g" y1="%g" x2="%g" y2="%g" stroke="#e5e7eb"/><text x="%g" y="%g" text-anchor="end">%g</text>`, left, y, w-right, y, left-8, y+4, p)
	}
	fmt.Fprintf(&b, `<text x="%g" y="%g" text-anchor="middle">Queries per second (QPS)</text>`, (left+w-right)/2, h-bot+48)
	fmt.Fprintf(&b, `<text transform="translate(22 %g) rotate(-90)" text-anchor="middle">p99 latency (ms)</text>`, (top+h-bot)/2)
	for _, r := range rs {
		x := logPos(r.QPS, qpsMin, qpsMax, left, w-right)
		y := logPos(r.P99, p99Min, p99Max, h-bot, top)
		anchor, dx := "start", 10.0
		if x > w-300 || r.Left {
			anchor, dx = "end", -10.0
		}
		dy := 0.0
		if r.Below {
			dy = 34
		}
		fmt.Fprintf(&b, `<circle cx="%g" cy="%g" r="6" fill="%s"/><text x="%g" y="%g" text-anchor="%s">%s</text>`, x, y, r.Color, x+dx, y-10+dy, anchor, r.Label)
		fmt.Fprintf(&b, `<text x="%g" y="%g" text-anchor="%s" fill="#6b7280" font-size="11">%s QPS, %g ms</text>`, x+dx, y+4+dy, anchor, commas(r.QPS), r.P99)
	}
	b.WriteString(`<text x="80" y="508" fill="#6b7280" font-size="11">Same Mac, k6 on the same machine, 20 users, 10 s, closed model. Measured by us. The source article's numbers are not drawn.</text></svg>`)
	return b.String()
}

func commas(v float64) string {
	s := fmt.Sprintf("%.0f", v)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func run(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(render(runs)), 0o644)
}

func main() {
	if err := run("docs/qps-vs-p99.svg"); err != nil {
		log.Fatal(err)
	}
}
