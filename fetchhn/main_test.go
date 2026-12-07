package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func page(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Query().Get("numericFilters") {
	case "":
		fmt.Fprint(w, `{"hits":[{"objectID":"3","title":"c","url":"http://c","story_text":"","created_at_i":300},{"objectID":"2","title":"b","url":"","story_text":"text b","created_at_i":200}]}`)
	case "created_at_i<=200":
		fmt.Fprint(w, `{"hits":[{"objectID":"2","title":"b","created_at_i":200},{"objectID":"1","title":"a","url":"http://a","created_at_i":100},{"objectID":"0","title":"","created_at_i":50}]}`)
	case "created_at_i<=50":
		fmt.Fprint(w, `{"hits":[]}`)
	default:
		fmt.Fprint(w, `{"hits":[]}`)
	}
}

func TestFetchStopsAtTarget(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(page))
	defer srv.Close()
	var buf bytes.Buffer
	n, err := fetch(srv.Client(), srv.URL, 3, &buf)
	if err != nil || n != 3 {
		t.Fatal(n, err)
	}
	want := `{"body":"http://c","id":3,"title":"c"}` + "\n" +
		`{"body":"text b","id":2,"title":"b"}` + "\n" +
		`{"body":"http://a","id":1,"title":"a"}` + "\n"
	if buf.String() != want {
		t.Fatal(buf.String())
	}
}

func TestFetchStopsWhenEmpty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(page))
	defer srv.Close()
	n, err := fetch(srv.Client(), srv.URL, 100, &bytes.Buffer{})
	if err != nil || n != 3 {
		t.Fatal(n, err)
	}
}

func TestFetchHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer srv.Close()
	if _, err := fetch(srv.Client(), srv.URL, 1, &bytes.Buffer{}); err == nil {
		t.Fatal("want error")
	}
}

func TestFetchBadJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "x") }))
	defer srv.Close()
	if _, err := fetch(srv.Client(), srv.URL, 1, &bytes.Buffer{}); err == nil {
		t.Fatal("want error")
	}
}

func TestFetchBadURL(t *testing.T) {
	if _, err := fetch(http.DefaultClient, "http://bad host", 1, &bytes.Buffer{}); err == nil {
		t.Fatal("want error")
	}
	if _, err := fetch(http.DefaultClient, "http://127.0.0.1:1", 1, &bytes.Buffer{}); err == nil {
		t.Fatal("want error")
	}
}

func TestRun(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(page))
	defer srv.Close()
	path := t.TempDir() + "/o.jsonl"
	if err := run(srv.URL, 2, path); err != nil {
		t.Fatal(err)
	}
	if err := run(srv.URL, 2, "/no/such/dir/o"); err == nil {
		t.Fatal("want error")
	}
	if err := run("http://127.0.0.1:1", 2, path); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatal(err)
	}
}

func TestFetchNoProgress(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"hits":[{"objectID":"1","title":"a","created_at_i":5}]}`)
	}))
	defer srv.Close()
	n, err := fetch(srv.Client(), srv.URL, 5, &bytes.Buffer{})
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
}
