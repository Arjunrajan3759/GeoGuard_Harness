package tools

import (
	"context"
	"encoding/json"
	"math"
	"sort"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/backend"
)

// WorkspaceData is the discoverable inclusive robot_base workspace, in meters.
type WorkspaceData struct {
	FrameID string     `json:"frame_id"`
	XM      [2]float64 `json:"x_m"`
	YM      [2]float64 `json:"y_m"`
	ZM      [2]float64 `json:"z_m"`
}

// ThresholdData converts the angle to degrees only at the tool boundary.
type ThresholdData struct {
	MaxResidualM float64 `json:"max_triangulation_residual_m"`
	MinAngleDeg  float64 `json:"min_triangulation_angle_deg"`
	MaxCondition float64 `json:"max_condition_number"`
}

// Capabilities is typed discovery data; names are sorted and schemas are complete JSON.
type Capabilities struct {
	CameraIDs  []string                   `json:"camera_ids"`
	FrameIDs   []string                   `json:"frame_ids"`
	Presets    []string                   `json:"presets"`
	Workspace  WorkspaceData              `json:"workspace"`
	Thresholds ThresholdData              `json:"thresholds"`
	Schemas    map[string]json.RawMessage `json:"schemas"`
}

func (d *Dispatcher) capabilities(ctx context.Context, input []byte) Response {
	if _, err := decode[struct{}](input, requestSchemas()["list_capabilities"]); err != nil {
		return failed(err, "list_capabilities", input)
	}
	if err := ctx.Err(); err != nil {
		return failed(err, "list_capabilities", input)
	}
	schemas, err := Schemas()
	if err != nil {
		return failed(err, "list_capabilities", input)
	}
	cameras := make([]string, 0, len(d.cameras))
	for id := range d.cameras {
		cameras = append(cameras, id)
	}
	sort.Strings(cameras)
	frames := d.graph.Frames()
	frameIDs := make([]string, len(frames))
	for i, frame := range frames {
		frameIDs[i] = string(frame)
	}
	x, y, z := d.workspace.BoundsM()
	caps := Capabilities{CameraIDs: cameras, FrameIDs: frameIDs, Presets: d.presets.Names(), Workspace: WorkspaceData{FrameID: string(d.workspace.Frame()), XM: x, YM: y, ZM: z}, Thresholds: ThresholdData{MaxResidualM: d.thresholds.MaxTriangulationResidualM, MinAngleDeg: d.thresholds.MinTriangulationAngleRad * 180 / math.Pi, MaxCondition: d.thresholds.MaxConditionNumber}, Schemas: schemas}
	return Response{result: OK[backend.BackendCommand](nil), capabilities: &caps}
}
