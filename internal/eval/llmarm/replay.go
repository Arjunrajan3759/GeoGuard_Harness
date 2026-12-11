package llmarm

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/eval"
	"io"
)

type replay struct {
	muIndex map[string]eval.Outcome
	arm     string
}

func trialKey(arm string, id int, bad bool) string { return fmt.Sprintf("%s/%d/%t", arm, id, bad) }
func (r *replay) Run(ctx context.Context, task eval.AgentTask) (eval.Outcome, error) {
	if err := ctx.Err(); err != nil {
		return eval.Outcome{}, err
	}
	value, ok := r.muIndex[trialKey(r.arm, task.Scene.ID, task.BadGrounding)]
	if !ok {
		return eval.Outcome{}, fmt.Errorf("missing replay outcome")
	}
	return value, nil
}

// LoadReplay reads a bounded versioned transcript; it constructs no HTTP client.
// Immutable recorded outcomes are re-scored against regenerated seeded scenes.
func LoadReplay(ctx context.Context, input io.Reader) (Metadata, eval.Agent, eval.Agent, error) {
	if input == nil {
		return Metadata{}, nil, nil, fmt.Errorf("missing transcript reader")
	}
	scanner := bufio.NewScanner(io.LimitReader(input, 128<<20+1))
	scanner.Buffer(make([]byte, 4096), 4<<20)
	var meta Metadata
	values := make(map[string]eval.Outcome)
	header := false
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return meta, nil, nil, err
		}
		var event record
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return meta, nil, nil, fmt.Errorf("invalid transcript JSON")
		}
		switch event.Kind {
		case "header":
			if header || event.Header == nil || event.Header.Version != 1 {
				return meta, nil, nil, fmt.Errorf("invalid/duplicate transcript header")
			}
			meta = *event.Header
			header = true
		case "exchange", "tool":
			if !header {
				return meta, nil, nil, fmt.Errorf("missing transcript header")
			}
		case "outcome":
			if !header || event.Outcome == nil || (event.Arm != "baseline" && event.Arm != "tools") {
				return meta, nil, nil, fmt.Errorf("invalid transcript outcome")
			}
			key := trialKey(event.Arm, event.TaskID, event.Bad)
			if _, ok := values[key]; ok {
				return meta, nil, nil, fmt.Errorf("duplicate transcript outcome")
			}
			values[key] = *event.Outcome
		default:
			return meta, nil, nil, fmt.Errorf("unknown transcript record")
		}
	}
	if err := scanner.Err(); err != nil {
		return meta, nil, nil, fmt.Errorf("transcript read failed")
	}
	if !header || meta.Options.Tasks < 50 || meta.Options.Tasks > 10000 || len(values) != meta.Options.Tasks*4 {
		return meta, nil, nil, fmt.Errorf("incomplete transcript")
	}
	for id := 0; id < meta.Options.Tasks; id++ {
		for _, arm := range []string{"baseline", "tools"} {
			for _, bad := range []bool{false, true} {
				if _, ok := values[trialKey(arm, id, bad)]; !ok {
					return meta, nil, nil, fmt.Errorf("missing transcript task")
				}
			}
		}
	}
	return meta, &replay{values, "baseline"}, &replay{values, "tools"}, nil
}
