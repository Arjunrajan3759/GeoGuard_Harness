package camera_test

import (
	"encoding/json"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/camera"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

func TestDistortionRoundTripAndZeroParity(t *testing.T) {
	t.Parallel()
	c, err := camera.NewIntrinsics("cam", 640, 480, 500, 515, 320, 240)
	if err != nil {
		t.Fatal(err)
	}
	zero, err := c.WithDistortion(camera.Distortion{})
	if err != nil {
		t.Fatal(err)
	}
	// #nosec G404 -- Explicit seeded property cases, not security randomness.
	rng := rand.New(rand.NewPCG(11, 12))
	for i := 0; i < 1000; i++ {
		x, y := rng.Float64()*.8-.4, rng.Float64()*.5-.25
		p, err := geom.NewPoint("cam", x, y, 1)
		if err != nil {
			t.Fatal(err)
		}
		u, v, err := c.Project(p)
		if err != nil {
			t.Fatal(err)
		}
		zu, zv, err := zero.Project(p)
		if err != nil || u != zu || v != zv {
			t.Fatal("zero projection changed bits")
		}
		a, err := c.Ray(u, v)
		if err != nil {
			t.Fatal(err)
		}
		b, err := zero.Ray(u, v)
		if err != nil || a != b {
			t.Fatal("zero ray changed bits")
		}
		d, err := camera.NewDistortion(.15*(rng.Float64()-.5), .04*(rng.Float64()-.5), .01*(rng.Float64()-.5), .004*(rng.Float64()-.5), .004*(rng.Float64()-.5))
		if err != nil {
			t.Fatal(err)
		}
		distorted, err := c.WithDistortion(d)
		if err != nil {
			t.Fatal(err)
		}
		u, v, err = distorted.Project(p)
		if err != nil {
			t.Fatal(err)
		}
		ray, err := distorted.Ray(u, v)
		if err != nil {
			t.Fatal(err)
		}
		if !testutil.AlmostEqual(ray.Vector().Norm(), 1, 1e-12) {
			t.Fatal("distorted ray norm")
		}
		if distorted.Distortion().Coefficients() != d.Coefficients() {
			t.Fatal("coefficient copy changed")
		}
		ix, iy, err := distorted.Undistort(u, v)
		if err != nil {
			t.Fatal(err)
		}
		if !testutil.AlmostEqual(ix*500, x*500, 1e-6) || !testutil.AlmostEqual(iy*515, y*515, 1e-6) {
			t.Fatal("round trip")
		}
	}
}
func TestOpenCVGolden(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../../testdata/golden/distortion.json")
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Cases []struct {
			Coefficients [5]float64 `json:"coefficients"`
			Pixel        [2]float64 `json:"pixel"`
			Ideal        [2]float64 `json:"ideal"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Cases) < 1000 {
		t.Fatal("too few vectors")
	}
	c, err := camera.NewIntrinsics("cam", 640, 480, 500, 515, 320, 240)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range data.Cases {
		q := v.Coefficients
		d, err := camera.NewDistortion(q[0], q[1], q[2], q[3], q[4])
		if err != nil {
			t.Fatal(err)
		}
		model, err := c.WithDistortion(d)
		if err != nil {
			t.Fatal(err)
		}
		x, y, err := model.Undistort(v.Pixel[0], v.Pixel[1])
		if err != nil {
			t.Fatal(err)
		}
		if !testutil.AlmostEqual(x*500, v.Ideal[0]*500, 1e-6) || !testutil.AlmostEqual(y*515, v.Ideal[1]*515, 1e-6) {
			t.Fatal("OpenCV parity")
		}
	}
}
func TestDistortionInvalid(t *testing.T) {
	t.Parallel()
	for _, q := range [][5]float64{{math.NaN(), 0, 0, 0, 0}, {2, 0, 0, 0, 0}, {0, 0, 0, .2, 0}} {
		if _, err := camera.NewDistortion(q[0], q[1], q[2], q[3], q[4]); err == nil {
			t.Fatal("invalid accepted")
		}
	}
	c, err := camera.NewIntrinsics("cam", 640, 480, 100, 100, 320, 240)
	if err != nil {
		t.Fatal(err)
	}
	d, err := camera.NewDistortion(-1, 0, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	c, err = c.WithDistortion(d)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Undistort(630, 470); err == nil {
		t.Fatal("folded model accepted")
	} else if e, ok := gerr.As(err); !ok || e.Code != gerr.DistortionNonConvergence {
		t.Fatal(err)
	}
	if _, err := c.Ray(630, 470); err == nil {
		t.Fatal("folded ray accepted")
	}
	if _, _, err := c.Undistort(math.NaN(), 0); err == nil {
		t.Fatal("NaN accepted")
	}
	if _, err := (camera.Intrinsics{}).WithDistortion(d); err == nil {
		t.Fatal("zero intrinsics accepted")
	}
}

func TestUndistortBoundaries(t *testing.T) {
	t.Parallel()
	if _, _, err := (camera.Intrinsics{}).Undistort(0, 0); err == nil {
		t.Fatal("invalid intrinsics")
	}
	c, err := camera.NewIntrinsics("cam", 640, 480, 500, 515, 320, 240)
	if err != nil {
		t.Fatal(err)
	}
	x, y, err := c.Undistort(320, 240)
	if err != nil || x != 0 || y != 0 {
		t.Fatal("zero inverse")
	}
	if _, _, err := c.Undistort(-1, 0); err == nil {
		t.Fatal("raw bounds")
	}
	d, err := camera.NewDistortion(.1, 0, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	c, err = c.WithDistortion(d)
	if err != nil {
		t.Fatal(err)
	}
	point, err := geom.NewPoint("cam", 10, 10, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Project(point); err == nil {
		t.Fatal("distorted raw bounds")
	}
}
