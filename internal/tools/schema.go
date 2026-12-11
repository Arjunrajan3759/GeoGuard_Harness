package tools

import "encoding/json"

// MaxPayloadBytes is the strict complete-request byte limit, including envelopes.
const MaxPayloadBytes = 64 * 1024

// Schema is the self-contained JSON Schema subset used by all semantic requests.
// It contains no raw quaternion, matrix, or transform input properties.
type Schema struct {
	Dialect              string            `json:"$schema,omitempty"`
	Description          string            `json:"description,omitempty"`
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

// ToolDescriptions returns an independent catalog shared by schema exports and adapters.
func ToolDescriptions() map[string]string {
	const order = " Call order: list_capabilities -> triangulate_object -> build_move_command."
	return map[string]string{
		"list_capabilities":  "Discover configured camera IDs, frame IDs, orientation presets, bounds and tool schemas. Call first; use returned names exactly." + order,
		"triangulate_object": "Localize an object from 2-16 calibrated camera pixel observations. Use after discovery and before requesting a move. Supply only observations and optional output_frame; orientation_preset and yaw_adjust_deg belong to build_move_command." + order,
		"build_move_command": "Validate a move using the triangulated point, a configured orientation preset, meter offset and degree yaw. Use after successful localization; failed calls never return a command. This builds data only, without hardware actuation." + order,
	}
}
func described(s Schema, text string) Schema { s.Description = text; return s }
func requestSchemas() map[string]Schema {
	observation := described(object(map[string]Schema{
		"capture_id": described(stringSchema(), "Optional unitless host capture identifier. Omit unless the host supplied a per-capture snapshot; never invent one."),
		"camera_id":  described(stringSchema(), "Unitless calibrated camera identifier from list_capabilities; use an exact configured name."),
		"u_px":       described(numberSchema(), "Horizontal raw image coordinate in pixels, from the left edge; must be finite and within image bounds."),
		"v_px":       described(numberSchema(), "Vertical raw image coordinate in pixels, from the top edge; must be finite and within image bounds."),
	}, "camera_id", "u_px", "v_px"), "One calibrated camera observation with raw pixel coordinates and optional host capture ID.")
	point := described(object(map[string]Schema{
		"x_m":      described(numberSchema(), "X coordinate in meters in frame_id; copy the triangulated point."),
		"y_m":      described(numberSchema(), "Y coordinate in meters in frame_id; copy the triangulated point."),
		"z_m":      described(numberSchema(), "Z coordinate in meters in frame_id; copy the triangulated point."),
		"frame_id": described(stringSchema(), "Unitless coordinate frame identifier from list_capabilities; keep the frame returned by triangulate_object."),
	}, "x_m", "y_m", "z_m", "frame_id"), "Frame-tagged target position in meters, normally copied from successful triangulate_object output.")
	schemas := map[string]Schema{
		"triangulate_object": object(map[string]Schema{
			"observations": described(Schema{Type: "array", Items: &observation, MinItems: 2, MaxItems: 16}, "Two to sixteen views of the same physical target; coordinates are raw pixels in each named camera."),
			"output_frame": described(stringSchema(), "Optional unitless output frame identifier; omit unless needed. Defaults to robot_base. Valid values come from list_capabilities; never invent a frame."),
		}, "observations"),
		"build_move_command": object(map[string]Schema{
			"target_point":       point,
			"orientation_preset": described(stringSchema(), "Unitless orientation preset name from list_capabilities; supplied only to build_move_command, never triangulate_object."),
			"z_offset_m":         described(numberSchema(), "Offset in meters along robot_base +Z, applied before bounds checking; explicitly use 0 if none."),
			"yaw_adjust_deg":     described(numberSchema(), "Yaw adjustment in degrees about robot_base +Z; explicitly use 0 if none. Supplied only to build_move_command."),
		}, "target_point", "orientation_preset", "z_offset_m", "yaw_adjust_deg"),
		"list_capabilities": object(map[string]Schema{}),
	}
	descriptions := ToolDescriptions()
	for name, schema := range schemas {
		schema.Dialect = "https://json-schema.org/draft/2020-12/schema"
		schema.Description = descriptions[name]
		schemas[name] = schema
	}
	return schemas
}

// MarshalJSON emits object closure only for objects, never leaf/array schemas.
// AdditionalProperties remains a bool in the typed validator API.
func (s Schema) MarshalJSON() ([]byte, error) {
	type plain Schema
	var additional *bool
	if s.Type == "object" {
		value := s.AdditionalProperties
		additional = &value
	}
	return json.Marshal(struct {
		plain
		Additional *bool `json:"additionalProperties,omitempty"`
	}{plain(s), additional})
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
