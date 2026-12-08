package geom_test

import (
	"math/rand/v2"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
)

func mustTransform(t *testing.T, target, source geom.FrameID, translationM geom.Vec3, rotation geom.Rotation) geom.RigidTransform {
	t.Helper()
	result, err := geom.NewRigidTransform(target, source, translationM, rotation)
	if err != nil {
		t.Fatal(err)
	}
	return result
}
func inverseTransform(t *testing.T, transform geom.RigidTransform) geom.RigidTransform {
	t.Helper()
	result, err := transform.Inverse()
	if err != nil {
		t.Fatal(err)
	}
	return result
}
func composeTransform(t *testing.T, a, b geom.RigidTransform) geom.RigidTransform {
	t.Helper()
	result, err := a.Compose(b)
	if err != nil {
		t.Fatal(err)
	}
	return result
}
func matrix4(t *testing.T, transform geom.RigidTransform) [4][4]float64 {
	t.Helper()
	m, err := transform.Matrix()
	if err != nil {
		t.Fatal(err)
	}
	return m
}
func closeMatrix4(t *testing.T, got, want [4][4]float64) {
	t.Helper()
	for i := range got {
		for j := range got[i] {
			closeFloat(t, got[i][j], want[i][j], 1e-9)
		}
	}
}
func mulMatrix4(a, b [4][4]float64) [4][4]float64 {
	var out [4][4]float64
	for i := range out {
		for j := range out[i] {
			for k := 0; k < 4; k++ {
				out[i][j] += a[i][k] * b[k][j]
			}
		}
	}
	return out
}

func TestTransformGroupProperties(t *testing.T) {
	t.Parallel()
	// #nosec G404 -- Explicit seeded PCG is required for deterministic geometry properties.
	rng := rand.New(rand.NewPCG(7, 8))
	randomTransform := func(target, source geom.FrameID) geom.RigidTransform {
		return mustTransform(t, target, source, geom.Vec3{rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64()}, randomRotation(t, rng))
	}
	for range 1000 {
		tBaseFromCamera := randomTransform("base", "camera")
		inverse := inverseTransform(t, tBaseFromCamera)
		identity := composeTransform(t, tBaseFromCamera, inverse)
		closeMatrix(t, identity.Rotation().Matrix(), geom.IdentityMatrix(), 1e-9)
		closeVector(t, identity.TranslationM(), geom.Vec3{}, 1e-9)
		if identity.Target() != "base" || identity.Source() != "base" || inverse.Target() != "camera" || inverse.Source() != "base" {
			t.Fatal("inverse/composition frame labels wrong")
		}
		p := mustPoint(t, "camera", geom.Vec3{rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64()})
		mapped, err := tBaseFromCamera.ApplyPoint(p)
		if err != nil {
			t.Fatal(err)
		}
		round, err := inverse.ApplyPoint(mapped)
		if err != nil {
			t.Fatal(err)
		}
		closeVector(t, round.CoordinatesM(), p.CoordinatesM(), 1e-9)
		if mapped.Frame() != "base" || round.Frame() != "camera" {
			t.Fatal("point frames wrong")
		}
		tCameraFromObject := randomTransform("camera", "object")
		tObjectFromTool := randomTransform("object", "tool")
		left := composeTransform(t, composeTransform(t, tBaseFromCamera, tCameraFromObject), tObjectFromTool)
		right := composeTransform(t, tBaseFromCamera, composeTransform(t, tCameraFromObject, tObjectFromTool))
		closeMatrix4(t, matrix4(t, left), matrix4(t, right))
		composed := composeTransform(t, tBaseFromCamera, tCameraFromObject)
		closeMatrix4(t, matrix4(t, composed), mulMatrix4(matrix4(t, tBaseFromCamera), matrix4(t, tCameraFromObject)))
		d := mustDirection(t, "camera", geom.Vec3{rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64()})
		rotated, err := tBaseFromCamera.ApplyDirection(d)
		if err != nil {
			t.Fatal(err)
		}
		closeFloat(t, rotated.Vector().Norm(), 1, 1e-12)
		closeVector(t, rotated.Vector(), tBaseFromCamera.Rotation().Rotate(d.Vector()), 1e-12)
		if rotated.Frame() != "base" {
			t.Fatal("direction frame wrong")
		}
		zeroTranslation := mustTransform(t, "base", "camera", geom.Vec3{}, tBaseFromCamera.Rotation())
		pure, err := zeroTranslation.ApplyDirection(d)
		if err != nil {
			t.Fatal(err)
		}
		closeVector(t, pure.Vector(), rotated.Vector(), 1e-12)
		pose := mustPose(t, p, randomRotation(t, rng))
		targetPose, err := tBaseFromCamera.ApplyPose(pose)
		if err != nil {
			t.Fatal(err)
		}
		if targetPose.Frame() != "base" {
			t.Fatal("pose frame wrong")
		}
		closeVector(t, targetPose.Position().CoordinatesM(), mapped.CoordinatesM(), 1e-9)
		closeMatrix(t, targetPose.Rotation().Matrix(), tBaseFromCamera.Rotation().Matrix().Mul(pose.Rotation().Matrix()), 1e-9)
		roundPose, err := inverse.ApplyPose(targetPose)
		if err != nil {
			t.Fatal(err)
		}
		closeVector(t, roundPose.Position().CoordinatesM(), p.CoordinatesM(), 1e-9)
		closeFloat(t, roundPose.Rotation().AngleTo(pose.Rotation()), 0, 1e-9)
		imported, err := geom.RigidTransformFromMatrix("base", "camera", matrix4(t, tBaseFromCamera))
		if err != nil {
			t.Fatal(err)
		}
		closeMatrix4(t, matrix4(t, imported), matrix4(t, tBaseFromCamera))
	}
}

func TestScipyGoldenTransforms(t *testing.T) {
	t.Parallel()
	golden, err := testutil.LoadGolden[testutil.TransformCase]("../../testdata/golden/transforms.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range golden.Cases {
		rotation, err := geom.RotationFromQuat(tc.QuatWXYZ, geom.WXYZ)
		if err != nil {
			t.Fatal(err)
		}
		transform := mustTransform(t, geom.FrameID(tc.Target), geom.FrameID(tc.Source), tc.TranslationM, rotation)
		closeMatrix4(t, matrix4(t, transform), tc.Matrix)
		closeMatrix4(t, matrix4(t, inverseTransform(t, transform)), tc.Inverse)
		result, err := transform.ApplyPoint(mustPoint(t, geom.FrameID(tc.Source), tc.PointSourceM))
		if err != nil {
			t.Fatal(err)
		}
		closeVector(t, result.CoordinatesM(), tc.PointTargetM, 1e-9)
		other, err := geom.RigidTransformFromMatrix(geom.FrameID(tc.Source), "other", tc.OtherMatrix)
		if err != nil {
			t.Fatal(err)
		}
		closeMatrix4(t, matrix4(t, composeTransform(t, transform, other)), tc.ComposedMatrix)
		imported, err := geom.RigidTransformFromMatrix(geom.FrameID(tc.Target), geom.FrameID(tc.Source), tc.Matrix)
		if err != nil {
			t.Fatal(err)
		}
		closeMatrix4(t, matrix4(t, imported), tc.Matrix)
	}
}
