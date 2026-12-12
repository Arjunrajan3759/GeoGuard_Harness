package agentloop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/assets"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

func TestCLIConfiguration(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("local auth should be optional")
		}
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"abstain"},"finish_reason":"stop"}]}`)
	}))
	defer server.Close()
	t.Setenv("GEOGUARD_LLM_BASE_URL", server.URL+"/v1")
	t.Setenv("GEOGUARD_LLM_MODEL", "fake-model")
	t.Setenv("GEOGUARD_LLM_API_KEY", "")
	dir := t.TempDir()
	valid := filepath.Join(dir, "valid.yaml")
	invalid := filepath.Join(dir, "invalid.yaml")
	if err := os.WriteFile(valid, assets.Demo(), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(invalid, []byte("bad: true"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args      []string
		wantError bool
	}{
		{nil, false}, {[]string{"--config", valid, "--task", "measured inputs"}, false},
		{[]string{"--unknown"}, true}, {[]string{"positional"}, true}, {[]string{"--config", valid}, true},
		{[]string{"--config", filepath.Join(dir, "missing.yaml"), "--task", "actual"}, true},
		{[]string{"--config", invalid, "--task", "actual"}, true},
		{[]string{"--max-turns", "0"}, true},
	} {
		var out bytes.Buffer
		err := CLI(context.Background(), "openai", tc.args, &out, io.Discard)
		if (err != nil) != tc.wantError {
			t.Fatal(tc.args, err)
		}
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestClientFailureBoundaries(t *testing.T) {
	t.Parallel()
	base := Config{BaseURL: "http://127.0.0.1/v1", Model: "fake", MaxTurns: 1, MaxOutputTokens: 100, MaxTotalTokens: 100000}
	for _, change := range []func(*Config){func(c *Config) { c.BaseURL = "%" }, func(c *Config) { c.BaseURL = "ftp://host" }, func(c *Config) { c.BaseURL = "http://user:secret@host" }, func(c *Config) { c.MaxTurns = 33 }, func(c *Config) { c.MaxOutputTokens = 8193 }, func(c *Config) { c.Model = "" }} {
		cfg := base
		change(&cfg)
		if err := Run(context.Background(), cfg, "openai", nil, "task", io.Discard); err == nil {
			t.Fatal("accepted invalid config")
		}
	}
	for _, api := range []string{"unknown", "anthropic"} {
		if err := Run(context.Background(), base, api, nil, "task", io.Discard); err == nil {
			t.Fatal("invalid API/key accepted")
		}
	}
	s, err := newSession(base)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.post(context.Background(), "/chat/completions", "openai", make(chan int), nil); err == nil {
		t.Fatal("invalid encoding accepted")
	}
	s.cfg.BaseURL = "%"
	if err := s.post(context.Background(), "/x", "openai", struct{}{}, nil); err == nil {
		t.Fatal("invalid URL accepted")
	}
	s.cfg.BaseURL = base.BaseURL
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.post(ctx, "/x", "openai", struct{}{}, nil); err == nil {
		t.Fatal("cancelled request proceeded")
	}
	if err := PrintFailure(brokenWriter{}, errors.New("failure")); err == nil {
		t.Fatal("lost output error")
	}
}

func TestProviderBodyBoundsAndRedirect(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"oversize", "redirect"} {
		t.Run(mode, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if mode == "redirect" {
					http.Redirect(w, r, "/other", http.StatusFound)
					return
				}
				_, _ = io.WriteString(w, strings.Repeat("x", (1<<20)+1))
			}))
			defer server.Close()
			s, err := newSession(Config{BaseURL: server.URL, Model: "fake", MaxTurns: 1, MaxOutputTokens: 1, MaxTotalTokens: 100000})
			if err != nil {
				t.Fatal(err)
			}
			if err := s.post(context.Background(), "/x", "openai", struct{}{}, new(json.RawMessage)); err == nil {
				t.Fatal("accepted oversize/redirect")
			}
		})
	}
}

func TestReadOnlyIsNotCompletion(t *testing.T) {
	t.Parallel()
	cfg, err := config.Load(assets.Demo())
	if err != nil {
		t.Fatal(err)
	}
	logger, err := audit.New(io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	d, err := tools.New(cfg, logger)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	last := d.Dispatch(context.Background(), "list_capabilities", []byte(`{}`))
	if err := finish(&out, last); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out.Bytes(), []byte(`"status":"error"`)) || bytes.Contains(out.Bytes(), []byte("backend_command")) {
		t.Fatal("read-only result claimed task success", out.String())
	}
	if result := dispatch(context.Background(), d, "build_move_command", json.RawMessage(`{`)); result.Command() != nil {
		t.Fatal("malformed arguments released command")
	}
}

func TestEscapedCredentialOmission(t *testing.T) {
	t.Parallel()
	for _, input := range []string{`{"name":"SECRET"}`, `{"name":"\u0053ECRET"}`, `{"name":"prefixSECRETtail"}`} {
		data := redactJSON([]byte(input), "SECRET")
		var parsed struct{ Name string }
		if err := json.Unmarshal(data, &parsed); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(parsed.Name, "SECRET") {
			t.Fatal("escaped key survived redaction")
		}
	}
	data := redactJSON([]byte(`{"arguments":"{\"name\":\"\\u0053ECRET\"}"}`), "SECRET")
	var call struct{ Arguments string }
	if err := json.Unmarshal(data, &call); err != nil {
		t.Fatal(err)
	}
	var args struct{ Name string }
	if err := json.Unmarshal(redactJSON([]byte(call.Arguments), "SECRET"), &args); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(args.Name, "SECRET") {
		t.Fatal("nested arguments leaked key")
	}
}
