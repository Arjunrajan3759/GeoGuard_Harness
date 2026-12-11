package llmarm

import (
	"context"
	"encoding/json"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Session shares a provider budget and transcript across both evaluation arms.
type Session struct {
	blocked  bool
	config   Config
	http     *http.Client
	recorder *Recorder
	audit    io.Writer
	mu       sync.Mutex
	tokens   int64
	cost     float64
}

// New validates opt-in settings without making any network request.
func New(ctx context.Context, c Config, recorder *Recorder, audit io.Writer) (*Session, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := c.validate(); err != nil {
		return nil, err
	}
	if recorder == nil || audit == nil {
		return nil, configurationError()
	}
	return &Session{config: c, recorder: recorder, audit: audit, http: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}
func problem(code gerr.Code, message string) error { return &gerr.Error{Code: code, Message: message} }
func (s *Session) reserve(bytes int) error {
	tokens := int64(bytes) + 1024 + int64(s.config.Limits.OutputTokens)
	cost := (float64(tokens-int64(s.config.Limits.OutputTokens))*s.config.InputRate + float64(s.config.Limits.OutputTokens)*s.config.OutputRate) / 1e6
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.blocked || tokens > s.config.Limits.MaxTokens-s.tokens || cost > s.config.Limits.MaxCostUSD-s.cost {
		return problem(gerr.LLMBudgetExceeded, "model token/cost reservation cap reached; try a smaller run or explicitly larger limits")
	}
	s.tokens += tokens
	s.cost += cost
	return nil
}
func (s *Session) complete(ctx context.Context, trial *trial, messages []message, functions []functionDefinition) (message, error) {
	request := completionRequest{Model: s.config.Model, Messages: messages, Tools: functions, MaxTokens: s.config.Limits.OutputTokens}
	body, err := json.Marshal(request)
	if err != nil {
		return message{}, problem(gerr.LLMProtocolError, "model request encoding failed; try valid messages")
	}
	if err := s.reserve(len(body)); err != nil {
		return message{}, err
	}
	safeRequest := redactJSON(body, s.config.key, 0)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(s.config.BaseURL, "/")+"/chat/completions", strings.NewReader(string(body)))
	if err != nil {
		return message{}, problem(gerr.LLMConfigurationError, "model URL invalid; try a Chat Completions base URL")
	}
	req.Header.Set("Authorization", "Bearer "+s.config.key)
	req.Header.Set("Content-Type", "application/json")
	// #nosec G704 -- Explicit host-configured opt-in endpoint, never a tool/LLM input.
	response, err := s.http.Do(req)
	if err != nil {
		if e := s.recorder.write(record{Kind: "exchange", Arm: trial.arm, TaskID: trial.taskID, Bad: trial.bad, Request: safeRequest, Response: json.RawMessage(`{"error":"transport failure"}`)}); e != nil {
			return message{}, e
		}
		return message{}, problem(gerr.LLMTransportError, "model transport failed; try the configured endpoint or network")
	}
	defer func() { _ = response.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(response.Body, 1<<20+1))
	safe := redactJSON(data, s.config.key, 0)
	if len(data) > 1<<20 {
		safe = json.RawMessage(`{"error":"oversized response omitted"}`)
	}
	if e := s.recorder.write(record{Kind: "exchange", Arm: trial.arm, TaskID: trial.taskID, Bad: trial.bad, Request: safeRequest, Response: safe}); e != nil {
		return message{}, e
	}
	if err != nil || len(data) > 1<<20 || response.StatusCode != http.StatusOK {
		return message{}, problem(gerr.LLMProtocolError, "model HTTP response failed bounds/status/read validation; try a compatible provider and bounded output")
	}
	var result completionResponse
	if err := json.Unmarshal(safe, &result); err != nil || len(result.Choices) != 1 || result.Choices[0].Message.Role != "assistant" {
		return message{}, problem(gerr.LLMProtocolError, "malformed model response; try Chat Completions with one assistant choice")
	}
	if result.Usage.PromptTokens < 0 || result.Usage.CompletionTokens < 0 {
		return message{}, problem(gerr.LLMProtocolError, "invalid model usage; try a compatible provider")
	}
	if result.Usage.PromptTokens > int64(len(body)+1024) || result.Usage.CompletionTokens > int64(s.config.Limits.OutputTokens) {
		s.mu.Lock()
		s.blocked = true
		s.mu.Unlock()
		return message{}, problem(gerr.LLMBudgetExceeded, "provider usage exceeded the reservation contract; try compatible limits/provider before resuming")
	}
	return result.Choices[0].Message, nil
}

// Close releases provider idle connections; it never closes caller-owned writers.
func (s *Session) Close() { s.http.CloseIdleConnections() }
