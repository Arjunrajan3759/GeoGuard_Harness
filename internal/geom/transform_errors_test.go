package geom_test

import (
	"math"
	"strings"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

func TestTransformFrameMismatch(t *testing.T) {
	t.Parallel()
	transform := mustTransform(t, "base", "camera", geom.Vec3{}, geom.Identity())
	point := mustPoint(t, "object", geom.Vec3{1, 2, 3})
	direction := mustDirection(t, "object", geom.Vec3{1, 0, 0})
	pose := mustPose(t, point, geom.Identity())
	cases := []struct {
		name string
		call func() error
	}{
		{"compose", func() error {
			_, err := transform.Compose(mustTransform(t, "object", "tool", geom.Vec3{}, geom.Identity()))
			return err
		}},
		{"point", func() error { _, err := transform.ApplyPoint(point); return err }},
		{"direction", func() error { _, err := transform.ApplyDirection(direction); return err }},
		{"pose", func() error { _, err := transform.ApplyPose(pose); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.call()
			requireCode(t, err, gerr.FrameMismatch)
			for _, name := range []string{"camera", "object", "try"} {
				if !strings.Contains(err.Error(), name) {
					t.Fatalf("error missing %q: %v", name, err)
				}
			}
		})
	}
}

func TestTransformRejectsInvalidValues(t *testing.T) {
	t.Parallel()
	valid := mustTransform(t, "base", "camera", geom.Vec3{}, geom.Identity())
	zero := geom.RigidTransform{}
	cases := []struct {
		name string
		call func() error
	}{
		{"constructor target", func() error { _, err := geom.NewRigidTransform("", "camera", geom.Vec3{}, geom.Identity()); return err }},
		{"constructor source", func() error { _, err := geom.NewRigidTransform("base", "", geom.Vec3{}, geom.Identity()); return err }},
		{"inverse zero", func() error { _, err := zero.Inverse(); return err }},
		{"matrix zero", func() error { _, err := zero.Matrix(); return err }},
		{"compose zero receiver", func() error { _, err := zero.Compose(valid); return err }},
		{"compose zero argument", func() error { _, err := valid.Compose(zero); return err }},
		{"apply point zero receiver", func() error { _, err := zero.ApplyPoint(geom.Point{}); return err }},
		{"apply direction zero receiver", func() error { _, err := zero.ApplyDirection(geom.Direction{}); return err }},
		{"apply point zero argument", func() error { _, err := valid.ApplyPoint(geom.Point{}); return err }},
		{"apply direction zero argument", func() error { _, err := valid.ApplyDirection(geom.Direction{}); return err }},
		{"apply pose zero argument", func() error { _, err := valid.ApplyPose(geom.Pose{}); return err }},
		{"import target", func() error { _, err := geom.RigidTransformFromMatrix("", "camera", matrix4(t, valid)); return err }},
		{"import source", func() error { _, err := geom.RigidTransformFromMatrix("base", "", matrix4(t, valid)); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { t.Parallel(); requireCode(t, tc.call(), gerr.UnknownFrame) })
	}
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		_, err := geom.NewRigidTransform("base", "camera", geom.Vec3{value, 0, 0}, geom.Identity())
		requireCode(t, err, gerr.NonFiniteInput)
	}
	// Every cell, including bottom-row cells and translation, must be finite.
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			m := matrix4(t, valid)
			m[i][j] = math.NaN()
			_, err := geom.RigidTransformFromMatrix("base", "camera", m)
			requireCode(t, err, gerr.NonFiniteInput)
		}
	}
	for _, bottom := range [][4]float64{{0, 0, 0, 0}, {0, 0, 0, 2}, {1e-16, 0, 0, 1}} {
		m := matrix4(t, valid)
		m[3] = bottom
		_, err := geom.RigidTransformFromMatrix("base", "camera", m)
		requireCode(t, err, gerr.SchemaValidationError)
	}
	for _, rotation := range []geom.Mat3{{{-1, 0, 0}, {0, 1, 0}, {0, 0, 1}}, {{2, 0, 0}, {0, 1, 0}, {0, 0, 1}}} {
		m := matrix4(t, valid)
		for i := range rotation {
			copy(m[i][:3], rotation[i][:])
		}
		_, err := geom.RigidTransformFromMatrix("base", "camera", m)
		requireCode(t, err, gerr.SchemaValidationError)
	}
}

func TestTransformOverflowFailsClosed(t *testing.T) {
	t.Parallel()
	huge := math.MaxFloat64
	transform := mustTransform(t, "base", "camera", geom.Vec3{huge, 0, 0}, geom.Identity())
	_, err := transform.ApplyPoint(mustPoint(t, "camera", geom.Vec3{huge, 0, 0}))
	requireCode(t, err, gerr.NonFiniteInput)
	_, err = transform.ApplyPose(mustPose(t, mustPoint(t, "camera", geom.Vec3{huge, 0, 0}), geom.Identity()))
	requireCode(t, err, gerr.NonFiniteInput)
	other := mustTransform(t, "camera", "object", geom.Vec3{huge, 0, 0}, geom.Identity())
	_, err = transform.Compose(other)
	requireCode(t, err, gerr.NonFiniteInput)
	rotation, err := geom.RotationFromEulerDeg(0, 0, 45)
	if err != nil {
		t.Fatal(err)
	}
	overflowInverse := mustTransform(t, "base", "camera", geom.Vec3{huge, huge, 0}, rotation)
	_, err = overflowInverse.Inverse()
	requireCode(t, err, gerr.NonFiniteInput)
}
