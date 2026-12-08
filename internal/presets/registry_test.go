package presets_test

import (
	"math"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/presets"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
)

func closeFloat(t *testing.T, a, b, tol float64) {
	t.Helper()
	if !testutil.AlmostEqual(a, b, tol) {
		t.Fatalf("got %.17g want %.17g", a, b)
	}
}
func TestConfiguredAxesAndBaseYaw(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../configs/demo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	configured := loaded.Presets()
	registry, err := presets.New(configured)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(registry.Names(), []string{"side_grasp_front", "top_down_grasp"}) {
		t.Fatal("names are not sorted")
	}
	names := registry.Names()
	names[0] = "changed"
	delete(configured, "top_down_grasp")
	for _, tc := range []struct {
		name string
		axis geom.Vec3
	}{{"top_down_grasp", geom.Vec3{0, 0, -1}}, {"side_grasp_front", geom.Vec3{0, -1, 0}}} {
		r, err := registry.Resolve(tc.name, 0)
		if err != nil {
			t.Fatal(err)
		}
		for i, v := range r.Rotate(geom.Vec3{0, 0, 1}) {
			closeFloat(t, v, tc.axis[i], 1e-9)
		}
	}
	for _, yawRad := range []float64{0, .3, -.7, math.Pi, 2 * math.Pi, math.MaxFloat64} {
		r, err := registry.Resolve("top_down_grasp", yawRad)
		if err != nil {
			t.Fatal(err)
		}
		for i, v := range r.Rotate(geom.Vec3{0, 0, 1}) {
			closeFloat(t, v, (geom.Vec3{0, 0, -1})[i], 1e-9)
		}
		angle := math.Remainder(yawRad, 2*math.Pi)
		heading := r.Rotate(geom.Vec3{1, 0, 0})
		closeFloat(t, heading[0], math.Cos(angle), 1e-9)
		closeFloat(t, heading[1], math.Sin(angle), 1e-9)
	}
	// General side orientation also gets base yaw, not yaw about its local tool axis.
	side, err := registry.Resolve("side_grasp_front", math.Pi/2)
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range side.Rotate(geom.Vec3{0, 0, 1}) {
		closeFloat(t, v, (geom.Vec3{1, 0, 0})[i], 1e-9)
	}
	_, err = registry.Resolve("missing", 0)
	e, ok := gerr.As(err)
	if !ok || e.Code != gerr.UnknownOrientation {
		t.Fatal(err)
	}
	for _, name := range []string{"missing", "side_grasp_front", "top_down_grasp", "try"} {
		if !strings.Contains(e.Message, name) {
			t.Fatalf("unknown-preset message missing %q", name)
		}
	}
}

func TestRegistryValidation(t *testing.T) {
	t.Parallel()
	for _, values := range []map[string]geom.Rotation{nil, {}, {" ": geom.Identity()}} {
		if _, err := presets.New(values); err == nil {
			t.Fatal("invalid presets accepted")
		}
	}
	registry, err := presets.New(map[string]geom.Rotation{"identity": geom.Identity()})
	if err != nil {
		t.Fatal(err)
	}
	for _, yaw := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		_, err := registry.Resolve("identity", yaw)
		e, ok := gerr.As(err)
		if !ok || e.Code != gerr.NonFiniteInput {
			t.Fatal("non-finite yaw accepted")
		}
	}
	if _, err := (presets.Registry{}).Resolve("identity", 0); err == nil {
		t.Fatal("zero registry resolved a preset")
	}
}
