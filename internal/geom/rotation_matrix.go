package geom

import (
	"math"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// RotationFromMatrix imports a finite proper rotation matrix. Orthogonality and
// determinant must be within 1e-9; reflections and scaled/sheared matrices fail.
// This invariant check occurs at import, never in Mul or Rotate hot paths.
func RotationFromMatrix(m Mat3) (Rotation, error) {
	if !m.finite() {
		return Rotation{}, invalid(gerr.NonFiniteInput, "rotation matrix contains NaN or infinity")
	}
	gram := m.Transpose().Mul(m)
	for i := range gram {
		for j := range gram[i] {
			want := 0.
			if i == j {
				want = 1
			}
			if !finite(gram[i][j]) || math.Abs(gram[i][j]-want) > 1e-9 {
				return Rotation{}, invalid(gerr.SchemaValidationError, "rotation matrix is not orthogonal")
			}
		}
	}
	if math.Abs(m.Determinant()-1) > 1e-9 {
		return Rotation{}, invalid(gerr.SchemaValidationError, "rotation matrix determinant is not +1")
	}
	var w, x, y, z float64
	trace := m[0][0] + m[1][1] + m[2][2]
	switch {
	case trace > 0:
		s := 2 * math.Sqrt(trace+1)
		w = s / 4
		x = (m[2][1] - m[1][2]) / s
		y = (m[0][2] - m[2][0]) / s
		z = (m[1][0] - m[0][1]) / s
	case m[0][0] > m[1][1] && m[0][0] > m[2][2]:
		s := 2 * math.Sqrt(1+m[0][0]-m[1][1]-m[2][2])
		w = (m[2][1] - m[1][2]) / s
		x = s / 4
		y = (m[0][1] + m[1][0]) / s
		z = (m[0][2] + m[2][0]) / s
	case m[1][1] > m[2][2]:
		s := 2 * math.Sqrt(1+m[1][1]-m[0][0]-m[2][2])
		w = (m[0][2] - m[2][0]) / s
		x = (m[0][1] + m[1][0]) / s
		y = s / 4
		z = (m[1][2] + m[2][1]) / s
	default:
		s := 2 * math.Sqrt(1+m[2][2]-m[0][0]-m[1][1])
		w = (m[1][0] - m[0][1]) / s
		x = (m[0][2] + m[2][0]) / s
		y = (m[1][2] + m[2][1]) / s
		z = s / 4
	}
	return NewRotation(w, x, y, z)
}
