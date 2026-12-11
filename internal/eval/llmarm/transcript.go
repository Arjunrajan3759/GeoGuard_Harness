package llmarm

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/eval"
	"io"
	"sync"
)

// Metadata preserves all scoring inputs; replay never substitutes current time/Git.
type Metadata struct {
	Version int               `json:"version"`
	Options eval.AgentOptions `json:"options"`
}
type record struct {
	Kind     string          `json:"kind"`
	Header   *Metadata       `json:"header,omitempty"`
	Arm      string          `json:"arm,omitempty"`
	TaskID   int             `json:"task_id"`
	Bad      bool            `json:"bad_grounding,omitempty"`
	Request  json.RawMessage `json:"request,omitempty"`
	Response json.RawMessage `json:"response,omitempty"`
	Outcome  *eval.Outcome   `json:"outcome,omitempty"`
}

// Recorder writes redacted JSONL metadata, exchanges, tool results and outcomes.
// The caller owns and closes its writer; authorization headers are never recorded.
type Recorder struct {
	mu     sync.Mutex
	writer io.Writer
	key    string
}

// NewRecorder writes the replay header before any provider call.
func NewRecorder(ctx context.Context, writer io.Writer, meta Metadata, key string) (*Recorder, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if writer == nil || len(key) < 8 || meta.Version != 1 {
		return nil, fmt.Errorf("invalid transcript setup; try version 1 with a writer and configured credential")
	}
	r := &Recorder{writer: writer, key: key}
	if err := r.write(record{Kind: "header", Header: &meta}); err != nil {
		return nil, err
	}
	return r, nil
}
func (r *Recorder) write(value record) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("transcript encoding failed")
	}
	data = append(redactJSON(data, r.key, 0), '\n')
	r.mu.Lock()
	defer r.mu.Unlock()
	n, err := r.writer.Write(data)
	if err != nil || n != len(data) {
		return fmt.Errorf("transcript write failed; try a writable private destination")
	}
	return nil
}
