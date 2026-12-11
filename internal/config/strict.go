package config

import (
	"fmt"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

// checkShape supplies precise paths before KnownFields typed decoding, and prevents
// aliases/custom tags from smuggling unvalidated or expansively decoded content.
func checkShape(node *yaml.Node, kind reflect.Type, path string, depth int) error {
	if depth > 64 {
		return bad(path, "nesting exceeds 64 levels")
	}
	if node.Kind == yaml.AliasNode {
		return bad(path, "YAML aliases are not supported")
	}
	for kind.Kind() == reflect.Pointer {
		kind = kind.Elem()
	}
	if node.Tag == "!!null" && strings.Contains(path, ".distortion") {
		return bad(path, "distortion requires a mapping with finite numeric coefficients")
	}
	if node.Tag == "!!null" {
		return nil
	} // Required nil values are diagnosed by semantic validation.
	switch kind.Kind() {
	case reflect.Struct:
		if node.Kind != yaml.MappingNode || node.Tag != "!!map" {
			return bad(path, "expected a mapping")
		}
		fields := make(map[string]reflect.Type)
		for i := 0; i < kind.NumField(); i++ {
			field := kind.Field(i)
			fields[strings.Split(field.Tag.Get("yaml"), ",")[0]] = field.Type
		}
		seen := make(map[string]bool)
		for i := 0; i < len(node.Content); i += 2 {
			key, value := node.Content[i], node.Content[i+1]
			child := key.Value
			if path != "" {
				child = path + "." + child
			}
			field, ok := fields[key.Value]
			if key.Tag != "!!str" || !ok {
				return bad(child, "unknown field")
			}
			if seen[key.Value] {
				return bad(child, "duplicate field")
			}
			seen[key.Value] = true
			if err := checkShape(value, field, child, depth+1); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		if node.Kind != yaml.SequenceNode || node.Tag != "!!seq" {
			return bad(path, "expected a sequence")
		}
		if kind.Kind() == reflect.Array && len(node.Content) != kind.Len() {
			return bad(path, fmt.Sprintf("expected exactly %d values", kind.Len()))
		}
		for i, value := range node.Content {
			if err := checkShape(value, kind.Elem(), fmt.Sprintf("%s[%d]", path, i), depth+1); err != nil {
				return err
			}
		}
	case reflect.String:
		if node.Kind != yaml.ScalarNode || node.Tag != "!!str" {
			return bad(path, "expected a string")
		}
	case reflect.Int:
		if node.Kind != yaml.ScalarNode || node.Tag != "!!int" {
			return bad(path, "expected an integer")
		}
		var value int
		if err := node.Decode(&value); err != nil {
			return bad(path, err.Error())
		}
	case reflect.Float64:
		if node.Kind != yaml.ScalarNode || (node.Tag != "!!float" && node.Tag != "!!int") {
			return bad(path, "expected a numeric value")
		}
		var value float64
		if err := node.Decode(&value); err != nil {
			return bad(path, err.Error())
		}
	}
	return nil
}
