package config

import (
	"fmt"
	"math"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
)

func (c *Config) loadSettings(raw document) error {
	if raw.Workspace == nil {
		return bad("workspace", "workspace limits are required")
	}
	if raw.Workspace.FrameID != "robot_base" {
		return bad("workspace.frame_id", "workspace must use robot_base")
	}
	c.workspace.FrameID = raw.Workspace.FrameID
	bounds := [3][2]*float64{raw.Workspace.XM, raw.Workspace.YM, raw.Workspace.ZM}
	paths := [3]string{"workspace.x_m", "workspace.y_m", "workspace.z_m"}
	parsed := [3][2]float64{}
	for axis, limits := range bounds {
		for j, value := range limits {
			number, err := number(value, fmt.Sprintf("%s[%d]", paths[axis], j))
			if err != nil {
				return err
			}
			parsed[axis][j] = number
		}
		if parsed[axis][0] >= parsed[axis][1] {
			return bad(paths[axis], "minimum must be smaller than maximum")
		}
	}
	c.workspace.XM, c.workspace.YM, c.workspace.ZM = parsed[0], parsed[1], parsed[2]
	if raw.Thresholds == nil {
		return bad("thresholds", "gate thresholds are required")
	}
	threshold := raw.Thresholds
	pointers := [3]*float64{threshold.MaxResidualM, threshold.MinAngleDeg, threshold.MaxCondition}
	names := [3]string{"max_triangulation_residual_m", "min_triangulation_angle_deg", "max_condition_number"}
	var values [3]float64
	for i, value := range pointers {
		parsed, err := number(value, "thresholds."+names[i])
		if err != nil {
			return err
		}
		if parsed <= 0 {
			return bad("thresholds."+names[i], "threshold must be positive")
		}
		values[i] = parsed
	}
	if values[1] >= 180 {
		return bad("thresholds.min_triangulation_angle_deg", "angle must be less than 180 degrees")
	}
	if values[2] < 1 {
		return bad("thresholds.max_condition_number", "condition number must be at least one")
	}
	c.thresholds = Thresholds{MaxTriangulationResidualM: values[0], MinTriangulationAngleRad: values[1] * (math.Pi / 180), MaxConditionNumber: values[2]}
	if len(raw.Presets) == 0 {
		return bad("presets", "at least one orientation preset is required")
	}
	c.presets = make(map[string]geom.Rotation, len(raw.Presets))
	for i, spec := range raw.Presets {
		path := fmt.Sprintf("presets[%d]", i)
		if !nonblank(spec.Name) {
			return bad(path+".name", "preset name is required")
		}
		if _, exists := c.presets[spec.Name]; exists {
			return bad(path+".name", "duplicate preset "+spec.Name)
		}
		var angles [3]float64
		for j, value := range [3]*float64{spec.RollDeg, spec.PitchDeg, spec.YawDeg} {
			name := [3]string{"roll_deg", "pitch_deg", "yaw_deg"}[j]
			parsed, err := number(value, path+"."+name)
			if err != nil {
				return err
			}
			angles[j] = parsed
		}
		rotation, err := geom.RotationFromEulerDeg(angles[0], angles[1], angles[2])
		if err != nil {
			return bad(path, err.Error())
		}
		c.presets[spec.Name] = rotation
	}
	if raw.Backend == nil {
		return bad("backend", "backend order is required")
	}
	order, err := order(raw.Backend.Order, "backend.quaternion_order")
	if err != nil {
		return err
	}
	c.order = order
	return nil
}
