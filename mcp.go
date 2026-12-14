package pereval

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// MCPService calls JSON-RPC methods.
type MCPService struct{ client *Client }

// Call performs a stateless JSON-RPC request. For tools/call, check the result's isError field
// as well as the returned error.
func (s MCPService) Call(ctx context.Context, method string, params, result any) error {
	return s.call(ctx, "/mcp", method, params, result)
}

// Demo calls the public, anonymous MCP demo.
func (s MCPService) Demo(ctx context.Context, method string, params, result any) error {
	return s.call(ctx, "/mcp/demo", method, params, result)
}

func (s MCPService) call(ctx context.Context, path, method string, params, result any) error {
	c := s.client
	req := map[string]any{"jsonrpc": "2.0", "id": 1, "method": method}
	if params != nil {
		req["params"] = params
	}
	var out struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      int             `json:"id"`
		Result  json.RawMessage `json:"result"`
		Error   *RPCError       `json:"error"`
	}
	if err := c.request(ctx, http.MethodPost, path, req, &out, false, http.Header{"Accept": {"application/json, text/event-stream"}}); err != nil {
		return err
	}
	if out.Error != nil {
		return out.Error
	}
	if out.JSONRPC != "2.0" || out.ID != 1 || len(out.Result) == 0 {
		return fmt.Errorf("pereval: invalid MCP response")
	}
	if result == nil {
		return nil
	}
	return json.Unmarshal(out.Result, result)
}
