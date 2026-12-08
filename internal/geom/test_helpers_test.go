package geom_test

import (
	"math/rand/v2"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
)

func closeFloat(t *testing.T, got, want, tol float64) {
	t.Helper()
	if !testutil.AlmostEqual(got, want, tol) {
		t.Fatalf("got %.17g want %.17g tolerance %g", got, want, tol)
	}
}
func closeVector(t *testing.T, got, want geom.Vec3, tol float64) {
	t.Helper()
	for i := range got {
		closeFloat(t, got[i], want[i], tol)
	}
}
func closeMatrix(t *testing.T, got, want geom.Mat3, tol float64) {
	t.Helper()
	for i := range got {
		closeVector(t, got[i], want[i], tol)
	}
}
func mustRotation(t *testing.T, w, x, y, z float64) geom.Rotation {
	t.Helper()
	r, err := geom.NewRotation(w, x, y, z)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func randomRotation(t *testing.T, rng *rand.Rand) geom.Rotation {
	t.Helper()
	return mustRotation(t, rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64())
}
func quaternion(t *testing.T, r geom.Rotation, order geom.QuatOrder) [4]float64 {
	t.Helper()
	q, err := r.Quat(order)
	if err != nil {
		t.Fatal(err)
	}
	return q
}
