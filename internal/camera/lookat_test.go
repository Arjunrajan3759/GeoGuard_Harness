package camera_test

import (
	"math/rand/v2"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/camera"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
)

func TestLookAtRandomOpticalAxes(t *testing.T) {
	t.Parallel()
	// #nosec G404 -- Explicit seeded PCG for reproducible orientation tests.
	rng := rand.New(rand.NewPCG(15, 16))
	for range 1000 {
		eye := point(t, "base", geom.Vec3{rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64()})
		target := point(t, "base", eye.CoordinatesM().Add(geom.Vec3{rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64()}))
		up := direction(t, "base", geom.Vec3{0, 0, 1})
		transform, err := camera.LookAt("cam", eye, target, up)
		if err != nil {
			t.Fatal(err)
		}
		inverse, err := transform.Inverse()
		if err != nil {
			t.Fatal(err)
		}
		optical, err := inverse.ApplyPoint(target)
		if err != nil {
			t.Fatal(err)
		}
		closeFloat(t, optical.CoordinatesM()[0], 0, 1e-9)
		closeFloat(t, optical.CoordinatesM()[1], 0, 1e-9)
		if optical.CoordinatesM()[2] <= 0 {
			t.Fatal("LookAt target behind camera")
		}
		closeFloat(t, transform.Rotation().Matrix().Determinant(), 1, 1e-9)
		// Positive optical x is right; optical y points opposite the world-up projection.
		down := transform.Rotation().Rotate(geom.Vec3{0, 1, 0})
		if down.Dot(up.Vector()) >= 0 {
			t.Fatal("optical y must point down")
		}
	}
}
