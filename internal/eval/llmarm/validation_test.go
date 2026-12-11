package llmarm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/eval"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/sim"
	"io"
	"math"
	"os"
	"strings"
	"testing"
)

func TestConfigurationAndSecretSafety(t *testing.T) {
	for key, value := range map[string]string{"GEOGUARD_LLM_BASE_URL": "https://example.invalid/v1", "GEOGUARD_LLM_MODEL": "fixture", "GEOGUARD_LLM_API_KEY": fakeKey, "GEOGUARD_LLM_INPUT_USD_PER_MILLION": "1", "GEOGUARD_LLM_OUTPUT_USD_PER_MILLION": "2"} {
		t.Setenv(key, value)
	}
	c, err := FromEnv(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fmt.Sprintf("%v %#v", c, c), fakeKey) {
		t.Fatal("secret formatting")
	}
	data, err := json.Marshal(c)
	if err != nil || bytes.Contains(data, []byte(fakeKey)) {
		t.Fatal("secret JSON")
	}
	if c.SafeModel() != "fixture" {
		t.Fatal("model")
	}
	for _, mutate := range []func(*Config){func(c *Config) { c.BaseURL = "file:///secret" }, func(c *Config) { c.BaseURL = "https://user:pass@host" }, func(c *Config) { c.BaseURL = "https://host/?key=x" }, func(c *Config) { c.Model = "" }, func(c *Config) { c.key = "short" }, func(c *Config) { c.InputRate = math.NaN() }, func(c *Config) { c.OutputRate = math.Inf(1) }, func(c *Config) { c.Limits.MaxTurns = 0 }, func(c *Config) { c.Limits.MaxTokens = 0 }, func(c *Config) { c.Limits.OutputTokens = 0 }, func(c *Config) { c.Limits.MaxCostUSD = 0 }} {
		bad := c
		mutate(&bad)
		if err := bad.validate(); err == nil {
			t.Fatal("invalid provider config")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := FromEnv(ctx); err == nil {
		t.Fatal("cancel")
	}
	for _, key := range []string{"GEOGUARD_LLM_INPUT_USD_PER_MILLION", "GEOGUARD_LLM_OUTPUT_USD_PER_MILLION", "GEOGUARD_LLM_API_KEY"} {
		old := os.Getenv(key)
		t.Setenv(key, "")
		if _, err := FromEnv(context.Background()); err == nil {
			t.Fatal("missing env")
		}
		t.Setenv(key, old)
	}
	if _, err := New(context.Background(), Config{}, nil, nil); err == nil {
		t.Fatal("invalid New")
	}
	if _, err := New(ctx, c, nil, nil); err == nil {
		t.Fatal("cancel New")
	}
	if _, err := New(context.Background(), c, nil, nil); err == nil {
		t.Fatal("nil sinks")
	}
}
func TestNumericOutputValidation(t *testing.T) {
	t.Parallel()
	for _, input := range []string{`bad`, `{} {}`, `{"status":"ok"}`, `{"status":"ok","frame_id":"robot_base","position_m":[null,0,0],"quaternion":[1,0,0,0],"quaternion_order":"WXYZ"}`, `{"status":"ok","frame_id":"robot_base","position_m":[0,0,0],"quaternion":[null,0,0,0],"quaternion_order":"WXYZ"}`, `{"status":"ok","frame_id":"robot_base","position_m":[0,0,0],"quaternion":[0,0,0,0],"quaternion_order":"bad"}`} {
		if _, err := numericOutcome(context.Background(), message{Content: input}); err == nil {
			t.Fatal("malformed pose")
		}
	}
	if _, err := numericOutcome(context.Background(), message{Content: `{"status":"rejected"}`, ToolCalls: []toolCall{{ID: "x"}}}); err == nil {
		t.Fatal("baseline tool")
	}
	if _, err := numericOutcome(context.Background(), message{Content: `{"status":"ok","frame_id":"robot_base","position_m":[0,0,0],"quaternion":[0,0,0,1],"quaternion_order":"XYZW"}`}); err != nil {
		t.Fatal(err)
	}
	nested := []byte(`{"value":"{\"echo\":\"fake-secret-DO-NOT-RECORD\"}","fake-secret-DO-NOT-RECORD":["fake-secret-DO-NOT-RECORD"]}`)
	if bytes.Contains(redactJSON(nested, fakeKey, 0), []byte(fakeKey)) {
		t.Fatal("nested secret")
	}
	if !json.Valid(redactJSON([]byte(`bad`), fakeKey, 0)) || !json.Valid(redactJSON([]byte(`{}`), fakeKey, 17)) {
		t.Fatal("redaction failure")
	}
}
func TestReplayAndRecorderFailures(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	meta := Metadata{Version: 1}
	if _, err := NewRecorder(ctx, io.Discard, meta, fakeKey); err == nil {
		t.Fatal("cancel")
	}
	if _, err := NewRecorder(context.Background(), nil, meta, fakeKey); err == nil {
		t.Fatal("nil writer")
	}
	if _, err := NewRecorder(context.Background(), badSink{}, meta, fakeKey); err == nil {
		t.Fatal("bad sink")
	}
	for _, text := range []string{"", `bad`, `{"kind":"other"}`, `{"kind":"outcome"}`, `{"kind":"exchange"}`, `{"kind":"header","header":{"version":2}}`, `{"kind":"header","header":{"version":1}}`} {
		if _, _, _, err := LoadReplay(context.Background(), strings.NewReader(text)); err == nil {
			t.Fatal("invalid replay")
		}
	}
	if _, _, _, err := LoadReplay(ctx, strings.NewReader("{}")); err == nil {
		t.Fatal("cancel replay")
	}
	if _, _, _, err := LoadReplay(context.Background(), nil); err == nil {
		t.Fatal("nil reader")
	}
	if _, _, _, err := LoadReplay(context.Background(), badSource{}); err == nil {
		t.Fatal("bad source")
	}
	if _, err := (&replay{muIndex: map[string]eval.Outcome{}, arm: "baseline"}).Run(context.Background(), eval.AgentTask{}); err == nil {
		t.Fatal("missing outcome")
	}
	if _, err := (&replay{}).Run(ctx, eval.AgentTask{}); err == nil {
		t.Fatal("cancel outcome")
	}
	tasks, err := sim.Generate(context.Background(), 1, 0, .5)
	if err != nil {
		t.Fatal(err)
	}
	server, _ := fakeProvider(t, "normal")
	defer server.Close()
	s, _, _, _ := fakeSession(t, server.URL, generous())
	s.Close()
	if _, err := s.Agent(false).Run(ctx, eval.AgentTask{Scene: tasks[0]}); err == nil {
		t.Fatal("cancel agent")
	}
	if _, err := s.Agent(false).Run(context.Background(), eval.AgentTask{}); err == nil {
		t.Fatal("nil scene")
	}
	if _, err := (&Session{}).Agent(false).Run(context.Background(), eval.AgentTask{}); err == nil {
		t.Fatal("invalid session")
	}
}

type badSink struct{}

func (badSink) Write([]byte) (int, error) { return 0, fmt.Errorf("test write failure") }

type badSource struct{}

func (badSource) Read([]byte) (int, error) { return 0, fmt.Errorf("test read failure") }
