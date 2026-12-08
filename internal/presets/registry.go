// Package presets resolves configured canonical orientations with yaw about base +Z.
// Positions are handled elsewhere; yaw inputs here use radians, never implicit degrees.
package presets

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// Registry is an immutable copy of named orientations supplied by configuration.
// A zero-value registry has no valid presets and cannot resolve an orientation.
type Registry struct {
	values map[string]geom.Rotation
	names  []string
}

// New copies explicit configured rotations. Empty maps and blank names are rejected.
// No orientations are hardcoded or invented; enumeration/errors use sorted names.
func New(values map[string]geom.Rotation) (Registry, error) {
	if len(values) == 0 {
		return Registry{}, &gerr.Error{Code: gerr.SchemaValidationError, Message: "no orientation presets configured; try loading explicit preset rotations"}
	}
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)
	copied := make(map[string]geom.Rotation, len(values))
	for _, name := range names {
		if strings.TrimSpace(name) == "" {
			return Registry{}, &gerr.Error{Code: gerr.SchemaValidationError, Message: fmt.Sprintf("blank orientation name %q; try a nonblank configured name", name)}
		}
		copied[name] = values[name]
	}
	return Registry{values: copied, names: names}, nil
}

// Names returns an independent sorted list of configured preset names.
func (r Registry) Names() []string { return append([]string(nil), r.names...) }

// Resolve returns Rz(yawRad)*preset: yaw is about base +Z and acts after the
// configured tool orientation. Unknown names list valid choices; non-finite yaw fails.
func (r Registry) Resolve(name string, yawRad float64) (geom.Rotation, error) {
	preset, ok := r.values[name]
	if !ok {
		return geom.Rotation{}, &gerr.Error{Code: gerr.UnknownOrientation, Message: fmt.Sprintf("unknown orientation %q; try one of %v", name, r.names)}
	}
	if math.IsNaN(yawRad) || math.IsInf(yawRad, 0) {
		return geom.Rotation{}, &gerr.Error{Code: gerr.NonFiniteInput, Message: "yaw is NaN or infinity; try a finite base-Z yaw in radians"}
	}
	sine, cosine := math.Sincos(math.Remainder(yawRad, 2*math.Pi) / 2)
	yaw, err := geom.NewRotation(cosine, 0, 0, sine)
	if err != nil {
		return geom.Rotation{}, err
	}
	return yaw.Mul(preset), nil
}
