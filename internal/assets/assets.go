// Package assets holds synthetic DEMO ONLY calibration for standalone use.
package assets

import _ "embed"

//go:embed demo.yaml
var demo string

// Demo returns a fresh copy of the synthetic DEMO ONLY calibration YAML.
func Demo() []byte { return []byte(demo) }
