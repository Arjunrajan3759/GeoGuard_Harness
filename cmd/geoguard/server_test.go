package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

const moveEnvelope = `{"tool":"build_move_command","arguments":{"target_point":{"x_m":0.5,"y_m":0,"z_m":0.4,"frame_id":"robot_base"},"orientation_preset":"top_down_grasp","z_offset_m":0.05,"yaw_adjust_deg":0}}`

func service(t *testing.T) (*tools.Dispatcher, *bytes.Buffer) {
	t.Helper()
	data, err := os.ReadFile("../../configs/demo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	logger, err := audit.New(&log)
	if err != nil {
		t.Fatal(err)
	}
	dispatcher, err := tools.New(cfg, logger)
	if err != nil {
		t.Fatal(err)
	}
	return dispatcher, &log
}
func assertFailure(t *testing.T, data []byte) {
	t.Helper()
	var result struct {
		Status    gerr.Status `json:"status"`
		ErrorType gerr.Code   `json:"error_type"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("invalid response %s: %v", data, err)
	}
	if result.Status == gerr.StatusOK || result.ErrorType == "" || bytes.Contains(data, []byte(`"backend_command"`)) {
		t.Fatalf("unsafe error response: %s", data)
	}
}
func TestStdioHTTPAndInProcessParity(t *testing.T) {
	t.Parallel()
	d, log := service(t)
	for _, input := range []string{moveEnvelope, `{"tool":"list_capabilities","arguments":{}}`, `{"tool":"missing","arguments":{}}`} {
		direct := d.DispatchEnvelope(context.Background(), []byte(input))
		expected, err := json.Marshal(direct)
		if err != nil {
			t.Fatal(err)
		}
		var output bytes.Buffer
		if err := serveStdio(context.Background(), strings.NewReader(input+"\n"), &output, d, time.Second); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(bytes.TrimSpace(output.Bytes()), expected) {
			t.Fatalf("stdio differs: %s", output.Bytes())
		}
		handler := newHTTPHandler(d.DispatchEnvelope, d.Reject, time.Second)
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(input))
		handler.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK || !bytes.Equal(bytes.TrimSpace(recorder.Body.Bytes()), expected) {
			t.Fatalf("HTTP differs: %s", recorder.Body.Bytes())
		}
	}
	if bytes.Count(log.Bytes(), []byte{10}) != 9 {
		t.Fatal("transport calls were not audited exactly once")
	}
}
func TestHTTPBodyLimitTimeoutAndTransportErrors(t *testing.T) {
	t.Parallel()
	d, log := service(t)
	handler := newHTTPHandler(d.DispatchEnvelope, d.Reject, time.Second)
	for _, size := range []int{tools.MaxPayloadBytes + 1, tools.MaxPayloadBytes + 100} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(strings.Repeat(" ", size))))
		if recorder.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("body limit status %d", recorder.Code)
		}
		assertFailure(t, recorder.Body.Bytes())
	}
	for _, tc := range []struct {
		method, path string
		status       int
	}{{http.MethodGet, "/", 405}, {http.MethodPost, "/wrong", 404}} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(tc.method, tc.path, nil))
		if recorder.Code != tc.status {
			t.Fatal("invalid transport accepted")
		}
		assertFailure(t, recorder.Body.Bytes())
	}
	request := httptest.NewRequest(http.MethodPost, "/", nil)
	request.Body = io.NopCloser(brokenReader{})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != 400 {
		t.Fatal("body read error accepted")
	}
	assertFailure(t, recorder.Body.Bytes())
	done := make(chan struct{})
	slow := func(ctx context.Context, input []byte) tools.Response {
		<-ctx.Done()
		response := d.DispatchEnvelope(ctx, input)
		close(done)
		return response
	}
	recorder = httptest.NewRecorder()
	newHTTPHandler(slow, d.Reject, 5*time.Millisecond).ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(moveEnvelope)))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatal("request deadline not enforced")
	}
	assertFailure(t, recorder.Body.Bytes())
	<-done
	if bytes.Count(log.Bytes(), []byte{10}) != 6 {
		t.Fatal("timeout/error audits duplicated or missing")
	}
}

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }
func TestStdioLimitsErrorsAndCancellation(t *testing.T) {
	t.Parallel()
	d, _ := service(t)
	var output bytes.Buffer
	if err := serveStdio(context.Background(), strings.NewReader(strings.Repeat("x", tools.MaxPayloadBytes+100)), &output, d, time.Second); err != nil {
		t.Fatal(err)
	}
	assertFailure(t, output.Bytes())
	if err := serveStdio(context.Background(), strings.NewReader(moveEnvelope+"\n"), brokenWriter{}, d, time.Second); err == nil {
		t.Fatal("output failure ignored")
	}
	if err := serveStdio(context.Background(), brokenReader{}, brokenWriter{}, d, time.Second); err == nil {
		t.Fatal("stream/output failure ignored")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := serveStdio(ctx, strings.NewReader(""), io.Discard, d, time.Second); err != nil {
		t.Fatalf("stdio cancellation must be a clean shutdown: %v", err)
	}
}
func TestCLIConfigurationAndHTTPShutdown(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{nil, {"eval", "--tasks", "49"}, {"serve", "extra"}, {"serve", "--unknown"}, {"serve", "--config", "missing.yaml"}, {"serve", "--config", "../../configs/demo.yaml", "--timeout", "0s"}, {"serve", "--config", "../../configs/demo.yaml", "extra"}, {"serve", "--config", "../../configs/demo.yaml", "--audit", "missing/path/audit.jsonl"}, {"serve", "--config", "../../configs/demo.yaml", "--http", "bad address"}} {
		if err := run(context.Background(), args, strings.NewReader(""), io.Discard, io.Discard); err == nil {
			t.Fatalf("invalid CLI accepted %v", args)
		}
	}
	var output bytes.Buffer
	if err := run(context.Background(), []string{"serve", "--config", "../../configs/demo.yaml"}, strings.NewReader(moveEnvelope+"\n"), &output, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !json.Valid(bytes.TrimSpace(output.Bytes())) {
		t.Fatal("CLI output invalid")
	}
	auditPath := t.TempDir() + "/audit.jsonl"
	if err := run(context.Background(), []string{"serve", "--config", "../../configs/demo.yaml", "--audit", auditPath}, strings.NewReader(moveEnvelope+"\n"), io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	// #nosec G304 -- Test-owned path created under t.TempDir, never agent input.
	log, err := os.ReadFile(auditPath)
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(bytes.TrimSpace(log)) {
		t.Fatal("audit file invalid")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := serveHTTP(ctx, "127.0.0.1:0", http.NotFoundHandler()); err != nil {
		t.Fatal(err)
	}
}
