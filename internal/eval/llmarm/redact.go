package llmarm

import (
	"bytes"
	"encoding/json"
	"strings"
)

// redactJSON operates on raw JSON containers, never untyped tool arguments.
// Nested JSON strings (function arguments/model JSON) are sanitized recursively.
func redactJSON(data []byte, key string, depth int) []byte {
	if depth > 16 {
		return []byte(`"[REDACTED DEPTH]"`)
	}
	data = bytes.TrimSpace(data)
	if !json.Valid(data) {
		return []byte(`"[unparseable response omitted]"`)
	}
	switch data[0] {
	case '"':
		var value string
		if json.Unmarshal(data, &value) != nil {
			return []byte(`"[redacted]"`)
		}
		value = strings.ReplaceAll(value, key, "[REDACTED]")
		if json.Valid([]byte(value)) {
			value = string(redactJSON([]byte(value), key, depth+1))
		}
		out, _ := json.Marshal(value)
		return out
	case '{':
		var values map[string]json.RawMessage
		_ = json.Unmarshal(data, &values)
		clean := make(map[string]json.RawMessage, len(values))
		for k, v := range values {
			clean[strings.ReplaceAll(k, key, "[REDACTED]")] = redactJSON(v, key, depth+1)
		}
		out, _ := json.Marshal(clean)
		return out
	case '[':
		var values []json.RawMessage
		_ = json.Unmarshal(data, &values)
		for i := range values {
			values[i] = redactJSON(values[i], key, depth+1)
		}
		out, _ := json.Marshal(values)
		return out
	default:
		return data
	}
}
