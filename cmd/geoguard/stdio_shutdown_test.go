package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

type observedReader struct {
	io.Reader
	started chan struct{}
	once    sync.Once
}

func (r *observedReader) Read(p []byte) (int, error) {
	r.once.Do(func() { close(r.started) })
	return r.Reader.Read(p)
}
func TestStdioShutsDownWhileIdle(t *testing.T) {
	t.Parallel()
	d, log := service(t)
	reader, writer := io.Pipe()
	// Neither pipe end is written/closed until after the shutdown assertion.
	t.Cleanup(func() {
		if err := reader.Close(); err != nil {
			t.Error(err)
		}
		if err := writer.Close(); err != nil {
			t.Error(err)
		}
	})
	input := &observedReader{Reader: reader, started: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	done := make(chan error, 1)
	go func() { done <- serveStdio(ctx, input, io.Discard, d, time.Second) }()
	select {
	case <-input.started:
	case <-time.After(time.Second):
		t.Fatal("stdio never began reading")
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("shutdown returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("stdio cancellation blocked on idle stdin")
	}
	if log.Len() != 0 {
		t.Fatal("idle shutdown must not fabricate an audit event")
	}
}

type heldAuditWriter struct {
	bytes.Buffer
	entered chan struct{}
	release chan struct{}
}

func (w *heldAuditWriter) Write(data []byte) (int, error) {
	close(w.entered)
	<-w.release
	return w.Buffer.Write(data)
}
func TestStdioShutdownFinishesInFlightRequest(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../configs/demo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	sink := &heldAuditWriter{entered: make(chan struct{}), release: make(chan struct{})}
	release := sync.OnceFunc(func() { close(sink.release) })
	t.Cleanup(release)
	logger, err := audit.New(sink)
	if err != nil {
		t.Fatal(err)
	}
	d, err := tools.New(cfg, logger)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	var output bytes.Buffer
	done := make(chan error, 1)
	// A second frame must not start once shutdown is requested.
	go func() {
		done <- serveStdio(ctx, strings.NewReader(moveEnvelope+"\n"+moveEnvelope+"\n"), &output, d, time.Second)
	}()
	select {
	case <-sink.entered:
	case <-time.After(time.Second):
		t.Fatal("request did not reach audit")
	}
	cancel()
	select {
	case err := <-done:
		t.Fatalf("shutdown abandoned in-flight audit: %v", err)
	default:
	}
	release()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("shutdown returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("in-flight request did not finish")
	}
	if bytes.Count(output.Bytes(), []byte{'\n'}) != 1 || bytes.Count(sink.Bytes(), []byte{'\n'}) != 1 {
		t.Fatal("expected exactly one completed response and audit")
	}
	var response struct {
		Status  gerr.Status     `json:"status"`
		Command json.RawMessage `json:"backend_command"`
	}
	if err := json.Unmarshal(output.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Status != gerr.StatusOK || len(response.Command) == 0 {
		t.Fatalf("accepted request did not complete: %s", output.Bytes())
	}
	var record audit.Record
	if err := json.Unmarshal(sink.Bytes(), &record); err != nil {
		t.Fatal(err)
	}
	if record.Tool != "build_move_command" || record.Status != gerr.StatusOK || !bytes.Equal(bytes.TrimSpace(record.Output), bytes.TrimSpace(output.Bytes())) {
		t.Fatal("audit does not match completed request")
	}
}

func TestStdioReaderCopiesScannerLines(t *testing.T) {
	t.Parallel()
	first, second := strings.Repeat("a", 4090), strings.Repeat("b", 4090)
	frames := make(chan stdioFrame)
	go readStdioFrames(context.Background(), strings.NewReader(first+"\n"+second+"\n"), frames)
	a, b := <-frames, <-frames
	if a.err != nil || b.err != nil || string(a.line) != first || string(b.line) != second {
		t.Fatal("scanner storage was reused across frames")
	}
	if _, ok := <-frames; ok {
		t.Fatal("reader did not close at EOF")
	}
}

func TestStdioFramingRejectionIndependentOfRequestTimeout(t *testing.T) {
	t.Parallel()
	for _, input := range []io.Reader{strings.NewReader(strings.Repeat("x", tools.MaxPayloadBytes+100)), brokenReader{}} {
		d, log := service(t)
		var output bytes.Buffer
		if err := serveStdio(context.Background(), input, &output, d, time.Nanosecond); err != nil {
			t.Fatal(err)
		}
		var failure struct {
			Status gerr.Status `json:"status"`
			Code   gerr.Code   `json:"error_type"`
		}
		if err := json.Unmarshal(output.Bytes(), &failure); err != nil {
			t.Fatal(err)
		}
		if failure.Status != gerr.StatusError || failure.Code != gerr.SchemaValidationError {
			t.Fatalf("transport rejection changed: %s", output.Bytes())
		}
		assertFailure(t, output.Bytes())
		if bytes.Count(log.Bytes(), []byte{'\n'}) != 1 {
			t.Fatal("framing error must be audited exactly once")
		}
	}
}
