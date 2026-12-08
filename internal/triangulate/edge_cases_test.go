package triangulate_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/triangulate"
)

func TestKnownIntersectionAndDiagnostics(t *testing.T) {
	t.Parallel()
	rays := []triangulate.Ray{simpleRay(t, "b", geom.Vec3{.5, 0, 0}, geom.Vec3{-.5, 0, 1}), simpleRay(t, "a", geom.Vec3{-.5, 0, 0}, geom.Vec3{.5, 0, 1})}
	result, err := triangulate.Intersect(rays)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range (geom.Vec3{0, 0, 1}) {
		closeFloat(t, result.Point().CoordinatesM()[i], want, 1e-9)
	}
	if rays[0].CameraID() != "b" {
		t.Fatal("Intersect sorted caller's slice")
	}
	closeFloat(t, result.ConditionNumber(), 5, 1e-9)
	closeFloat(t, result.MinTriangulationAngleRad(), 2*math.Atan(.5), 1e-9)
	pair := result.PairwiseAngles()[0]
	a, b := pair.CameraIDs()
	if a != "a" || b != "b" {
		t.Fatal("unsorted camera pair")
	}
	closeFloat(t, pair.AngleRad(), result.MinTriangulationAngleRad(), 1e-12)
	views := result.Views()
	closeFloat(t, views[0].DepthM(), 1, 1e-9)
	if views[0].CameraID() != "a" {
		t.Fatal("unsorted view diagnostics")
	}
	views[0] = triangulate.ViewDiagnostic{}
	pairs := result.PairwiseAngles()
	pairs[0] = triangulate.PairAngle{}
	if result.Views()[0].CameraID() != "a" || result.PairwiseAngles()[0].AngleRad() == 0 {
		t.Fatal("diagnostic accessors alias results")
	}
	for _, typ := range []reflect.Type{reflect.TypeOf(triangulate.Ray{}), reflect.TypeOf(triangulate.Result{}), reflect.TypeOf(triangulate.ViewDiagnostic{}), reflect.TypeOf(triangulate.PairAngle{})} {
		for i := 0; i < typ.NumField(); i++ {
			if typ.Field(i).IsExported() {
				t.Fatalf("mutable field %s", typ.Field(i).Name)
			}
		}
	}
}

func TestRayValidationAndDegeneracy(t *testing.T) {
	t.Parallel()
	valid := simpleRay(t, "a", geom.Vec3{}, geom.Vec3{0, 0, 1})
	for _, input := range [][]triangulate.Ray{nil, {valid}} {
		_, err := triangulate.Intersect(input)
		requireCode(t, err, gerr.InsufficientViews)
	}
	_, err := triangulate.Intersect([]triangulate.Ray{{}, valid})
	requireCode(t, err, gerr.UnknownCamera)
	_, err = triangulate.Intersect([]triangulate.Ray{valid, valid})
	requireCode(t, err, gerr.SchemaValidationError)
	transform, err := geom.NewRigidTransform("other", "b", geom.Vec3{1, 0, 0}, geom.Identity())
	if err != nil {
		t.Fatal(err)
	}
	other, err := triangulate.NewRay("b", transform, direction(t, "b", geom.Vec3{0, 0, 1}))
	if err != nil {
		t.Fatal(err)
	}
	_, err = triangulate.Intersect([]triangulate.Ray{valid, other})
	requireCode(t, err, gerr.FrameMismatch)
	transform, err = geom.NewRigidTransform("base", "a", geom.Vec3{}, geom.Identity())
	if err != nil {
		t.Fatal(err)
	}
	_, err = triangulate.NewRay("", transform, direction(t, "a", geom.Vec3{0, 0, 1}))
	requireCode(t, err, gerr.UnknownCamera)
	_, err = triangulate.NewRay("a", geom.RigidTransform{}, direction(t, "a", geom.Vec3{0, 0, 1}))
	requireCode(t, err, gerr.UnknownFrame)
	_, err = triangulate.NewRay("a", transform, direction(t, "wrong", geom.Vec3{0, 0, 1}))
	requireCode(t, err, gerr.FrameMismatch)
	_, err = triangulate.NewRay("a", transform, direction(t, "a", geom.Vec3{0, 0, -1}))
	requireCode(t, err, gerr.NegativeDepth)
	for _, angleRad := range []float64{0, 1e-10, .001} {
		second := simpleRay(t, "b", geom.Vec3{1, 0, 0}, geom.Vec3{math.Sin(angleRad), 0, math.Cos(angleRad)})
		result, err := triangulate.Intersect([]triangulate.Ray{valid, second})
		if err == nil {
			_, err = limits(t).Check(result)
		}
		e, ok := gerr.As(err)
		if !ok || (e.Code != gerr.IllConditionedRays && e.Code != gerr.LowTriangulationAngle) {
			t.Fatalf("near parallel rays not rejected: %v", err)
		}
	}
	// Antiparallel observations must be recognized as degenerate line geometry too.
	rotation, err := geom.RotationFromEulerDeg(180, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	oppositeTransform, err := geom.NewRigidTransform("base", "b", geom.Vec3{1, 0, 1}, rotation)
	if err != nil {
		t.Fatal(err)
	}
	opposite, err := triangulate.NewRay("b", oppositeTransform, direction(t, "b", geom.Vec3{0, 0, 1}))
	if err != nil {
		t.Fatal(err)
	}
	_, err = triangulate.Intersect([]triangulate.Ray{valid, opposite})
	requireCode(t, err, gerr.IllConditionedRays)
}

func TestArithmeticOverflowIsRejected(t *testing.T) {
	t.Parallel()
	huge := math.MaxFloat64
	first := simpleRay(t, "a", geom.Vec3{-huge, 0, 0}, geom.Vec3{.5, 0, 1})
	second := simpleRay(t, "b", geom.Vec3{huge, 0, 0}, geom.Vec3{-.5, 0, 1})
	_, err := triangulate.Intersect([]triangulate.Ray{first, second})
	requireCode(t, err, gerr.NonFiniteInput)
	// Finite centered solve, but the recovered common-frame x would overflow.
	first = simpleRay(t, "a", geom.Vec3{huge, 0, 0}, geom.Vec3{1, 0, 1})
	rotation, err := geom.RotationFromEulerDeg(180, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	transform, err := geom.NewRigidTransform("base", "b", geom.Vec3{huge, 0, huge}, rotation)
	if err != nil {
		t.Fatal(err)
	}
	second, err = triangulate.NewRay("b", transform, direction(t, "b", geom.Vec3{1, 0, 1}))
	if err != nil {
		t.Fatal(err)
	}
	_, err = triangulate.Intersect([]triangulate.Ray{first, second})
	requireCode(t, err, gerr.NonFiniteInput)
}

func TestConsistentTwoViewBadGroundingIsNotObservable(t *testing.T) {
	t.Parallel()
	// A 60px horizontal change at fx=500 on the epipolar line still yields intersecting
	// rays in front of both cameras. Geometry alone cannot identify this wrong feature.
	rays := []triangulate.Ray{simpleRay(t, "a", geom.Vec3{-.5, 0, 0}, geom.Vec3{.5 + 60./500, 0, 1}), simpleRay(t, "b", geom.Vec3{.5, 0, 0}, geom.Vec3{-.5, 0, 1})}
	result, err := triangulate.Intersect(rays)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := limits(t).Check(result); err != nil {
		t.Fatal(err)
	}
	if result.Point().CoordinatesM().Sub(geom.Vec3{0, 0, 1}).Norm() < .01 {
		t.Fatal("limitation fixture did not produce a meaningful grounding error")
	}
}

func TestOpticalDepthAndResidualOverflow(t *testing.T) {
	t.Parallel()
	huge := math.MaxFloat64
	// The world coordinates fit, but optical depth along a diagonal exceeds MaxFloat64.
	rotation, err := geom.RotationFromEulerDeg(0, 45, 0)
	if err != nil {
		t.Fatal(err)
	}
	transform, err := geom.NewRigidTransform("base", "a", geom.Vec3{}, rotation)
	if err != nil {
		t.Fatal(err)
	}
	diagonal, err := triangulate.NewRay("a", transform, direction(t, "a", geom.Vec3{0, 0, 1}))
	if err != nil {
		t.Fatal(err)
	}
	vertical := simpleRay(t, "b", geom.Vec3{.75 * huge, 0, 0}, geom.Vec3{0, 0, 1})
	_, err = triangulate.Intersect([]triangulate.Ray{diagonal, vertical})
	requireCode(t, err, gerr.NonFiniteInput)
	// The estimate and each component fit, but the far ray's perpendicular distance
	// has a Euclidean norm above MaxFloat64. No infinite diagnostics may escape.
	var rays []triangulate.Ray
	vectors := [4]geom.Vec3{{.5, 0, 1}, {-.5, 0, 1}, {0, .5, 1}, {0, -.5, 1}}
	ids := [8]string{"a0", "a1", "a2", "a3", "a4", "a5", "a6", "a7"}
	for i, id := range ids {
		rays = append(rays, simpleRay(t, id, geom.Vec3{}, vectors[i%4]))
	}
	rays = append(rays, simpleRay(t, "z", geom.Vec3{.9 * huge, .9 * huge, 0}, geom.Vec3{0, 0, 1}))
	_, err = triangulate.Intersect(rays)
	requireCode(t, err, gerr.NonFiniteInput)
}

func TestAntiparallelPairWithThirdView(t *testing.T) {
	t.Parallel()
	first := simpleRay(t, "a", geom.Vec3{}, geom.Vec3{0, 0, 1})
	rotation, err := geom.RotationFromEulerDeg(180, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	transform, err := geom.NewRigidTransform("base", "b", geom.Vec3{0, 0, 2}, rotation)
	if err != nil {
		t.Fatal(err)
	}
	second, err := triangulate.NewRay("b", transform, direction(t, "b", geom.Vec3{0, 0, 1}))
	if err != nil {
		t.Fatal(err)
	}
	rotation, err = geom.RotationFromEulerDeg(0, -90, 0)
	if err != nil {
		t.Fatal(err)
	}
	transform, err = geom.NewRigidTransform("base", "c", geom.Vec3{1, 0, 1}, rotation)
	if err != nil {
		t.Fatal(err)
	}
	third, err := triangulate.NewRay("c", transform, direction(t, "c", geom.Vec3{0, 0, 1}))
	if err != nil {
		t.Fatal(err)
	}
	result, err := triangulate.Intersect([]triangulate.Ray{first, second, third})
	if err != nil {
		t.Fatal(err)
	}
	closeFloat(t, result.MinTriangulationAngleRad(), 0, 1e-9)
	_, err = limits(t).Check(result)
	requireCode(t, err, gerr.LowTriangulationAngle)
}
