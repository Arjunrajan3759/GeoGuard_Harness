package geom

import (
	"math"
	"sort"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// SymmetricEigenvalues returns ascending real eigenvalues using the closed-form
// symmetric 3x3 algorithm. Input must be finite and exactly symmetric.
func (m Mat3) SymmetricEigenvalues() ([3]float64, error) {
	if !m.finite() {
		return [3]float64{}, invalid(gerr.NonFiniteInput, "eigenvalue matrix contains NaN or infinity")
	}
	for i := 0; i < 3; i++ {
		for j := i + 1; j < 3; j++ {
			if m[i][j] != m[j][i] {
				return [3]float64{}, invalid(gerr.SchemaValidationError, "eigenvalue matrix is not symmetric")
			}
		}
	}
	scale := m.maxAbs()
	if scale == 0 {
		return [3]float64{}, nil
	}
	for i := range m {
		for j := range m[i] {
			m[i][j] /= scale
		}
	}
	off := m[0][1]*m[0][1] + m[0][2]*m[0][2] + m[1][2]*m[1][2]
	var values [3]float64
	if off == 0 {
		values = [3]float64{m[0][0], m[1][1], m[2][2]}
	} else {
		mean := (m[0][0] + m[1][1] + m[2][2]) / 3
		p := math.Sqrt(((m[0][0]-mean)*(m[0][0]-mean) + (m[1][1]-mean)*(m[1][1]-mean) + (m[2][2]-mean)*(m[2][2]-mean) + 2*off) / 6)
		b := m
		for i := range b {
			b[i][i] -= mean
			for j := range b[i] {
				b[i][j] /= p
			}
		}
		cosine := math.Max(-1, math.Min(1, b.Determinant()/2))
		angle := math.Acos(cosine) / 3
		values[2] = mean + 2*p*math.Cos(angle)
		values[0] = mean + 2*p*math.Cos(angle+2*math.Pi/3)
		values[1] = 3*mean - values[0] - values[2]
		values = m.refineEigenvalues(values)
	}
	sort.Float64s(values[:])
	for i := range values {
		values[i] *= scale
		if !finite(values[i]) {
			return [3]float64{}, invalid(gerr.NonFiniteInput, "eigenvalues exceed finite range")
		}
	}
	return values, nil
}

// refineEigenvalues obtains the isolated root's eigenvector from row cross-products,
// then solves the orthogonal 2x2 restriction with hypot. This algebraic refinement
// avoids acos precision loss for clustered eigenvalues, without iteration.
func (m Mat3) refineEigenvalues(values [3]float64) [3]float64 {
	isolated := 0
	if values[1]-values[0] < values[2]-values[1] {
		isolated = 2
	}
	shifted := m
	for i := range shifted {
		shifted[i][i] -= values[isolated]
	}
	rows := [3]Vec3{Vec3(shifted[0]), Vec3(shifted[1]), Vec3(shifted[2])}
	candidates := [3]Vec3{rows[0].Cross(rows[1]), rows[0].Cross(rows[2]), rows[1].Cross(rows[2])}
	best := candidates[0]
	for _, candidate := range candidates[1:] {
		if candidate.Norm() > best.Norm() {
			best = candidate
		}
	}
	eigenvector, err := best.Normalize()
	if err != nil {
		return values
	} // All roots indistinguishable at floating-point precision.
	axis := 0
	for i := 1; i < 3; i++ {
		if math.Abs(eigenvector[i]) < math.Abs(eigenvector[axis]) {
			axis = i
		}
	}
	var basis Vec3
	basis[axis] = 1
	u := basis.Cross(eigenvector)
	u = u.Scale(1 / u.Norm()) // Smallest-component axis ensures length >= sqrt(2/3).
	v := eigenvector.Cross(u)
	a, d, b := u.Dot(m.MulVec(u)), v.Dot(m.MulVec(v)), u.Dot(m.MulVec(v))
	center := (a + d) / 2
	radius := math.Hypot((a-d)/2, b)
	return [3]float64{center - radius, center + radius, eigenvector.Dot(m.MulVec(eigenvector))}
}
