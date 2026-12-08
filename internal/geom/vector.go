// Package geom implements deterministic, right-handed geometry using SI units.
// Vec3 and Mat3 are untagged algebra values; Point, Direction, and Pose carry frame IDs.
package geom

import (
	"fmt"
	"math"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// Vec3 is a value vector; coordinate units are determined by the caller.
// Raw arithmetic follows IEEE 754; validated geometry boundaries reject non-finite values.
type Vec3 [3]float64

// Add returns the componentwise sum, in the same units.
func (v Vec3) Add(other Vec3) Vec3 { return Vec3{v[0] + other[0], v[1] + other[1], v[2] + other[2]} }

// Sub returns the componentwise difference, in the same units.
func (v Vec3) Sub(other Vec3) Vec3 { return Vec3{v[0] - other[0], v[1] - other[1], v[2] - other[2]} }

// Scale multiplies each component by a scalar.
func (v Vec3) Scale(s float64) Vec3 { return Vec3{v[0] * s, v[1] * s, v[2] * s} }

// Dot returns the inner product, in squared coordinate units.
func (v Vec3) Dot(other Vec3) float64 { return v[0]*other[0] + v[1]*other[1] + v[2]*other[2] }

// Cross returns the right-handed cross product.
func (v Vec3) Cross(other Vec3) Vec3 {
	return Vec3{v[1]*other[2] - v[2]*other[1], v[2]*other[0] - v[0]*other[2], v[0]*other[1] - v[1]*other[0]}
}

// Norm returns Euclidean length, using overflow-resistant hypot operations.
func (v Vec3) Norm() float64 { return math.Hypot(math.Hypot(v[0], v[1]), v[2]) }

// Normalize returns a unit vector; zero and non-finite inputs are errors.
func (v Vec3) Normalize() (Vec3, error) {
	if !v.finite() {
		return Vec3{}, invalid(gerr.NonFiniteInput, "vector contains NaN or infinity")
	}
	scale := math.Max(math.Abs(v[0]), math.Max(math.Abs(v[1]), math.Abs(v[2])))
	if scale == 0 {
		return Vec3{}, invalid(gerr.SchemaValidationError, "zero vector has no direction")
	}
	scaled := Vec3{v[0] / scale, v[1] / scale, v[2] / scale}
	return scaled.Scale(1 / scaled.Norm()), nil
}
func finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }
func (v Vec3) finite() bool     { return finite(v[0]) && finite(v[1]) && finite(v[2]) }
func invalid(code gerr.Code, message string) error {
	return &gerr.Error{Code: code, Message: fmt.Sprintf("%s; try supplying finite, valid geometry", message)}
}
