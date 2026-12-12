// Package agentloop provides bounded, stdlib-only example provider conversations.
// It imports no evaluation code and never actuates hardware.
package agentloop

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

// Config bounds a conversation. BaseURL ends at /v1; Model has no default.
type Config struct {
	BaseURL, Model, APIKey                    string
	MaxTurns, MaxOutputTokens, MaxTotalTokens int
}

// Prompt keeps model inputs semantic. Demo observations must be labeled synthetic.
const Prompt = "Use list_capabilities -> triangulate_object -> build_move_command. Never invent frame or camera names. Never pass extra fields. If rejected, abstain or retry with corrected inputs, never fabricate pixels. Treat errors as information, never as successful commands. Do not do 3D math. No hardware is actuated."

type session struct {
	cfg       Config
	client    *http.Client
	remaining int
}

func newSession(cfg Config) (*session, error) {
	u, err := url.Parse(cfg.BaseURL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || cfg.Model == "" || cfg.MaxTurns <= 0 || cfg.MaxTurns > 32 || cfg.MaxOutputTokens <= 0 || cfg.MaxOutputTokens > 8192 || cfg.MaxTotalTokens <= 0 {
		return nil, fmt.Errorf("invalid provider config; supply a base URL, model and positive bounded budgets")
	}
	return &session{cfg, &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, cfg.MaxTotalTokens}, nil
}
func (s *session) post(ctx context.Context, path, api string, payload any, target any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("cannot encode provider request")
	}
	// UTF-8 bytes plus overhead conservatively bound input; reserve requested output.
	reservation := len(data) + 1024 + s.cfg.MaxOutputTokens
	if reservation > s.remaining {
		return fmt.Errorf("token reservation cap reached")
	}
	s.remaining -= reservation
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(s.cfg.BaseURL, "/")+path, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("cannot construct provider request")
	}
	req.Header.Set("Content-Type", "application/json")
	if api == "anthropic" {
		req.Header.Set("x-api-key", s.cfg.APIKey)
		req.Header.Set("anthropic-version", "2023-06-01")
	} else if s.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.cfg.APIKey)
	}
	response, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("provider transport failed; check endpoint and connectivity")
	}
	defer func() { _ = response.Body.Close() }() // Read errors are checked below.
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20+1))
	if err != nil || len(body) > 1<<20 {
		return fmt.Errorf("provider response unreadable or too large")
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("provider HTTP status %d; check configuration", response.StatusCode)
	}
	// Sanitize before parsing: model tool arguments and echoed text cannot leak the key.
	if s.cfg.APIKey != "" {
		body = redactJSON(body, s.cfg.APIKey)
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("invalid provider JSON response")
	}
	return nil
}

func dispatch(ctx context.Context, d *tools.Dispatcher, name string, args json.RawMessage) tools.Response {
	// DispatchEnvelope is the same validation/audit boundary as the CLI transports.
	envelope, err := json.Marshal(struct {
		Tool      string          `json:"tool"`
		Arguments json.RawMessage `json:"arguments"`
	}{name, args})
	if err != nil {
		return d.DispatchEnvelope(ctx, nil)
	}
	return d.DispatchEnvelope(ctx, envelope)
}

// Run executes a bounded conversation. Only a dispatcher-produced command can be
// printed as success; provider prose is never interpreted as a command.
func Run(ctx context.Context, cfg Config, api string, d *tools.Dispatcher, task string, out io.Writer) error {
	s, err := newSession(cfg)
	if err != nil {
		return err
	}
	switch api {
	case "openai":
		return s.openai(ctx, d, task, out)
	case "anthropic":
		if cfg.APIKey == "" {
			return fmt.Errorf("anthropic API key required")
		}
		return s.anthropic(ctx, d, task, out)
	default:
		return fmt.Errorf("unknown provider protocol")
	}
}

func finish(out io.Writer, last tools.Response) error {
	// A failed/rejected call has no command by construction, even after an earlier success.
	if last.Command() == nil && last.Failure() == nil {
		return PrintFailure(out, fmt.Errorf("model finished without a checked move command; try completing the tool sequence or abstain"))
	}
	return json.NewEncoder(out).Encode(last)
}
