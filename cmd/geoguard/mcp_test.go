package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

func TestMCPSessionParity(t *testing.T) {
	t.Parallel()
	cfg, err := loadCLIConfig("")
	if err != nil {
		t.Fatal(err)
	}
	logger, err := audit.New(io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	d, err := tools.New(cfg, logger)
	if err != nil {
		t.Fatal(err)
	}
	var input strings.Builder
	input.WriteString(`{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}` + "\n")
	input.WriteString(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n" + `{"jsonrpc":"2.0","id":1,"method":"tools/list"}` + "\n")
	calls := []struct{ name, args string }{
		{"list_capabilities", `{}`},
		{"triangulate_object", `{"observations":[{"camera_id":"head_cam","u_px":320,"v_px":240},{"camera_id":"side_cam","u_px":320,"v_px":240}]}`},
		{"build_move_command", `{"target_point":{"x_m":0.5,"y_m":0,"z_m":0.45,"frame_id":"robot_base"},"orientation_preset":"top_down_grasp","z_offset_m":0.01,"yaw_adjust_deg":0}`},
		{"build_move_command", `{"target_point":{"x_m":100,"y_m":0,"z_m":0.45,"frame_id":"robot_base"},"orientation_preset":"top_down_grasp","z_offset_m":0,"yaw_adjust_deg":0}`},
		{"build_move_command", `{}`},
	}
	for _, c := range calls {
		input.WriteString(`{"jsonrpc":"2.0","id":"call","method":"tools/call","params":{"name":"` + c.name + `","arguments":` + c.args + `}}` + "\n")
	}
	input.WriteString(`{"jsonrpc":"2.0","id":9,"method":"ping"}` + "\n")
	var output, diagnostics bytes.Buffer
	if err := run(context.Background(), []string{"mcp"}, strings.NewReader(input.String()), &output, &diagnostics); err != nil {
		t.Fatal(err)
	}
	scanner := bufio.NewScanner(&output)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	lines := [][]byte{}
	for scanner.Scan() {
		lines = append(lines, append([]byte(nil), scanner.Bytes()...))
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(lines) != 8 {
		t.Fatalf("%d responses: %s", len(lines), lines)
	}
	for i, c := range calls {
		envelope := []byte(`{"tool":"` + c.name + `","arguments":` + c.args + `}`)
		want, err := json.Marshal(d.DispatchEnvelope(context.Background(), envelope))
		if err != nil {
			t.Fatal(err)
		}
		var stdio bytes.Buffer
		if err := run(context.Background(), []string{"serve"}, bytes.NewReader(append(envelope, '\n')), &stdio, io.Discard); err != nil {
			t.Fatal(err)
		}
		var reply struct {
			Result struct {
				Structured json.RawMessage `json:"structuredContent"`
				Content    []struct{ Text string }
				IsError    bool
			}
		}
		if err := json.Unmarshal(lines[i+2], &reply); err != nil {
			t.Fatal(err)
		}
		got := reply.Result
		if !bytes.Equal(want, got.Structured) || got.Content[0].Text != string(want) || !bytes.Equal(want, bytes.TrimSpace(stdio.Bytes())) {
			t.Fatalf("parity mismatch %s", c.name)
		}
		if i >= 3 && (!got.IsError || bytes.Contains(got.Structured, []byte("backend_command"))) {
			t.Fatal("failure released command")
		}
	}
	if bytes.Count(diagnostics.Bytes(), []byte{'\n'}) != len(calls) {
		t.Fatal("missing audit")
	}
}
