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

type QueryResult struct {
	Server          *mcp.Implementation     `json:"serverInfo,omitempty"`
	ProtocolVersion string                  `json:"protocolVersion,omitempty"`
	Instructions    string                  `json:"instructions,omitempty"`
	Capabilities    *mcp.ServerCapabilities `json:"capabilities,omitempty"`
	Tools           []*mcp.Tool             `json:"tools"`
}

func (t bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(req)
}

func query(ctx context.Context, url, token string) (*QueryResult, error) {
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

	initialize := session.InitializeResult()
	result := &QueryResult{}
	if initialize != nil {
		result.Server = initialize.ServerInfo
		result.ProtocolVersion = initialize.ProtocolVersion
		result.Instructions = initialize.Instructions
		result.Capabilities = initialize.Capabilities
	}

	params := &mcp.ListToolsParams{}
	for {
		toolResult, err := session.ListTools(ctx, params)
		if err != nil {
			return result, fmt.Errorf("list MCP tools: %w", err)
		}
		result.Tools = append(result.Tools, toolResult.Tools...)
		if toolResult.NextCursor == "" {
			return result, nil
		}
		params.Cursor = toolResult.NextCursor
	}
}

// Query connects to an MCP server, authenticates with token when provided,
// and returns server information and the server's available tools.
func Query(url, token string) (*QueryResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return query(ctx, url, token)
}
