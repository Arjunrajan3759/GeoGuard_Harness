package testutil_test

import (
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
	"math"
	"testing"
)

func TestAlmostEqual(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		a, b, tol float64
		want      bool
	}{
		{"equal", 1, 1, 0, true}, {"within", 0, 1e-10, 1e-9, true}, {"edge", 0, 1e-9, 1e-9, true}, {"outside", 0, 2e-9, 1e-9, false},
		{"negative tolerance", 1, 1, -1, false}, {"nan a", math.NaN(), 0, 1, false}, {"nan b", 0, math.NaN(), 1, false}, {"nan tol", 0, 0, math.NaN(), false},
		{"infinity a", math.Inf(1), 0, 1, false}, {"infinity b", 0, math.Inf(-1), 1, false}, {"infinity tol", 0, 0, math.Inf(1), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if testutil.AlmostEqual(tc.a, tc.b, tc.tol) != tc.want {
				t.Fatal("comparison mismatch")
			}
		})
	}
}
