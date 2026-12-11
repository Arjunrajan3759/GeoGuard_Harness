// Package gerr defines stable errors and result statuses shared by GeoGuard.
package gerr

import "errors"

// Code identifies a failure independently of its human-readable message.
type Code string

// Stable failure codes from SPECS.md section 8.
const (
	LLMTransportError        Code = "LLM_TRANSPORT_ERROR"
	LLMProtocolError         Code = "LLM_PROTOCOL_ERROR"
	LLMBudgetExceeded        Code = "LLM_BUDGET_EXCEEDED"
	LLMConfigurationError    Code = "LLM_CONFIGURATION_ERROR"
	UnknownCapture           Code = "UNKNOWN_CAPTURE"
	StaleCapture             Code = "STALE_CAPTURE"
	CaptureCameraMismatch    Code = "CAPTURE_CAMERA_MISMATCH"
	DistortionNonConvergence Code = "DISTORTION_NON_CONVERGENCE"
	InsufficientViews        Code = "INSUFFICIENT_VIEWS"
	UnknownCamera            Code = "UNKNOWN_CAMERA"
	UnknownFrame             Code = "UNKNOWN_FRAME"
	PixelOutOfBounds         Code = "PIXEL_OUT_OF_BOUNDS"
	NonFiniteInput           Code = "NON_FINITE_INPUT"
	IllConditionedRays       Code = "ILL_CONDITIONED_RAYS"
	LowTriangulationAngle    Code = "LOW_TRIANGULATION_ANGLE"
	HighReprojectionResidual Code = "HIGH_REPROJECTION_RESIDUAL"
	NegativeDepth            Code = "NEGATIVE_DEPTH"
	FrameMismatch            Code = "FRAME_MISMATCH"
	NoTransformPath          Code = "NO_TRANSFORM_PATH"
	ConflictingTransform     Code = "CONFLICTING_TRANSFORM"
	UnknownOrientation       Code = "UNKNOWN_ORIENTATION"
	WorkspaceViolation       Code = "WORKSPACE_VIOLATION"
	SchemaValidationError    Code = "SCHEMA_VALIDATION_ERROR"
	ConfigError              Code = "CONFIG_ERROR"
	InternalError            Code = "INTERNAL_ERROR"
)

// Error carries a stable code, an actionable message, and optional diagnostics.
// Details is the explicit diagnostic-map exception to the kernel's typed API rule.
type Error struct {
	Code    Code
	Message string
	Details map[string]any
}

// Error implements error without changing the stable code.
func (e *Error) Error() string { return string(e.Code) + ": " + e.Message }

// As extracts a structured error through wrapping; ok is false otherwise.
func As(err error) (structured *Error, ok bool) {
	ok = errors.As(err, &structured)
	return structured, ok
}

// Status is the outcome of a tool call; the zero value is invalid.
type Status string

// Tool result statuses.
const (
	StatusOK       Status = "ok"
	StatusError    Status = "error"
	StatusRejected Status = "rejected"
)
