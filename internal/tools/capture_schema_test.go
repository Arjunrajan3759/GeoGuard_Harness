package tools

import (
	"context"
	"fmt"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/captures"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"testing"
	"time"
)

func TestCaptureSchemaAndStaticFallback(t *testing.T) {
	t.Parallel()
	schema := requestSchemas()["triangulate_object"]
	base := `{"observations":[{"camera_id":"head_cam","u_px":320,"v_px":240%s},{"camera_id":"side_cam","u_px":320,"v_px":240}]}`
	for _, value := range []string{``, `,"capture_id":"snapshot"`} {
		if _, err := decode[TriangulateRequest]([]byte(fmt.Sprintf(base, value)), schema); err != nil {
			t.Fatal(err)
		}
	}
	for _, value := range []string{`null`, `3`, `false`, `{}`, `""`} {
		if _, err := decode[TriangulateRequest]([]byte(fmt.Sprintf(base, `,"capture_id":`+value)), schema); err == nil {
			t.Fatal("invalid capture selector")
		}
	}
	d, _, _ := dispatcher(t)
	response := d.TriangulateObject(context.Background(), []byte(fmt.Sprintf(base, `,"capture_id":"unknown"`)))
	if response.Failure() == nil || response.Failure().Code != gerr.UnknownCapture {
		t.Fatal(response.Failure())
	}
	noCommandOnFailure(t, response)
	if _, err := NewWithCaptures(nil, nil, nil); err == nil {
		t.Fatal("nil registry")
	}
	registry, err := captures.New(1, time.Second, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewWithCaptures(nil, nil, registry); err == nil {
		t.Fatal("nil config")
	}
}
