package mcp

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

type activeReader struct {
	io.Reader
	once    sync.Once
	started chan struct{}
}

func (r *activeReader) Read(p []byte) (int, error) {
	r.once.Do(func() { close(r.started) })
	return r.Reader.Read(p)
}

func TestActiveIdleShutdown(t *testing.T) {
	t.Parallel()
	reader, writer := io.Pipe()
	defer func() { _ = reader.Close(); _ = writer.Close() }()
	input := &activeReader{Reader: reader, started: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	d := service(t, io.Discard)
	go func() { done <- Serve(ctx, input, io.Discard, d, "test", time.Second) }()
	select {
	case <-input.started:
	case <-time.After(time.Second):
		t.Fatal("reader did not start")
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("waited on blocked reader")
	}
}

type cancelAudit struct {
	cancel context.CancelFunc
	bytes.Buffer
}

func (w *cancelAudit) Write(p []byte) (int, error) { w.cancel(); return w.Buffer.Write(p) }
func TestInflightFinishesAndAudits(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sink := &cancelAudit{cancel: cancel}
	d := service(t, sink)
	line := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_capabilities","arguments":{}}}` + "\n"
	var output bytes.Buffer
	if err := Serve(ctx, strings.NewReader(line+line), &output, d, "test", time.Second); err != nil {
		t.Fatal(err)
	}
	if bytes.Count(output.Bytes(), []byte{'\n'}) != 1 || bytes.Count(sink.Bytes(), []byte{'\n'}) != 1 || !bytes.Contains(output.Bytes(), []byte(`"status":"ok"`)) {
		t.Fatal("accepted call did not finish exactly once")
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, errors.New("writer closed") }

type failedReader struct{}

func (failedReader) Read([]byte) (int, error) { return 0, errors.New("reader failed") }

func TestBoundariesAndIO(t *testing.T) {
	t.Parallel()
	d := service(t, io.Discard)
	s := New(d, "test")
	base := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	for _, eol := range []string{"\n", "\r\n"} {
		line := base + strings.Repeat(" ", tools.MaxPayloadBytes-len(base))
		var out bytes.Buffer
		if err := Serve(context.Background(), strings.NewReader(line+eol), &out, d, "test", time.Second); err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(out.Bytes(), []byte(`"result":{}`)) {
			t.Fatal(out.String())
		}
		out.Reset()
		if err := Serve(context.Background(), strings.NewReader(line+" "+eol), &out, d, "test", time.Second); err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(out.Bytes(), []byte("-32600")) {
			t.Fatal(out.String())
		}
		out.Reset()
		if err := Serve(context.Background(), strings.NewReader(line+" "+eol+base+eol), &out, d, "test", time.Second); err != nil {
			t.Fatal(err)
		}
		if bytes.Count(out.Bytes(), []byte{'\n'}) != 1 {
			t.Fatal("oversized frame did not terminate stream")
		}
	}
	out, err := s.Handle(context.Background(), bytes.Repeat([]byte{'x'}, tools.MaxPayloadBytes+1))
	if err != nil || !bytes.Contains(out, []byte("-32600")) {
		t.Fatal(err, string(out))
	}
	for _, input := range []io.Reader{strings.NewReader(base + "\n"), failedReader{}} {
		if err := Serve(context.Background(), input, failedWriter{}, d, "test", time.Second); err == nil {
			t.Fatal("lost write error")
		}
	}
	for _, line := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_capabilities"}}`,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"triangulate_object","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"build_move_command","arguments":{}}}`,
	} {
		out, err := s.Handle(context.Background(), []byte(line))
		if err != nil || !bytes.Contains(out, []byte(`"structuredContent"`)) {
			t.Fatal(err, string(out))
		}
	}
}
