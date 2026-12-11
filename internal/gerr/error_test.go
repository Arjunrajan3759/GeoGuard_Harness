package gerr_test

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

func TestCodesMatchSpecification(t *testing.T) {
	t.Parallel()
	codes := []gerr.Code{gerr.LLMTransportError, gerr.LLMProtocolError, gerr.LLMBudgetExceeded, gerr.LLMConfigurationError, gerr.UnknownCapture, gerr.StaleCapture, gerr.CaptureCameraMismatch, gerr.DistortionNonConvergence, gerr.InsufficientViews, gerr.UnknownCamera, gerr.UnknownFrame, gerr.PixelOutOfBounds, gerr.NonFiniteInput, gerr.IllConditionedRays, gerr.LowTriangulationAngle, gerr.HighReprojectionResidual, gerr.NegativeDepth, gerr.FrameMismatch, gerr.NoTransformPath, gerr.ConflictingTransform, gerr.UnknownOrientation, gerr.WorkspaceViolation, gerr.SchemaValidationError, gerr.ConfigError, gerr.InternalError}
	data, err := os.ReadFile("../../SPECS.md")
	if err != nil {
		t.Fatal(err)
	}
	section := strings.Split(strings.Split(string(data), "## 8. Error taxonomy")[1], "## 9.")[0]
	expected := regexp.MustCompile("`([A-Z][A-Z_]+)`").FindAllStringSubmatch(section, -1)
	if len(codes) != len(expected) {
		t.Fatalf("codes=%d specification=%d", len(codes), len(expected))
	}
	seen := make(map[string]bool)
	for _, code := range codes {
		if code == "" || seen[string(code)] {
			t.Fatalf("empty or duplicate code %q", code)
		}
		seen[string(code)] = true
	}
	for _, match := range expected {
		if !seen[match[1]] {
			t.Errorf("missing code %s", match[1])
		}
	}
}

func TestWrappedError(t *testing.T) {
	t.Parallel()
	original := &gerr.Error{Code: gerr.FrameMismatch, Message: "frame camera differs from base; try converting frames", Details: map[string]any{"source": "camera"}}
	wrapped := fmt.Errorf("operation: %w", original)
	var extracted *gerr.Error
	if !errors.As(wrapped, &extracted) || extracted != original {
		t.Fatal("errors.As lost structured error")
	}
	if extracted.Code != gerr.FrameMismatch || !strings.Contains(extracted.Error(), original.Message) {
		t.Fatal("code or message lost")
	}
	got, ok := gerr.As(wrapped)
	if !ok || got != original {
		t.Fatal("helper lost error")
	}
	for _, err := range []error{nil, errors.New("plain")} {
		if _, ok := gerr.As(err); ok {
			t.Fatal("unexpected structured error")
		}
	}
}
