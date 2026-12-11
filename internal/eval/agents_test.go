package eval

import (
	"context"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/sim"
	"testing"
)

type fixtureAgent struct{ malformed bool }

func (a fixtureAgent) Run(ctx context.Context, task AgentTask) (Outcome, error) {
	if a.malformed {
		return Outcome{Failure: "malformed"}, nil
	}
	if task.BadGrounding {
		return Outcome{Rejected: true}, nil
	}
	r, err := sim.ExpectedRotation(task.Scene)
	if err != nil {
		return Outcome{}, err
	}
	pose, err := geom.NewPose(task.Scene.Truth, r)
	if err != nil {
		return Outcome{}, err
	}
	return OutcomeFromPose(ctx, pose)
}
func TestAgentScoringAndFailures(t *testing.T) {
	t.Parallel()
	o := AgentOptions{Options: Options{Tasks: 50, Seed: 0, NoisePx: .5, GitCommit: "fixture"}, Model: "fake-model", Date: "2026-12-09T00:00:00Z"}
	r, err := RunAgents(context.Background(), o, fixtureAgent{}, fixtureAgent{true})
	if err != nil {
		t.Fatal(err)
	}
	if r.Kind != "real LLM" || r.Arms[0].Completed != 50 || r.Arms[0].CaughtRate != 1 || r.Arms[1].Failures != 50 {
		t.Fatal(r)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := RunAgents(ctx, o, fixtureAgent{}, fixtureAgent{}); err == nil {
		t.Fatal("cancel")
	}
	o.Tasks = 1
	if _, err := RunAgents(context.Background(), o, fixtureAgent{}, fixtureAgent{}); err == nil {
		t.Fatal("task floor")
	}
}

func TestHeuristicClasses(t *testing.T) {
	t.Parallel()
	tasks, err := sim.Generate(context.Background(), 1, 0, .5)
	if err != nil {
		t.Fatal(err)
	}
	task := tasks[0]
	for _, tc := range []struct {
		kind     sim.Kind
		expected string
	}{{sim.ReversedTransform, "frame_reversal"}, {sim.WrongFrame, "frame_reversal"}, {sim.SwappedQuaternion, "quaternion_order"}, {sim.DegreesRadians, "units"}} {
		pose, err := sim.Baseline(context.Background(), task, tc.kind)
		if err != nil {
			t.Fatal(err)
		}
		pose, err = task.Config.Graph().TransformPose("robot_base", pose)
		if err != nil {
			t.Fatal(err)
		}
		if classify(context.Background(), task, pose) != tc.expected {
			t.Fatal(tc.kind)
		}
	}
	r, err := sim.ExpectedRotation(task)
	if err != nil {
		t.Fatal(err)
	}
	v := task.Truth.CoordinatesM().Scale(1000)
	p, err := geom.NewPoint("robot_base", v[0], v[1], v[2])
	if err != nil {
		t.Fatal(err)
	}
	pose, err := geom.NewPose(p, r)
	if err != nil {
		t.Fatal(err)
	}
	if classify(context.Background(), task, pose) != "units" {
		t.Fatal("unit scale")
	}
	p, err = geom.NewPoint("camera", 1, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	pose, err = geom.NewPose(p, r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := OutcomeFromPose(context.Background(), pose); err == nil {
		t.Fatal("frame")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := OutcomeFromPose(ctx, pose); err == nil {
		t.Fatal("cancel")
	}
}
