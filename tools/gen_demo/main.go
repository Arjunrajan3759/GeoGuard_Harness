//go:build ignore

// Regenerate manually from the repository root: go run tools/gen_demo/main.go
// This synthetic DEMO ONLY calibration is built with tested camera.LookAt.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/camera"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
)

func main() {
	if err := generate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func generate() error {
	target, err := geom.NewPoint("robot_base", .5, 0, .41)
	if err != nil {
		return err
	}
	var text strings.Builder
	text.WriteString("# DEMO ONLY: synthetic calibration, never real robot calibration.\n# Generated: go run tools/gen_demo/main.go\nframes:\n")
	for i, frame := range []geom.FrameID{"head_optical", "side_optical"} {
		positions := [2]geom.Vec3{{.5, 0, 1.41}, {.5, -1, .41}}
		ups := [2]geom.Vec3{{0, 1, 0}, {0, 0, 1}}
		v := positions[i]
		eye, err := geom.NewPoint("robot_base", v[0], v[1], v[2])
		if err != nil {
			return err
		}
		up, err := geom.NewDirection("robot_base", ups[i])
		if err != nil {
			return err
		}
		transform, err := camera.LookAt(frame, eye, target, up)
		if err != nil {
			return err
		}
		q, err := transform.Rotation().Quat(geom.WXYZ)
		if err != nil {
			return err
		}
		fmt.Fprintf(&text, "  - target: robot_base\n    source: %s\n    translation_m: [%.17g, %.17g, %.17g]\n    quaternion: {order: WXYZ, values: [%.17g, %.17g, %.17g, %.17g]}\n", frame, v[0], v[1], v[2], q[0], q[1], q[2], q[3])
	}
	text.WriteString(`cameras:
  - id: head_cam
    frame_id: head_optical
    intrinsics: {width_px: 640, height_px: 480, fx_px: 500, fy_px: 500, cx_px: 320, cy_px: 240}
  - id: side_cam
    frame_id: side_optical
    intrinsics: {width_px: 640, height_px: 480, fx_px: 500, fy_px: 500, cx_px: 320, cy_px: 240}
workspace:
  frame_id: robot_base
  x_m: [0.15, 0.85]
  y_m: [-0.50, 0.50]
  z_m: [0.02, 0.80]
thresholds:
  max_triangulation_residual_m: 0.015
  min_triangulation_angle_deg: 5
  max_condition_number: 10000
presets:
  - {name: top_down_grasp, roll_deg: 180, pitch_deg: 0, yaw_deg: 0}
  - {name: side_grasp_front, roll_deg: 90, pitch_deg: 0, yaw_deg: 0}
backend:
  quaternion_order: WXYZ
`)
	return os.WriteFile("configs/demo.yaml", []byte(text.String()), 0600)
}
