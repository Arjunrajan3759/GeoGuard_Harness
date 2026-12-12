package agentloop

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/toolcatalog"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

type functionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}
type toolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function functionCall `json:"function"`
}
type chatMessage struct {
	Role    string     `json:"role"`
	Content *string    `json:"content"`
	Calls   []toolCall `json:"tool_calls,omitempty"`
	CallID  string     `json:"tool_call_id,omitempty"`
}

func text(s string) *string { return &s }
func (s *session) openai(ctx context.Context, d *tools.Dispatcher, task string, out io.Writer) error {
	definitions, err := toolcatalog.Export("openai", "")
	if err != nil {
		return err
	}
	messages := []chatMessage{{Role: "system", Content: text(Prompt)}, {Role: "user", Content: text(task)}}
	var last tools.Response
	for turn := 0; turn < s.cfg.MaxTurns; turn++ {
		request := struct {
			Model     string        `json:"model"`
			Messages  []chatMessage `json:"messages"`
			Tools     any           `json:"tools"`
			MaxTokens int           `json:"max_tokens"`
		}{s.cfg.Model, messages, definitions, s.cfg.MaxOutputTokens}
		var reply struct {
			Choices []struct {
				Message chatMessage `json:"message"`
				Finish  string      `json:"finish_reason"`
			} `json:"choices"`
		}
		if err := s.post(ctx, "/chat/completions", "openai", request, &reply); err != nil {
			return err
		}
		if len(reply.Choices) != 1 || reply.Choices[0].Message.Role != "assistant" {
			return fmt.Errorf("provider returned invalid assistant choice")
		}
		choice := reply.Choices[0]
		message := choice.Message
		if choice.Finish == "length" {
			return fmt.Errorf("provider output token cap reached")
		}
		if len(message.Calls) == 0 {
			return finish(out, last)
		}
		if len(message.Calls) > 16 {
			return fmt.Errorf("too many tool calls in one turn")
		}
		messages = append(messages, message)
		for _, call := range message.Calls {
			if call.ID == "" || call.Type != "function" {
				return fmt.Errorf("invalid provider tool call")
			}
			last = dispatch(ctx, d, call.Function.Name, redactJSON([]byte(call.Function.Arguments), s.cfg.APIKey))
			data, err := json.Marshal(last)
			if err != nil {
				return err
			}
			messages = append(messages, chatMessage{Role: "tool", CallID: call.ID, Content: text(string(data))})
		}
	}
	return fmt.Errorf("turn cap reached; no final result accepted")
}
