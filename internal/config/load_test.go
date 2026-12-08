package config_test

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/camera"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
	"gopkg.in/yaml.v3"
)

func demo(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile("../../configs/demo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return data
}
func closeFloat(t *testing.T, a, b, tol float64) {
	t.Helper()
	if !testutil.AlmostEqual(a, b, tol) {
		t.Fatalf("got %.17g want %.17g tol %g", a, b, tol)
	}
}
func configurationError(t *testing.T, result *config.Config, err error, path string) {
	t.Helper()
	e, ok := gerr.As(err)
	if !ok || e.Code != gerr.ConfigError || result != nil {
		t.Fatalf("expected nil config and CONFIG_ERROR; got %v, %v", result, err)
	}
	if !strings.Contains(e.Message, path) || !strings.Contains(e.Message, "try") || e.Details["field_path"] != path {
		t.Fatalf("missing field path %q: %v", path, err)
	}
}

// patch edits a YAML node so tests can remove or replace precisely one nested field.
func patch(t *testing.T, data []byte, path, snippet string) []byte {
	t.Helper()
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	node := document.Content[0]
	parts := strings.Split(path, ".")
	for i, key := range parts {
		if node.Kind == yaml.SequenceNode {
			index := int(key[0] - '0')
			node = node.Content[index]
			continue
		}
		found := false
		for j := 0; j < len(node.Content); j += 2 {
			if node.Content[j].Value != key {
				continue
			}
			found = true
			if i == len(parts)-1 {
				if snippet == "DROP" {
					node.Content = append(node.Content[:j], node.Content[j+2:]...)
				} else {
					var value yaml.Node
					if err := yaml.Unmarshal([]byte(snippet), &value); err != nil {
						t.Fatal(err)
					}
					node.Content[j+1] = value.Content[0]
				}
				result, err := yaml.Marshal(&document)
				if err != nil {
					t.Fatal(err)
				}
				return result
			}
			node = node.Content[j+1]
			break
		}
		if !found {
			t.Fatalf("patch path %q missing", path)
		}
	}
	t.Fatalf("could not patch %q", path)
	return nil
}

func TestDemoConfigVisibilityAndData(t *testing.T) {
	t.Parallel()
	data := demo(t)
	if !strings.Contains(string(data), "DEMO ONLY") {
		t.Fatal("demo is not labeled")
	}
	loaded, err := config.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	workspace := loaded.Workspace()
	if workspace.FrameID != "robot_base" {
		t.Fatal("workspace frame lost")
	}
	centerM := geom.Vec3{(workspace.XM[0] + workspace.XM[1]) / 2, (workspace.YM[0] + workspace.YM[1]) / 2, (workspace.ZM[0] + workspace.ZM[1]) / 2}
	center, err := geom.NewPoint("robot_base", centerM[0], centerM[1], centerM[2])
	if err != nil {
		t.Fatal(err)
	}
	cameras := loaded.Cameras()
	if len(cameras) != 2 {
		t.Fatal("demo camera count")
	}
	for id, intrinsics := range cameras {
		optical, err := loaded.Graph().TransformPoint(intrinsics.Frame(), center)
		if err != nil {
			t.Fatal(err)
		}
		if optical.CoordinatesM()[2] <= 0 {
			t.Fatalf("%s sees target behind camera", id)
		}
		u, v, err := intrinsics.Project(optical)
		if err != nil {
			t.Fatal(err)
		}
		closeFloat(t, u, 320, 1e-6)
		closeFloat(t, v, 240, 1e-6)
		baseFromCamera, err := loaded.Graph().Get("robot_base", intrinsics.Frame())
		if err != nil {
			t.Fatal(err)
		}
		eyeM := baseFromCamera.TranslationM()
		eye, err := geom.NewPoint("robot_base", eyeM[0], eyeM[1], eyeM[2])
		if err != nil {
			t.Fatal(err)
		}
		upVector := geom.Vec3{0, 1, 0}
		if id == "side_cam" {
			upVector = geom.Vec3{0, 0, 1}
		}
		up, err := geom.NewDirection("robot_base", upVector)
		if err != nil {
			t.Fatal(err)
		}
		expected, err := camera.LookAt(intrinsics.Frame(), eye, center, up)
		if err != nil {
			t.Fatal(err)
		}
		closeFloat(t, baseFromCamera.Rotation().AngleTo(expected.Rotation()), 0, 1e-9)
	}
	for _, frame := range loaded.Graph().Frames() {
		if _, err := loaded.Graph().Get("robot_base", frame); err != nil {
			t.Fatal(err)
		}
	}
	thresholds := loaded.Thresholds()
	closeFloat(t, thresholds.MaxTriangulationResidualM, .015, 1e-12)
	closeFloat(t, thresholds.MinTriangulationAngleRad, 5*math.Pi/180, 1e-12)
	closeFloat(t, thresholds.MaxConditionNumber, 1e4, 1e-12)
	if loaded.BackendOrder() != geom.WXYZ {
		t.Fatal("backend order lost")
	}
	presets := loaded.Presets()
	if len(presets) != 2 {
		t.Fatal("presets lost")
	}
	closeFloat(t, presets["top_down_grasp"].Rotate(geom.Vec3{0, 0, 1})[2], -1, 1e-9)
	delete(cameras, "head_cam")
	delete(presets, "top_down_grasp")
	workspace.XM[0] = 100
	if len(loaded.Cameras()) != 2 || len(loaded.Presets()) != 2 || loaded.Workspace().XM[0] > 1 {
		t.Fatal("configuration accessors alias state")
	}
}

func TestExplicitXYZW(t *testing.T) {
	t.Parallel()
	data := patch(t, demo(t), "frames.0.quaternion.order", "XYZW")
	data = patch(t, data, "frames.0.quaternion.values", "[1,0,0,0]")
	data = patch(t, data, "backend.quaternion_order", "XYZW")
	loaded, err := config.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.BackendOrder() != geom.XYZW {
		t.Fatal("explicit XYZW lost")
	}
	rotation, err := loaded.Graph().Get("robot_base", "head_optical")
	if err != nil {
		t.Fatal(err)
	}
	closeFloat(t, rotation.Rotation().Rotate(geom.Vec3{0, 0, 1})[2], -1, 1e-9)
}
