package tools

import (
	"encoding/json"
	"testing"
)

// FuzzDecode targets strict decoding directly, independently of dispatcher gates.
func FuzzDecode(f *testing.F) {
	f.Add(uint8(0), []byte(validMove))
	f.Add(uint8(1), []byte(`{"observations":[{"camera_id":"head_cam","u_px":320,"v_px":240},{"camera_id":"side_cam","u_px":320,"v_px":240}]}`))
	f.Add(uint8(2), []byte(`{}`))
	f.Add(uint8(0), []byte(`{"target_point":null}`))
	f.Add(uint8(2), []byte(`{"x":1,"x":2}`))
	f.Add(uint8(2), []byte("{} {}"))
	schemas := requestSchemas()
	f.Fuzz(func(t *testing.T, kind uint8, data []byte) {
		switch kind % 3 {
		case 0:
			value, err := decode[MoveRequest](data, schemas["build_move_command"])
			if err == nil {
				assertDecodeRoundTrip(t, value, schemas["build_move_command"])
			}
		case 1:
			value, err := decode[TriangulateRequest](data, schemas["triangulate_object"])
			if err == nil {
				if len(value.Observations) < 2 || len(value.Observations) > 16 {
					t.Fatal("observation limit bypass")
				}
				assertDecodeRoundTrip(t, value, schemas["triangulate_object"])
			}
		case 2:
			_, err := decode[struct{}](data, schemas["list_capabilities"])
			if err == nil && !json.Valid(data) {
				t.Fatal("invalid JSON accepted")
			}
		}
	})
}
func assertDecodeRoundTrip[T any](t *testing.T, value T, schema Schema) {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decode[T](encoded, schema); err != nil {
		t.Fatalf("accepted value fails typed round-trip: %v", err)
	}
}
