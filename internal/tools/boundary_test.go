package tools

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/backend"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

type failedAudit struct {
	panicOnWrite bool
	attempts     int
}

func (w *failedAudit) Write([]byte) (int, error) {
	w.attempts++
	if w.panicOnWrite {
		panic("audit injected panic")
	}
	return 0, errors.New("audit injected error")
}
func TestAuditFailureAndLateCancellationDiscardCommands(t *testing.T) {
	t.Parallel()
	for _, panicOnWrite := range []bool{false, true} {
		d, _, _ := dispatcher(t)
		writer := &failedAudit{panicOnWrite: panicOnWrite}
		logger, err := audit.New(writer)
		if err != nil {
			t.Fatal(err)
		}
		d.logger = logger
		response := d.BuildMoveCommand(context.Background(), []byte(validMove))
		noCommandOnFailure(t, response)
		if response.Failure().Code != gerr.InternalError || writer.attempts != 1 {
			t.Fatal("audit failure not fail-closed/single-attempt")
		}
	}
	d, _, _ := dispatcher(t)
	original := d.handlers["build_move_command"]
	ctx, cancel := context.WithCancel(context.Background())
	d.handlers["build_move_command"] = func(ctx context.Context, input []byte) Response {
		response := original(ctx, input)
		cancel()
		return response
	}
	response := d.BuildMoveCommand(ctx, []byte(validMove))
	noCommandOnFailure(t, response)
	if response.Status() == gerr.StatusOK {
		t.Fatal("late cancellation released command")
	}
	d.handlers["build_move_command"] = func(context.Context, []byte) Response { return Response{result: OK(&backend.BackendCommand{})} }
	response = d.BuildMoveCommand(context.Background(), []byte(validMove))
	noCommandOnFailure(t, response)
	if response.Failure().Code != gerr.InternalError {
		t.Fatal("unserializable backend command escaped")
	}
}
func TestEnvelopesInitializationAndMalformedShapes(t *testing.T) {
	t.Parallel()
	d, _, cfg := dispatcher(t)
	logger, err := audit.New(io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []*config.Config{nil, {}} {
		if _, err := New(bad, logger); err == nil {
			t.Fatal("uninitialized config accepted")
		}
	}
	if _, err := New(cfg, nil); err == nil {
		t.Fatal("nil audit accepted")
	}
	for _, input := range []string{`{}`, `{"tool":"list_capabilities","arguments":{},"extra":1}`, `{"tool":"list_capabilities","arguments":{}} {}`, `{"tool":"list_capabilities","arguments":null}`, `{"tool":"list_capabilities","arguments":[]}`} {
		response := d.DispatchEnvelope(context.Background(), []byte(input))
		noCommandOnFailure(t, response)
		if response.Status() == gerr.StatusOK {
			t.Fatal("malformed envelope accepted")
		}
	}
	noCommandOnFailure(t, (*Dispatcher)(nil).Dispatch(context.Background(), "test", nil))
	//lint:ignore SA1012 Intentionally testing nil-context rejection at the dispatcher boundary.
	noCommandOnFailure(t, d.Dispatch(nil, "list_capabilities", []byte(`{}`))) //nolint:staticcheck // Negative test of the nil-context guard.
	noCommandOnFailure(t, d.Reject(context.Background(), nil, errors.New("transport error")))
	for _, input := range []string{
		strings.Replace(validMove, `"target_point":{`, `"target_point":null,"ignored":{`, 1),
		strings.Replace(validMove, `"z_offset_m":0.05`, `"z_offset_m":true`, 1),
		strings.Replace(validMove, `"orientation_preset":"top_down_grasp"`, `"orientation_preset":""`, 1),
		`{"observations":{}}`,
		`{"observations":[{"camera_id":"head_cam","u_px":320,"v_px":240},null]}`,
	} {
		name := "build_move_command"
		if strings.Contains(input, "observations") {
			name = "triangulate_object"
		}
		response := d.Dispatch(context.Background(), name, []byte(input))
		noCommandOnFailure(t, response)
		if response.Status() == gerr.StatusOK {
			t.Fatal("wrong shape accepted")
		}
	}
}
