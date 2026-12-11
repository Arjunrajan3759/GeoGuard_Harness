// Package config strictly loads explicit calibration and application settings.
// YAML is a boundary format; kernel packages never read files or depend on YAML.
package config

import (
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/camera"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/frames"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
)

type document struct {
	Frames     []frameSpec    `yaml:"frames"`
	Cameras    []cameraSpec   `yaml:"cameras"`
	Workspace  *workspaceSpec `yaml:"workspace"`
	Thresholds *thresholdSpec `yaml:"thresholds"`
	Presets    []presetSpec   `yaml:"presets"`
	Backend    *backendSpec   `yaml:"backend"`
}
type quaternionSpec struct {
	Order  string      `yaml:"order"`
	Values [4]*float64 `yaml:"values"`
}
type frameSpec struct {
	Target       geom.FrameID    `yaml:"target"`
	Source       geom.FrameID    `yaml:"source"`
	TranslationM [3]*float64     `yaml:"translation_m"`
	Quaternion   *quaternionSpec `yaml:"quaternion"`
}
type distortionSpec struct {
	K1 float64 `yaml:"k1"`
	K2 float64 `yaml:"k2"`
	K3 float64 `yaml:"k3"`
	P1 float64 `yaml:"p1"`
	P2 float64 `yaml:"p2"`
}
type cameraSpec struct {
	Distortion *distortionSpec `yaml:"distortion"`
	ID         string          `yaml:"id"`
	FrameID    geom.FrameID    `yaml:"frame_id"`
	Intrinsics *intrinsicsSpec `yaml:"intrinsics"`
}
type intrinsicsSpec struct {
	WidthPx  *int     `yaml:"width_px"`
	HeightPx *int     `yaml:"height_px"`
	FxPx     *float64 `yaml:"fx_px"`
	FyPx     *float64 `yaml:"fy_px"`
	CxPx     *float64 `yaml:"cx_px"`
	CyPx     *float64 `yaml:"cy_px"`
}
type workspaceSpec struct {
	FrameID geom.FrameID `yaml:"frame_id"`
	XM      [2]*float64  `yaml:"x_m"`
	YM      [2]*float64  `yaml:"y_m"`
	ZM      [2]*float64  `yaml:"z_m"`
}
type thresholdSpec struct {
	MaxResidualM *float64 `yaml:"max_triangulation_residual_m"`
	MinAngleDeg  *float64 `yaml:"min_triangulation_angle_deg"`
	MaxCondition *float64 `yaml:"max_condition_number"`
}
type presetSpec struct {
	Name     string   `yaml:"name"`
	RollDeg  *float64 `yaml:"roll_deg"`
	PitchDeg *float64 `yaml:"pitch_deg"`
	YawDeg   *float64 `yaml:"yaw_deg"`
}
type backendSpec struct {
	Order string `yaml:"quaternion_order"`
}

// Workspace is validated configuration data in meters; enforcement arrives in Phase 6.
// The supported guard frame is robot_base.
type Workspace struct {
	FrameID    geom.FrameID
	XM, YM, ZM [2]float64
}

// Thresholds is validated configuration data in SI units; gates arrive in Phase 5.
type Thresholds struct{ MaxTriangulationResidualM, MinTriangulationAngleRad, MaxConditionNumber float64 }

// Config holds a built graph, immutable camera calibrations, and validated settings.
// Collection accessors return copies; Graph returns the concurrency-safe graph.
type Config struct {
	graph      *frames.Graph
	cameras    map[string]camera.Intrinsics
	workspace  Workspace
	thresholds Thresholds
	presets    map[string]geom.Rotation
	order      geom.QuatOrder
}

// Graph returns the shared, concurrency-safe calibrated frame graph.
func (c *Config) Graph() *frames.Graph { return c.graph }

// Cameras returns an independent map of camera IDs to immutable calibrations.
func (c *Config) Cameras() map[string]camera.Intrinsics {
	out := make(map[string]camera.Intrinsics, len(c.cameras))
	for id, value := range c.cameras {
		out[id] = value
	}
	return out
}

// Workspace returns validated meter limits as data, without applying a safety gate.
func (c *Config) Workspace() Workspace { return c.workspace }

// Thresholds returns validated SI gate parameters, without performing triangulation.
func (c *Config) Thresholds() Thresholds { return c.thresholds }

// Presets returns an independent map of names to canonical rotations.
func (c *Config) Presets() map[string]geom.Rotation {
	out := make(map[string]geom.Rotation, len(c.presets))
	for id, value := range c.presets {
		out[id] = value
	}
	return out
}

// BackendOrder returns the explicit validated quaternion export order.
func (c *Config) BackendOrder() geom.QuatOrder { return c.order }
