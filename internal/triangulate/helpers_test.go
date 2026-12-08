package triangulate_test

import (
	"math/rand/v2"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/camera"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gates"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/triangulate"
)

func closeFloat(t *testing.T, got, want, tol float64) {
	t.Helper()
	if !testutil.AlmostEqual(got, want, tol) {
		t.Fatalf("got %.17g want %.17g tolerance %g", got, want, tol)
	}
}
func requireCode(t *testing.T, err error, want gerr.Code) {
	t.Helper()
	e, ok := gerr.As(err)
	if !ok || e.Code != want {
		t.Fatalf("want %s got %v", want, err)
	}
}
func point(t *testing.T, frame geom.FrameID, v geom.Vec3) geom.Point {
	t.Helper()
	p, err := geom.NewPoint(frame, v[0], v[1], v[2])
	if err != nil {
		t.Fatal(err)
	}
	return p
}
func direction(t *testing.T, frame geom.FrameID, v geom.Vec3) geom.Direction {
	t.Helper()
	d, err := geom.NewDirection(frame, v)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
func limits(t *testing.T) gates.Limits {
	t.Helper()
	l, err := gates.NewLimits(1e4, 5*3.141592653589793/180, .015)
	if err != nil {
		t.Fatal(err)
	}
	return l
}
func simpleRay(t *testing.T, id string, originM, vector geom.Vec3) triangulate.Ray {
	t.Helper()
	transform, err := geom.NewRigidTransform("base", geom.FrameID(id), originM, geom.Identity())
	if err != nil {
		t.Fatal(err)
	}
	r, err := triangulate.NewRay(id, transform, direction(t, geom.FrameID(id), vector))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

type testCamera struct {
	id               string
	intrinsics       camera.Intrinsics
	commonFromCamera geom.RigidTransform
	cameraFromCommon geom.RigidTransform
}

// SYNTHETIC TEST ONLY: wide-baseline cameras, never real calibration. Test rigs
// stay outside internal/sim; that later phase has not been implemented.
func rig(t *testing.T, rng *rand.Rand) []testCamera {
	t.Helper()
	eyes := [4]geom.Vec3{{-.3, -.6, 1.5}, {1.3, -.6, 1.5}, {.5, .9, 1.5}, {.5, -.6, 2.1}}
	ids := [4]string{"cam_a", "cam_b", "cam_c", "cam_d"}
	target := point(t, "base", geom.Vec3{.5, 0, .41})
	up := direction(t, "base", geom.Vec3{0, 0, 1})
	result := make([]testCamera, 4)
	for i, v := range eyes {
		for j := range v {
			v[j] += .05 * (rng.Float64() - .5)
		}
		frame := geom.FrameID(ids[i])
		transform, err := camera.LookAt(frame, point(t, "base", v), target, up)
		if err != nil {
			t.Fatal(err)
		}
		inverse, err := transform.Inverse()
		if err != nil {
			t.Fatal(err)
		}
		intrinsics, err := camera.NewIntrinsics(frame, 1920, 1440, 700, 700, 960, 720)
		if err != nil {
			t.Fatal(err)
		}
		result[i] = testCamera{id: ids[i], intrinsics: intrinsics, commonFromCamera: transform, cameraFromCommon: inverse}
	}
	return result
}
func workspacePoint(t *testing.T, rng *rand.Rand, index int) geom.Point {
	t.Helper()
	bounds := [3][2]float64{{.15, .85}, {-.5, .5}, {.02, .8}}
	var v geom.Vec3
	for axis, b := range bounds {
		fraction := rng.Float64()
		if index < 27 {
			fraction = float64((index/intPow(3, axis))%3) / 2
		}
		v[axis] = b[0] + fraction*(b[1]-b[0])
	}
	return point(t, "base", v)
}
func intPow(a, n int) int {
	result := 1
	for range n {
		result *= a
	}
	return result
}
func observations(t *testing.T, cameras []testCamera, target geom.Point, noisePx [][2]float64) []triangulate.Ray {
	t.Helper()
	rays := make([]triangulate.Ray, len(cameras))
	for i, c := range cameras {
		optical, err := c.cameraFromCommon.ApplyPoint(target)
		if err != nil {
			t.Fatal(err)
		}
		u, v, err := c.intrinsics.Project(optical)
		if err != nil {
			t.Fatal(err)
		}
		if noisePx != nil {
			u += noisePx[i][0]
			v += noisePx[i][1]
		}
		opticalRay, err := c.intrinsics.Ray(u, v)
		if err != nil {
			t.Fatal(err)
		}
		ray, err := triangulate.NewRay(c.id, c.commonFromCamera, opticalRay)
		if err != nil {
			t.Fatal(err)
		}
		rays[i] = ray
	}
	return rays
}
