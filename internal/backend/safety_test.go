package backend_test

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/backend"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/presets"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/safety"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

func TestNoCommandForRejectedPositionsOrInvalidInputs(t *testing.T) {
	t.Parallel()
	w := workspace(t)
	x, y, z := w.BoundsM()
	bounds := [3][2]float64{x, y, z}
	// #nosec G404 -- Explicit seeded PCG tests reproducible rejection of unsafe targets.
	rng := rand.New(rand.NewPCG(21, 22))
	for trial := 0; trial < 1000; trial++ {
		var v geom.Vec3
		for axis, b := range bounds {
			v[axis] = b[0] + rng.Float64()*(b[1]-b[0])
		}
		axis, side := trial%3, (trial/3)%2
		v[axis] = bounds[axis][side]
		if side == 0 {
			v[axis] -= 1e-6 + rng.Float64()*.01
		} else {
			v[axis] += 1e-6 + rng.Float64()*.01
		}
		command, err := backend.Export(pose(t, "robot_base", v, geom.Identity()), w, geom.WXYZ)
		e, ok := gerr.As(err)
		if command != nil || !ok || e.Code != gerr.WorkspaceViolation {
			t.Fatalf("unsafe command escaped: %v %v", command, err)
		}
		rejected := tools.Rejected[backend.BackendCommand](e)
		if tools.HasCommand(rejected) || rejected.Command() != nil || rejected.Status() != gerr.StatusRejected {
			t.Fatal("rejection carried a backend command")
		}
	}
	target := pose(t, "robot_base", geom.Vec3{.5, 0, .4}, geom.Identity())
	for _, order := range []geom.QuatOrder{0, -1, 3} {
		command, err := backend.Export(target, w, order)
		if command != nil || err == nil {
			t.Fatal("invalid order produced a command")
		}
	}
	for _, invalid := range []geom.Pose{{}, pose(t, "camera", geom.Vec3{.5, 0, .4}, geom.Identity())} {
		command, err := backend.Export(invalid, w, geom.WXYZ)
		if command != nil || err == nil {
			t.Fatal("invalid frame produced a command")
		}
	}
	command, err := backend.Export(target, safety.Workspace{}, geom.WXYZ)
	if command != nil || err == nil {
		t.Fatal("zero workspace produced a command")
	}
	_, err = json.Marshal(backend.BackendCommand{})
	e, ok := gerr.As(err)
	if !ok || e.Code != gerr.SchemaValidationError {
		t.Fatal("zero command serialized successfully")
	}
}

func TestRoundedPositionMustStillBeInWorkspace(t *testing.T) {
	t.Parallel()
	narrow, err := safety.NewWorkspace([2]float64{.15, .51236}, [2]float64{-.5, .5}, [2]float64{.02, .8})
	if err != nil {
		t.Fatal(err)
	}
	target := pose(t, "robot_base", geom.Vec3{.5123599, 0, .4}, geom.Identity())
	if err := narrow.Validate(target.Position()); err != nil {
		t.Fatal(err)
	}
	command, err := backend.Export(target, narrow, geom.WXYZ)
	e, ok := gerr.As(err)
	if command != nil || !ok || e.Code != gerr.WorkspaceViolation {
		t.Fatal("rounded output crossed a workspace boundary")
	}
	// A precise point already outside must be rejected even if rounding would put it inside.
	command, err = backend.Export(pose(t, "robot_base", geom.Vec3{.850001, 0, .4}, geom.Identity()), workspace(t), geom.WXYZ)
	if command != nil || err == nil {
		t.Fatal("rounding rescued an unsafe target")
	}
}

func TestLargeFiniteValuesDoNotOverflowRounding(t *testing.T) {
	t.Parallel()
	w, err := safety.NewWorkspace([2]float64{-math.MaxFloat64, math.MaxFloat64}, [2]float64{-1, 1}, [2]float64{-1, 1})
	if err != nil {
		t.Fatal(err)
	}
	target := pose(t, "robot_base", geom.Vec3{math.MaxFloat64 / 2, 0, 0}, geom.Identity())
	command, err := backend.Export(target, w, geom.WXYZ)
	if err != nil {
		t.Fatal(err)
	}
	closeFloat(t, command.PositionM()[0], math.MaxFloat64/2, 0)
	if _, err := json.Marshal(command); err != nil {
		t.Fatal(err)
	}
}

func TestConfigThroughOffsetPresetAndBackend(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../configs/demo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	bounds := loaded.Workspace()
	w, err := safety.NewWorkspace(bounds.XM, bounds.YM, bounds.ZM)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := presets.New(loaded.Presets())
	if err != nil {
		t.Fatal(err)
	}
	p, err := geom.NewPoint("robot_base", .5, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	shifted, err := w.OffsetAndValidate(p, .05)
	if err != nil {
		t.Fatal(err)
	}
	rotation, err := registry.Resolve("top_down_grasp", math.Pi/4)
	if err != nil {
		t.Fatal(err)
	}
	target, err := geom.NewPose(shifted, rotation)
	if err != nil {
		t.Fatal(err)
	}
	command, err := backend.Export(target, w, loaded.BackendOrder())
	if err != nil {
		t.Fatal(err)
	}
	successful := tools.OK(command)
	if successful.Status() != gerr.StatusOK || !tools.HasCommand(successful) {
		t.Fatal("typed success lost backend command")
	}
	closeFloat(t, successful.Command().PositionM()[2], .05, 1e-12)
	for _, order := range []geom.QuatOrder{geom.WXYZ, geom.XYZW} {
		for corner := 0; corner < 8; corner++ {
			limits := [3][2]float64{bounds.XM, bounds.YM, bounds.ZM}
			var v geom.Vec3
			for axis := range v {
				v[axis] = limits[axis][(corner>>axis)&1]
			}
			if _, err := backend.Export(pose(t, "robot_base", v, rotation), w, order); err != nil {
				t.Fatalf("exact boundary rejected: %v", err)
			}
		}
	}
}
