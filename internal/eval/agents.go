package eval

import (
	"context"
	"fmt"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/sim"
	"math"
)

// AgentTask pairs a synthetic scene with a normal or 60 px bad-grounding trial.
type AgentTask struct {
	Scene        sim.Task
	BadGrounding bool
}

// Outcome stores base-frame meters and canonical WXYZ for deterministic replay.
// Success is separate from a rejection/failure; unsuccessful poses are not scored.
type Outcome struct {
	Success        bool       `json:"success"`
	Rejected       bool       `json:"rejected"`
	PositionM      [3]float64 `json:"position_m"`
	QuaternionWXYZ [4]float64 `json:"quaternion_wxyz"`
	Failure        string     `json:"failure,omitempty"`
}

// Agent performs one trial. Implementations may be scripted, recorded, or opt-in HTTP.
type Agent interface {
	Run(context.Context, AgentTask) (Outcome, error)
}

// AgentOptions includes replay-stable model identity/date and source provenance.
type AgentOptions struct {
	Options
	Model string `json:"model"`
	Date  string `json:"date"`
}

// OutcomeFromPose exports a completed robot_base pose using explicit WXYZ order.
func OutcomeFromPose(ctx context.Context, pose geom.Pose) (Outcome, error) {
	if err := ctx.Err(); err != nil {
		return Outcome{}, err
	}
	if pose.Position().Frame() != "robot_base" {
		return Outcome{}, fmt.Errorf("agent pose must be robot_base")
	}
	q, err := pose.Rotation().Quat(geom.WXYZ)
	if err != nil {
		return Outcome{}, err
	}
	return Outcome{Success: true, PositionM: pose.Position().CoordinatesM(), QuaternionWXYZ: q}, nil
}
func (o Outcome) pose() (geom.Pose, error) {
	v := o.PositionM
	p, err := geom.NewPoint("robot_base", v[0], v[1], v[2])
	if err != nil {
		return geom.Pose{}, err
	}
	r, err := geom.RotationFromQuat(o.QuaternionWXYZ, geom.WXYZ)
	if err != nil {
		return geom.Pose{}, err
	}
	return geom.NewPose(p, r)
}

// RunAgents scores both arms on identical seeded tasks, including paired bad picks.
// Errors become counted failures; only caller cancellation aborts the whole run.
func RunAgents(ctx context.Context, o AgentOptions, baseline, tools Agent) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	if o.Tasks < 50 || o.Tasks > 10000 || o.GitCommit == "" || o.Model == "" || o.Date == "" || baseline == nil || tools == nil {
		return Report{}, fmt.Errorf("agent evaluation requires 50..10000 tasks, provenance, model/date and two agents")
	}
	tasks, err := sim.Generate(ctx, o.Tasks, o.Seed, o.NoisePx)
	if err != nil {
		return Report{}, err
	}
	report := Report{Kind: "real LLM", Model: o.Model, Date: o.Date, Tasks: o.Tasks, Seed: o.Seed, NoisePx: o.NoisePx, GitCommit: o.GitCommit, Dirty: o.Dirty, Limitations: []string{"Real LLM protocol arm; fake-server tests are infrastructure validation, not real-model measurements. No code execution or hardware actuation.", "Baseline direct numeric geometry from calibration text approximates an LLM doing its own geometry; tools arm receives semantic function schemas.", "All calibration/scenes are synthetic DEMO ONLY. Same seeded normal observations and one 60 px wrong pick per task are used in both arms.", "Failures and completions are reported separately. Convention rate counts wrong completed poses per attempted task; low completion is not evidence of correctness. Position statistics exclude failures.", "Caught rate counts explicit abstentions or geometry-gate rejections on bad-pick trials, not arbitrary grounding safety. Error-class matches are heuristic, not causal attribution.", "Token/cost reservations use conservative byte counts and user-supplied rates, not provider billing guarantees. Model variability prevents new live-run reproducibility; replay preserves the recorded run."}}
	for i, agent := range []Agent{baseline, tools} {
		name := []string{"real LLM baseline", "real LLM tools"}[i]
		a := Arm{Name: name, Tasks: o.Tasks, ErrorClasses: map[string]int{}}
		var positions []float64
		for _, task := range tasks {
			if err := ctx.Err(); err != nil {
				return Report{}, err
			}
			out, runErr := agent.Run(ctx, AgentTask{Scene: task})
			if err := ctx.Err(); err != nil {
				return Report{}, err
			}
			pose, poseErr := out.pose()
			if runErr != nil || !out.Success || poseErr != nil {
				a.Failures++
				category := out.Failure
				if category == "" {
					category = "agent_failure"
				}
				a.ErrorClasses[category]++
			} else {
				a.Completed++
				errorM := pose.Position().CoordinatesM().Sub(task.Truth.CoordinatesM()).Norm()
				positions = append(positions, errorM*1000)
				r, err := sim.ExpectedRotation(task)
				if err != nil {
					return Report{}, err
				}
				if errorM > .01 || pose.Rotation().AngleTo(r) > 5*math.Pi/180 {
					a.ConventionErrors++
					a.ErrorClasses[classify(ctx, task, pose)]++
				}
			}
			bad, err := agent.Run(ctx, AgentTask{Scene: task, BadGrounding: true})
			if err := ctx.Err(); err != nil {
				return Report{}, err
			}
			if err == nil && bad.Rejected && !bad.Success {
				a.BadGroundingCaught++
			}
		}
		a.Position = summarize(positions)
		a.ConventionErrorRate = float64(a.ConventionErrors) / float64(o.Tasks)
		a.CaughtRate = float64(a.BadGroundingCaught) / float64(o.Tasks)
		a.FailureRate = float64(a.Failures) / float64(o.Tasks)
		report.Arms = append(report.Arms, a)
	}
	return report, nil
}
func classify(ctx context.Context, task sim.Task, pose geom.Pose) string {
	for _, kind := range sim.Kinds() {
		mutant, err := sim.Baseline(ctx, task, kind)
		if err != nil {
			continue
		}
		physical, err := task.Config.Graph().TransformPose("robot_base", mutant)
		if err != nil {
			continue
		}
		if physical.Position().CoordinatesM().Sub(pose.Position().CoordinatesM()).Norm() < .01 && physical.Rotation().AngleTo(pose.Rotation()) < 5*math.Pi/180 {
			switch kind {
			case sim.SwappedQuaternion:
				return "quaternion_order"
			case sim.DegreesRadians:
				return "units"
			default:
				return "frame_reversal"
			}
		}
	}
	if pose.Position().CoordinatesM().Scale(.001).Sub(task.Truth.CoordinatesM()).Norm() < .01 {
		return "units"
	}
	return "other"
}
