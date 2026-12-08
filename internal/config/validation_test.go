package config_test

import (
	"strings"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
)

func TestStrictConfigurationFields(t *testing.T) {
	t.Parallel()
	base := demo(t)
	cases := []struct{ path, value, field string }{
		{"frames", "[]", "frames"}, {"cameras", "null", "cameras"}, {"workspace", "null", "workspace"}, {"thresholds", "null", "thresholds"}, {"presets", "[]", "presets"}, {"backend", "null", "backend"},
		{"frames.0.target", "''", "frames[0].target"}, {"frames.0.source", "''", "frames[0].source"},
		{"frames.0.translation_m", "[0,0]", "frames[0].translation_m"}, {"frames.0.translation_m", "[null,0,1]", "frames[0].translation_m[0]"}, {"frames.0.translation_m", "[.inf,0,1]", "frames[0].translation_m[0]"},
		{"frames.0.quaternion", "null", "frames[0].quaternion"}, {"frames.0.quaternion.order", "DROP", "frames[0].quaternion.order"}, {"frames.0.quaternion.order", "BAD", "frames[0].quaternion.order"},
		{"frames.0.quaternion.values", "[0,0,0,0]", "frames[0].quaternion.values"}, {"frames.0.quaternion.values", "[null,1,0,0]", "frames[0].quaternion.values[0]"},
		{"frames.0.quaternion.values", "[.nan,1,0,0]", "frames[0].quaternion.values[0]"},
		{"frames.0.target", "island", "frames[0]"}, {"frames.1.source", "head_optical", "frames[1]"},
		{"cameras.0.id", "''", "cameras[0].id"}, {"cameras.1.id", "head_cam", "cameras[1].id"}, {"cameras.0.frame_id", "missing", "cameras[0].frame_id"},
		{"cameras.0.intrinsics", "DROP", "cameras[0].intrinsics"}, {"cameras.0.intrinsics.width_px", "null", "cameras[0].intrinsics.width_px"},
		{"cameras.0.intrinsics.width_px", "0", "cameras[0].intrinsics.width_px"}, {"cameras.0.intrinsics.height_px", "-1", "cameras[0].intrinsics.height_px"},
		{"cameras.0.intrinsics.fx_px", "-1", "cameras[0].intrinsics.fx_px"}, {"cameras.0.intrinsics.fy_px", "0", "cameras[0].intrinsics.fy_px"},
		{"cameras.0.intrinsics.fx_px", "DROP", "cameras[0].intrinsics.fx_px"}, {"cameras.0.intrinsics.cy_px", ".inf", "cameras[0].intrinsics.cy_px"},
		{"cameras.0.intrinsics.width_px", "1.5", "cameras[0].intrinsics.width_px"}, {"cameras.0.intrinsics.fx_px", "'500'", "cameras[0].intrinsics.fx_px"},
		{"workspace.frame_id", "camera", "workspace.frame_id"}, {"workspace.x_m", "[1,0]", "workspace.x_m"}, {"workspace.y_m", "[null,1]", "workspace.y_m[0]"},
		{"thresholds.max_triangulation_residual_m", "0", "thresholds.max_triangulation_residual_m"},
		{"thresholds.min_triangulation_angle_deg", "180", "thresholds.min_triangulation_angle_deg"}, {"thresholds.max_condition_number", "0.5", "thresholds.max_condition_number"},
		{"thresholds.max_condition_number", "DROP", "thresholds.max_condition_number"},
		{"presets.0.name", "''", "presets[0].name"}, {"presets.1.name", "top_down_grasp", "presets[1].name"}, {"presets.0.roll_deg", "DROP", "presets[0].roll_deg"}, {"presets.0.yaw_deg", ".nan", "presets[0].yaw_deg"},
		{"backend.quaternion_order", "DROP", "backend.quaternion_order"}, {"backend.quaternion_order", "BAD", "backend.quaternion_order"},
	}
	for _, tc := range cases {
		t.Run(tc.path+"="+tc.value, func(t *testing.T) {
			t.Parallel()
			result, err := config.Load(patch(t, base, tc.path, tc.value))
			configurationError(t, result, err, tc.field)
		})
	}
}

func TestMalformedDocuments(t *testing.T) {
	t.Parallel()
	base := demo(t)
	cases := []struct {
		name string
		data []byte
		path string
	}{
		{"empty", nil, "config"}, {"sequence", []byte("[]"), "config"}, {"syntax", []byte("{["), "config"},
		{"oversized", []byte(strings.Repeat(" ", 1<<20+1)), "config"},
		{"trailing", append(append([]byte{}, base...), []byte("---\n{}\n")...), "config"},
		{"unknown root", append(append([]byte{}, base...), []byte("mystery: 1\n")...), "mystery"},
		{"unknown nested", []byte(strings.Replace(string(base), "fx_px: 500", "mystery: 500", 1)), "cameras[0].intrinsics.mystery"},
		{"duplicate key", []byte(strings.Replace(string(base), "fx_px: 500", "fx_px: 500, fx_px: 600", 1)), "cameras[0].intrinsics.fx_px"},
		{"alias", []byte("frames: &x []\ncameras: *x\n"), "cameras"},
		{"custom tag", []byte("frames: !custom []\n"), "frames"},
		{"wrong string type", []byte(strings.Replace(string(base), "id: head_cam", "id: true", 1)), "cameras[0].id"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			result, err := config.Load(tc.data)
			configurationError(t, result, err, tc.path)
		})
	}
}
