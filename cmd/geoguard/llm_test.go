package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestLLMCLIOptInAndOfflineReplay(t *testing.T) {
	const secret = "cli-fake-secret-value"
	var calls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer "+secret {
			t.Error("authorization")
		}
		if _, err := w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"malformed"}}],"usage":{"prompt_tokens":2,"completion_tokens":2}}`)); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	for key, value := range map[string]string{"GEOGUARD_LLM_BASE_URL": server.URL, "GEOGUARD_LLM_MODEL": "fake-model", "GEOGUARD_LLM_API_KEY": secret, "GEOGUARD_LLM_INPUT_USD_PER_MILLION": "1", "GEOGUARD_LLM_OUTPUT_USD_PER_MILLION": "1"} {
		t.Setenv(key, value)
	}
	var out bytes.Buffer
	prefix := filepath.Join(t.TempDir(), "model")
	if err := runEval(context.Background(), []string{"--arm", "llm", "--tasks", "50", "--seed", "0", "--out", prefix, "--max-tokens", "10000000", "--max-cost-usd", "100"}, &out, &out); err != nil {
		t.Fatal(err)
	}
	if calls.Load() == 0 {
		t.Fatal("fake adapter not called")
	}
	// #nosec G304 -- Private t.TempDir report destination.
	first, err := os.ReadFile(prefix + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		Kind string `json:"kind"`
		Arms []struct {
			Failures int `json:"failures"`
		} `json:"arms"`
	}
	if err := json.Unmarshal(first, &report); err != nil {
		t.Fatal(err)
	}
	if report.Kind != "real LLM" || report.Arms[0].Failures != 50 {
		t.Fatal("malformed outcomes not counted")
	}
	before := calls.Load()
	replayPrefix := filepath.Join(t.TempDir(), "replay")
	if err := runEval(context.Background(), []string{"--replay", prefix + ".transcript.jsonl", "--out", replayPrefix}, &out, &out); err != nil {
		t.Fatal(err)
	}
	// #nosec G304 -- Private t.TempDir replay destination.
	second, err := os.ReadFile(replayPrefix + ".json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) || calls.Load() != before {
		t.Fatal("replay made HTTP calls or changed JSON")
	}
	if err := runEval(context.Background(), []string{"--tasks", "50", "--seed", "0", "--out", filepath.Join(t.TempDir(), "scripted")}, &out, &out); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != before {
		t.Fatal("scripted default enabled HTTP")
	}
	for _, suffix := range []string{".json", ".md", ".transcript.jsonl", ".audit.jsonl"} {
		// #nosec G304 -- Test-owned model artifacts.
		data, err := os.ReadFile(prefix + suffix)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(data, []byte(secret)) {
			t.Fatal("secret persisted")
		}
	}
	for _, args := range [][]string{{"--arm", "other", "--tasks", "50"}, {"--replay", prefix + ".transcript.jsonl", "--tasks", "50"}, {"--tasks", "50", "--max-turns", "1"}, {"--replay", "missing-transcript"}} {
		if err := runEval(context.Background(), args, &out, &out); err == nil {
			t.Fatal("invalid model flags accepted")
		}
	}
	t.Setenv("GEOGUARD_LLM_API_KEY", "")
	err = runEval(context.Background(), []string{"--arm", "llm", "--tasks", "50", "--out", filepath.Join(t.TempDir(), "missing-env")}, &out, &out)
	if err == nil || !strings.Contains(err.Error(), "GEOGUARD_LLM_API_KEY") {
		t.Fatal("missing configuration unclear")
	}
}
