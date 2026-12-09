package testutil_test

import (
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
)

// This fixed case retains the original property-generator finding even though
// that old rapid stream ended before the now-corrected property draws finish.
func TestComputedMatrixExactSymmetry(t *testing.T) {
	t.Parallel()
	rotation, err := geom.RotationFromEulerDeg(1, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	r := rotation.Matrix()
	a := r.Mul(geom.Mat3{{1, 0, 0}, {0, 2, 0}, {0, 0, 3}}).Mul(r.Transpose())
	symmetric := true
	for i := range 3 {
		for j := i + 1; j < 3; j++ {
			if a[i][j] != a[j][i] {
				symmetric = false
			}
		}
	}
	if !symmetric {
		if _, err := a.SymmetricEigenvalues(); err == nil {
			t.Fatal("inexactly symmetric input accepted")
		} else if e, ok := gerr.As(err); !ok || e.Code != gerr.SchemaValidationError {
			t.Fatal(err)
		}
	}
	for i := range 3 {
		for j := i + 1; j < 3; j++ {
			a[j][i] = a[i][j]
		}
	}
	eigen, err := a.SymmetricEigenvalues()
	if err != nil {
		t.Fatal(err)
	}
	for i, value := range eigen {
		if !testutil.AlmostEqual(value, float64(i+1), 1e-9) {
			t.Fatal("incorrect symmetric eigenvalue", eigen)
		}
	}
}
