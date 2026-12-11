package llmarm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/eval"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/sim"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

const fakeKey = "fake-secret-DO-NOT-RECORD"

func fakeProvider(t *testing.T, mode string) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	tasks, err := sim.Generate(context.Background(), 50, 0, .5)
	if err != nil {
		t.Fatal(err)
	}
	calls := &atomic.Int64{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer "+fakeKey {
			t.Error("missing fake authentication")
		}
		var request completionRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		var prompt taskPrompt
		if len(request.Messages) < 2 || json.Unmarshal([]byte(request.Messages[1].Content), &prompt) != nil {
			t.Error("missing prompt")
			w.WriteHeader(400)
			return
		}
		task := tasks[prompt.TaskID]
		bad := reflect.DeepEqual(prompt.Observations, task.Bad.Observations)
		reply := message{Role: "assistant"}
		switch {
		case mode == "malformed":
			reply.Content = "not JSON " + fakeKey
		case len(request.Tools) == 0:
			if bad {
				reply.Content = `{"status":"rejected"}`
			} else {
				rotation, err := sim.ExpectedRotation(task)
				if err != nil {
					t.Error(err)
					return
				}
				q, err := rotation.Quat(geom.WXYZ)
				if err != nil {
					t.Error(err)
					return
				}
				p := task.Truth.CoordinatesM()
				if mode == "mutant" {
					pose, err := sim.Baseline(context.Background(), task, sim.SwappedQuaternion)
					if err != nil {
						t.Error(err)
						return
					}
					q, err = pose.Rotation().Quat(geom.WXYZ)
					if err != nil {
						t.Error(err)
						return
					}
				}
				reply.Content = fmt.Sprintf(`{"status":"ok","frame_id":"robot_base","position_m":%s,"quaternion":%s,"quaternion_order":"WXYZ"}`, mustJSON(t, p), mustJSON(t, q))
			}
		default:
			var latest message
			for _, m := range request.Messages {
				if m.Role == "tool" {
					latest = m
				}
			}
			call := toolCall{ID: fmt.Sprintf("turn-%d", len(request.Messages)), Type: "function"}
			switch {
			case mode == "loop":
				call.Function = functionCall{Name: "list_capabilities", Arguments: `{}`}
			case latest.Role == "":
				call.Function = functionCall{Name: "triangulate_object", Arguments: fmt.Sprintf(`{"observations":%s,"output_frame":"robot_base"}`, mustJSON(t, prompt.Observations))}
			default:
				var response struct {
					Status string          `json:"status"`
					Point  json.RawMessage `json:"point"`
				}
				if json.Unmarshal([]byte(latest.Content), &response) != nil {
					t.Error("tool response")
					return
				}
				if response.Status != "ok" {
					reply.Content = "Abstain: rejected geometry " + fakeKey
				} else {
					call.Function = functionCall{Name: "build_move_command", Arguments: fmt.Sprintf(`{"target_point":%s,"orientation_preset":%q,"z_offset_m":0,"yaw_adjust_deg":%g}`, response.Point, prompt.Preset, prompt.YawDeg)}
				}
			}
			if reply.Content == "" {
				reply.ToolCalls = []toolCall{call}
			}
		}
		if mode == "http_error" {
			w.WriteHeader(500)
			_, _ = io.WriteString(w, fakeKey)
			return
		}
		response := completionResponse{Model: "fake-model"}
		response.Choices = append(response.Choices, struct {
			Message      message `json:"message"`
			FinishReason string  `json:"finish_reason"`
		}{reply, "stop"})
		response.Usage.PromptTokens = 10
		response.Usage.CompletionTokens = 10
		if mode == "usage_overflow" {
			response.Usage.CompletionTokens = 1000000
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Error(err)
		}
	}))
	return server, calls
}
func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
func fakeSession(t *testing.T, url string, limits Limits) (*Session, *bytes.Buffer, *bytes.Buffer, Metadata) {
	t.Helper()
	meta := Metadata{Version: 1, Options: eval.AgentOptions{Options: eval.Options{Tasks: 50, Seed: 0, NoisePx: .5, GitCommit: "fake-revision"}, Model: "fake-model", Date: "2026-12-09T00:00:00Z"}}
	var transcript, audits bytes.Buffer
	recorder, err := NewRecorder(context.Background(), &transcript, meta, fakeKey)
	if err != nil {
		t.Fatal(err)
	}
	config := Config{BaseURL: url, Model: "fake-model", key: fakeKey, InputRate: 1, OutputRate: 1, Limits: limits}
	session, err := New(context.Background(), config, recorder, &audits)
	if err != nil {
		t.Fatal(err)
	}
	return session, &transcript, &audits, meta
}
func generous() Limits {
	return Limits{MaxTurns: 4, MaxTokens: 10000000, MaxCostUSD: 100, OutputTokens: 512}
}
func TestFakeModelBothArmsAndReplay(t *testing.T) {
	t.Parallel()
	server, calls := fakeProvider(t, "normal")
	defer server.Close()
	session, transcript, audits, meta := fakeSession(t, server.URL, generous())
	report, err := eval.RunAgents(context.Background(), meta.Options, session.Agent(false), session.Agent(true))
	if err != nil {
		t.Fatal(err)
	}
	for _, arm := range report.Arms {
		if arm.Completed != 50 || arm.ConventionErrors != 0 || arm.Failures != 0 || arm.CaughtRate < .95 {
			t.Fatalf("fake infrastructure arm: %+v", arm)
		}
	}
	before := calls.Load()
	metadata, baseline, tools, err := LoadReplay(context.Background(), bytes.NewReader(transcript.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := eval.RunAgents(context.Background(), metadata.Options, baseline, tools)
	if err != nil {
		t.Fatal(err)
	}
	a, err := report.JSON()
	if err != nil {
		t.Fatal(err)
	}
	b, err := replayed.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) || calls.Load() != before {
		t.Fatal("replay changed report or made HTTP requests")
	}
	for name, text := range map[string]string{"report": string(a), "markdown": report.Markdown(), "transcript": transcript.String(), "audit": audits.String()} {
		if strings.Contains(text, fakeKey) {
			t.Fatal("credential leaked in " + name)
		}
	}
	if !strings.Contains(report.Markdown(), "real LLM") {
		t.Fatal("label")
	}
}
func TestCapsMalformedAndMutantClassification(t *testing.T) {
	t.Parallel()
	tasks, err := sim.Generate(context.Background(), 50, 0, .5)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"loop", "malformed", "http_error", "mutant"} {
		t.Run(mode, func(t *testing.T) {
			server, calls := fakeProvider(t, mode)
			defer server.Close()
			limits := generous()
			limits.MaxTurns = 1
			session, transcript, audits, meta := fakeSession(t, server.URL, limits)
			if mode == "mutant" {
				r, err := eval.RunAgents(context.Background(), meta.Options, session.Agent(false), session.Agent(false))
				if err != nil {
					t.Fatal(err)
				}
				if r.Arms[0].ErrorClasses["quaternion_order"] != 50 {
					t.Fatal("mutant classification")
				}
				return
			}
			out, err := session.Agent(mode == "loop").Run(context.Background(), eval.AgentTask{Scene: tasks[0]})
			if err == nil || out.Success || calls.Load() != 1 {
				t.Fatal("cap/protocol not enforced", err)
			}
			if strings.Contains(fmt.Sprint(err)+transcript.String()+audits.String(), fakeKey) {
				t.Fatal("secret leak")
			}
		})
	}
	for _, kind := range []string{"tokens", "cost"} {
		limits := generous()
		if kind == "tokens" {
			limits.MaxTokens = 1
		} else {
			limits.MaxCostUSD = 1e-10
		}
		server, calls := fakeProvider(t, "normal")
		session, _, _, _ := fakeSession(t, server.URL, limits)
		out, err := session.Agent(false).Run(context.Background(), eval.AgentTask{Scene: tasks[0]})
		server.Close()
		if err == nil || out.Success || calls.Load() != 0 {
			t.Fatal("preflight cap")
		}
	}
}

func TestProviderUsageFuse(t *testing.T) {
	t.Parallel()
	server, calls := fakeProvider(t, "usage_overflow")
	defer server.Close()
	session, _, _, _ := fakeSession(t, server.URL, generous())
	defer session.Close()
	tasks, err := sim.Generate(context.Background(), 1, 0, .5)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		out, err := session.Agent(false).Run(context.Background(), eval.AgentTask{Scene: tasks[0]})
		if err == nil || out.Success || out.Failure != "budget" {
			t.Fatal("usage contract")
		}
	}
	if calls.Load() != 1 {
		t.Fatal("usage fuse made another call")
	}
}
