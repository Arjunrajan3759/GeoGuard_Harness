package geom_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"gonum.org/v1/gonum/mat"
)

func TestDegenerateEigenvalues(t *testing.T) {
	t.Parallel()
	// #nosec G404 -- Explicitly seeded reproducible numerical regression tests.
	rng := rand.New(rand.NewPCG(5, 6))
	for range 1000 {
		r := randomRotation(t, rng).Matrix()
		for _, spectrum := range []geom.Vec3{{0, 0, 3}, {1, 3, 3}, {1, 1 + 1e-8, 3}, {-2, -2, 4}} {
			diagonal := geom.Mat3{{spectrum[0], 0, 0}, {0, spectrum[1], 0}, {0, 0, spectrum[2]}}
			m := r.Mul(diagonal).Mul(r.Transpose())
			// Roundoff in matrix multiplication need not produce bitwise symmetry.
			for i := 0; i < 3; i++ {
				for j := i + 1; j < 3; j++ {
					m[j][i] = m[i][j]
				}
			}
			reference := mat.NewSymDense(3, nil)
			for i := 0; i < 3; i++ {
				for j := i; j < 3; j++ {
					reference.SetSym(i, j, m[i][j])
				}
			}
			var eigen mat.EigenSym
			if !eigen.Factorize(reference, false) {
				t.Fatal("gonum factorization failed")
			}
			values, err := m.SymmetricEigenvalues()
			if err != nil {
				t.Fatal(err)
			}
			for i, want := range eigen.Values(nil) {
				closeFloat(t, values[i], want, 1e-9)
			}
		}
	}
}

func TestExtremeInputsAndTypedFailures(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		call func() error
		code gerr.Code
	}{
		{"zero quaternion", func() error { _, err := geom.NewRotation(0, 0, 0, 0); return err }, gerr.SchemaValidationError},
		{"infinite quaternion", func() error { _, err := geom.NewRotation(1, 0, math.Inf(1), 0); return err }, gerr.NonFiniteInput},
		{"singular", func() error { _, err := (geom.Mat3{}).Solve(geom.Vec3{}); return err }, gerr.IllConditionedRays},
		{"overflow solution", func() error {
			_, err := (geom.Mat3{{1e-308, 0, 0}, {0, 1e-308, 0}, {0, 0, 1e-308}}).Solve(geom.Vec3{1e308, 0, 0})
			return err
		}, gerr.NonFiniteInput},
		{"overflow eigenvalues", func() error {
			_, err := (geom.Mat3{{1e308, 1e308, 1e308}, {1e308, 1e308, 1e308}, {1e308, 1e308, 1e308}}).SymmetricEigenvalues()
			return err
		}, gerr.NonFiniteInput},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			structured, ok := gerr.As(tc.call())
			if !ok || structured.Code != tc.code {
				t.Fatalf("want code %s got %v", tc.code, structured)
			}
		})
	}
	r, err := geom.RotationFromEulerDeg(math.MaxFloat64, math.MaxFloat64, -math.MaxFloat64)
	if err != nil {
		t.Fatal(err)
	}
	closeMatrix(t, r.Matrix().Transpose().Mul(r.Matrix()), geom.IdentityMatrix(), 1e-9)
	for _, tc := range [][4]float64{{0, -1, 0, 0}, {0, 0, -1, 0}, {0, 0, 0, -1}} {
		a := mustRotation(t, tc[0], tc[1], tc[2], tc[3])
		b := mustRotation(t, -tc[0], -tc[1], -tc[2], -tc[3])
		if quaternion(t, a, geom.WXYZ) != quaternion(t, b, geom.WXYZ) {
			t.Fatal("pi double-cover mismatch")
		}
		closeMatrix(t, a.Inverse().Mul(a).Matrix(), geom.IdentityMatrix(), 1e-9)
	}
}
