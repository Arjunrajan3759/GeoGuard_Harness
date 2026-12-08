package geom

import (
	"math"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// QuatOrder is an explicit import/export convention; zero is invalid.
type QuatOrder int

// Supported boundary quaternion component orders.
const (
	QuatInvalid QuatOrder = iota
	WXYZ
	XYZW
)

// Rotation is an immutable, canonical unit quaternion in WXYZ order.
// Its zero value is deliberately the identity, matching Identity().
// Raw quaternion order is exposed only by explicit import/export methods.
type Rotation struct {
	w, x, y, z  float64
	initialized bool
}

// Identity returns the dimensionless identity rotation.
func Identity() Rotation { return Rotation{} }

// NewRotation normalizes finite nonzero WXYZ components. W is nonnegative;
// at W==0 the first nonzero vector component is positive to resolve the double cover.
func NewRotation(w, x, y, z float64) (Rotation, error) {
	if !finite(w) || !finite(x) || !finite(y) || !finite(z) {
		return Rotation{}, invalid(gerr.NonFiniteInput, "quaternion contains NaN or infinity")
	}
	scale := math.Max(math.Max(math.Abs(w), math.Abs(x)), math.Max(math.Abs(y), math.Abs(z)))
	if scale == 0 {
		return Rotation{}, invalid(gerr.SchemaValidationError, "zero quaternion cannot define a rotation")
	}
	return normalized(w/scale, x/scale, y/scale, z/scale), nil
}

// normalized is used only with finite nonzero bounded components, from a validated
// constructor or unit-quaternion group operations; it does not validate SO(3) matrices.
func normalized(w, x, y, z float64) Rotation {
	norm := math.Sqrt(w*w + x*x + y*y + z*z)
	w /= norm
	x /= norm
	y /= norm
	z /= norm
	flip := w < 0 || (w == 0 && (x < 0 || (x == 0 && (y < 0 || (y == 0 && z < 0)))))
	if flip {
		w = -w
		x = -x
		y = -y
		z = -z
	}
	// Remove signed zeros so canonical output is byte-stable.
	if w == 0 {
		w = 0
	}
	if x == 0 {
		x = 0
	}
	if y == 0 {
		y = 0
	}
	if z == 0 {
		z = 0
	}
	return Rotation{w: w, x: x, y: y, z: z, initialized: true}
}
func (r Rotation) components() (w, x, y, z float64) {
	if !r.initialized {
		return 1, 0, 0, 0
	}
	return r.w, r.x, r.y, r.z
}

// RotationFromQuat imports components using the explicitly specified order.
func RotationFromQuat(q [4]float64, order QuatOrder) (Rotation, error) {
	switch order {
	case WXYZ:
		return NewRotation(q[0], q[1], q[2], q[3])
	case XYZW:
		return NewRotation(q[3], q[0], q[1], q[2])
	default:
		return Rotation{}, invalid(gerr.SchemaValidationError, "quaternion order is invalid")
	}
}

// Quat exports a copy in the explicitly specified boundary order.
func (r Rotation) Quat(order QuatOrder) ([4]float64, error) {
	w, x, y, z := r.components()
	switch order {
	case WXYZ:
		return [4]float64{w, x, y, z}, nil
	case XYZW:
		return [4]float64{x, y, z, w}, nil
	default:
		return [4]float64{}, invalid(gerr.SchemaValidationError, "quaternion order is invalid")
	}
}

// Inverse returns the conjugate rotation, preserving canonical representation.
func (r Rotation) Inverse() Rotation { w, x, y, z := r.components(); return normalized(w, -x, -y, -z) }

// Mul returns r*other: other acts first, then r, on column vectors.
func (r Rotation) Mul(other Rotation) Rotation {
	w, x, y, z := r.components()
	a, b, c, d := other.components()
	return normalized(w*a-x*b-y*c-z*d, w*b+x*a+y*d-z*c, w*c-x*d+y*a+z*b, w*d+x*c-y*b+z*a)
}

// Rotate actively rotates an untagged vector; it does not change its units.
func (r Rotation) Rotate(v Vec3) Vec3 { return r.Matrix().MulVec(v) }

// Matrix returns a dimensionless proper rotation matrix acting on column vectors.
func (r Rotation) Matrix() Mat3 {
	w, x, y, z := r.components()
	return checkedRotationMatrix(Mat3{{1 - 2*(y*y+z*z), 2 * (x*y - z*w), 2 * (x*z + y*w)},
		{2 * (x*y + z*w), 1 - 2*(x*x+z*z), 2 * (y*z - x*w)},
		{2 * (x*z - y*w), 2 * (y*z + x*w), 1 - 2*(x*x+y*y)}})
}

// AngleTo returns the shortest angular separation in radians, in [0, pi].
func (r Rotation) AngleTo(other Rotation) float64 {
	delta := r.Inverse().Mul(other)
	w, x, y, z := delta.components()
	return 2 * math.Atan2(math.Hypot(math.Hypot(x, y), z), math.Abs(w))
}

// RotationFromEulerDeg converts boundary roll, pitch, yaw in degrees using
// Rz(yaw)*Ry(pitch)*Rx(roll), equivalent to scipy extrinsic "xyz".
func RotationFromEulerDeg(rollDeg, pitchDeg, yawDeg float64) (Rotation, error) {
	if !finite(rollDeg) || !finite(pitchDeg) || !finite(yawDeg) {
		return Rotation{}, invalid(gerr.NonFiniteInput, "Euler angles contain NaN or infinity")
	}
	// Reduce before converting so finite extreme degree values do not overflow.
	sr, cr := math.Sincos(math.Remainder(rollDeg, 360) * (math.Pi / 360))
	sp, cp := math.Sincos(math.Remainder(pitchDeg, 360) * (math.Pi / 360))
	sy, cy := math.Sincos(math.Remainder(yawDeg, 360) * (math.Pi / 360))
	return normalized(cr*cp*cy+sr*sp*sy, sr*cp*cy-cr*sp*sy, cr*sp*cy+sr*cp*sy, cr*cp*sy-sr*sp*cy), nil
}
