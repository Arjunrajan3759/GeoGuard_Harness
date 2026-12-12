package agentloop

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/toolcatalog"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

type block struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   string          `json:"content,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
}
type anthropicMessage struct {
	Role    string  `json:"role"`
	Content []block `json:"content"`
}

func (s *session) anthropic(ctx context.Context, d *tools.Dispatcher, task string, out io.Writer) error {
	definitions, err := toolcatalog.Export("anthropic", "")
	if err != nil {
		return err
	}
	messages := []anthropicMessage{{"user", []block{{Type: "text", Text: task}}}}
	var last tools.Response
	for turn := 0; turn < s.cfg.MaxTurns; turn++ {
		request := struct {
			Model     string             `json:"model"`
			System    string             `json:"system"`
			Messages  []anthropicMessage `json:"messages"`
			Tools     any                `json:"tools"`
			MaxTokens int                `json:"max_tokens"`
		}{s.cfg.Model, Prompt, messages, definitions, s.cfg.MaxOutputTokens}
		var reply struct {
			Role    string  `json:"role"`
			Content []block `json:"content"`
			Stop    string  `json:"stop_reason"`
		}
		if err := s.post(ctx, "/messages", "anthropic", request, &reply); err != nil {
			return err
		}
		if reply.Role != "assistant" || len(reply.Content) == 0 || len(reply.Content) > 16 {
			return fmt.Errorf("invalid provider assistant blocks")
		}
		if reply.Stop == "max_tokens" {
			return fmt.Errorf("provider output token cap reached")
		}
		messages = append(messages, anthropicMessage{"assistant", reply.Content})
		results := []block{}
		for _, b := range reply.Content {
			switch b.Type {
			case "text":
				continue
			case "tool_use":
			default:
				return fmt.Errorf("unsupported provider content block")
			}
			if b.ID == "" || b.Name == "" {
				return fmt.Errorf("invalid provider tool use")
			}
			last = dispatch(ctx, d, b.Name, b.Input)
			data, err := json.Marshal(last)
			if err != nil {
				return err
			}
			results = append(results, block{Type: "tool_result", ToolUseID: b.ID, Content: string(data), IsError: last.Status() != gerr.StatusOK})
		}
		if len(results) == 0 {
			return finish(out, last)
		}
		messages = append(messages, anthropicMessage{"user", results})
	}
	return fmt.Errorf("turn cap reached; no final result accepted")
}
