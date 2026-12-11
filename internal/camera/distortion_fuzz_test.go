package camera_test

import (
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/camera"
	"math"
	"testing"
)

func FuzzUndistort(f *testing.F) {
	f.Add(320., 240., .1, .01, 0., .001, 0.)
	f.Add(0., 0., -1., 0., 0., 0., 0.)
	f.Fuzz(func(t *testing.T, u, v, k1, k2, k3, p1, p2 float64) {
		d, err := camera.NewDistortion(k1, k2, k3, p1, p2)
		if err != nil {
			return
		}
		c, err := camera.NewIntrinsics("cam", 640, 480, 500, 515, 320, 240)
		if err != nil {
			t.Fatal(err)
		}
		c, err = c.WithDistortion(d)
		if err != nil {
			t.Fatal(err)
		}
		x, y, err := c.Undistort(u, v)
		if err == nil && (math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0)) {
			t.Fatal("nonfinite inverse")
		}
	})
}
