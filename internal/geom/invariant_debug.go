//go:build debug

package geom

import "math"

// checkedRotationMatrix checks internal programmer invariants in debug builds only.
// A failure is unreachable for validated Rotation values and their group operations;
// panic here identifies a kernel implementation defect, never invalid caller input.
func checkedRotationMatrix(m Mat3) Mat3 {
	gram := m.Transpose().Mul(m)
	for i := range gram {
		for j := range gram[i] {
			want := 0.
			if i == j {
				want = 1
			}
			if !finite(gram[i][j]) || math.Abs(gram[i][j]-want) > 1e-6 {
				panic("geom: internal rotation orthogonality invariant violated")
			}
		}
	}
	if !finite(m.Determinant()) || math.Abs(m.Determinant()-1) > 1e-6 {
		panic("geom: internal rotation determinant invariant violated")
	}
	return m
}
