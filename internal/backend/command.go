// Package backend exports validated poses into the configured robot wire format.
// It performs final decimal rounding; kernel geometry remains unrounded.
package backend

import (
	"encoding/json"
	"math"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/safety"
)

// BackendCommand is an immutable rounded robot command, not a hardware action.
// It can only be exported after both precise and rounded workspace checks pass.
// Its zero value is invalid and cannot be serialized as a valid command.
//
//nolint:revive // BackendCommand is the explicit contract name required by SPECS.md and TESTS.md.
type BackendCommand struct {
	frameID     geom.FrameID
	positionM   [3]float64
	quaternion  [4]float64
	order       geom.QuatOrder
	orderName   string
	initialized bool
}

// FrameID returns the robot command's frame, robot_base for valid commands.
func (c BackendCommand) FrameID() geom.FrameID { return c.frameID }

// PositionM returns a copy of the position rounded to four decimal places in meters.
func (c BackendCommand) PositionM() [3]float64 { return c.positionM }

// Quaternion returns a copy rounded to six decimal places in QuaternionOrder().
// These wire components are not renormalized after quantization.
func (c BackendCommand) Quaternion() [4]float64 { return c.quaternion }

// QuaternionOrder returns the explicit component order echoed by the command.
func (c BackendCommand) QuaternionOrder() geom.QuatOrder { return c.order }

// Export creates a command from a robot_base pose, an explicit validated workspace,
// and an explicit quaternion order. It returns nil on every error. Raw and rounded
// positions must both be in bounds; rounding cannot rescue a rejected target or
// move an accepted precise target outside a non-decimal-aligned workspace limit.
func Export(pose geom.Pose, workspace safety.Workspace, order geom.QuatOrder) (*BackendCommand, error) {
	var orderName string
	switch order {
	case geom.WXYZ:
		orderName = "WXYZ"
	case geom.XYZW:
		orderName = "XYZW"
	default:
		return nil, &gerr.Error{Code: gerr.SchemaValidationError, Message: "invalid backend quaternion order; try explicit WXYZ or XYZW"}
	}
	if err := workspace.Validate(pose.Position()); err != nil {
		return nil, err
	}
	quaternion, err := pose.Rotation().Quat(order)
	if err != nil {
		return nil, err
	}
	coordinatesM := pose.Position().CoordinatesM()
	var positionM [3]float64
	for i, v := range coordinatesM {
		positionM[i] = round(v, 1e4)
	}
	roundedPoint, err := geom.NewPoint(pose.Frame(), positionM[0], positionM[1], positionM[2])
	if err != nil {
		return nil, err
	}
	if err := workspace.Validate(roundedPoint); err != nil {
		return nil, err
	}
	for i, v := range quaternion {
		quaternion[i] = round(v, 1e6)
	}
	return &BackendCommand{frameID: pose.Frame(), positionM: positionM, quaternion: quaternion, order: order, orderName: orderName, initialized: true}, nil
}
func round(value, scale float64) float64 {
	// Large finite floats already have spacing much coarser than the requested
	// decimal precision. Do not overflow by multiplying them by the decimal scale.
	if math.Abs(value) > math.MaxFloat64/scale {
		return value
	}
	result := math.Round(value*scale) / scale
	if result == 0 {
		return 0
	} // Canonicalize negative zero in robot output.
	return result
}

// MarshalJSON serializes the robot wire format with its explicit component order.
// It rejects the invalid zero command rather than emitting plausible zero geometry.
func (c BackendCommand) MarshalJSON() ([]byte, error) {
	if !c.initialized {
		return nil, &gerr.Error{Code: gerr.SchemaValidationError, Message: "uninitialized backend command; try exporting a validated pose"}
	}
	return json.Marshal(struct {
		FrameID         geom.FrameID `json:"frame_id"`
		PositionM       [3]float64   `json:"position_m"`
		Quaternion      [4]float64   `json:"quaternion"`
		QuaternionOrder string       `json:"quaternion_order"`
	}{FrameID: c.frameID, PositionM: c.positionM, Quaternion: c.quaternion, QuaternionOrder: c.orderName})
}
