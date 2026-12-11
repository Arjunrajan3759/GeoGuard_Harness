package llmarm

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func FuzzModelNumericOutput(f *testing.F) {
	f.Add([]byte(`{"status":"rejected"}`))
	f.Add([]byte(`{"status":"ok","frame_id":"robot_base","position_m":[0.5,0,0.4],"quaternion":[1,0,0,0],"quaternion_order":"WXYZ"}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		out, err := numericOutcome(context.Background(), message{Content: string(data)})
		if err != nil && out.Success {
			t.Fatal("malformed output succeeded")
		}
	})
}
func FuzzTranscriptRedaction(f *testing.F) {
	f.Add([]byte(`{"echo":"fake-secret-DO-NOT-RECORD"}`))
	f.Add([]byte(`bad`))
	f.Fuzz(func(t *testing.T, data []byte) {
		safe := redactJSON(data, fakeKey, 0)
		if !json.Valid(safe) || bytes.Contains(safe, []byte(fakeKey)) {
			t.Fatal("invalid/unredacted transcript")
		}
	})
}
