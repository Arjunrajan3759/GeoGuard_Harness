package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/camera"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/captures"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/triangulate"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"
)

type captureClock struct{ now time.Time }

func (c *captureClock) Now() time.Time { return c.now }
func TestMovingCaptureExtrinsics(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../../configs/demo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(b)
	if err != nil {
		t.Fatal(err)
	}
	clock := &captureClock{time.Unix(100, 0)}
	registry, err := captures.New(32, time.Minute, clock)
	if err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	logger, err := audit.New(&log)
	if err != nil {
		t.Fatal(err)
	}
	d, err := NewWithCaptures(cfg, logger, registry)
	if err != nil {
		t.Fatal(err)
	}
	truth, err := geom.NewPoint("robot_base", .55, .08, .55)
	if err != nil {
		t.Fatal(err)
	}
	up, err := geom.NewDirection("robot_base", geom.Vec3{0, 0, 1})
	if err != nil {
		t.Fatal(err)
	}
	// #nosec G404 -- Explicit seeded moving-camera fixtures.
	rng := rand.New(rand.NewPCG(12, 13))
	for i := 0; i < 20; i++ {
		eye, err := geom.NewPoint("robot_base", .3+.4*rng.Float64(), -1+.3*rng.Float64(), .8+.3*rng.Float64())
		if err != nil {
			t.Fatal(err)
		}
		moving, err := camera.LookAt("side_optical", eye, truth, up)
		if err != nil {
			t.Fatal(err)
		}
		id := fmt.Sprintf("capture-%02d", i)
		if err := registry.Register(id, "side_cam", moving, clock.now.Add(-50*time.Millisecond), time.Second); err != nil {
			t.Fatal(err)
		}
		request := TriangulateRequest{OutputFrame: "robot_base"}
		var staticRays []triangulate.Ray
		for _, cameraID := range []string{"head_cam", "side_cam"} {
			calibration := cfg.Cameras()[cameraID]
			transform, err := cfg.Graph().Get("robot_base", calibration.Frame())
			if err != nil {
				t.Fatal(err)
			}
			actual := transform
			captureID := ""
			if cameraID == "side_cam" {
				actual = moving
				captureID = id
			}
			inverse, err := actual.Inverse()
			if err != nil {
				t.Fatal(err)
			}
			optical, err := inverse.ApplyPoint(truth)
			if err != nil {
				t.Fatal(err)
			}
			u, v, err := calibration.Project(optical)
			if err != nil {
				t.Fatal(err)
			}
			request.Observations = append(request.Observations, Observation{CameraID: cameraID, CaptureID: captureID, UPx: u, VPx: v})
			direction, err := calibration.Ray(u, v)
			if err != nil {
				t.Fatal(err)
			}
			ray, err := triangulate.NewRay(cameraID, transform, direction)
			if err != nil {
				t.Fatal(err)
			}
			staticRays = append(staticRays, ray)
		}
		input, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		response := d.TriangulateObject(context.Background(), input)
		if response.Status() != gerr.StatusOK {
			t.Fatal(response.Failure())
		}
		p := response.Point()
		if (geom.Vec3{p.XM, p.YM, p.ZM}).Sub(truth.CoordinatesM()).Norm() >= 1e-6 {
			t.Fatal("moving recovery")
		}
		fixed, err := triangulate.Intersect(staticRays)
		if err != nil {
			t.Fatal(err)
		}
		if fixed.Point().CoordinatesM().Sub(truth.CoordinatesM()).Norm() <= .01 {
			t.Fatal("fixed-extrinsic ablation is not wrong")
		}
	}
	lines := bytes.Split(bytes.TrimSpace(log.Bytes()), []byte{'\n'})
	if len(lines) != 20 {
		t.Fatal("audit count")
	}
	for _, line := range lines {
		var event audit.Record
		if err := json.Unmarshal(line, &event); err != nil {
			t.Fatal(err)
		}
		if len(event.Captures) != 1 || event.Captures[0].AgeMS != 50 || event.Captures[0].CaptureID == "" {
			t.Fatal("missing snapshot provenance")
		}
	}
	// Every capture selection failure must fail closed.
	static := []Observation{{CameraID: "head_cam", UPx: 320, VPx: 240}, {CameraID: "side_cam", UPx: 320, VPx: 240}}
	for _, tc := range []struct {
		id, camera string
		code       gerr.Code
	}{{"missing", "side_cam", gerr.UnknownCapture}, {"capture-00", "head_cam", gerr.CaptureCameraMismatch}} {
		request := TriangulateRequest{Observations: append([]Observation(nil), static...)}
		request.Observations[0].CameraID = tc.camera
		request.Observations[0].CaptureID = tc.id
		payload, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		response := d.TriangulateObject(context.Background(), payload)
		if response.Failure() == nil || response.Failure().Code != tc.code {
			t.Fatal(response.Failure())
		}
		noCommandOnFailure(t, response)
	}
	clock.now = clock.now.Add(2 * time.Second)
	static[1].CaptureID = "capture-00"
	payload, err := json.Marshal(TriangulateRequest{Observations: static})
	if err != nil {
		t.Fatal(err)
	}
	response := d.TriangulateObject(context.Background(), payload)
	if response.Failure() == nil || response.Failure().Code != gerr.StaleCapture {
		t.Fatal(response.Failure())
	}
	noCommandOnFailure(t, response)
	for _, name := range []string{"register_capture", "Register", "admin"} {
		response := d.Dispatch(context.Background(), name, []byte(`{}`))
		if response.Status() == gerr.StatusOK {
			t.Fatal("host registration exposed")
		}
		noCommandOnFailure(t, response)
	}
	capabilities, err := json.Marshal(d.ListCapabilities(context.Background()))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(capabilities), "register_capture") {
		t.Fatal("registration advertised")
	}
}
