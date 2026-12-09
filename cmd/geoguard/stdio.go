package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

// serveStdio consumes one JSON envelope per line. An oversized unterminated frame
// gets one structured rejection and terminates the stream rather than losing framing.
func serveStdio(ctx context.Context, input io.Reader, output io.Writer, dispatcher *tools.Dispatcher, timeout time.Duration) error {
	if ctx.Err() != nil {
		return nil
	}
	readCtx, stopReading := context.WithCancel(ctx)
	defer stopReading()
	frames := make(chan stdioFrame)
	go readStdioFrames(readCtx, input, frames)
	encoder := json.NewEncoder(output)
	for {
		if ctx.Err() != nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case frame, ok := <-frames:
			if !ok {
				return nil
			}
			// Once accepted, finish and audit the request under its own timeout.
			// Preserve context values, but do not cancel an in-flight call on shutdown.
			if frame.err != nil {
				// Framing errors retain their transport rejection independently
				// of the processing timeout (no tool request was accepted).
				response := dispatcher.Reject(context.WithoutCancel(ctx), nil, &gerr.Error{Code: gerr.SchemaValidationError, Message: fmt.Sprintf("stdio frame exceeds %d bytes or stream failed (%v); try a bounded JSON line", tools.MaxPayloadBytes, frame.err)})
				return encoder.Encode(response)
			}
			requestCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
			response := dispatcher.DispatchEnvelope(requestCtx, frame.line)
			cancel()
			if err := encoder.Encode(response); err != nil {
				return fmt.Errorf("write stdio response: %w", err)
			}
		}
	}
}

type stdioFrame struct {
	line []byte
	err  error
}

// The caller owns input: a blocked Read can outlive cancellation. Never wait for
// this goroutine on shutdown. Cancellation releases any pending channel send.
func readStdioFrames(ctx context.Context, input io.Reader, frames chan<- stdioFrame) {
	defer close(frames)
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), tools.MaxPayloadBytes+2)
	for scanner.Scan() {
		// Scanner reuses its storage as soon as the next Scan begins.
		frame := stdioFrame{line: append([]byte(nil), scanner.Bytes()...)}
		select {
		case <-ctx.Done():
			return
		case frames <- frame:
		}
	}
	if err := scanner.Err(); err != nil {
		select {
		case <-ctx.Done():
		case frames <- stdioFrame{err: err}:
		}
	}
}
