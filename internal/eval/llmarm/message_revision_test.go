package llmarm

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/eval"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
	"io"
	"os"
	"testing"
)

// A synthetic fixture varies diagnostic text only. Recorded run files are never
// rewritten, and scoring continues to consume typed outcomes, not message prose.
func TestMessageRevisionDoesNotChangeReplayScoring(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/message_revision.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Metadata Metadata        `json:"metadata"`
		Request  json.RawMessage `json:"request"`
		Legacy   json.RawMessage `json:"legacy_response"`
		Normal   eval.Outcome    `json:"normal_outcome"`
		Bad      eval.Outcome    `json:"bad_outcome"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	calibration, err := os.ReadFile("../../../configs/demo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(calibration)
	if err != nil {
		t.Fatal(err)
	}
	logger, err := audit.New(io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	dispatcher, err := tools.New(cfg, logger)
	if err != nil {
		t.Fatal(err)
	}
	response := dispatcher.TriangulateObject(context.Background(), fixture.Request)
	if response.Status() != gerr.StatusError || response.Command() != nil || response.Failure().Code != gerr.SchemaValidationError {
		t.Fatal("strict rejection changed")
	}
	current, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	var old, newResponse struct {
		Message string `json:"message"`
		Status  string `json:"status"`
		Code    string `json:"error_type"`
	}
	if err := json.Unmarshal(fixture.Legacy, &old); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(current, &newResponse); err != nil {
		t.Fatal(err)
	}
	if old.Status != newResponse.Status || old.Code != newResponse.Code {
		t.Fatal("fixture changes failure semantics")
	}
	if old.Message == newResponse.Message {
		t.Fatal("fixture does not exercise changed wording")
	}
	score := func(diagnostic json.RawMessage) []byte {
		t.Helper()
		var transcript bytes.Buffer
		encoder := json.NewEncoder(&transcript)
		if err := encoder.Encode(record{Kind: "header", Header: &fixture.Metadata}); err != nil {
			t.Fatal(err)
		}
		for id := 0; id < fixture.Metadata.Options.Tasks; id++ {
			for _, arm := range []string{"baseline", "tools"} {
				for _, bad := range []bool{false, true} {
					out := fixture.Normal
					if bad {
						out = fixture.Bad
					}
					if err := encoder.Encode(record{Kind: "tool", Arm: arm, TaskID: id, Bad: bad, Response: diagnostic}); err != nil {
						t.Fatal(err)
					}
					if err := encoder.Encode(record{Kind: "outcome", Arm: arm, TaskID: id, Bad: bad, Outcome: &out}); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
		metadata, baseline, toolAgent, err := LoadReplay(context.Background(), &transcript)
		if err != nil {
			t.Fatal(err)
		}
		report, err := eval.RunAgents(context.Background(), metadata.Options, baseline, toolAgent)
		if err != nil {
			t.Fatal(err)
		}
		for _, arm := range report.Arms {
			if arm.Failures != 50 || arm.Completed != 0 || arm.CaughtRate != 1 {
				t.Fatal("fixture scoring changed")
			}
		}
		result, err := report.JSON()
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	if !bytes.Equal(score(fixture.Legacy), score(current)) {
		t.Fatal("message text affected replay report")
	}
}
