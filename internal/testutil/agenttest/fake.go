// Package agenttest contains fake-provider assertions used only by example tests.
package agenttest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/agentloop"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/assets"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

// CheckFake checks a full round trip, rejection/correction, caps and credential omission.
func CheckFake(t *testing.T, api string) {
	t.Helper()
	for _, mode := range []string{"correct", "turn-cap", "token-cap", "http-error", "bad-json", "echo-key", "echo-key-tool", "no-command", "truncated", "bad-role", "bad-call", "too-many"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			const key = "FAKE_PRIVATE_KEY_123"
			requests := 0
			var auditOutput bytes.Buffer
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if api == "anthropic" {
					if r.Header.Get("x-api-key") != key || r.Header.Get("anthropic-version") != "2023-06-01" || r.URL.Path != "/v1/messages" {
						t.Error("wrong headers/path")
					}
				} else if r.Header.Get("Authorization") != "Bearer "+key || r.URL.Path != "/v1/chat/completions" {
					t.Error("wrong authorization/path")
				}
				data, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				if requests > 1 && mode == "correct" {
					if !bytes.Contains(data, []byte("tool")) {
						t.Error("missing tool result")
					}
					if requests == 3 && (!bytes.Contains(data, []byte("rejected")) || bytes.Contains(data, []byte("backend_command"))) {
						t.Error("rejection treated as success")
					}
					if requests == 3 && api == "anthropic" && !bytes.Contains(data, []byte(`"is_error":true`)) {
						t.Error("missing is_error")
					}
				}
				if mode == "http-error" {
					w.WriteHeader(401)
					_, _ = io.WriteString(w, key)
					return
				}
				if mode == "bad-json" {
					_, _ = io.WriteString(w, "{"+key)
					return
				}
				if mode == "echo-key" {
					_, _ = io.WriteString(w, final(api, key))
					return
				}
				if mode == "no-command" {
					_, _ = io.WriteString(w, final(api, "abstain"))
					return
				}
				if mode == "echo-key-tool" {
					if requests == 1 {
						_, _ = io.WriteString(w, call(api, "key-test", "triangulate_object", `{"observations":[{"camera_id":"\u0046AKE_PRIVATE_KEY_123","u_px":320,"v_px":240},{"camera_id":"side_cam","u_px":320,"v_px":240}]}`))
					} else {
						_, _ = io.WriteString(w, final(api, "abstain"))
					}
					return
				}
				if mode == "truncated" {
					body := strings.ReplaceAll(final(api, "partial"), "end_turn", "max_tokens")
					body = strings.ReplaceAll(body, `"finish_reason":"stop"`, `"finish_reason":"length"`)
					_, _ = io.WriteString(w, body)
					return
				}
				if mode == "bad-role" {
					_, _ = io.WriteString(w, strings.ReplaceAll(final(api, "bad"), "assistant", "user"))
					return
				}
				if mode == "too-many" {
					if api == "anthropic" {
						_, _ = io.WriteString(w, `{"role":"assistant","content":[`+strings.Repeat(`{"type":"text","text":"x"},`, 16)+`{"type":"text","text":"x"}]}`)
					} else {
						_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","tool_calls":[`+strings.Repeat(`{"id":"x","type":"function","function":{"name":"list_capabilities","arguments":"{}"}},`, 16)+`{"id":"x","type":"function","function":{"name":"list_capabilities","arguments":"{}"}}]}}]}`)
					}
					return
				}
				if mode == "bad-call" {
					_, _ = io.WriteString(w, call(api, "", "list_capabilities", `{}`))
					return
				}
				if requests == 4 {
					_, _ = io.WriteString(w, final(api, "done"))
					return
				}
				name, args := "list_capabilities", `{}`
				if requests > 1 {
					name = "build_move_command"
					x := "100"
					if requests == 3 {
						x = "0.5"
					}
					args = `{"target_point":{"x_m":` + x + `,"y_m":0,"z_m":0.45,"frame_id":"robot_base"},"orientation_preset":"top_down_grasp","z_offset_m":0.01,"yaw_adjust_deg":0}`
				}
				_, _ = io.WriteString(w, call(api, fmt.Sprint(requests), name, args))
			}))
			defer server.Close()
			cfg, err := config.Load(assets.Demo())
			if err != nil {
				t.Fatal(err)
			}
			log, err := audit.New(&auditOutput)
			if err != nil {
				t.Fatal(err)
			}
			d, err := tools.New(cfg, log)
			if err != nil {
				t.Fatal(err)
			}
			settings := agentloop.Config{BaseURL: server.URL + "/v1", Model: "fake-tool-model", APIKey: key, MaxTurns: 8, MaxOutputTokens: 100, MaxTotalTokens: 100000}
			if mode == "turn-cap" {
				settings.MaxTurns = 1
			}
			if mode == "token-cap" {
				settings.MaxTotalTokens = 1
			}
			var output bytes.Buffer
			err = agentloop.Run(context.Background(), settings, api, d, "DEMO ONLY observations", &output)
			switch mode {
			case "correct":
				if err != nil || !strings.Contains(output.String(), `"backend_command"`) || requests != 4 {
					t.Fatalf("%v %d %s", err, requests, output.String())
				}
			case "echo-key", "echo-key-tool", "no-command":
				if err != nil || strings.Contains(output.String(), "backend_command") {
					t.Fatal("untrusted prose became command")
				}
			default:
				if err == nil {
					t.Fatal("expected bounded failure")
				}
			}
			if mode == "token-cap" && requests != 0 {
				t.Fatal("cap did not stop HTTP")
			}
			if err != nil {
				if e := agentloop.PrintFailure(&output, err); e != nil {
					t.Fatal(e)
				}
			}
			if strings.Contains(output.String()+auditOutput.String(), key) {
				t.Fatal("credential leaked")
			}
		})
	}
}
func call(api, id, name, args string) string {
	if api == "anthropic" {
		return `{"role":"assistant","stop_reason":"tool_use","content":[{"type":"tool_use","id":"` + id + `","name":"` + name + `","input":` + args + `}]}`
	}
	encoded, _ := json.Marshal(args)
	return `{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","tool_calls":[{"id":"` + id + `","type":"function","function":{"name":"` + name + `","arguments":` + string(encoded) + `}}]}}]}`
}
func final(api, text string) string {
	encoded, _ := json.Marshal(text)
	if api == "anthropic" {
		return `{"role":"assistant","stop_reason":"end_turn","content":[{"type":"text","text":` + string(encoded) + `}]}`
	}
	return `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":` + string(encoded) + `}}]}`
}
