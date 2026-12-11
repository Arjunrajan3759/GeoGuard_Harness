// Package audit writes concurrency-safe JSONL records outside the geometry kernel.
package audit

import (
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// GateOutcome is a typed gate measurement; angle units are radians, distances meters.
type GateOutcome struct {
	Code     gerr.Code `json:"code"`
	Passed   bool      `json:"passed"`
	Measured float64   `json:"measured"`
	Limit    float64   `json:"limit"`
	CameraID string    `json:"camera_id,omitempty"`
}

// CaptureUse identifies the snapshot used, with age in milliseconds.
type CaptureUse struct {
	CaptureID string  `json:"capture_id"`
	CameraID  string  `json:"camera_id"`
	AgeMS     float64 `json:"age_ms"`
}

// Record is the one-line audit envelope for a dispatcher call.
type Record struct {
	Captures   []CaptureUse    `json:"captures,omitempty"`
	Timestamp  time.Time       `json:"timestamp"`
	Tool       string          `json:"tool"`
	Input      string          `json:"input"`
	Output     json.RawMessage `json:"output"`
	Status     gerr.Status     `json:"status"`
	ErrorType  gerr.Code       `json:"error_type"`
	Gates      []GateOutcome   `json:"gate_outcomes"`
	DurationMS float64         `json:"duration_ms"`
}

// Logger serializes complete records under a mutex. It never owns/closes its writer.
type Logger struct {
	mu     sync.Mutex
	writer io.Writer
}

// New requires an explicit audit destination, including io.Discard for tests.
func New(writer io.Writer) (*Logger, error) {
	if writer == nil {
		return nil, fmt.Errorf("audit destination is nil; try supplying a writer")
	}
	return &Logger{writer: writer}, nil
}

// Write appends exactly one JSON line to a healthy writer; partial/failed writes
// return errors so the dispatcher can fail closed without releasing a command.
func (l *Logger) Write(record Record) error {
	if l == nil || l.writer == nil {
		return fmt.Errorf("audit logger is uninitialized; try configuring a writer")
	}
	if record.Gates == nil {
		record.Gates = []GateOutcome{}
	}
	data, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("encode audit: %w", err)
	}
	data = append(data, '\n')
	l.mu.Lock()
	defer l.mu.Unlock()
	n, err := l.writer.Write(data)
	if err != nil {
		return fmt.Errorf("write audit: %w", err)
	}
	if n != len(data) {
		return fmt.Errorf("write audit: %w", io.ErrShortWrite)
	}
	return nil
}
