package pereval

import "fmt"

// Error contains the HTTP status and the partner API error code and message.
type Error struct {
	Status int
	Code   string `json:"error"`
	Msg    string `json:"message"`
}

func (e *Error) Error() string { return fmt.Sprintf("network %d %s", e.Status, e.Code) }

// RPCError reports a JSON-RPC failure. Tool errors appear in the result's isError field.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *RPCError) Error() string { return fmt.Sprintf("MCP %d: %s", e.Code, e.Message) }
