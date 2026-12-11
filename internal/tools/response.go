package tools

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/backend"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// PointData is the semantic point returned at the tool boundary, in meters.
type PointData struct {
	XM      float64 `json:"x_m"`
	YM      float64 `json:"y_m"`
	ZM      float64 `json:"z_m"`
	FrameID string  `json:"frame_id"`
}

// Response extends the existing typed result foundation with read-only tool payloads.
// Private fields and serialization ensure failed/rejected responses omit commands.
type Response struct {
	captures                  []audit.CaptureUse
	result                    Result[backend.BackendCommand]
	point                     *PointData
	maxResidualM, minAngleDeg float64
	depthsM                   map[string]float64
	capabilities              *Capabilities
	gates                     []audit.GateOutcome
}

// Status returns ok/error/rejected; the zero response fails closed.
func (r Response) Status() gerr.Status { return r.result.Status() }

// Command returns a defensive copy only for successful move responses.
func (r Response) Command() *backend.BackendCommand { return r.result.Command() }

// Failure returns the structured diagnostic on an unsuccessful response.
func (r Response) Failure() *gerr.Error {
	if e := r.result.Failure(); e != nil {
		return e
	}
	if r.Status() != gerr.StatusOK {
		return &gerr.Error{Code: gerr.InternalError, Message: "uninitialized tool response; try a valid dispatcher call"}
	}
	return nil
}

// Point returns a copy of the successful triangulated point, or nil.
func (r Response) Point() *PointData {
	if r.Status() != gerr.StatusOK || r.point == nil {
		return nil
	}
	value := *r.point
	return &value
}

// MarshalJSON emits only successful payloads or actionable structured failures.
func (r Response) MarshalJSON() ([]byte, error) {
	if r.Status() != gerr.StatusOK {
		e := r.Failure()
		return json.Marshal(struct {
			Status    gerr.Status    `json:"status"`
			ErrorType gerr.Code      `json:"error_type"`
			Message   string         `json:"message"`
			Details   map[string]any `json:"details,omitempty"`
		}{r.Status(), e.Code, e.Message, e.Details})
	}
	type output struct {
		Status         gerr.Status             `json:"status"`
		BackendCommand *backend.BackendCommand `json:"backend_command,omitempty"`
		Point          *PointData              `json:"point,omitempty"`
		MaxResidualM   *float64                `json:"max_residual_m,omitempty"`
		MinAngleDeg    *float64                `json:"min_triangulation_angle_deg,omitempty"`
		DepthsM        map[string]float64      `json:"depths_m,omitempty"`
		Capabilities   *Capabilities           `json:"capabilities,omitempty"`
	}
	value := output{Status: r.Status(), BackendCommand: r.Command(), Point: r.point, Capabilities: r.capabilities}
	if r.point != nil {
		value.MaxResidualM = &r.maxResidualM
		value.MinAngleDeg = &r.minAngleDeg
		value.DepthsM = r.depthsM
	}
	return json.Marshal(value)
}
func failed(err error, name string, input []byte) Response {
	structured, ok := gerr.As(err)
	if !ok {
		structured = &gerr.Error{Code: gerr.InternalError, Message: fmt.Sprintf("%v; try correcting the request or service configuration", err)}
	}
	copied := *structured
	copied.Message = fmt.Sprintf("tool %q input %s: %s", name, preview(input, 256), structured.Message)
	if !strings.Contains(strings.ToLower(copied.Message), "try") {
		copied.Message += "; try a corrected request"
	}
	rejected := copied.Code == gerr.WorkspaceViolation || copied.Code == gerr.IllConditionedRays || copied.Code == gerr.LowTriangulationAngle || copied.Code == gerr.HighReprojectionResidual || copied.Code == gerr.NegativeDepth
	if rejected {
		return Response{result: Rejected[backend.BackendCommand](&copied)}
	}
	return Response{result: Failed[backend.BackendCommand](&copied)}
}
func schemaError(message string) error {
	return &gerr.Error{Code: gerr.SchemaValidationError, Message: message + "; try a request matching the advertised schema"}
}
func preview(input []byte, maxBytes int) string {
	if len(input) > maxBytes {
		return string(input[:maxBytes]) + "..."
	}
	return string(input)
}
