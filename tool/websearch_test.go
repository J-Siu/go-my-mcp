package tool

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchSkipTlsVerify(t *testing.T) {
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[{"title":"Result","url":"https://example.com"}]}`))
	}))
	defer ts.Close()

	oldConf := ConfWebSearch
	t.Cleanup(func() { ConfWebSearch = oldConf })
	ConfWebSearch.SearXngUrl = ts.URL
	ConfWebSearch.SkipTlsVerify = true
	ConfWebSearch.SearchBodySizeMax = 1 << 20

	_, result, err := new(TypeWebSearch).Search(context.Background(), nil, SearchInput{Query: "test"})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(result.Results) != 1 {
		t.Fatalf("Search() returned %d results; want 1", len(result.Results))
	}
}

func TestSearchRejectsOversizedResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[{"title":"123456","url":"https://example.com"}]}`))
	}))
	defer ts.Close()

	oldConf := ConfWebSearch
	t.Cleanup(func() { ConfWebSearch = oldConf })
	ConfWebSearch.SearXngUrl = ts.URL
	ConfWebSearch.SkipTlsVerify = false
	ConfWebSearch.SearchBodySizeMax = 16

	_, _, err := new(TypeWebSearch).Search(context.Background(), nil, SearchInput{Query: "test"})
	if err == nil {
		t.Fatal("Search() error = nil; want oversized-response error")
	}
}
