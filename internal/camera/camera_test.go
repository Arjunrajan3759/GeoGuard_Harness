package camera_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/camera"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/frames"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
)

func closeFloat(t *testing.T, a, b, tol float64) {
	t.Helper()
	if !testutil.AlmostEqual(a, b, tol) {
		t.Fatalf("got %.17g want %.17g tol %g", a, b, tol)
	}
}
func code(t *testing.T, err error, want gerr.Code) {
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
func intrinsics(t *testing.T) camera.Intrinsics {
	t.Helper()
	c, err := camera.NewIntrinsics("cam", 640, 480, 500, 510, 320, 240)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestProjectionRoundTrip(t *testing.T) {
	t.Parallel()
	c := intrinsics(t)
	width, height := c.ImageSizePx()
	if c.Frame() != "cam" || width != 640 || height != 480 {
		t.Fatal("intrinsics metadata lost")
	}
	fx, fy := c.FocalLengthsPx()
	cx, cy := c.PrincipalPointPx()
	closeFloat(t, fx, 500, 1e-12)
	closeFloat(t, fy, 510, 1e-12)
	principal, err := c.Ray(cx, cy)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range (geom.Vec3{0, 0, 1}) {
		closeFloat(t, principal.Vector()[i], want, 1e-12)
	}
	// #nosec G404 -- Explicit seeded PCG for reproducible camera geometry tests.
	rng := rand.New(rand.NewPCG(13, 14))
	for range 1000 {
		uPx, vPx := rng.Float64()*640, rng.Float64()*480
		ray, err := c.Ray(uPx, vPx)
		if err != nil {
			t.Fatal(err)
		}
		closeFloat(t, ray.Vector().Norm(), 1, 1e-12)
		if ray.Frame() != "cam" {
			t.Fatal("ray frame lost")
		}
		v := ray.Vector().Scale((.1 + 10*rng.Float64()) / ray.Vector()[2])
		u, vv, err := c.Project(point(t, "cam", v))
		if err != nil {
			t.Fatal(err)
		}
		closeFloat(t, u, uPx, 1e-6)
		closeFloat(t, vv, vPx, 1e-6)
	}
	// Hand-calculated optical convention independent of round-trip generation.
	u, v, err := c.Project(point(t, "cam", geom.Vec3{.2, .1, 1}))
	if err != nil {
		t.Fatal(err)
	}
	closeFloat(t, u, 420, 1e-6)
	closeFloat(t, v, 291, 1e-6)
}

func TestCameraFailures(t *testing.T) {
	t.Parallel()
	c := intrinsics(t)
	for _, pixel := range [][2]float64{{-1, 0}, {640, 0}, {0, 480}, {0, -1}, {math.Inf(1), 0}, {0, math.NaN()}} {
		_, err := c.Ray(pixel[0], pixel[1])
		want := gerr.PixelOutOfBounds
		if math.IsNaN(pixel[1]) || math.IsInf(pixel[0], 0) {
			want = gerr.NonFiniteInput
		}
		code(t, err, want)
	}
	for _, v := range []geom.Vec3{{0, 0, 0}, {0, 0, -1}} {
		_, _, err := c.Project(point(t, "cam", v))
		code(t, err, gerr.NegativeDepth)
	}
	_, _, err := c.Project(point(t, "other", geom.Vec3{0, 0, 1}))
	code(t, err, gerr.FrameMismatch)
	_, _, err = c.Project(point(t, "cam", geom.Vec3{10, 0, 1}))
	code(t, err, gerr.PixelOutOfBounds)
	_, _, err = c.Project(point(t, "cam", geom.Vec3{math.MaxFloat64, 0, 1e-300}))
	code(t, err, gerr.NonFiniteInput)
	_, err = (camera.Intrinsics{}).Ray(0, 0)
	code(t, err, gerr.SchemaValidationError)
	_, _, err = (camera.Intrinsics{}).Project(geom.Point{})
	code(t, err, gerr.SchemaValidationError)
	cases := []struct {
		frame          geom.FrameID
		w, h           int
		fx, fy, cx, cy float64
	}{
		{"", 640, 480, 500, 500, 320, 240}, {"cam", 0, 480, 500, 500, 320, 240}, {"cam", 640, -1, 500, 500, 320, 240},
		{"cam", 640, 480, -1, 500, 320, 240}, {"cam", 640, 480, 500, 0, 320, 240}, {"cam", 640, 480, 500, 500, math.NaN(), 240},
	}
	for _, tc := range cases {
		if _, err := camera.NewIntrinsics(tc.frame, tc.w, tc.h, tc.fx, tc.fy, tc.cx, tc.cy); err == nil {
			t.Fatal("invalid intrinsics accepted")
		}
	}
	tiny, err := camera.NewIntrinsics("cam", 640, 480, math.SmallestNonzeroFloat64, 1, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tiny.Ray(100, 0)
	code(t, err, gerr.NonFiniteInput)
}

func TestLookAtAndRayInFrame(t *testing.T) {
	t.Parallel()
	c := intrinsics(t)
	eye := point(t, "base", geom.Vec3{1, 2, 3})
	target := point(t, "base", geom.Vec3{1, 3, 3})
	up := direction(t, "base", geom.Vec3{0, 0, 1})
	transform, err := camera.LookAt("cam", eye, target, up)
	if err != nil {
		t.Fatal(err)
	}
	closeFloat(t, transform.Rotation().Matrix().Determinant(), 1, 1e-9)
	inverse, err := transform.Inverse()
	if err != nil {
		t.Fatal(err)
	}
	optical, err := inverse.ApplyPoint(target)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range (geom.Vec3{0, 0, 1}) {
		closeFloat(t, optical.CoordinatesM()[i], want, 1e-9)
	}
	graph := frames.New()
	if err := graph.Register(transform); err != nil {
		t.Fatal(err)
	}
	origin, ray, err := c.RayInFrame(graph, "base", 320, 240)
	if err != nil {
		t.Fatal(err)
	}
	if origin.Frame() != "base" || ray.Frame() != "base" {
		t.Fatal("world ray frame lost")
	}
	for i, want := range eye.CoordinatesM() {
		closeFloat(t, origin.CoordinatesM()[i], want, 1e-9)
	}
	for i, want := range (geom.Vec3{0, 1, 0}) {
		closeFloat(t, ray.Vector()[i], want, 1e-9)
	}
	_, _, err = c.RayInFrame(nil, "base", 320, 240)
	code(t, err, gerr.SchemaValidationError)
	_, _, err = c.RayInFrame(graph, "missing", 320, 240)
	code(t, err, gerr.UnknownFrame)
	_, _, err = c.RayInFrame(graph, "base", -1, 0)
	code(t, err, gerr.PixelOutOfBounds)
	for _, tc := range []struct {
		eye, target geom.Point
		up          geom.Direction
	}{
		{eye, eye, up}, {eye, target, direction(t, "base", geom.Vec3{0, 1, 0})},
		{eye, point(t, "other", geom.Vec3{}), up}, {eye, target, direction(t, "other", geom.Vec3{0, 0, 1})},
		{geom.Point{}, target, up}, {eye, target, geom.Direction{}},
	} {
		if _, err := camera.LookAt("cam", tc.eye, tc.target, tc.up); err == nil {
			t.Fatal("invalid LookAt accepted")
		}
	}
	if _, err := camera.LookAt("", eye, target, up); err == nil {
		t.Fatal("empty camera frame accepted")
	}
}
