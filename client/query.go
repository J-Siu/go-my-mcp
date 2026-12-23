package client

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/J-Siu/go-helper-mini/ver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type bearerTransport struct {
	base  http.RoundTripper
	token string
}

func (t bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(req)
}

func query(ctx context.Context, url, token string) ([]*mcp.Tool, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return nil, fmt.Errorf("MCP server URL is required")
	}

	httpClient := &http.Client{Timeout: 30 * time.Second}
	if token = strings.TrimSpace(token); token != "" {
		httpClient.Transport = bearerTransport{
			base:  http.DefaultTransport,
			token: token,
		}
	}

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "go-my-mcp-query",
		Version: ver.BuildVersion(),
	}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:             url,
		HTTPClient:           httpClient,
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("connect to MCP server: %w", err)
	}
	defer session.Close()

	var tools []*mcp.Tool
	params := &mcp.ListToolsParams{}
	for {
		result, err := session.ListTools(ctx, params)
		if err != nil {
			return tools, fmt.Errorf("list MCP tools: %w", err)
		}
		tools = append(tools, result.Tools...)
		if result.NextCursor == "" {
			return tools, nil
		}
		params.Cursor = result.NextCursor
	}
}

// Query connects to an MCP server, authenticates with token when provided,
// and returns the server's available tools.
func Query(url, token string) ([]*mcp.Tool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return query(ctx, url, token)
}
