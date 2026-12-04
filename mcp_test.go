package pereval

import (
	"context"
	"errors"
	"testing"
)

func TestMCP(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "POST", "/mcp", 200, `{"id":1,"jsonrpc":"2.0","result":{"tools":[]}}`, field(t, "method", "tools/list"))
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
