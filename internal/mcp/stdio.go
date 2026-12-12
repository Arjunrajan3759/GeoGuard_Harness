package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

// Serve runs newline-delimited JSON-RPC until EOF or cancellation. Accepted calls
// finish and audit under their own timeout. Caller owns input; cancellation does
// not wait for a blocked reader goroutine or close stdin.
func Serve(ctx context.Context, input io.Reader, output io.Writer, d *tools.Dispatcher, version string, timeout time.Duration) error {
	if ctx.Err() != nil {
		return nil
	}
	reading, stop := context.WithCancel(ctx)
	defer stop()
	frames := make(chan frame)
	go readFrames(reading, input, frames)
	s := New(d, version)
	for {
		if ctx.Err() != nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case f, ok := <-frames:
			if !ok {
				return nil
			}
			if f.err != nil {
				data, err := json.Marshal(failure(nil, -32600, "request exceeds 64 KiB or stream failed; try a bounded JSON line"))
				if err != nil {
					return err
				}
				_, err = fmt.Fprintln(output, string(data))
				return err
			}
			call, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
			data, err := s.Handle(call, f.line)
			cancel()
			if err != nil {
				return err
			}
			if len(data) > 0 {
				if _, err := fmt.Fprintln(output, string(data)); err != nil {
					return fmt.Errorf("write MCP response: %w", err)
				}
			}
			if len(f.line) > tools.MaxPayloadBytes {
				return nil
			}
		}
	}
}

type frame struct {
	line []byte
	err  error
}

func readFrames(ctx context.Context, input io.Reader, frames chan<- frame) {
	defer close(frames)
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), tools.MaxPayloadBytes+2)
	for scanner.Scan() {
		f := frame{line: append([]byte(nil), scanner.Bytes()...)}
		select {
		case <-ctx.Done():
			return
		case frames <- f:
		}
	}
	if err := scanner.Err(); err != nil {
		select {
		case <-ctx.Done():
		case frames <- frame{err: err}:
		}
	}
}
