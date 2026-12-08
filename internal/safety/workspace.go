// Package safety implements deterministic workspace checks in robot_base meters.
// Workspace validation is geometric containment, not motion planning or collision avoidance.
package safety

import (
	"fmt"
	"math"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

const baseFrame geom.FrameID = "robot_base"

// Workspace is immutable inclusive axis-aligned bounds in robot_base meters.
// Its lower Z bound is the configured table-clearance margin. Zero value is invalid.
type Workspace struct {
	boundsM     [3][2]float64
	initialized bool
}

// NewWorkspace validates finite increasing X/Y/Z meter bounds without guessing limits.
func NewWorkspace(xM, yM, zM [2]float64) (Workspace, error) {
	boundsM := [3][2]float64{xM, yM, zM}
	for axis, bounds := range boundsM {
		if !finite(bounds[0]) || !finite(bounds[1]) || bounds[0] >= bounds[1] {
			return Workspace{}, &gerr.Error{Code: gerr.SchemaValidationError, Message: fmt.Sprintf("invalid %s workspace limits %v m; try finite increasing bounds", [3]string{"x", "y", "z"}[axis], bounds)}
		}
	}
	return Workspace{boundsM: boundsM, initialized: true}, nil
}

// Frame returns robot_base, the only supported workspace guard frame.
func (w Workspace) Frame() geom.FrameID { return baseFrame }

// BoundsM returns independent value copies of inclusive X, Y, Z meter limits.
func (w Workspace) BoundsM() (xM, yM, zM [2]float64) { return w.boundsM[0], w.boundsM[1], w.boundsM[2] }
func finite(value float64) bool                      { return !math.IsNaN(value) && !math.IsInf(value, 0) }
func frameError(frame geom.FrameID) error {
	return &gerr.Error{Code: gerr.FrameMismatch, Message: fmt.Sprintf("workspace expects %q, received %q; try resolving the point into robot_base first", baseFrame, frame)}
}

// Validate accepts exactly-on-boundary points and rejects every point outside,
// without rounding or tolerance expansion. Failures name the first violating axis
// in X/Y/Z order, its limit, and the excess in meters when representable.
func (w Workspace) Validate(point geom.Point) error {
	if !w.initialized {
		return &gerr.Error{Code: gerr.SchemaValidationError, Message: "uninitialized workspace; try constructing validated meter bounds"}
	}
	if point.Frame() != baseFrame {
		return frameError(point.Frame())
	}
	for axis, value := range point.CoordinatesM() {
		bounds := w.boundsM[axis]
		limit := bounds[0]
		excessM := limit - value
		if value >= bounds[0] {
			limit = bounds[1]
			excessM = value - limit
		}
		if excessM > 0 {
			name := [3]string{"x", "y", "z"}[axis]
			details := map[string]any{"axis": name, "position_m": value, "limit_m": limit}
			if finite(excessM) {
				details["excess_m"] = excessM
			}
			return &gerr.Error{Code: gerr.WorkspaceViolation, Message: fmt.Sprintf("%s position %g m violates limit %g m by %g m; try an in-bounds target or a safe offset", name, value, limit, excessM), Details: details}
		}
	}
	return nil
}

// OffsetAndValidate applies the base-Z offset in meters before workspace/table
// checks. It returns an invalid zero point on failure and never rounds the result.
func (w Workspace) OffsetAndValidate(point geom.Point, zOffsetM float64) (geom.Point, error) {
	if !finite(zOffsetM) {
		return geom.Point{}, &gerr.Error{Code: gerr.NonFiniteInput, Message: "Z offset is NaN or infinity; try a finite offset in meters"}
	}
	if point.Frame() != baseFrame {
		return geom.Point{}, frameError(point.Frame())
	}
	v := point.CoordinatesM()
	shifted, err := geom.NewPoint(baseFrame, v[0], v[1], v[2]+zOffsetM)
	if err != nil {
		return geom.Point{}, err
	}
	if err := w.Validate(shifted); err != nil {
		return geom.Point{}, err
	}
	return shifted, nil
}
