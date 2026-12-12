package agentloop

import (
	"encoding/json"
	"regexp"
	"strings"
)

var jsonString = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)

// Normalize each typed JSON string before redaction, including Unicode escapes.
// Run again on Chat Completions' nested arguments JSON after decoding that string.
func redactJSON(data []byte, key string) []byte {
	if key == "" {
		return data
	}
	return jsonString.ReplaceAllFunc(data, func(token []byte) []byte {
		var value string
		if json.Unmarshal(token, &value) != nil {
			return token
		}
		if !strings.Contains(value, key) {
			return token
		}
		encoded, err := json.Marshal(strings.ReplaceAll(value, key, "[REDACTED]"))
		if err != nil {
			return token
		}
		return encoded
	})
}
