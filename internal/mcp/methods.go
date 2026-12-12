package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/toolcatalog"
)

// SupportedVersions returns the supported revisions in preference order.
func SupportedVersions() []string { return strings.Split(supportedVersions, ",") }

func (s *Server) route(ctx context.Context, r request) reply {
	ok := func(result any) reply { return reply{JSONRPC: "2.0", ID: r.ID, Result: result} }
	bad := func() reply { return failure(r.ID, -32602, "invalid params; try the advertised method schema") }
	switch r.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string          `json:"protocolVersion"`
			Capabilities    json.RawMessage `json:"capabilities"`
			Meta            json.RawMessage `json:"_meta,omitempty"`
			ClientInfo      struct {
				Name    string `json:"name"`
				Title   string `json:"title,omitempty"`
				Version string `json:"version"`
			} `json:"clientInfo"`
		}
		if !decode(r.Params, &p) || p.ProtocolVersion == "" || !isObject(p.Capabilities) || p.ClientInfo.Name == "" || p.ClientInfo.Version == "" {
			return bad()
		}
		versions := SupportedVersions()
		version := versions[0]
		for _, v := range versions {
			if p.ProtocolVersion == v {
				version = v
				break
			}
		}
		return ok(struct {
			Protocol     string `json:"protocolVersion"`
			Capabilities any    `json:"capabilities"`
			Info         any    `json:"serverInfo"`
		}{version, struct {
			Tools any `json:"tools"`
		}{struct {
			ListChanged bool `json:"listChanged"`
		}{false}}, struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		}{"geoguard", s.version}})
	case "ping", "notifications/initialized", "tools/list":
		var p struct {
			Meta json.RawMessage `json:"_meta,omitempty"`
		}
		if len(r.Params) > 0 && !decode(r.Params, &p) {
			return bad()
		}
		if r.Method == "tools/list" {
			catalog, err := toolcatalog.List()
			if err != nil {
				return failure(r.ID, -32603, "cannot serialize tool catalog")
			}
			return ok(struct {
				Tools []toolcatalog.Tool `json:"tools"`
			}{catalog})
		}
		return ok(struct{}{})
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
			Meta      json.RawMessage `json:"_meta,omitempty"`
		}
		if !decode(r.Params, &p) || p.Name == "" {
			return bad()
		}
		if len(p.Arguments) == 0 {
			p.Arguments = json.RawMessage("{}")
		}
		if !isObject(p.Arguments) {
			return bad()
		}
		catalog, err := toolcatalog.List()
		if err != nil {
			return failure(r.ID, -32603, "cannot serialize tool catalog")
		}
		found := false
		for _, t := range catalog {
			if t.Name == p.Name {
				found = true
				break
			}
		}
		if !found {
			return failure(r.ID, -32602, "unknown tool; only list_capabilities, triangulate_object and build_move_command are exposed")
		}
		envelope, err := json.Marshal(struct {
			Tool      string          `json:"tool"`
			Arguments json.RawMessage `json:"arguments"`
		}{p.Name, p.Arguments})
		if err != nil {
			return bad()
		}
		response := s.dispatcher.DispatchEnvelope(ctx, envelope)
		data, err := json.Marshal(response)
		if err != nil {
			return failure(r.ID, -32603, "cannot serialize tool result")
		}
		return ok(struct {
			Content    []textContent   `json:"content"`
			Structured json.RawMessage `json:"structuredContent"`
			IsError    bool            `json:"isError"`
		}{[]textContent{{"text", string(data)}}, data, response.Status() != gerr.StatusOK})
	default:
		return failure(r.ID, -32601, "method not found; try initialize, ping, tools/list or tools/call")
	}
}

type textContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func isObject(data []byte) bool {
	data = bytes.TrimSpace(data)
	return len(data) > 0 && data[0] == '{' && json.Valid(data)
}
func decode(data []byte, target any) bool {
	if !isObject(data) {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return d.Decode(target) == nil
}
