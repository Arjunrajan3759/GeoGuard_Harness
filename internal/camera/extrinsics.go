package camera

import (
	"fmt"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/frames"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// LookAt constructs TWorldFromCamera from a meter eye position, a target in the
// same world frame, and a world up direction. Camera +z points toward target,
// +x points right, and +y points down. Parallel up/view and coincident points fail.
func LookAt(cameraFrame geom.FrameID, eye, target geom.Point, up geom.Direction) (geom.RigidTransform, error) {
	if eye.Frame() == "" || target.Frame() == "" || up.Frame() == "" {
		return geom.RigidTransform{}, failure(gerr.UnknownFrame, "LookAt requires initialized framed values")
	}
	if eye.Frame() != target.Frame() || eye.Frame() != up.Frame() {
		return geom.RigidTransform{}, failure(gerr.FrameMismatch, fmt.Sprintf("LookAt eye frame %q, target %q, and up %q differ", eye.Frame(), target.Frame(), up.Frame()))
	}
	forward, err := target.CoordinatesM().Sub(eye.CoordinatesM()).Normalize()
	if err != nil {
		return geom.RigidTransform{}, fmt.Errorf("LookAt view: %w", err)
	}
	right, err := forward.Cross(up.Vector()).Normalize()
	if err != nil {
		return geom.RigidTransform{}, fmt.Errorf("LookAt up parallel to view: %w", err)
	}
	down := forward.Cross(right)
	matrix := geom.Mat3{{right[0], down[0], forward[0]}, {right[1], down[1], forward[1]}, {right[2], down[2], forward[2]}}
	rotation, err := geom.RotationFromMatrix(matrix)
	if err != nil {
		return geom.RigidTransform{}, err
	}
	return geom.NewRigidTransform(eye.Frame(), cameraFrame, eye.CoordinatesM(), rotation)
}

// RayInFrame returns the camera origin in target-frame meters and a unit ray in
// that frame, using one graph transform snapshot. No hand chaining is required.
func (c Intrinsics) RayInFrame(graph *frames.Graph, target geom.FrameID, uPx, vPx float64) (geom.Point, geom.Direction, error) {
	if graph == nil {
		return geom.Point{}, geom.Direction{}, failure(gerr.SchemaValidationError, "ray conversion requires a frame graph")
	}
	ray, err := c.Ray(uPx, vPx)
	if err != nil {
		return geom.Point{}, geom.Direction{}, err
	}
	transform, err := graph.Get(target, c.frame)
	if err != nil {
		return geom.Point{}, geom.Direction{}, err
	}
	// TTargetFromCamera's translation is exactly the camera origin in target.
	// Avoid rotating an identically zero vector and validating the same origin twice.
	translationM := transform.TranslationM()
	origin, err := geom.NewPoint(target, translationM[0], translationM[1], translationM[2])
	if err != nil {
		return geom.Point{}, geom.Direction{}, err
	}
	direction, err := transform.ApplyDirection(ray)
	return origin, direction, err
}
