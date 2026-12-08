package config_test

import (
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

func FuzzLoadConfig(f *testing.F) {
	f.Add(demo(f))
	f.Add([]byte("{}"))
	f.Add([]byte("frames: &x [*x]"))
	f.Add([]byte("---\n[]\n---\n{}"))
	f.Fuzz(func(t *testing.T, data []byte) {
		result, err := config.Load(data)
		if err != nil {
			e, ok := gerr.As(err)
			if !ok || e.Code != gerr.ConfigError || result != nil {
				t.Fatalf("invalid failure: %v", err)
			}
			return
		}
		if result == nil || result.Graph() == nil || len(result.Cameras()) == 0 {
			t.Fatal("successful config missing required calibration")
		}
		for _, frame := range result.Graph().Frames() {
			if _, err := result.Graph().Get("robot_base", frame); err != nil {
				t.Fatal(err)
			}
		}
	})
}
