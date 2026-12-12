package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/assets"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

func service(t testing.TB, sink io.Writer) *tools.Dispatcher {
	t.Helper()
	cfg, err := config.Load(assets.Demo())
	if err != nil {
		t.Fatal(err)
	}
	log, err := audit.New(sink)
	if err != nil {
		t.Fatal(err)
	}
	d, err := tools.New(cfg, log)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestMethods(t *testing.T) {
	t.Parallel()
	s := New(service(t, io.Discard), "test-version")
	for _, tc := range []struct {
		line   string
		code   int
		silent bool
	}{
		{`{"jsonrpc":"2.0","id":1,"method":"ping"}`, 0, false},
		{`{"jsonrpc":"2.0","id":"a","method":"tools/list"}`, 0, false},
		{`{"jsonrpc":"2.0","method":"notifications/initialized"}`, 0, true},
		{`{"jsonrpc":"2.0","method":"unknown"}`, 0, true},
		{`{"jsonrpc":"2.0","method":"tools/call","params":false}`, 0, true},
		{`{"jsonrpc":"2.0","id":1,"method":"unknown"}`, -32601, false},
		{`{`, -32700, false}, {`[]`, -32600, false}, {`null`, -32600, false},
		{`{"jsonrpc":"1.0","id":1,"method":"ping"}`, -32600, false},
		{`{"jsonrpc":"2.0","id":{},"method":"ping"}`, -32600, false},
		{`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`, -32602, false},
		{`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"register_capture","arguments":{}}}`, -32602, false},
		{`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":[]}`, -32602, false},
		{`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_capabilities","arguments":null}}`, -32602, false},
		{`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"cursor":"bad"}}`, -32602, false},
		{`{"jsonrpc":"2.0","id":1,"method":"ping","params":false}`, -32602, false},
	} {
		t.Run(tc.line, func(t *testing.T) {
			out, err := s.Handle(context.Background(), []byte(tc.line))
			if err != nil {
				t.Fatal(err)
			}
			if tc.silent {
				if len(out) != 0 {
					t.Fatal(string(out))
				}
				return
			}
			var r struct {
				Error *struct{ Code int }
				ID    json.RawMessage
			}
			if json.Unmarshal(out, &r) != nil {
				t.Fatal(string(out))
			}
			if tc.code == 0 {
				if r.Error != nil {
					t.Fatal(string(out))
				}
			} else if r.Error == nil || r.Error.Code != tc.code {
				t.Fatal(string(out))
			}
			if tc.code == -32700 && string(r.ID) != "null" {
				t.Fatal("parse error must have null id", string(out))
			}
		})
	}
}

func TestNegotiationAndCatalog(t *testing.T) {
	t.Parallel()
	s := New(service(t, io.Discard), "test-version")
	for _, v := range append(SupportedVersions(), "future") {
		line := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"` + v + `","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`
		out, err := s.Handle(context.Background(), []byte(line))
		if err != nil {
			t.Fatal(err)
		}
		want := v
		if v == "future" {
			want = SupportedVersions()[0]
		}
		if !bytes.Contains(out, []byte(`"protocolVersion":"`+want+`"`)) || !bytes.Contains(out, []byte(`"version":"test-version"`)) {
			t.Fatal(string(out))
		}
	}
	out, _ := s.Handle(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	var r struct {
		Result struct {
			Tools []struct {
				Name        string
				InputSchema json.RawMessage
				Title       string
				Description string
				Annotations struct {
					ReadOnlyHint, IdempotentHint   bool
					DestructiveHint, OpenWorldHint bool
				}
			}
		}
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	schemas, _ := tools.Schemas()
	names := []string{}
	for _, tool := range r.Result.Tools {
		names = append(names, tool.Name)
		if !bytes.Equal(tool.InputSchema, schemas[tool.Name]) || tool.Description != tools.ToolDescriptions()[tool.Name] || tool.Title == "" || !tool.Annotations.ReadOnlyHint || !tool.Annotations.IdempotentHint || tool.Annotations.DestructiveHint || tool.Annotations.OpenWorldHint {
			t.Fatal(tool)
		}
	}
	if strings.Join(names, ",") != "build_move_command,list_capabilities,triangulate_object" {
		t.Fatal(names)
	}
}

func TestStreamAndIdleShutdown(t *testing.T) {
	t.Parallel()
	d := service(t, io.Discard)
	var out bytes.Buffer
	input := "{\r\n" + `{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\r\n"
	if err := Serve(context.Background(), strings.NewReader(input), &out, d, "test", time.Second); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out.Bytes(), []byte{'\r'}) || bytes.Count(out.Bytes(), []byte{'\n'}) != 2 {
		t.Fatal(out.String())
	}
	out.Reset()
	if err := Serve(context.Background(), strings.NewReader(strings.Repeat("x", tools.MaxPayloadBytes+1)+"\n"), &out, d, "test", time.Second); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "-32600") {
		t.Fatal(out.String())
	}
	reader, writer := io.Pipe()
	defer func() { _ = reader.Close() }()
	defer func() { _ = writer.Close() }()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, reader, io.Discard, d, "test", time.Second) }()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("blocked on stdin")
	}
}

func FuzzMCPLine(f *testing.F) {
	for _, s := range []string{`{`, `[]`, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"build_move_command","arguments":{}}}`} {
		f.Add(s)
	}
	d := service(f, io.Discard)
	s := New(d, "fuzz")
	f.Fuzz(func(t *testing.T, line string) {
		out, err := s.Handle(context.Background(), []byte(line))
		if err != nil {
			t.Fatal(err)
		}
		if len(out) == 0 {
			return
		}
		if !json.Valid(out) {
			t.Fatal("stdout garbage")
		}
		var r struct {
			Result struct {
				Structured json.RawMessage `json:"structuredContent"`
			}
		}
		if err := json.Unmarshal(out, &r); err != nil {
			t.Fatal(err)
		}
		var body struct {
			Status  string
			Command json.RawMessage `json:"backend_command"`
		}
		if len(r.Result.Structured) > 0 {
			if err := json.Unmarshal(r.Result.Structured, &body); err != nil {
				t.Fatal(err)
			}
			if body.Status != "ok" && len(body.Command) > 0 {
				t.Fatal("command on failure")
			}
		}
	})
}
