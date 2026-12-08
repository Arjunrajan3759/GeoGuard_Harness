package backend_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/backend"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/safety"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
)

func workspace(t *testing.T) safety.Workspace {
	t.Helper()
	w, err := safety.NewWorkspace([2]float64{.15, .85}, [2]float64{-.5, .5}, [2]float64{.02, .8})
	if err != nil {
		t.Fatal(err)
	}
	return w
}
func pose(t *testing.T, frame geom.FrameID, v geom.Vec3, r geom.Rotation) geom.Pose {
	t.Helper()
	p, err := geom.NewPoint(frame, v[0], v[1], v[2])
	if err != nil {
		t.Fatal(err)
	}
	result, err := geom.NewPose(p, r)
	if err != nil {
		t.Fatal(err)
	}
	return result
}
func closeFloat(t *testing.T, a, b, tol float64) {
	t.Helper()
	if !testutil.AlmostEqual(a, b, tol) {
		t.Fatalf("got %.17g want %.17g tol %g", a, b, tol)
	}
}

type wireCommand struct {
	FrameID         string     `json:"frame_id"`
	PositionM       [3]float64 `json:"position_m"`
	Quaternion      [4]float64 `json:"quaternion"`
	QuaternionOrder string     `json:"quaternion_order"`
}

// parseRobot simulates a robot with an explicitly selected parser convention;
// it intentionally does not infer convention from the payload's order label.
func parseRobot(t *testing.T, data []byte, order geom.QuatOrder) (wireCommand, geom.Rotation) {
	t.Helper()
	var wire wireCommand
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	q := wire.Quaternion
	w, x, y, z := q[0], q[1], q[2], q[3]
	if order == geom.XYZW {
		w, x, y, z = q[3], q[0], q[1], q[2]
	}
	rotation, err := geom.NewRotation(w, x, y, z)
	if err != nil {
		t.Fatal(err)
	}
	return wire, rotation
}

func TestOrderExportAndOppositeParser(t *testing.T) {
	t.Parallel()
	// Exactly representable, nonsymmetric unit components isolate convention errors
	// from the separately tested six-decimal quantization of arbitrary rotations.
	original, err := geom.NewRotation(.5, -.5, .5, .5)
	if err != nil {
		t.Fatal(err)
	}
	target := pose(t, "robot_base", geom.Vec3{.5, .1, .4}, original)
	commands := make([]*backend.BackendCommand, 2)
	for i, order := range []geom.QuatOrder{geom.WXYZ, geom.XYZW} {
		command, err := backend.Export(target, workspace(t), order)
		if err != nil {
			t.Fatal(err)
		}
		commands[i] = command
		if command.FrameID() != "robot_base" || command.QuaternionOrder() != order {
			t.Fatal("command frame/order lost")
		}
		data, err := json.Marshal(command)
		if err != nil {
			t.Fatal(err)
		}
		wire, correct := parseRobot(t, data, order)
		expectedLabel := "WXYZ"
		opposite := geom.XYZW
		if order == geom.XYZW {
			expectedLabel = "XYZW"
			opposite = geom.WXYZ
		}
		if wire.QuaternionOrder != expectedLabel || wire.FrameID != "robot_base" {
			t.Fatal("wire metadata lost")
		}
		closeFloat(t, correct.AngleTo(original), 0, 1e-6)
		_, wrong := parseRobot(t, data, opposite)
		if wrong.AngleTo(original) < 1e-6 {
			t.Fatal("opposite convention went undetected")
		}
	}
	a, b := commands[0].Quaternion(), commands[1].Quaternion()
	if b != [4]float64{a[1], a[2], a[3], a[0]} {
		t.Fatal("order export is not an exact permutation")
	}
}

func TestRoundingOnlyAtBackendBoundary(t *testing.T) {
	t.Parallel()
	original, err := geom.NewRotation(1, 2, 3, 4)
	if err != nil {
		t.Fatal(err)
	}
	coordinates := geom.Vec3{.5123456789, -.1234567891, .4123456789}
	target := pose(t, "robot_base", coordinates, original)
	rawQuat, err := original.Quat(geom.WXYZ)
	if err != nil {
		t.Fatal(err)
	}
	command, err := backend.Export(target, workspace(t), geom.WXYZ)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range [3]float64{.5123, -.1235, .4123} {
		closeFloat(t, command.PositionM()[i], want, 1e-12)
		closeFloat(t, target.Position().CoordinatesM()[i], coordinates[i], 0)
	}
	for i, v := range rawQuat {
		closeFloat(t, command.Quaternion()[i], math.Round(v*1e6)/1e6, 1e-12)
	}
	after, err := target.Rotation().Quat(geom.WXYZ)
	if err != nil {
		t.Fatal(err)
	}
	if rawQuat != after {
		t.Fatal("adapter mutated kernel rotation")
	}
	if command.Quaternion() == rawQuat {
		t.Fatal("rounding fixture did not exercise quaternion quantization")
	}
	copyPosition := command.PositionM()
	copyPosition[0] = 99
	copyQuat := command.Quaternion()
	copyQuat[0] = 99
	closeFloat(t, command.PositionM()[0], .5123, 1e-12)
	nearZero := pose(t, "robot_base", geom.Vec3{.5, -.000000001, .4}, geom.Identity())
	zeroCommand, err := backend.Export(nearZero, workspace(t), geom.WXYZ)
	if err != nil {
		t.Fatal(err)
	}
	if math.Signbit(zeroCommand.PositionM()[1]) {
		t.Fatal("negative zero leaked into wire output")
	}
}
