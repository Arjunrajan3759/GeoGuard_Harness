package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

func dispatcher(t testing.TB) (*Dispatcher, *bytes.Buffer, *config.Config) {
	t.Helper()
	data, err := os.ReadFile("../../configs/demo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	logger, err := audit.New(&log)
	if err != nil {
		t.Fatal(err)
	}
	d, err := New(cfg, logger)
	if err != nil {
		t.Fatal(err)
	}
	return d, &log, cfg
}
func noCommandOnFailure(t testing.TB, response Response) {
	t.Helper()
	data, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	if response.Status() != gerr.StatusOK && (response.Command() != nil || bytes.Contains(data, []byte(`"backend_command"`))) {
		t.Fatalf("command on failure: %s", data)
	}
	if response.Status() != gerr.StatusOK {
		e := response.Failure()
		if e == nil || !regexp.MustCompile(`(?i)try`).MatchString(e.Message) {
			t.Fatalf("non-actionable error: %s", data)
		}
	}
}

const validMove = `{"target_point":{"x_m":0.5,"y_m":0,"z_m":0.4,"frame_id":"robot_base"},"orientation_preset":"top_down_grasp","z_offset_m":0.05,"yaw_adjust_deg":0}`

func TestStrictDecodingAndFailureSafety(t *testing.T) {
	t.Parallel()
	d, log, _ := dispatcher(t)
	cases := []struct{ name, tool, input, offending string }{
		{"unknown field", "build_move_command", strings.Replace(validMove, `"yaw_adjust_deg":0`, `"unknown":0`, 1), "unknown"},
		{"case mismatch", "build_move_command", strings.Replace(validMove, "x_m", "X_M", 1), "X_M"},
		{"duplicate", "build_move_command", strings.Replace(validMove, `"yaw_adjust_deg":0`, `"yaw_adjust_deg":0,"yaw_adjust_deg":1`, 1), "yaw_adjust_deg"},
		{"trailing", "build_move_command", validMove + ` {}`, "JSON"},
		{"missing", "build_move_command", `{}`, "target_point"},
		{"null", "build_move_command", `null`, "object"},
		{"string number", "build_move_command", strings.Replace(validMove, `"x_m":0.5`, `"x_m":"NaN"`, 1), "x_m"},
		{"nan literal", "build_move_command", strings.Replace(validMove, "0.5", "NaN", 1), "JSON"},
		{"infinity", "build_move_command", strings.Replace(validMove, "0.5", "1e999", 1), "JSON"},
		{"too few", "triangulate_object", `{"observations":[]}`, "observations"},
		{"too many", "triangulate_object", `{"observations":[` + strings.TrimSuffix(strings.Repeat(`{"camera_id":"head_cam","u_px":320,"v_px":240},`, 17), ",") + `]}`, "observations"},
		{"oversized", "list_capabilities", strings.Repeat(" ", MaxPayloadBytes+1), "65536"},
		{"unknown tool", "hallucinated", `{}`, "hallucinated"},
		{"unknown camera", "triangulate_object", `{"observations":[{"camera_id":"missing","u_px":320,"v_px":240},{"camera_id":"head_cam","u_px":320,"v_px":240}]}`, "missing"},
		{"pixel bounds", "triangulate_object", `{"observations":[{"camera_id":"head_cam","u_px":-1,"v_px":240},{"camera_id":"side_cam","u_px":320,"v_px":240}]}`, "-1"},
		{"unknown preset", "build_move_command", strings.Replace(validMove, "top_down_grasp", "not_a_preset", 1), "not_a_preset"},
		{"unsafe", "build_move_command", strings.Replace(validMove, `"x_m":0.5`, `"x_m":5`, 1), "5"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response := d.Dispatch(context.Background(), tc.tool, []byte(tc.input))
			if response.Status() == gerr.StatusOK {
				t.Fatal("invalid input accepted")
			}
			noCommandOnFailure(t, response)
			if !strings.Contains(response.Failure().Message, tc.offending) {
				t.Fatalf("offending value %q missing: %s", tc.offending, response.Failure().Message)
			}
		})
	}
	if got := bytes.Count(log.Bytes(), []byte{'\n'}); got != len(cases) {
		t.Fatalf("audit lines %d want %d", got, len(cases))
	}
}

func TestPanicCancellationAndAudit(t *testing.T) {
	t.Parallel()
	d, log, _ := dispatcher(t)
	d.handlers["list_capabilities"] = func(context.Context, []byte) Response { panic("injected boom") }
	response := d.ListCapabilities(context.Background())
	noCommandOnFailure(t, response)
	if response.Failure().Code != gerr.InternalError {
		t.Fatal("panic did not become INTERNAL_ERROR")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	response = d.BuildMoveCommand(ctx, []byte(validMove))
	noCommandOnFailure(t, response)
	if response.Status() == gerr.StatusOK {
		t.Fatal("cancelled context accepted")
	}
	lines := bytes.Split(bytes.TrimSpace(log.Bytes()), []byte{'\n'})
	if len(lines) != 2 {
		t.Fatal("panic/cancellation not each audited once")
	}
	for _, line := range lines {
		var record audit.Record
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatal(err)
		}
		if record.Tool == "" || record.Status == "" || record.ErrorType == "" || record.DurationMS < 0 || record.Timestamp.IsZero() {
			t.Fatal("incomplete audit record")
		}
	}
}
