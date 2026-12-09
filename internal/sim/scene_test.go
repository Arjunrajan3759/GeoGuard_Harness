package sim_test

import (
	"context"
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/sim"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
)

func TestSeededScenesAndIndependentTruth(t *testing.T) {
	t.Parallel()
	a, err := sim.Generate(context.Background(), 50, 0, .5)
	if err != nil {
		t.Fatal(err)
	}
	b, err := sim.Generate(context.Background(), 50, 0, .5)
	if err != nil {
		t.Fatal(err)
	}
	for i, task := range a {
		if !reflect.DeepEqual(task.Noisy, b[i].Noisy) || !reflect.DeepEqual(task.Bad, b[i].Bad) || task.Truth != b[i].Truth || task.YawAdjustDeg != b[i].YawAdjustDeg {
			t.Fatal("seeded scene is not reproducible")
		}
		estimate, err := sim.Estimate(context.Background(), task, task.Clean)
		if err != nil {
			t.Fatal(err)
		}
		if !testutil.AlmostEqual(estimate.CoordinatesM().Sub(task.Truth.CoordinatesM()).Norm(), 0, 1e-6) {
			t.Fatal("independent scene truth not recovered")
		}
		mutations := 0
		for j, observation := range task.Bad.Observations {
			source := task.Noisy.Observations[j]
			shift := math.Hypot(observation.UPx-source.UPx, observation.VPx-source.VPx)
			if shift > 0 {
				mutations++
				if !testutil.AlmostEqual(shift, 60, 1e-9) {
					t.Fatal("grounding mutation not exactly 60 px")
				}
			}
		}
		if mutations != 1 {
			t.Fatal("bad grounding changed multiple/no views")
		}
	}
	clean, err := sim.Generate(context.Background(), 50, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	for i := range clean {
		if clean[i].Truth != a[i].Truth || !reflect.DeepEqual(clean[i].Clean, a[i].Clean) {
			t.Fatal("noise amount changed paired task geometry")
		}
	}
}
func TestMutantsMeasurablyWrong(t *testing.T) {
	t.Parallel()
	tasks, err := sim.Generate(context.Background(), 100, 0, .5)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range sim.Kinds() {
		wrong := 0
		for _, task := range tasks {
			predicted, err := sim.Baseline(context.Background(), task, kind)
			if err != nil {
				t.Fatal(err)
			}
			physical, err := task.Config.Graph().TransformPose("robot_base", predicted)
			if err != nil {
				t.Fatal(err)
			}
			expected, err := sim.ExpectedRotation(task)
			if err != nil {
				t.Fatal(err)
			}
			positionErrorM := physical.Position().CoordinatesM().Sub(task.Truth.CoordinatesM()).Norm()
			angleRad := physical.Rotation().AngleTo(expected)
			if positionErrorM > .01 || angleRad > 5*math.Pi/180 {
				wrong++
			}
		}
		t.Logf("%s wrong %d/100", kind, wrong)
		if wrong < 90 {
			t.Fatalf("%s mutant does not expose the convention error", kind)
		}
	}
}
func TestInvalidSimulationAndBaseline(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range []struct {
		ctx   context.Context
		count int
		noise float64
	}{{ctx, 1, 0}, {context.Background(), 0, 0}, {context.Background(), 1, -1}, {context.Background(), 1, math.NaN()}} {
		if _, err := sim.Generate(tc.ctx, tc.count, 0, tc.noise); err == nil {
			t.Fatal("invalid simulation accepted")
		}
	}
	tasks, err := sim.Generate(context.Background(), 1, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sim.Baseline(context.Background(), tasks[0], sim.Kind("unknown")); err == nil {
		t.Fatal("unknown mutant accepted")
	}
	if _, err := sim.Baseline(ctx, tasks[0], sim.WrongFrame); err == nil {
		t.Fatal("cancelled baseline accepted")
	}
	if _, err := json.Marshal(tasks[0].Noisy); err != nil {
		t.Fatal(err)
	}
}
