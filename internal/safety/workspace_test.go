package safety_test

import (
	"math"
	"strings"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/safety"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
)

func point(t *testing.T, frame geom.FrameID, v geom.Vec3) geom.Point {
	t.Helper()
	p, err := geom.NewPoint(frame, v[0], v[1], v[2])
	if err != nil {
		t.Fatal(err)
	}
	return p
}
func workspace(t *testing.T) safety.Workspace {
	t.Helper()
	w, err := safety.NewWorkspace([2]float64{.15, .85}, [2]float64{-.5, .5}, [2]float64{.02, .8})
	if err != nil {
		t.Fatal(err)
	}
	return w
}
func requireCode(t *testing.T, err error, code gerr.Code) *gerr.Error {
	t.Helper()
	e, ok := gerr.As(err)
	if !ok || e.Code != code {
		t.Fatalf("want %s got %v", code, err)
	}
	return e
}

func TestWorkspaceEdgesAndAxisViolations(t *testing.T) {
	t.Parallel()
	w := workspace(t)
	x, y, z := w.BoundsM()
	bounds := [3][2]float64{x, y, z}
	if w.Frame() != "robot_base" {
		t.Fatal("workspace frame")
	}
	for corner := 0; corner < 8; corner++ {
		v := geom.Vec3{}
		for axis := range v {
			v[axis] = bounds[axis][(corner>>axis)&1]
		}
		if err := w.Validate(point(t, "robot_base", v)); err != nil {
			t.Fatalf("inclusive corner rejected: %v", err)
		}
	}
	names := [3]string{"x", "y", "z"}
	for axis, limits := range bounds {
		for side := 0; side < 2; side++ {
			v := geom.Vec3{.5, 0, .4}
			v[axis] = limits[side]
			if err := w.Validate(point(t, "robot_base", v)); err != nil {
				t.Fatal(err)
			}
			if side == 0 {
				v[axis] -= 1e-6
			} else {
				v[axis] += 1e-6
			}
			e := requireCode(t, w.Validate(point(t, "robot_base", v)), gerr.WorkspaceViolation)
			if e.Details["axis"] != names[axis] || !strings.Contains(e.Message, names[axis]) {
				t.Fatal("missing axis diagnostics")
			}
			excess, ok := e.Details["excess_m"].(float64)
			if !ok || !testutil.AlmostEqual(excess, 1e-6, 1e-12) {
				t.Fatal("missing violation magnitude")
			}
		}
	}
	// Copies of exported bounds cannot modify the validated workspace.
	x[0] = 100
	if err := w.Validate(point(t, "robot_base", geom.Vec3{.5, 0, .4})); err != nil {
		t.Fatal(err)
	}
	_ = requireCode(t, w.Validate(point(t, "camera", geom.Vec3{.5, 0, .4})), gerr.FrameMismatch)
	_ = requireCode(t, (safety.Workspace{}).Validate(point(t, "robot_base", geom.Vec3{.5, 0, .4})), gerr.SchemaValidationError)
}

func TestOffsetBeforeTableAndWorkspaceCheck(t *testing.T) {
	t.Parallel()
	w := workspace(t)
	cases := []struct {
		name        string
		zM, offsetM float64
		accepted    bool
	}{
		{"raise into workspace", 0, .05, true}, {"offset exits ceiling", .79, .02, false},
		{"offset below table", .03, -.02, false}, {"exact table margin", 0, .02, true},
		{"below table unshifted", .019, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			shifted, err := w.OffsetAndValidate(point(t, "robot_base", geom.Vec3{.5, 0, tc.zM}), tc.offsetM)
			if tc.accepted {
				if err != nil {
					t.Fatal(err)
				}
				if !testutil.AlmostEqual(shifted.CoordinatesM()[2], tc.zM+tc.offsetM, 1e-12) {
					t.Fatal("offset not applied")
				}
			} else {
				_ = requireCode(t, err, gerr.WorkspaceViolation)
				if shifted.Frame() != "" {
					t.Fatal("failed offset returned valid point")
				}
			}
		})
	}
	for _, offset := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		_, err := w.OffsetAndValidate(point(t, "robot_base", geom.Vec3{.5, 0, .4}), offset)
		_ = requireCode(t, err, gerr.NonFiniteInput)
	}
	_, err := w.OffsetAndValidate(point(t, "camera", geom.Vec3{}), .05)
	_ = requireCode(t, err, gerr.FrameMismatch)
	_, err = w.OffsetAndValidate(point(t, "robot_base", geom.Vec3{.5, 0, math.MaxFloat64}), math.MaxFloat64)
	_ = requireCode(t, err, gerr.NonFiniteInput)
}

func TestWorkspaceConstructorFailures(t *testing.T) {
	t.Parallel()
	for _, bounds := range [][2]float64{{0, 0}, {1, 0}, {math.NaN(), 1}, {0, math.Inf(1)}} {
		for axis := 0; axis < 3; axis++ {
			all := [3][2]float64{{0, 1}, {0, 1}, {0, 1}}
			all[axis] = bounds
			if _, err := safety.NewWorkspace(all[0], all[1], all[2]); err == nil {
				t.Fatal("invalid bounds accepted")
			}
		}
	}
}
