package tool

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestFetchRejectsPrivateURL(t *testing.T) {
	_, _, err := new(TypeWebFetch).Fetch(
		context.Background(),
		&mcp.CallToolRequest{},
		FetchInput{URL: "http://127.0.0.1/"},
	)
	if err == nil {
		t.Fatal("Fetch() error = nil; want private-address rejection")
	}
}

func TestFetchRejectsInvalidScheme(t *testing.T) {
	_, _, err := new(TypeWebFetch).Fetch(
		context.Background(),
		&mcp.CallToolRequest{},
		FetchInput{URL: "file:///etc/passwd"},
	)
	if err == nil {
		t.Fatal("Fetch() error = nil; want invalid-scheme rejection")
	}
}
