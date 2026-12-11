package tools

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"unicode/utf8"
)

// Decode performs exact-key/duplicate/required/type validation, followed by typed
// DisallowUnknownFields decoding. Requests never decode into map[string]any.
func decode[T any](data []byte, schema Schema) (T, error) {
	var value T
	if len(data) > MaxPayloadBytes {
		return value, schemaError(fmt.Sprintf("payload exceeds %d bytes", MaxPayloadBytes))
	}
	if !utf8.Valid(data) {
		return value, schemaError("JSON contains invalid UTF-8")
	}
	shape := json.NewDecoder(bytes.NewReader(data))
	if err := walkJSON(shape, schema, "request"); err != nil {
		return value, schemaError("JSON " + err.Error() + "; allowed fields for tool: " + propertyNames(schema))
	}
	if _, err := shape.Token(); !errors.Is(err, io.EOF) {
		return value, schemaError("JSON contains trailing data")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		return value, schemaError("JSON typed request decoding failed; allowed fields for tool: " + propertyNames(schema))
	}
	return value, nil
}
func walkJSON(decoder *json.Decoder, schema Schema, path string) error {
	if schema.Type == "" {
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			return fmt.Errorf("%s expected JSON value", path)
		}
		return nil
	}
	token, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("%s malformed JSON; expected %s", path, schema.Type)
	}
	switch schema.Type {
	case "object":
		if token != json.Delim('{') {
			return fmt.Errorf("%s expected object", path)
		}
		seen := make(map[string]bool)
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return fmt.Errorf("%s malformed JSON; expected %s", path, schema.Type)
			}
			key, ok := keyToken.(string)
			if !ok {
				return fmt.Errorf("%s expected property name", path)
			}
			child := path + "." + diagnosticField(key)
			if seen[key] {
				return fmt.Errorf("%s duplicate field", child)
			}
			seen[key] = true
			property, exists := schema.Properties[key]
			if !exists && !schema.AdditionalProperties {
				if path == "request" {
					return fmt.Errorf("%s unknown field", child)
				}
				return fmt.Errorf("%s unknown field; allowed fields: %s", child, propertyNames(schema))
			}
			if err := walkJSON(decoder, property, child); err != nil {
				return err
			}
		}
		if _, err := decoder.Token(); err != nil {
			return fmt.Errorf("%s malformed JSON; expected %s", path, schema.Type)
		}
		for _, key := range schema.Required {
			if !seen[key] {
				return fmt.Errorf("%s.%s required field missing; expected %s", path, key, expectedType(schema.Properties[key]))
			}
		}
	case "array":
		if token != json.Delim('[') {
			return fmt.Errorf("%s expected array", path)
		}
		count := 0
		for decoder.More() {
			if schema.MaxItems > 0 && count >= schema.MaxItems {
				return fmt.Errorf("%s has more than %d observations", path, schema.MaxItems)
			}
			if err := walkJSON(decoder, *schema.Items, fmt.Sprintf("%s[%d]", path, count)); err != nil {
				return err
			}
			count++
		}
		if _, err := decoder.Token(); err != nil {
			return fmt.Errorf("%s malformed JSON; expected %s", path, schema.Type)
		}
		if count < schema.MinItems {
			return fmt.Errorf("%s has %d observations, minimum %d", path, count, schema.MinItems)
		}
	case "string":
		value, ok := token.(string)
		if !ok {
			return fmt.Errorf("%s expected string", path)
		}
		if utf8.RuneCountInString(value) < schema.MinLength {
			return fmt.Errorf("%s expected non-empty string", path)
		}
	case "number":
		value, ok := token.(float64)
		if !ok || math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("%s expected finite number", path)
		}
	}
	return nil
}

// Observation is an LLM-supplied camera identifier and pixel coordinate.
type Observation struct {
	CaptureID string  `json:"capture_id,omitempty"`
	CameraID  string  `json:"camera_id"`
	UPx       float64 `json:"u_px"`
	VPx       float64 `json:"v_px"`
}

// TriangulateRequest contains semantic observations and an optional output frame.
type TriangulateRequest struct {
	Observations []Observation `json:"observations"`
	OutputFrame  string        `json:"output_frame,omitempty"`
}

// MoveRequest contains only semantic position, preset, offset, and yaw boundary units.
type MoveRequest struct {
	TargetPoint       PointData `json:"target_point"`
	OrientationPreset string    `json:"orientation_preset"`
	ZOffsetM          float64   `json:"z_offset_m"`
	YawAdjustDeg      float64   `json:"yaw_adjust_deg"`
}
type envelope struct {
	Tool      string          `json:"tool"`
	Arguments json.RawMessage `json:"arguments"`
}
