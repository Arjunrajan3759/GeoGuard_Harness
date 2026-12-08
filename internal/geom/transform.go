package geom

import "github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"

// RigidTransform is an immutable TTargetFromSource: p_target=R*p_source+t,
// with translation in meters. Its zero value is invalid, never an identity shortcut.
type RigidTransform struct {
	target, source FrameID
	translationM   Vec3
	rotation       Rotation
}

// NewRigidTransform validates frame IDs and a finite translation in target-frame
// meters. Rotation maps source-frame axes into the target frame.
func NewRigidTransform(target, source FrameID, translationM Vec3, rotation Rotation) (RigidTransform, error) {
	if err := validateFrame(target); err != nil {
		return RigidTransform{}, err
	}
	if err := validateFrame(source); err != nil {
		return RigidTransform{}, err
	}
	if !translationM.finite() {
		return RigidTransform{}, invalid(gerr.NonFiniteInput, "transform translation in meters contains NaN or infinity")
	}
	return RigidTransform{target: target, source: source, translationM: translationM, rotation: rotation}, nil
}

// Target returns the output frame ID, empty for an invalid zero value.
func (t RigidTransform) Target() FrameID { return t.target }

// Source returns the input frame ID, empty for an invalid zero value.
func (t RigidTransform) Source() FrameID { return t.source }

// TranslationM returns a value copy of the translation in target-frame meters.
func (t RigidTransform) TranslationM() Vec3 { return t.translationM }

// Rotation returns the source-to-target orientation by value.
func (t RigidTransform) Rotation() Rotation { return t.rotation }

func (t RigidTransform) validate() error {
	if err := validateFrame(t.target); err != nil {
		return err
	}
	return validateFrame(t.source)
}

// Inverse returns TSourceFromTarget. Invalid zero values and finite-range overflow
// return errors; callers must check the error before using the result.
func (t RigidTransform) Inverse() (RigidTransform, error) {
	if err := t.validate(); err != nil {
		return RigidTransform{}, err
	}
	rotation := t.rotation.Inverse()
	return NewRigidTransform(t.source, t.target, rotation.Rotate(t.translationM).Scale(-1), rotation)
}

// Compose returns TTargetFromOtherSource = t * other, so other acts first.
// t.Source must equal other.Target; mismatches identify both frames.
func (t RigidTransform) Compose(other RigidTransform) (RigidTransform, error) {
	if err := t.validate(); err != nil {
		return RigidTransform{}, err
	}
	if err := other.validate(); err != nil {
		return RigidTransform{}, err
	}
	if t.source != other.target {
		return RigidTransform{}, frameMismatch(t.source, other.target)
	}
	return NewRigidTransform(t.target, other.source, t.rotation.Rotate(other.translationM).Add(t.translationM), t.rotation.Mul(other.rotation))
}

// ApplyPoint maps a source-frame position into target-frame meters using R*p+t.
// Frame mismatch and arithmetic overflow return errors instead of a usable point.
func (t RigidTransform) ApplyPoint(p Point) (Point, error) {
	if err := t.validate(); err != nil {
		return Point{}, err
	}
	if err := validateFrame(p.frame); err != nil {
		return Point{}, err
	}
	if t.source != p.frame {
		return Point{}, frameMismatch(t.source, p.frame)
	}
	coordinatesM := t.rotation.Rotate(p.coordinatesM).Add(t.translationM)
	return NewPoint(t.target, coordinatesM[0], coordinatesM[1], coordinatesM[2])
}

// ApplyDirection rotates a source-frame unit vector into the target frame.
// Translation is ignored and unit length is retained without output rounding.
func (t RigidTransform) ApplyDirection(d Direction) (Direction, error) {
	if err := t.validate(); err != nil {
		return Direction{}, err
	}
	if err := validateFrame(d.frame); err != nil {
		return Direction{}, err
	}
	if t.source != d.frame {
		return Direction{}, frameMismatch(t.source, d.frame)
	}
	return NewDirection(t.target, t.rotation.Rotate(d.vector))
}

// ApplyPose maps a source-frame pose into the target frame, composing its
// object orientation as R_target_from_source * R_source_from_object.
func (t RigidTransform) ApplyPose(p Pose) (Pose, error) {
	position, err := t.ApplyPoint(p.position)
	if err != nil {
		return Pose{}, err
	}
	return NewPose(position, t.rotation.Mul(p.rotation))
}
