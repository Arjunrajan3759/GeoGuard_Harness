package geom_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"gonum.org/v1/gonum/mat"
)

func TestVectorAndMatrixBasics(t *testing.T) {
	t.Parallel()
	a, b := geom.Vec3{1, 2, 3}, geom.Vec3{4, 5, 6}
	closeFloat(t, a.Dot(b), 32, 1e-12)
	closeVector(t, a.Cross(b), geom.Vec3{-3, 6, -3}, 1e-12)
	closeVector(t, a.Add(b), geom.Vec3{5, 7, 9}, 1e-12)
	closeVector(t, b.Sub(a), geom.Vec3{3, 3, 3}, 1e-12)
	closeVector(t, a.Scale(2), geom.Vec3{2, 4, 6}, 1e-12)
	closeFloat(t, (geom.Vec3{3, 4, 0}).Norm(), 5, 1e-12)
	for _, v := range []geom.Vec3{{3, 4, 0}, {1e308, 1e308, 0}, {1e-320, 0, 0}} {
		unit, err := v.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		closeFloat(t, unit.Norm(), 1, 1e-12)
	}
	for _, v := range []geom.Vec3{{}, {math.NaN(), 0, 0}, {0, math.Inf(1), 0}} {
		if _, err := v.Normalize(); err == nil {
			t.Fatal("invalid vector accepted")
		}
	}
	m := geom.Mat3{{1, 2, 3}, {0, 1, 4}, {5, 6, 0}}
	closeFloat(t, m.Determinant(), 1, 1e-12)
	closeMatrix(t, m.Transpose(), geom.Mat3{{1, 0, 5}, {2, 1, 6}, {3, 4, 0}}, 1e-12)
	closeVector(t, m.MulVec(a), geom.Vec3{14, 14, 17}, 1e-12)
	closeMatrix(t, m.Mul(m), geom.Mat3{{16, 22, 11}, {20, 25, 4}, {5, 16, 39}}, 1e-12)
}

func TestSolveAndEigenvaluesParity(t *testing.T) {
	t.Parallel()
	// #nosec G404 -- Reproducible geometry tests require an explicit seeded PCG, not cryptographic randomness.
	rng := rand.New(rand.NewPCG(1, 2))
	for range 1000 {
		var raw geom.Mat3
		for i := range raw {
			for j := range raw[i] {
				raw[i][j] = rng.NormFloat64()
			}
		}
		matrix := raw.Transpose().Mul(raw)
		// EigenSym is independent of the kernel's closed-form eigenvalue algorithm.
		dense := mat.NewSymDense(3, nil)
		for i := range matrix {
			for j := i; j < 3; j++ {
				dense.SetSym(i, j, matrix[i][j])
			}
		}
		var decomposition mat.EigenSym
		if !decomposition.Factorize(dense, false) {
			t.Fatal("gonum factorization failed")
		}
		values, err := matrix.SymmetricEigenvalues()
		if err != nil {
			t.Fatal(err)
		}
		for i, want := range decomposition.Values(nil) {
			closeFloat(t, values[i], want, 1e-9)
		}
		if values[0] > values[1] || values[1] > values[2] {
			t.Fatal("unsorted eigenvalues")
		}
		// A positive diagonal shift makes these systems well conditioned.
		for i := range matrix {
			matrix[i][i] += 3
		}
		b := geom.Vec3{rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64()}
		x, err := matrix.Solve(b)
		if err != nil {
			t.Fatal(err)
		}
		closeVector(t, matrix.MulVec(x), b, 1e-9)
		var reference mat.VecDense
		flat := make([]float64, 0, 9)
		for _, row := range matrix {
			flat = append(flat, row[:]...)
		}
		if err := reference.SolveVec(mat.NewDense(3, 3, flat), mat.NewVecDense(3, b[:])); err != nil {
			t.Fatal(err)
		}
		for i := range x {
			closeFloat(t, x[i], reference.AtVec(i), 1e-9)
		}
	}
}

func TestAlgebraEdgeCases(t *testing.T) {
	t.Parallel()
	for _, matrix := range []geom.Mat3{{}, {{1, 2, 3}, {1, 2, 3}, {0, 1, 1}}, {{math.NaN(), 0, 0}, {0, 1, 0}, {0, 0, 1}}} {
		if _, err := matrix.Solve(geom.Vec3{1, 2, 3}); err == nil {
			t.Fatal("invalid system accepted")
		}
	}
	identity := geom.IdentityMatrix()
	if _, err := identity.Solve(geom.Vec3{math.Inf(1), 0, 0}); err == nil {
		t.Fatal("infinite rhs accepted")
	}
	// Requires a pivot swap rather than assuming a nonzero leading diagonal.
	permutation := geom.Mat3{{0, 1, 0}, {1, 0, 0}, {0, 0, 1}}
	x, err := permutation.Solve(geom.Vec3{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	closeVector(t, x, geom.Vec3{2, 1, 3}, 1e-12)
	for _, tc := range []struct {
		m    geom.Mat3
		want [3]float64
	}{
		{geom.Mat3{}, [3]float64{}}, {geom.Mat3{{3, 0, 0}, {0, 1, 0}, {0, 0, 2}}, [3]float64{1, 2, 3}},
		{geom.Mat3{{1, 1, 1}, {1, 1, 1}, {1, 1, 1}}, [3]float64{0, 0, 3}},
		{geom.Mat3{{2, 1, 0}, {1, 2, 0}, {0, 0, 3}}, [3]float64{1, 3, 3}},
	} {
		got, err := tc.m.SymmetricEigenvalues()
		if err != nil {
			t.Fatal(err)
		}
		for i := range got {
			closeFloat(t, got[i], tc.want[i], 1e-9)
		}
	}
	for _, m := range []geom.Mat3{{{1, 1, 0}, {0, 1, 0}, {0, 0, 1}}, {{math.Inf(1), 0, 0}, {0, 1, 0}, {0, 0, 1}}} {
		if _, err := m.SymmetricEigenvalues(); err == nil {
			t.Fatal("invalid symmetric matrix accepted")
		}
	}
}
