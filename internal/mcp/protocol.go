// Package mcp implements the MCP 2025-06-18 tools subset over bounded stdio JSON-RPC.
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"unicode/utf8"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

// One immutable version list, newest first. Returned slices are independent.
const supportedVersions = "2025-06-18,2025-03-26,2024-11-05"

// Server wraps the existing strict, audited dispatcher; it owns no calibration.
type Server struct {
	dispatcher *tools.Dispatcher
	version    string
}

// New uses the CLI's existing build version as MCP serverInfo.version.
func New(d *tools.Dispatcher, version string) *Server { return &Server{d, version} }

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
type reply struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

func failure(id json.RawMessage, code int, message string) reply {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	return reply{JSONRPC: "2.0", ID: id, Error: &rpcError{code, message}}
}

// Handle returns one serialized reply, or nil for a notification. No logging or
// framing bytes are emitted here. The full JSON-RPC line has the 64 KiB limit.
func (s *Server) Handle(ctx context.Context, line []byte) ([]byte, error) {
	if len(line) > tools.MaxPayloadBytes {
		return json.Marshal(failure(nil, -32600, "request exceeds 64 KiB; try a shorter JSON line"))
	}
	if !utf8.Valid(line) || !json.Valid(line) {
		return json.Marshal(failure(nil, -32700, "malformed JSON; try one UTF-8 JSON object per line"))
	}
	line = bytes.TrimSpace(line)
	if len(line) == 0 || line[0] != '{' {
		return json.Marshal(failure(nil, -32600, "expected one JSON-RPC object; batch arrays are unsupported"))
	}
	var r request
	if json.Unmarshal(line, &r) != nil || r.JSONRPC != "2.0" || r.Method == "" || !validID(r.ID) {
		return json.Marshal(failure(nil, -32600, "invalid JSON-RPC request"))
	}
	// Notifications must neither reply nor execute tools (which can create commands).
	if len(r.ID) == 0 {
		return nil, nil
	}
	result := s.route(ctx, r)
	return json.Marshal(result)
}
func validID(id json.RawMessage) bool {
	if len(id) == 0 {
		return true
	}
	if id[0] == '"' {
		var value string
		return json.Unmarshal(id, &value) == nil
	}
	var number json.Number
	return string(id) != "null" && json.Unmarshal(id, &number) == nil
}
