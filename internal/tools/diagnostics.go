package tools

import (
	"fmt"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Only short identifiers are reflected. Arbitrary scalar values/bodies are not.
func diagnosticField(name string) string {
	if len(name) > 64 {
		return "<oversized-name>"
	}
	if !utf8.ValidString(name) {
		return "<invalid-name>"
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "<invalid-name>"
		}
	}
	if strings.HasPrefix(name, "sk-") || strings.HasPrefix(strings.ToLower(name), "bearer ") {
		return "<redacted-name>"
	}
	return name
}
func diagnosticName(name string) string { return fmt.Sprintf("%q", diagnosticField(name)) }
func listedNames(names []string) string {
	names = append([]string(nil), names...)
	sort.Strings(names)
	if len(names) == 0 {
		return "(none)"
	}
	var b strings.Builder
	for i, name := range names {
		safe := diagnosticField(name)
		if b.Len()+len(safe) > 240 {
			b.WriteString(", ... (see list_capabilities)")
			break
		}
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(safe)
	}
	return b.String()
}
func propertyNames(schema Schema) string {
	names := make([]string, 0, len(schema.Properties))
	for name := range schema.Properties {
		names = append(names, name)
	}
	return listedNames(names)
}
func expectedType(schema Schema) string {
	if schema.Type == "" {
		return "JSON value"
	}
	return schema.Type
}
func (d *Dispatcher) cameraNames() string {
	names := make([]string, 0, len(d.cameras))
	for name := range d.cameras {
		names = append(names, name)
	}
	return listedNames(names)
}
func (d *Dispatcher) frameFailure(err error, frame, name string, input []byte) Response {
	if e, ok := gerr.As(err); ok && e.Code == gerr.UnknownFrame {
		frames := d.graph.Frames()
		names := make([]string, len(frames))
		for i, f := range frames {
			names[i] = string(f)
		}
		err = &gerr.Error{Code: e.Code, Message: fmt.Sprintf("unknown frame %s; allowed frames: %s; try list_capabilities and an exact frame name", diagnosticName(frame), listedNames(names))}
	}
	return failed(err, name, input)
}
func shortMessage(message string) string {
	message = strings.ToValidUTF8(message, "?")
	if len(message) <= 340 {
		return message
	}
	end := 337
	for !utf8.ValidString(message[:end]) {
		end--
	}
	return message[:end] + "..."
}
