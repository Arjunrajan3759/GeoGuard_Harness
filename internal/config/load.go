package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"strings"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/frames"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"gopkg.in/yaml.v3"
)

// Load validates one strict YAML document and constructs its calibration graph.
// All sections/fields are explicit: there are no guessed calibration defaults.
// Input is limited to 1 MiB; aliases, custom tags, and nesting beyond 64 are rejected.
// Every failure returns CONFIG_ERROR with a field path; the config result is nil.
func Load(data []byte) (*Config, error) {
	if len(data) > 1<<20 {
		return nil, bad("config", "document exceeds 1 MiB")
	}
	var node yaml.Node
	if err := yaml.NewDecoder(bytes.NewReader(data)).Decode(&node); err != nil {
		return nil, bad("config", err.Error())
	}
	if len(node.Content) != 1 || node.Content[0].Kind != yaml.MappingNode {
		return nil, bad("config", "expected a mapping document")
	}
	if err := checkShape(node.Content[0], reflect.TypeOf(document{}), "", 0); err != nil {
		return nil, err
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	var raw document
	if err := decoder.Decode(&raw); err != nil {
		return nil, bad("config", err.Error())
	}
	var trailing yaml.Node
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, bad("config", "expected exactly one YAML document")
	}
	result := &Config{graph: frames.New()}
	if err := result.loadFrames(raw.Frames); err != nil {
		return nil, err
	}
	if err := result.loadCameras(raw.Cameras); err != nil {
		return nil, err
	}
	if err := result.loadSettings(raw); err != nil {
		return nil, err
	}
	return result, nil
}

func bad(path, message string) error {
	if path == "" {
		path = "config"
	}
	return &gerr.Error{Code: gerr.ConfigError, Message: fmt.Sprintf("%s: %s; try correcting this configuration field", path, message), Details: map[string]any{"field_path": path}}
}
func number(value *float64, path string) (float64, error) {
	if value == nil {
		return 0, bad(path, "required numeric field is missing")
	}
	if math.IsNaN(*value) || math.IsInf(*value, 0) {
		return 0, bad(path, "value must be finite")
	}
	return *value, nil
}
func order(value, path string) (geom.QuatOrder, error) {
	switch value {
	case "WXYZ":
		return geom.WXYZ, nil
	case "XYZW":
		return geom.XYZW, nil
	default:
		return geom.QuatInvalid, bad(path, "explicit WXYZ or XYZW order is required")
	}
}
func nonblank(value string) bool { return strings.TrimSpace(value) != "" }

func (c *Config) loadFrames(specs []frameSpec) error {
	if len(specs) == 0 {
		return bad("frames", "at least one explicit transform is required")
	}
	for i, spec := range specs {
		path := fmt.Sprintf("frames[%d]", i)
		if !nonblank(string(spec.Target)) {
			return bad(path+".target", "frame ID is required")
		}
		if !nonblank(string(spec.Source)) {
			return bad(path+".source", "frame ID is required")
		}
		var translationM geom.Vec3
		for j := range translationM {
			value, err := number(spec.TranslationM[j], fmt.Sprintf("%s.translation_m[%d]", path, j))
			if err != nil {
				return err
			}
			translationM[j] = value
		}
		if spec.Quaternion == nil {
			return bad(path+".quaternion", "quaternion is required")
		}
		quatOrder, err := order(spec.Quaternion.Order, path+".quaternion.order")
		if err != nil {
			return err
		}
		var values [4]float64
		for j := range values {
			value, err := number(spec.Quaternion.Values[j], fmt.Sprintf("%s.quaternion.values[%d]", path, j))
			if err != nil {
				return err
			}
			values[j] = value
		}
		rotation, err := geom.RotationFromQuat(values, quatOrder)
		if err != nil {
			return bad(path+".quaternion.values", err.Error())
		}
		transform, err := geom.NewRigidTransform(spec.Target, spec.Source, translationM, rotation)
		if err != nil {
			return bad(path, err.Error())
		}
		if err := c.graph.Register(transform); err != nil {
			return bad(path, err.Error())
		}
	}
	for i, spec := range specs {
		for _, frame := range []geom.FrameID{spec.Target, spec.Source} {
			if _, err := c.graph.Get("robot_base", frame); err != nil {
				return bad(fmt.Sprintf("frames[%d]", i), err.Error())
			}
		}
	}
	return nil
}
