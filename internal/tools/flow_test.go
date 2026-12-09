package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
)

func marshal(t testing.TB, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
func assertClose(t *testing.T, a, b, tol float64) {
	t.Helper()
	if !testutil.AlmostEqual(a, b, tol) {
		t.Fatalf("got %.17g want %.17g", a, b)
	}
}
func observations(t *testing.T, d *Dispatcher, point geom.Point) TriangulateRequest {
	t.Helper()
	request := TriangulateRequest{}
	// Fixed sorted IDs keep fixture construction deterministic without map iteration.
	for _, id := range []string{"head_cam", "side_cam"} {
		calibration := d.cameras[id]
		optical, err := d.graph.TransformPoint(calibration.Frame(), point)
		if err != nil {
			t.Fatal(err)
		}
		u, v, err := calibration.Project(optical)
		if err != nil {
			t.Fatal(err)
		}
		request.Observations = append(request.Observations, Observation{CameraID: id, UPx: u, VPx: v})
	}
	return request
}
func TestScriptedAgentTwentyScenesAndSelfCorrection(t *testing.T) {
	t.Parallel()
	d, _, _ := dispatcher(t)
	for i := 0; i < 20; i++ {
		target, err := geom.NewPoint("robot_base", .43+.007123*float64(i), -.05+.004321*float64(i), .35+.003141*float64(i))
		if err != nil {
			t.Fatal(err)
		}
		request := observations(t, d, target)
		response := d.TriangulateObject(context.Background(), marshal(t, request))
		if response.Status() != gerr.StatusOK || response.Point() == nil || response.Command() != nil {
			t.Fatalf("triangulation failed: %v", response.Failure())
		}
		move := MoveRequest{TargetPoint: *response.Point(), OrientationPreset: "top_down_grasp", ZOffsetM: 0, YawAdjustDeg: 0}
		result := d.BuildMoveCommand(context.Background(), marshal(t, move))
		if result.Status() != gerr.StatusOK || result.Command() == nil {
			t.Fatalf("move failed: %v", result.Failure())
		}
		actual := geom.Vec3(result.Command().PositionM())
		if actual.Sub(target.CoordinatesM()).Norm() >= .002 {
			t.Fatal("scripted pick error >=2mm")
		}
	}
	target, err := geom.NewPoint("robot_base", .5, 0, .41)
	if err != nil {
		t.Fatal(err)
	}
	request := observations(t, d, target)
	request.Observations[0].UPx += 60
	rejected := d.TriangulateObject(context.Background(), marshal(t, request))
	noCommandOnFailure(t, rejected)
	if rejected.Failure() == nil || rejected.Failure().Code != gerr.HighReprojectionResidual {
		t.Fatalf("expected residual self-correction cue, got %v", rejected.Failure())
	}
	request.Observations[0].UPx -= 60
	corrected := d.TriangulateObject(context.Background(), marshal(t, request))
	if corrected.Status() != gerr.StatusOK {
		t.Fatal(corrected.Failure())
	}
	move := d.BuildMoveCommand(context.Background(), marshal(t, MoveRequest{TargetPoint: *corrected.Point(), OrientationPreset: "top_down_grasp"}))
	if move.Command() == nil {
		t.Fatal(move.Failure())
	}
}
func TestFrameAutoResolveAndCapabilities(t *testing.T) {
	t.Parallel()
	d, _, cfg := dispatcher(t)
	// Explicit test-only identity alias supplies the literal head_cam frame used by
	// TESTS.md; the demo's native optical frame is named head_optical.
	alias, err := geom.NewRigidTransform("head_cam", "head_optical", geom.Vec3{}, geom.Identity())
	if err != nil {
		t.Fatal(err)
	}
	if err := d.graph.Register(alias); err != nil {
		t.Fatal(err)
	}
	physical, err := geom.NewPoint("robot_base", .5, 0, .41)
	if err != nil {
		t.Fatal(err)
	}
	optical, err := d.graph.TransformPoint("head_cam", physical)
	if err != nil {
		t.Fatal(err)
	}
	var commands [2][]byte
	for i, point := range []geom.Point{physical, optical} {
		v := point.CoordinatesM()
		response := d.BuildMoveCommand(context.Background(), marshal(t, MoveRequest{TargetPoint: PointData{XM: v[0], YM: v[1], ZM: v[2], FrameID: string(point.Frame())}, OrientationPreset: "top_down_grasp", ZOffsetM: .05, YawAdjustDeg: 30}))
		if response.Command() == nil {
			t.Fatal(response.Failure())
		}
		commands[i] = marshal(t, response.Command())
	}
	if string(commands[0]) != string(commands[1]) {
		t.Fatalf("frame dependent command: %s vs %s", commands[0], commands[1])
	}
	request := observations(t, d, physical)
	request.OutputFrame = "head_cam"
	triangulated := d.TriangulateObject(context.Background(), marshal(t, request))
	if triangulated.Point() == nil || triangulated.Point().FrameID != "head_cam" {
		t.Fatal(triangulated.Failure())
	}
	response := d.ListCapabilities(context.Background())
	data := marshal(t, response)
	var wire struct {
		Capabilities Capabilities `json:"capabilities"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	caps := wire.Capabilities
	if !reflect.DeepEqual(caps.CameraIDs, []string{"head_cam", "side_cam"}) || !reflect.DeepEqual(caps.Presets, d.presets.Names()) {
		t.Fatal("configured discovery names differ")
	}
	var expectedFrames []string
	for _, frame := range cfg.Graph().Frames() {
		expectedFrames = append(expectedFrames, string(frame))
	}
	if !reflect.DeepEqual(caps.FrameIDs, expectedFrames) {
		t.Fatal("configured frame list differs")
	}
	bounds := cfg.Workspace()
	if caps.Workspace.XM != bounds.XM || caps.Workspace.YM != bounds.YM || caps.Workspace.ZM != bounds.ZM {
		t.Fatal("workspace discovery differs")
	}
	assertClose(t, caps.Thresholds.MinAngleDeg, 5, 1e-12)
	assertClose(t, caps.Thresholds.MaxResidualM, .015, 1e-12)
	assertClose(t, caps.Thresholds.MaxCondition, 1e4, 1e-12)
	if len(caps.Schemas) != 3 {
		t.Fatal("missing tool schemas")
	}
}

func TestSchemaSamplesWithIndependentValidator(t *testing.T) {
	t.Parallel()
	schemas, err := Schemas()
	if err != nil {
		t.Fatal(err)
	}
	samples := map[string][]byte{"build_move_command": []byte(validMove), "list_capabilities": []byte(`{}`), "triangulate_object": []byte(`{"observations":[{"camera_id":"head_cam","u_px":320,"v_px":240},{"camera_id":"side_cam","u_px":320,"v_px":240}]}`)}
	for name, data := range schemas {
		if !json.Valid(data) {
			t.Fatalf("invalid JSON Schema %s", name)
		}
		var schema Schema
		if err := json.Unmarshal(data, &schema); err != nil {
			t.Fatal(err)
		}
		if schema.Dialect != "https://json-schema.org/draft/2020-12/schema" {
			t.Fatal("missing schema dialect")
		}
		if err := validateSample(schema, samples[name]); err != nil {
			t.Fatalf("sample %s violates emitted schema: %v", name, err)
		}
	}
}

// validateSample independently checks the emitted subset using typed RawMessage
// decoding, rather than calling the production token-stream validator.
func validateSample(schema Schema, data []byte) error {
	switch schema.Type {
	case "object":
		var values map[string]json.RawMessage
		if err := json.Unmarshal(data, &values); err != nil {
			return err
		}
		if values == nil {
			return fmt.Errorf("expected object")
		}
		for _, required := range schema.Required {
			if _, ok := values[required]; !ok {
				return fmt.Errorf("missing %s", required)
			}
		}
		for key, value := range values {
			child, ok := schema.Properties[key]
			if !ok && !schema.AdditionalProperties {
				return fmt.Errorf("unknown %s", key)
			}
			if err := validateSample(child, value); err != nil {
				return err
			}
		}
	case "array":
		var values []json.RawMessage
		if err := json.Unmarshal(data, &values); err != nil {
			return err
		}
		if len(values) < schema.MinItems || (schema.MaxItems > 0 && len(values) > schema.MaxItems) {
			return fmt.Errorf("array size")
		}
		for _, value := range values {
			if err := validateSample(*schema.Items, value); err != nil {
				return err
			}
		}
	case "number":
		var value float64
		return json.Unmarshal(data, &value)
	case "string":
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		if len(value) < schema.MinLength {
			return fmt.Errorf("short string")
		}
	}
	return nil
}
