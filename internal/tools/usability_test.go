package tools

import (
	"context"
	"encoding/json"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"strings"
	"testing"
)

const validTriangulate = `{"observations":[{"camera_id":"head_cam","u_px":320,"v_px":240},{"camera_id":"side_cam","u_px":320,"v_px":240}]}`

func TestActionableToolErrors(t *testing.T) {
	t.Parallel()
	d, _, _ := dispatcher(t)
	for _, tc := range []struct {
		name, tool, input, offending, expected string
		code                                   gerr.Code
		allowed                                []string
	}{
		{"extra preset", "triangulate_object", strings.TrimSuffix(validTriangulate, "}") + `,"orientation_preset":"top_down_grasp"}`, "orientation_preset", "", gerr.SchemaValidationError, []string{"observations", "output_frame"}},
		{"extra yaw", "triangulate_object", strings.TrimSuffix(validTriangulate, "}") + `,"yaw_adjust_deg":0}`, "yaw_adjust_deg", "", gerr.SchemaValidationError, []string{"observations", "output_frame"}},
		{"nested extra", "triangulate_object", strings.Replace(validTriangulate, `"u_px":320`, `"extra":1,"u_px":320`, 1), "extra", "", gerr.SchemaValidationError, []string{"camera_id", "capture_id", "u_px", "v_px"}},
		{"missing observations", "triangulate_object", `{}`, "observations", "array", gerr.SchemaValidationError, []string{"observations", "output_frame"}},
		{"wrong pixel type", "triangulate_object", strings.Replace(validTriangulate, `"u_px":320`, `"u_px":"private-do-not-echo"`, 1), "u_px", "number", gerr.SchemaValidationError, []string{"observations", "output_frame"}},
		{"missing point", "build_move_command", `{}`, "target_point", "object", gerr.SchemaValidationError, []string{"target_point", "orientation_preset", "z_offset_m", "yaw_adjust_deg"}},
		{"invented output frame", "triangulate_object", strings.TrimSuffix(validTriangulate, "}") + `,"output_frame":"frame_12345"}`, "frame_12345", "", gerr.UnknownFrame, []string{"head_optical", "robot_base", "side_optical"}},
		{"invented point frame", "build_move_command", strings.Replace(validMove, "robot_base", "frame_12345", 1), "frame_12345", "", gerr.UnknownFrame, []string{"head_optical", "robot_base", "side_optical"}},
		{"invented camera", "triangulate_object", strings.Replace(validTriangulate, "head_cam", "camera_12345", 1), "camera_12345", "", gerr.UnknownCamera, []string{"head_cam", "side_cam"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := d.Dispatch(context.Background(), tc.tool, []byte(tc.input))
			noCommandOnFailure(t, r)
			e := r.Failure()
			if e == nil || e.Code != tc.code {
				t.Fatal(e)
			}
			for _, text := range append(tc.allowed, tc.offending, tc.expected, "try") {
				if !strings.Contains(e.Message, text) {
					t.Fatalf("missing %q: %s", text, e.Message)
				}
			}
			if len(e.Message) > 512 || strings.Contains(e.Message, "private-do-not-echo") {
				t.Fatal("large/secret-bearing message", e.Message)
			}
		})
	}
}
func TestSchemaDescriptionsAndObjectClosure(t *testing.T) {
	t.Parallel()
	schemas, err := Schemas()
	if err != nil {
		t.Fatal(err)
	}
	var visit func(json.RawMessage)
	visit = func(data json.RawMessage) {
		t.Helper()
		var node struct {
			Type        string                     `json:"type"`
			Description string                     `json:"description"`
			Properties  map[string]json.RawMessage `json:"properties"`
			Items       json.RawMessage            `json:"items"`
			Additional  *bool                      `json:"additionalProperties"`
		}
		if err := json.Unmarshal(data, &node); err != nil {
			t.Fatal(err)
		}
		if node.Description == "" {
			t.Fatalf("missing description: %s", data)
		}
		if node.Type == "object" {
			if node.Additional == nil || *node.Additional {
				t.Fatal("object is not closed")
			}
		} else if node.Additional != nil {
			t.Fatal("additionalProperties on non-object")
		}
		for _, child := range node.Properties {
			visit(child)
		}
		if node.Items != nil {
			visit(node.Items)
		}
	}
	for name, data := range schemas {
		visit(data)
		var s struct {
			Description string `json:"description"`
		}
		if err := json.Unmarshal(data, &s); err != nil {
			t.Fatal(err)
		}
		for _, part := range []string{"list_capabilities", "triangulate_object", "build_move_command"} {
			if !strings.Contains(s.Description, part) {
				t.Fatal(name, "missing call order")
			}
		}
	}
}
func TestFailureMessagesDoNotEchoPayloads(t *testing.T) {
	t.Parallel()
	d, _, _ := dispatcher(t)
	secret := "private-credential-do-not-echo"
	for _, input := range []string{`{"extra":"` + secret + `"}`, strings.Replace(validMove, `"x_m":0.5`, `"x_m":"`+secret+`"`, 1), `{"observations":"` + strings.Repeat(secret, 1000) + `"}`, `{"` + strings.Repeat("X", 30000) + `":1}`} {
		r := d.Dispatch(context.Background(), "build_move_command", []byte(input))
		noCommandOnFailure(t, r)
		if r.Failure() == nil || len(r.Failure().Message) > 512 || strings.Contains(r.Failure().Message, secret) {
			t.Fatal("payload echoed")
		}
	}
}
