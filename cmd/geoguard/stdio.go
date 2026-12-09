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
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), tools.MaxPayloadBytes+2)
	encoder := json.NewEncoder(output)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !scanner.Scan() {
			break
		}
		requestCtx, cancel := context.WithTimeout(ctx, timeout)
		response := dispatcher.DispatchEnvelope(requestCtx, scanner.Bytes())
		cancel()
		if err := encoder.Encode(response); err != nil {
			return fmt.Errorf("write stdio response: %w", err)
		}
	}
	if err := scanner.Err(); err != nil {
		response := dispatcher.Reject(ctx, nil, &gerr.Error{Code: gerr.SchemaValidationError, Message: fmt.Sprintf("stdio frame exceeds %d bytes or stream failed (%v); try a bounded JSON line", tools.MaxPayloadBytes, err)})
		if err := encoder.Encode(response); err != nil {
			return err
		}
	}
	return nil
}
