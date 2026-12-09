// Package sim creates explicit seeded DEMO ONLY scenes and scripted convention
// mutants for offline evaluation. It does not provide hardware/simulator drivers.
package sim

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/camera"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

// Task is an independently sampled target and paired clean/noisy/bad observations.
// Config and all numeric calibration values are synthetic DEMO ONLY.
type Task struct {
	ID                int
	Truth             geom.Point
	Config            *config.Config
	Clean, Noisy, Bad tools.TriangulateRequest
	Preset            string
	YawAdjustDeg      float64
}

// Generate creates count reproducible three-view tasks with explicit PCG seeds.
// Objects are sampled inside the default workspace with a 0.05m boundary margin;
// yaw is sampled from common operational angles, not filtered by mutant success.
// Noise normals are always drawn, preserving paired geometry when noisePx changes.
func Generate(ctx context.Context, count int, seed uint64, noisePx float64) ([]Task, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if count < 1 || math.IsNaN(noisePx) || math.IsInf(noisePx, 0) || noisePx < 0 {
		return nil, &gerr.Error{Code: gerr.SchemaValidationError, Message: "invalid scene count/noise; try positive count and finite nonnegative pixel noise"}
	}
	// #nosec G404 -- Deterministic offline simulation explicitly requires seeded PCG.
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	tasks := make([]Task, 0, count)
	for id := 0; id < count; id++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		task, err := generateTask(ctx, rng, id, noisePx)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}
func generateTask(ctx context.Context, rng *rand.Rand, id int, noisePx float64) (Task, error) {
	truth, err := geom.NewPoint("robot_base", .20+.60*rng.Float64(), -.45+.90*rng.Float64(), .07+.68*rng.Float64())
	if err != nil {
		return Task{}, err
	}
	center, err := geom.NewPoint("robot_base", .5, 0, .41)
	if err != nil {
		return Task{}, err
	}
	up, err := geom.NewDirection("robot_base", geom.Vec3{0, 0, 1})
	if err != nil {
		return Task{}, err
	}
	text := "# DEMO ONLY: seeded synthetic calibration, never real robot calibration.\nframes:\n"
	ids := [3]string{"cam_a", "cam_b", "cam_c"}
	eyes := [3]geom.Vec3{{-.3, -.6, 1.5}, {1.3, -.6, 1.5}, {.5, .9, 1.5}}
	for i, eyeM := range eyes {
		for axis := range eyeM {
			eyeM[axis] += .05 * (rng.Float64() - .5)
		}
		eye, err := geom.NewPoint("robot_base", eyeM[0], eyeM[1], eyeM[2])
		if err != nil {
			return Task{}, err
		}
		transform, err := camera.LookAt(geom.FrameID(ids[i]), eye, center, up)
		if err != nil {
			return Task{}, err
		}
		q, err := transform.Rotation().Quat(geom.WXYZ)
		if err != nil {
			return Task{}, err
		}
		text += fmt.Sprintf("  - target: robot_base\n    source: %s\n    translation_m: [%.17g, %.17g, %.17g]\n    quaternion: {order: WXYZ, values: [%.17g, %.17g, %.17g, %.17g]}\n", ids[i], eyeM[0], eyeM[1], eyeM[2], q[0], q[1], q[2], q[3])
	}
	text += "cameras:\n"
	for _, cameraID := range ids {
		text += fmt.Sprintf("  - id: %s\n    frame_id: %s\n    intrinsics: {width_px: 1920, height_px: 1440, fx_px: 700, fy_px: 700, cx_px: 960, cy_px: 720}\n", cameraID, cameraID)
	}
	cfg, err := config.Load([]byte(text + settingsYAML))
	if err != nil {
		return Task{}, err
	}
	task := Task{ID: id, Truth: truth, Config: cfg, Preset: "top_down_grasp"}
	palette := [6]float64{30, 45, 60, 90, 120, 150}
	task.YawAdjustDeg = palette[rng.IntN(len(palette))]
	calibrations := cfg.Cameras()
	for _, cameraID := range ids {
		if err := ctx.Err(); err != nil {
			return Task{}, err
		}
		calibration := calibrations[cameraID]
		optical, err := cfg.Graph().TransformPoint(calibration.Frame(), truth)
		if err != nil {
			return Task{}, err
		}
		u, v, err := calibration.Project(optical)
		if err != nil {
			return Task{}, err
		}
		task.Clean.Observations = append(task.Clean.Observations, tools.Observation{CameraID: cameraID, UPx: u, VPx: v})
		noisyU, noisyV := u+noisePx*rng.NormFloat64(), v+noisePx*rng.NormFloat64()
		if _, err := calibration.Ray(noisyU, noisyV); err != nil {
			return Task{}, err
		}
		task.Noisy.Observations = append(task.Noisy.Observations, tools.Observation{CameraID: cameraID, UPx: noisyU, VPx: noisyV})
	}
	task.Bad.Observations = append([]tools.Observation(nil), task.Noisy.Observations...)
	view, angle := rng.IntN(3), rng.Float64()*2*math.Pi
	task.Bad.Observations[view].UPx += 60 * math.Cos(angle)
	task.Bad.Observations[view].VPx += 60 * math.Sin(angle)
	return task, nil
}

const settingsYAML = `workspace:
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
`
