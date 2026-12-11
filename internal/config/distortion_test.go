package config_test

import (
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"os"
	"strings"
	"testing"
)

func TestDistortionConfig(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../../configs/demo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		block string
		valid bool
	}{{"{k1: 0.1, k2: 0, k3: 0, p1: 0.001, p2: 0}", true}, {"{k1: 2}", false}, {"{p1: .nan}", false}, {"{p2: .2}", false}, {"{unknown: 1}", false}, {"{k1: null}", false}, {"null", false}, {"{k1: bad}", false}} {
		input := strings.Replace(string(b), "    frame_id: head_optical", "    distortion: "+tc.block+"\n    frame_id: head_optical", 1)
		cfg, err := config.Load([]byte(input))
		if tc.valid {
			if err != nil || cfg.Cameras()["head_cam"].Distortion().Coefficients()[0] != .1 {
				t.Fatal(err)
			}
		} else {
			e, ok := gerr.As(err)
			if !ok || e.Code != gerr.ConfigError || !strings.Contains(e.Message, "cameras[0].distortion") {
				t.Fatal(err)
			}
		}
	}
}
