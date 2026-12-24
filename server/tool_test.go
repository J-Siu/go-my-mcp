package server

import (
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type testTool struct {
	registered bool
}

func (t *testTool) Register(_ *mcp.Server) {
	t.registered = true
}

func TestTypeToolsAddUsesReceiver(t *testing.T) {
	registry := TypeTools{}
	tool := &testTool{}

	registry.Add(tool)

	if len(registry) != 1 {
		t.Fatalf("registry length = %d; want 1", len(registry))
	}
	if len(Tools) != 0 {
		t.Fatalf("package global Tools length = %d; want 0", len(Tools))
	}
}
