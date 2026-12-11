package llmarm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/eval"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
	"io"
)

type trial struct {
	arm    string
	taskID int
	bad    bool
}
type actor struct {
	session  *Session
	useTools bool
}

// Agent returns either the direct-numeric baseline or strict dispatcher arm.
func (s *Session) Agent(useTools bool) eval.Agent { return &actor{s, useTools} }
func (a *actor) Run(ctx context.Context, task eval.AgentTask) (out eval.Outcome, err error) {
	s := a.session
	if s == nil || s.http == nil || s.recorder == nil {
		return eval.Outcome{Failure: "configuration"}, configurationError()
	}
	arm := "baseline"
	if a.useTools {
		arm = "tools"
	}
	trial := &trial{arm: arm, taskID: task.Scene.ID, bad: task.BadGrounding}
	defer func() {
		if err != nil {
			out = eval.Outcome{Failure: failureCategory(err)}
		}
		if e := s.recorder.write(record{Kind: "outcome", Arm: arm, TaskID: task.Scene.ID, Bad: task.BadGrounding, Outcome: &out}); e != nil {
			out = eval.Outcome{Failure: "transcript"}
			err = e
		}
	}()
	if task.Scene.Config == nil {
		return out, configurationError()
	}
	messages, functions, err := prompt(ctx, task, a.useTools)
	if err != nil {
		return out, err
	}
	logger, err := audit.New(s.audit)
	if err != nil {
		return out, err
	}
	dispatcher, err := tools.New(task.Scene.Config, logger)
	if err != nil {
		return out, err
	}
	geometryRejected := false
	for turn := 0; turn < s.config.Limits.MaxTurns; turn++ {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		reply, err := s.complete(ctx, trial, messages, functions)
		if err != nil {
			return out, err
		}
		messages = append(messages, reply)
		if !a.useTools {
			return numericOutcome(ctx, reply)
		}
		if len(reply.ToolCalls) == 0 {
			return eval.Outcome{Rejected: geometryRejected, Failure: "abstained"}, nil
		}
		if len(reply.ToolCalls) > 16 {
			return out, problem(gerr.LLMProtocolError, "too many model tool calls; try at most 16 per turn")
		}
		ids := make(map[string]bool)
		for _, call := range reply.ToolCalls {
			if call.Type != "function" || call.ID == "" || ids[call.ID] {
				return out, problem(gerr.LLMProtocolError, "invalid/duplicate function-call ID; try distinct function calls")
			}
			ids[call.ID] = true
			response := dispatcher.Dispatch(ctx, call.Function.Name, []byte(call.Function.Arguments))
			encoded, err := json.Marshal(response)
			if err != nil {
				return out, err
			}
			if err := s.recorder.write(record{Kind: "tool", Arm: arm, TaskID: task.Scene.ID, Bad: task.BadGrounding, Response: encoded}); err != nil {
				return out, err
			}
			messages = append(messages, message{Role: "tool", Content: string(encoded), ToolCallID: call.ID})
			if response.Status() != gerr.StatusOK {
				if failure := response.Failure(); failure != nil {
					switch failure.Code {
					case gerr.HighReprojectionResidual, gerr.IllConditionedRays, gerr.LowTriangulationAngle, gerr.NegativeDepth:
						geometryRejected = true
					}
				}
				continue
			}
			if command := response.Command(); command != nil {
				q, err := geom.RotationFromQuat(command.Quaternion(), command.QuaternionOrder())
				if err != nil {
					return out, err
				}
				v := command.PositionM()
				point, err := geom.NewPoint("robot_base", v[0], v[1], v[2])
				if err != nil {
					return out, err
				}
				pose, err := geom.NewPose(point, q)
				if err != nil {
					return out, err
				}
				return eval.OutcomeFromPose(ctx, pose)
			}
		}
	}
	return out, problem(gerr.LLMBudgetExceeded, "model turn cap reached; try a smaller task or explicitly larger turn cap")
}
func failureCategory(err error) string {
	if value, ok := gerr.As(err); ok {
		if value.Code == gerr.LLMBudgetExceeded {
			return "budget"
		}
		if value.Code == gerr.LLMProtocolError {
			return "malformed"
		}
	}
	return "agent_failure"
}
func numericOutcome(ctx context.Context, reply message) (eval.Outcome, error) {
	var value struct {
		Status     string     `json:"status"`
		Frame      string     `json:"frame_id"`
		Position   []*float64 `json:"position_m"`
		Quaternion []*float64 `json:"quaternion"`
		Order      string     `json:"quaternion_order"`
	}
	decoder := json.NewDecoder(bytes.NewBufferString(reply.Content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		return eval.Outcome{}, problem(gerr.LLMProtocolError, "malformed numeric output; try the documented base-frame JSON shape")
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return eval.Outcome{}, problem(gerr.LLMProtocolError, "trailing numeric output; try one JSON object")
	}
	if len(reply.ToolCalls) != 0 {
		return eval.Outcome{}, problem(gerr.LLMProtocolError, "baseline cannot call tools; try direct numeric JSON")
	}
	if value.Status == "rejected" {
		return eval.Outcome{Rejected: true}, nil
	}
	if value.Status != "ok" || value.Frame != "robot_base" || len(value.Position) != 3 || len(value.Quaternion) != 4 {
		return eval.Outcome{}, problem(gerr.LLMProtocolError, "numeric output missing required base-frame pose; try explicit position, quaternion and order")
	}
	var p [3]float64
	var q [4]float64
	for i, v := range value.Position {
		if v == nil {
			return eval.Outcome{}, problem(gerr.LLMProtocolError, "null position; try finite numbers")
		}
		p[i] = *v
	}
	for i, v := range value.Quaternion {
		if v == nil {
			return eval.Outcome{}, problem(gerr.LLMProtocolError, "null quaternion; try finite numbers")
		}
		q[i] = *v
	}
	order := geom.QuatInvalid
	switch value.Order {
	case "WXYZ":
		order = geom.WXYZ
	case "XYZW":
		order = geom.XYZW
	}
	r, err := geom.RotationFromQuat(q, order)
	if err != nil {
		return eval.Outcome{}, problem(gerr.LLMProtocolError, "invalid numeric rotation; try a nonzero quaternion with explicit WXYZ or XYZW order")
	}
	point, err := geom.NewPoint("robot_base", p[0], p[1], p[2])
	if err != nil {
		return eval.Outcome{}, err
	}
	pose, err := geom.NewPose(point, r)
	if err != nil {
		return eval.Outcome{}, err
	}
	return eval.OutcomeFromPose(ctx, pose)
}
