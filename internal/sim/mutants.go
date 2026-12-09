package sim

import (
	"context"
	"fmt"
	"math"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/presets"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/triangulate"
)

// Kind identifies one deliberately injected scripted convention error.
type Kind string

// Scripted baseline mutation kinds; these are not real-model observations.
const (
	ReversedTransform Kind = "reversed_transform"
	SwappedQuaternion Kind = "swapped_quaternion_order"
	WrongFrame        Kind = "wrong_frame"
	DegreesRadians    Kind = "degrees_radians"
)

// Kinds returns the fixed deterministic baseline ordering.
func Kinds() []Kind { return []Kind{ReversedTransform, SwappedQuaternion, WrongFrame, DegreesRadians} }

// Estimate runs the common correct least-squares solver without geometry gates.
// This controls triangulation quality while isolating later baseline convention bugs.
func Estimate(ctx context.Context, task Task, observations tools.TriangulateRequest) (geom.Point, error) {
	if err := ctx.Err(); err != nil {
		return geom.Point{}, err
	}
	if task.Config == nil {
		return geom.Point{}, &gerr.Error{Code: gerr.ConfigError, Message: "nil task configuration; try a generated calibrated task"}
	}
	cameras := task.Config.Cameras()
	rays := make([]triangulate.Ray, 0, len(observations.Observations))
	for _, observation := range observations.Observations {
		if err := ctx.Err(); err != nil {
			return geom.Point{}, err
		}
		calibration, ok := cameras[observation.CameraID]
		if !ok {
			return geom.Point{}, &gerr.Error{Code: gerr.UnknownCamera, Message: fmt.Sprintf("unknown synthetic camera %q; try a generated observation", observation.CameraID)}
		}
		optical, err := calibration.Ray(observation.UPx, observation.VPx)
		if err != nil {
			return geom.Point{}, err
		}
		transform, err := task.Config.Graph().Get("robot_base", calibration.Frame())
		if err != nil {
			return geom.Point{}, err
		}
		ray, err := triangulate.NewRay(observation.CameraID, transform, optical)
		if err != nil {
			return geom.Point{}, err
		}
		rays = append(rays, ray)
	}
	result, err := triangulate.Intersect(rays)
	if err != nil {
		return geom.Point{}, err
	}
	return result.Point(), nil
}

// ExpectedRotation returns the intended configured preset plus correctly converted yaw.
func ExpectedRotation(task Task) (geom.Rotation, error) {
	if task.Config == nil {
		return geom.Rotation{}, &gerr.Error{Code: gerr.ConfigError, Message: "nil task config; try a generated task"}
	}
	registry, err := presets.New(task.Config.Presets())
	if err != nil {
		return geom.Rotation{}, err
	}
	return registry.Resolve(task.Preset, task.YawAdjustDeg*math.Pi/180)
}

// Baseline predicts a pose after correct shared triangulation, then deliberately
// applies one bug. Retagging in the reversed/frame mutants is intentional baseline
// guard bypass, never production geometry or a backend/hardware command.
func Baseline(ctx context.Context, task Task, kind Kind) (geom.Pose, error) {
	if err := ctx.Err(); err != nil {
		return geom.Pose{}, err
	}
	if kind != ReversedTransform && kind != SwappedQuaternion && kind != WrongFrame && kind != DegreesRadians {
		return geom.Pose{}, &gerr.Error{Code: gerr.SchemaValidationError, Message: fmt.Sprintf("unknown mutant %q; try a documented kind", kind)}
	}
	point, err := Estimate(ctx, task, task.Noisy)
	if err != nil {
		return geom.Pose{}, err
	}
	rotation, err := ExpectedRotation(task)
	if err != nil {
		return geom.Pose{}, err
	}
	switch kind {
	case ReversedTransform:
		optical, err := task.Config.Graph().TransformPoint("cam_a", point)
		if err != nil {
			return geom.Pose{}, err
		}
		v := optical.CoordinatesM()
		mistagged, err := geom.NewPoint("robot_base", v[0], v[1], v[2])
		if err != nil {
			return geom.Pose{}, err
		}
		reversed, err := task.Config.Graph().Get("cam_a", "robot_base")
		if err != nil {
			return geom.Pose{}, err
		}
		wrong, err := reversed.ApplyPoint(mistagged)
		if err != nil {
			return geom.Pose{}, err
		}
		v = wrong.CoordinatesM()
		point, err = geom.NewPoint("robot_base", v[0], v[1], v[2])
		if err != nil {
			return geom.Pose{}, err
		}
	case SwappedQuaternion:
		q, err := rotation.Quat(geom.WXYZ)
		if err != nil {
			return geom.Pose{}, err
		}
		rotation, err = geom.RotationFromQuat(q, geom.XYZW)
		if err != nil {
			return geom.Pose{}, err
		}
	case WrongFrame:
		v := point.CoordinatesM()
		point, err = geom.NewPoint("cam_a", v[0], v[1], v[2])
		if err != nil {
			return geom.Pose{}, err
		}
	case DegreesRadians:
		registry, err := presets.New(task.Config.Presets())
		if err != nil {
			return geom.Pose{}, err
		}
		rotation, err = registry.Resolve(task.Preset, task.YawAdjustDeg)
		if err != nil {
			return geom.Pose{}, err
		}
	}
	return geom.NewPose(point, rotation)
}
