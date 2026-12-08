package geom_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

func requireCode(t *testing.T, err error, code gerr.Code) {
	t.Helper()
	structured, ok := gerr.As(err)
	if !ok || structured.Code != code {
		t.Fatalf("want %s got %v", code, err)
	}
}
func mustPoint(t *testing.T, frame geom.FrameID, v geom.Vec3) geom.Point {
	t.Helper()
	p, err := geom.NewPoint(frame, v[0], v[1], v[2])
	if err != nil {
		t.Fatal(err)
	}
	return p
}
func mustDirection(t *testing.T, frame geom.FrameID, v geom.Vec3) geom.Direction {
	t.Helper()
	d, err := geom.NewDirection(frame, v)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
func mustPose(t *testing.T, p geom.Point, r geom.Rotation) geom.Pose {
	t.Helper()
	pose, err := geom.NewPose(p, r)
	if err != nil {
		t.Fatal(err)
	}
	return pose
}

func TestFrameTaggedPrimitives(t *testing.T) {
	t.Parallel()
	p := mustPoint(t, "camera", geom.Vec3{1, 2, 3})
	closeVector(t, p.CoordinatesM(), geom.Vec3{1, 2, 3}, 1e-12)
	if p.Frame() != "camera" {
		t.Fatal("point lost frame")
	}
	d := mustDirection(t, "camera", geom.Vec3{3, 4, 0})
	closeVector(t, d.Vector(), geom.Vec3{.6, .8, 0}, 1e-12)
	if d.Frame() != "camera" {
		t.Fatal("direction lost frame")
	}
	rotation := mustRotation(t, 1, 2, 3, 4)
	pose := mustPose(t, p, rotation)
	if pose.Frame() != "camera" || pose.Position() != p || pose.Rotation() != rotation {
		t.Fatal("pose lost position, rotation or frame")
	}
	for _, frame := range []geom.FrameID{"", "  "} {
		_, err := geom.NewPoint(frame, 1, 2, 3)
		requireCode(t, err, gerr.UnknownFrame)
		_, err = geom.NewDirection(frame, geom.Vec3{1, 0, 0})
		requireCode(t, err, gerr.UnknownFrame)
	}
	for _, v := range []geom.Vec3{{math.NaN(), 0, 0}, {0, math.Inf(1), 0}, {0, 0, math.Inf(-1)}} {
		_, err := geom.NewPoint("camera", v[0], v[1], v[2])
		requireCode(t, err, gerr.NonFiniteInput)
		_, err = geom.NewDirection("camera", v)
		requireCode(t, err, gerr.NonFiniteInput)
	}
	_, err := geom.NewDirection("camera", geom.Vec3{})
	requireCode(t, err, gerr.SchemaValidationError)
	_, err = geom.NewPose(geom.Point{}, geom.Identity())
	requireCode(t, err, gerr.UnknownFrame)
}

func TestKernelValueImmutability(t *testing.T) {
	t.Parallel()
	for _, value := range []reflect.Type{reflect.TypeOf(geom.Rotation{}), reflect.TypeOf(geom.RigidTransform{}), reflect.TypeOf(geom.Point{}), reflect.TypeOf(geom.Direction{}), reflect.TypeOf(geom.Pose{})} {
		for i := 0; i < value.NumField(); i++ {
			if value.Field(i).IsExported() {
				t.Fatalf("%s exposes mutable field %s", value, value.Field(i).Name)
			}
		}
	}
	vector := geom.Vec3{1, 2, 3}
	p := mustPoint(t, "camera", vector)
	vector[0] = 99
	copyPoint := p
	coords := copyPoint.CoordinatesM()
	coords[0] = 100
	closeVector(t, p.CoordinatesM(), geom.Vec3{1, 2, 3}, 1e-12)
	d := mustDirection(t, "camera", geom.Vec3{0, 1, 0})
	directionCopy := d.Vector()
	directionCopy[0] = 1
	closeVector(t, d.Vector(), geom.Vec3{0, 1, 0}, 1e-12)
	r := mustRotation(t, 1, 2, 3, 4)
	rCopy := r
	q := quaternion(t, rCopy, geom.WXYZ)
	q[0] = 99
	closeMatrix(t, r.Matrix(), rCopy.Matrix(), 1e-12)
	transform := mustTransform(t, "base", "camera", geom.Vec3{1, 2, 3}, r)
	copied := transform
	translation := copied.TranslationM()
	translation[0] = 99
	matrix, err := copied.Matrix()
	if err != nil {
		t.Fatal(err)
	}
	matrix[0][3] = 99
	closeVector(t, transform.TranslationM(), geom.Vec3{1, 2, 3}, 1e-12)
	if transform.Target() != "base" || transform.Source() != "camera" {
		t.Fatal("transform lost frames")
	}
	closeMatrix(t, transform.Rotation().Matrix(), r.Matrix(), 1e-12)
}
