package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

type dispatchFunc func(context.Context, []byte) tools.Response
type rejectFunc func(context.Context, []byte, error) tools.Response

func newHTTPHandler(dispatch dispatchFunc, reject rejectFunc, timeout time.Duration) http.Handler {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var response tools.Response
		status := http.StatusOK
		if r.Method != http.MethodPost || r.URL.Path != "/" {
			status = http.StatusMethodNotAllowed
			if r.URL.Path != "/" {
				status = http.StatusNotFound
			}
			response = reject(r.Context(), nil, &gerr.Error{Code: gerr.SchemaValidationError, Message: fmt.Sprintf("method %q path %q invalid; try POST / with a tool envelope", r.Method, r.URL.Path)})
		} else {
			// Read one sentinel byte above the tool limit, preserving a bounded prefix for audit.
			r.Body = http.MaxBytesReader(w, r.Body, int64(tools.MaxPayloadBytes+1))
			data, err := io.ReadAll(r.Body)
			if err != nil {
				status = http.StatusBadRequest
				var tooLarge *http.MaxBytesError
				if errors.As(err, &tooLarge) || len(data) > tools.MaxPayloadBytes {
					status = http.StatusRequestEntityTooLarge
				}
				response = reject(r.Context(), data, &gerr.Error{Code: gerr.SchemaValidationError, Message: fmt.Sprintf("HTTP body exceeds %d bytes or read failed (%v); try a bounded complete JSON request", tools.MaxPayloadBytes, err)})
			} else {
				if len(data) > tools.MaxPayloadBytes {
					status = http.StatusRequestEntityTooLarge
				}
				response = dispatch(r.Context(), data)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			return
		} // Disconnected clients cannot receive another response.
	})
	timeoutBody := `{"status":"error","error_type":"INTERNAL_ERROR","message":"request deadline exceeded; try a request within the configured timeout"}`
	bounded := http.TimeoutHandler(handler, timeout, timeoutBody)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		bounded.ServeHTTP(w, r)
	})
}
func serveHTTP(ctx context.Context, address string, handler http.Handler) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("listen HTTP: %w", err)
	}
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	done := make(chan struct{})
	shutdown := make(chan error, 1)
	go func() {
		select {
		case <-ctx.Done():
			stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			shutdown <- server.Shutdown(stopCtx)
		case <-done:
			shutdown <- nil
		}
	}()
	serveErr := server.Serve(listener)
	close(done)
	shutdownErr := <-shutdown
	if errors.Is(serveErr, http.ErrServerClosed) {
		return shutdownErr
	}
	return errors.Join(serveErr, shutdownErr)
}
