package tools

import (
	"context"
	"encoding/json"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"io"
	"os"
	"strings"
	"testing"
)

func TestDistortedCameraTriangulation(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../../configs/demo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(b), "    frame_id:", "    distortion: {k1: 0.08, k2: -0.01, k3: 0.001, p1: 0.002, p2: -0.001}\n    frame_id:")
	cfg, err := config.Load([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	logger, err := audit.New(io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	d, err := New(cfg, logger)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		truth, err := geom.NewPoint("robot_base", .4+float64(i)*.01, .04, .4)
		if err != nil {
			t.Fatal(err)
		}
		request := TriangulateRequest{}
		for _, id := range []string{"head_cam", "side_cam"} {
			c := cfg.Cameras()[id]
			optical, err := cfg.Graph().TransformPoint(c.Frame(), truth)
			if err != nil {
				t.Fatal(err)
			}
			u, v, err := c.Project(optical)
			if err != nil {
				t.Fatal(err)
			}
			request.Observations = append(request.Observations, Observation{CameraID: id, UPx: u, VPx: v})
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
			t.Fatal("distorted recovery")
		}
	}
}
