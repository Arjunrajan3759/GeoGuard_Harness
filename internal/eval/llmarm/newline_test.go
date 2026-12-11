package llmarm

import (
	"bytes"
	"context"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/eval"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/sim"
	"testing"
)

func TestTranscriptInputNewlines(t *testing.T) {
	t.Parallel()
	var output bytes.Buffer
	meta := Metadata{Version: 1, Options: eval.AgentOptions{Options: eval.Options{Tasks: 50}}}
	recorder, err := NewRecorder(context.Background(), &output, meta, fakeKey)
	if err != nil {
		t.Fatal(err)
	}
	for id := 0; id < 50; id++ {
		for _, arm := range []string{"baseline", "tools"} {
			for _, bad := range []bool{false, true} {
				out := eval.Outcome{Failure: "fixture"}
				if err := recorder.write(record{Kind: "outcome", Arm: arm, TaskID: id, Bad: bad, Outcome: &out}); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if bytes.Contains(output.Bytes(), []byte("\r\n")) {
		t.Fatal("recorder must write LF")
	}
	for _, ending := range [][]byte{[]byte("\n"), []byte("\r\n")} {
		input := bytes.ReplaceAll(output.Bytes(), []byte("\n"), ending)
		metadata, baseline, _, err := LoadReplay(context.Background(), bytes.NewReader(input))
		if err != nil || metadata.Version != 1 {
			t.Fatal(err)
		}
		out, err := baseline.Run(context.Background(), eval.AgentTask{Scene: sim.Task{ID: 0}})
		if err != nil || out.Failure != "fixture" {
			t.Fatal("newline changed replay")
		}
	}
}
