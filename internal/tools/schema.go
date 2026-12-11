package tools

import "encoding/json"

// MaxPayloadBytes is the strict complete-request byte limit, including envelopes.
const MaxPayloadBytes = 64 * 1024

// Schema is the self-contained JSON Schema subset used by all semantic requests.
// It contains no raw quaternion, matrix, or transform input properties.
type Schema struct {
	Dialect              string            `json:"$schema,omitempty"`
	Type                 string            `json:"type,omitempty"`
	Properties           map[string]Schema `json:"properties,omitempty"`
	Required             []string          `json:"required,omitempty"`
	AdditionalProperties bool              `json:"additionalProperties"`
	Items                *Schema           `json:"items,omitempty"`
	MinItems             int               `json:"minItems,omitempty"`
	MaxItems             int               `json:"maxItems,omitempty"`
	MinLength            int               `json:"minLength,omitempty"`
}

func object(properties map[string]Schema, required ...string) Schema {
	return Schema{Type: "object", Properties: properties, Required: required}
}
func stringSchema() Schema { return Schema{Type: "string", MinLength: 1} }
func numberSchema() Schema { return Schema{Type: "number"} }
func requestSchemas() map[string]Schema {
	observation := object(map[string]Schema{"capture_id": stringSchema(), "camera_id": stringSchema(), "u_px": numberSchema(), "v_px": numberSchema()}, "camera_id", "u_px", "v_px")
	point := object(map[string]Schema{"x_m": numberSchema(), "y_m": numberSchema(), "z_m": numberSchema(), "frame_id": stringSchema()}, "x_m", "y_m", "z_m", "frame_id")
	schemas := map[string]Schema{
		"triangulate_object": object(map[string]Schema{"observations": {Type: "array", Items: &observation, MinItems: 2, MaxItems: 16}, "output_frame": stringSchema()}, "observations"),
		"build_move_command": object(map[string]Schema{"target_point": point, "orientation_preset": stringSchema(), "z_offset_m": numberSchema(), "yaw_adjust_deg": numberSchema()}, "target_point", "orientation_preset", "z_offset_m", "yaw_adjust_deg"),
		"list_capabilities":  object(map[string]Schema{}),
	}
	for name, schema := range schemas {
		schema.Dialect = "https://json-schema.org/draft/2020-12/schema"
		schemas[name] = schema
	}
	return schemas
}

// Schemas returns independent complete schema documents keyed by tool name.
func Schemas() (map[string]json.RawMessage, error) {
	result := make(map[string]json.RawMessage)
	for name, schema := range requestSchemas() {
		data, err := json.Marshal(schema)
		if err != nil {
			return nil, err
		}
		result[name] = data
	}
	return result, nil
}
