package geom

import (
	"math"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// Mat3 is a row-major 3 by 3 value matrix acting on column vectors.
type Mat3 [3][3]float64

// IdentityMatrix returns the dimensionless identity matrix.
func IdentityMatrix() Mat3 { return Mat3{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}} }

// MulVec applies this matrix to a column vector.
func (m Mat3) MulVec(v Vec3) Vec3 {
	return Vec3{Vec3(m[0]).Dot(v), Vec3(m[1]).Dot(v), Vec3(m[2]).Dot(v)}
}

// Mul returns m * other; other acts first on column vectors.
func (m Mat3) Mul(other Mat3) Mat3 {
	var result Mat3
	for i := range result {
		for j := range result[i] {
			for k := 0; k < 3; k++ {
				result[i][j] += m[i][k] * other[k][j]
			}
		}
	}
	return result
}

// Transpose returns the matrix transpose without mutating its receiver.
func (m Mat3) Transpose() Mat3 {
	var result Mat3
	for i := range result {
		for j := range result[i] {
			result[i][j] = m[j][i]
		}
	}
	return result
}

// Determinant returns the signed determinant.
func (m Mat3) Determinant() float64 { return Vec3(m[0]).Dot(Vec3(m[1]).Cross(Vec3(m[2]))) }
func (m Mat3) finite() bool         { return Vec3(m[0]).finite() && Vec3(m[1]).finite() && Vec3(m[2]).finite() }
func (m Mat3) maxAbs() float64 {
	scale := 0.
	for _, row := range m {
		for _, value := range row {
			scale = math.Max(scale, math.Abs(value))
		}
	}
	return scale
}

// Solve solves m*x=b by scaled partial-pivot elimination. Singular or numerically
// unresolved systems return ILL_CONDITIONED_RAYS; non-finite values never succeed.
func (m Mat3) Solve(b Vec3) (Vec3, error) {
	if !m.finite() || !b.finite() {
		return Vec3{}, invalid(gerr.NonFiniteInput, "linear system contains NaN or infinity")
	}
	scale := m.maxAbs()
	if scale == 0 {
		return Vec3{}, invalid(gerr.IllConditionedRays, "linear system is singular")
	}
	for i := range m {
		b[i] /= scale
		for j := range m[i] {
			m[i][j] /= scale
		}
	}
	for k := 0; k < 3; k++ {
		pivot := k
		for i := k + 1; i < 3; i++ {
			if math.Abs(m[i][k]) > math.Abs(m[pivot][k]) {
				pivot = i
			}
		}
		if math.Abs(m[pivot][k]) <= 1e-15 {
			return Vec3{}, invalid(gerr.IllConditionedRays, "linear system has an unresolved pivot")
		}
		m[k], m[pivot] = m[pivot], m[k]
		b[k], b[pivot] = b[pivot], b[k]
		for i := k + 1; i < 3; i++ {
			factor := m[i][k] / m[k][k]
			m[i][k] = 0
			for j := k + 1; j < 3; j++ {
				m[i][j] -= factor * m[k][j]
			}
			b[i] -= factor * b[k]
		}
	}
	var x Vec3
	for i := 2; i >= 0; i-- {
		sum := b[i]
		for j := i + 1; j < 3; j++ {
			sum -= m[i][j] * x[j]
		}
		x[i] = sum / m[i][i]
	}
	if !x.finite() {
		return Vec3{}, invalid(gerr.NonFiniteInput, "linear solution exceeds finite range")
	}
	return x, nil
}
