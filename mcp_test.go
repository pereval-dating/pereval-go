package pereval

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestMCP(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "POST", "/mcp", 200, `{"id":1,"jsonrpc":"2.0","result":{"tools":[]}}`, field(t, "method", "tools/list"))
	c.APIKey = ""
	var out struct {
		Tools []any `json:"tools"`
	}
	if err := c.MCP.Call(ctx, "tools/list", nil, &out); err != nil || out.Tools == nil {
		t.Fatal(err)
	}
	c = fixture(t, "POST", "/mcp", 200, `{"id":1,"jsonrpc":"2.0","error":{"code":-32601,"message":"unknown"}}`, nil)
	var rpc *RPCError
	if err := c.MCP.Call(ctx, "unknown", nil, nil); !errors.As(err, &rpc) || rpc.Code != -32601 {
		t.Fatal(err)
	}
}

func TestRejectedMCPKey(t *testing.T) {
	// Both keys are present. The fixture verifies the header and exactly one request.
	c := fixture(t, "POST", "/mcp", http.StatusUnauthorized, `{"error":"unauthorized"}`, field(t, "method", "tools/list"))
	var apiErr *Error
	err := c.MCP.Call(context.Background(), "tools/list", nil, nil)
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusUnauthorized {
		t.Fatal("expected MCP authentication failure")
	}
}

func TestNoCredentialFallback(t *testing.T) {
	ctx := context.Background()
	c := NewClient(Config{APIKey: "api", BaseURL: "https://example.org"})
	c.HTTP = &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
		t.Fatal("missing credential reached transport")
		return nil, nil
	})}
	if c.MCP.Call(ctx, "tools/list", nil, nil) == nil {
		t.Fatal("expected missing MCP key")
	}
	c.APIKey = ""
	c.MCPKey = "mcp"
	if _, err := c.Capabilities.Get(ctx); err == nil {
		t.Fatal("expected missing API key")
	}
}
