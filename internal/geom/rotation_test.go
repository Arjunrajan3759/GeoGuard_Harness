package geom_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
	"gonum.org/v1/gonum/num/quat"
)

func TestScipyGoldenRotations(t *testing.T) {
	t.Parallel()
	golden, err := testutil.LoadGolden[testutil.RotationCase]("../../testdata/golden/rotations.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range golden.Cases {
		r, err := geom.RotationFromQuat(tc.QuatWXYZ, geom.WXYZ)
		if err != nil {
			t.Fatal(err)
		}
		closeMatrix(t, r.Matrix(), geom.Mat3(tc.Matrix), 1e-9)
		closeVector(t, r.Rotate(geom.Vec3(tc.Vector)), geom.Vec3(tc.RotatedVector), 1e-9)
		euler, err := geom.RotationFromEulerDeg(tc.EulerDeg[0], tc.EulerDeg[1], tc.EulerDeg[2])
		if err != nil {
			t.Fatal(err)
		}
		closeMatrix(t, euler.Matrix(), geom.Mat3(tc.Matrix), 1e-9)
		fromMatrix, err := geom.RotationFromMatrix(geom.Mat3(tc.Matrix))
		if err != nil {
			t.Fatal(err)
		}
		closeFloat(t, r.AngleTo(fromMatrix), 0, 1e-9)
		xyzw, err := geom.RotationFromQuat(tc.QuatXYZW, geom.XYZW)
		if err != nil {
			t.Fatal(err)
		}
		closeMatrix(t, xyzw.Matrix(), r.Matrix(), 1e-9)
	}
}

func TestRotationProperties(t *testing.T) {
	t.Parallel()
	// #nosec G404 -- Reproducible geometry tests require an explicit seeded PCG, not cryptographic randomness.
	rng := rand.New(rand.NewPCG(3, 4))
	for range 1000 {
		a, b := randomRotation(t, rng), randomRotation(t, rng)
		q := quaternion(t, a, geom.WXYZ)
		closeFloat(t, q[0]*q[0]+q[1]*q[1]+q[2]*q[2]+q[3]*q[3], 1, 1e-12)
		if q[0] < 0 {
			t.Fatal("noncanonical sign")
		}
		negative := mustRotation(t, -q[0], -q[1], -q[2], -q[3])
		if quaternion(t, negative, geom.WXYZ) != quaternion(t, mustRotation(t, q[0], q[1], q[2], q[3]), geom.WXYZ) {
			t.Fatal("double cover differs")
		}
		for _, order := range []geom.QuatOrder{geom.WXYZ, geom.XYZW} {
			round, err := geom.RotationFromQuat(quaternion(t, a, order), order)
			if err != nil {
				t.Fatal(err)
			}
			closeFloat(t, a.AngleTo(round), 0, 1e-9)
		}
		matrix := a.Matrix()
		closeMatrix(t, matrix.Transpose().Mul(matrix), geom.IdentityMatrix(), 1e-9)
		closeFloat(t, matrix.Determinant(), 1, 1e-9)
		product := a.Mul(b)
		closeMatrix(t, product.Matrix(), matrix.Mul(b.Matrix()), 1e-9)
		closeMatrix(t, a.Mul(a.Inverse()).Matrix(), geom.IdentityMatrix(), 1e-9)
		fromMatrix, err := geom.RotationFromMatrix(matrix)
		if err != nil {
			t.Fatal(err)
		}
		closeFloat(t, a.AngleTo(fromMatrix), 0, 1e-9)
		// gonum independently verifies Hamilton composition and active vector rotation.
		toGonum := func(r geom.Rotation) quat.Number {
			q := quaternion(t, r, geom.WXYZ)
			return quat.Number{Real: q[0], Imag: q[1], Jmag: q[2], Kmag: q[3]}
		}
		reference := quat.Mul(toGonum(a), toGonum(b))
		expected := mustRotation(t, reference.Real, reference.Imag, reference.Jmag, reference.Kmag)
		closeMatrix(t, product.Matrix(), expected.Matrix(), 1e-9)
		v := geom.Vec3{rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64()}
		rotated := quat.Mul(quat.Mul(toGonum(a), quat.Number{Imag: v[0], Jmag: v[1], Kmag: v[2]}), quat.Conj(toGonum(a)))
		closeVector(t, a.Rotate(v), geom.Vec3{rotated.Imag, rotated.Jmag, rotated.Kmag}, 1e-9)
	}
}

func TestRotationValidationAndKnownValues(t *testing.T) {
	t.Parallel()
	for _, q := range [][4]float64{{}, {math.NaN(), 0, 0, 1}, {1, math.Inf(1), 0, 0}} {
		if _, err := geom.NewRotation(q[0], q[1], q[2], q[3]); err == nil {
			t.Fatal("invalid quaternion accepted")
		}
	}
	for _, q := range [][4]float64{{1e308, 1e308, 1e308, 1e308}, {1e-320, 0, 0, 0}, {0, -1, 0, 0}, {0, 0, -1, 0}, {0, 0, 0, -1}} {
		r := mustRotation(t, q[0], q[1], q[2], q[3])
		canonical := quaternion(t, r, geom.WXYZ)
		closeFloat(t, math.Hypot(math.Hypot(canonical[0], canonical[1]), math.Hypot(canonical[2], canonical[3])), 1, 1e-12)
	}
	for _, order := range []geom.QuatOrder{0, -1, 3} {
		if _, err := geom.RotationFromQuat([4]float64{1, 0, 0, 0}, order); err == nil {
			t.Fatal("invalid import order accepted")
		}
		if _, err := geom.Identity().Quat(order); err == nil {
			t.Fatal("invalid export order accepted")
		}
	}
	for _, angles := range [][3]float64{{math.NaN(), 0, 0}, {0, math.Inf(1), 0}, {0, 0, math.Inf(-1)}} {
		if _, err := geom.RotationFromEulerDeg(angles[0], angles[1], angles[2]); err == nil {
			t.Fatal("nonfinite Euler accepted")
		}
	}
	q := [4]float64{1, 2, 3, 4}
	a, err := geom.RotationFromQuat(q, geom.WXYZ)
	if err != nil {
		t.Fatal(err)
	}
	b, err := geom.RotationFromQuat(q, geom.XYZW)
	if err != nil {
		t.Fatal(err)
	}
	if a.AngleTo(b) < 0.1 {
		t.Fatal("order insensitive")
	}
	z, err := geom.RotationFromEulerDeg(0, 0, 90)
	if err != nil {
		t.Fatal(err)
	}
	closeVector(t, z.Rotate(geom.Vec3{1, 0, 0}), geom.Vec3{0, 1, 0}, 1e-9)
	x, err := geom.RotationFromEulerDeg(180, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	closeVector(t, x.Rotate(geom.Vec3{0, 0, 1}), geom.Vec3{0, 0, -1}, 1e-9)
	closeFloat(t, geom.Identity().AngleTo(x), math.Pi, 1e-9)
	closeMatrix(t, (geom.Rotation{}).Matrix(), geom.IdentityMatrix(), 1e-12)
	for _, m := range []geom.Mat3{{}, {{-1, 0, 0}, {0, 1, 0}, {0, 0, 1}}, {{1, 1, 0}, {0, 1, 0}, {0, 0, 1}}, {{math.NaN(), 0, 0}, {0, 1, 0}, {0, 0, 1}}} {
		if _, err := geom.RotationFromMatrix(m); err == nil {
			t.Fatal("improper matrix accepted")
		}
	}
}
