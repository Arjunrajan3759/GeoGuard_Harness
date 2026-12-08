package geom

import (
	"fmt"
	"strings"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// FrameID identifies an explicit coordinate frame. Empty or blank IDs are invalid.
// IDs are compared exactly; constructors never trim or invent frame names.
type FrameID string

func validateFrame(frame FrameID) error {
	if strings.TrimSpace(string(frame)) == "" {
		return &gerr.Error{Code: gerr.UnknownFrame, Message: fmt.Sprintf("frame %q is empty or blank; try supplying an explicit frame ID", frame)}
	}
	return nil
}

func frameMismatch(expected, actual FrameID) error {
	return &gerr.Error{Code: gerr.FrameMismatch, Message: fmt.Sprintf("expected frame %q but received %q; try transforming into frame %q first", expected, actual, expected)}
}

// Point is an immutable position in meters in one frame. Its zero value is invalid.
type Point struct {
	frame        FrameID
	coordinatesM Vec3
}

// NewPoint validates finite meter coordinates and an explicit frame ID.
func NewPoint(frame FrameID, xM, yM, zM float64) (Point, error) {
	if err := validateFrame(frame); err != nil {
		return Point{}, err
	}
	coordinatesM := Vec3{xM, yM, zM}
	if !coordinatesM.finite() {
		return Point{}, invalid(gerr.NonFiniteInput, "point coordinates contain NaN or infinity")
	}
	return Point{frame: frame, coordinatesM: coordinatesM}, nil
}

// Frame returns the point's coordinate frame, or empty for an invalid zero value.
func (p Point) Frame() FrameID { return p.frame }

// CoordinatesM returns a value copy of the position coordinates in meters.
func (p Point) CoordinatesM() Vec3 { return p.coordinatesM }

// Direction is an immutable unit vector in one frame, without position units.
// Its zero value is invalid; translation never affects a direction.
type Direction struct {
	frame  FrameID
	vector Vec3
}

// NewDirection normalizes a finite nonzero vector in the given frame.
func NewDirection(frame FrameID, vector Vec3) (Direction, error) {
	if err := validateFrame(frame); err != nil {
		return Direction{}, err
	}
	unit, err := vector.Normalize()
	if err != nil {
		return Direction{}, fmt.Errorf("direction in frame %q: %w", frame, err)
	}
	return Direction{frame: frame, vector: unit}, nil
}

// Frame returns the direction's coordinate frame, or empty for an invalid zero value.
func (d Direction) Frame() FrameID { return d.frame }

// Vector returns a value copy of the dimensionless unit vector.
func (d Direction) Vector() Vec3 { return d.vector }

// Pose is an immutable position and object orientation expressed in Position's frame.
// Its rotation maps object-local axes into that frame. Its zero value is invalid.
type Pose struct {
	position Point
	rotation Rotation
}

// NewPose combines a valid framed position in meters with an object orientation.
// Frame is derived from position, so the two cannot acquire contradictory frame tags.
func NewPose(position Point, rotation Rotation) (Pose, error) {
	if err := validateFrame(position.Frame()); err != nil {
		return Pose{}, err
	}
	return Pose{position: position, rotation: rotation}, nil
}

// Frame returns the pose's common position and orientation frame.
func (p Pose) Frame() FrameID { return p.position.Frame() }

// Position returns the framed position, in meters, by value.
func (p Pose) Position() Point { return p.position }

// Rotation returns the object orientation in the pose's frame by value.
func (p Pose) Rotation() Rotation { return p.rotation }
