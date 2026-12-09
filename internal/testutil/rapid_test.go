package testutil_test

import (
	"flag"
	"math"
	"os"
	"strconv"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
	"pgregory.net/rapid"
)

// Enforce the release floor even for plain go test; callers may increase it.
// Rapid seed zero means random, so the reproducible default is explicitly 2026.
func TestMain(m *testing.M) {
	flag.Parse()
	checks, err := strconv.Atoi(flag.Lookup("rapid.checks").Value.String())
	if err != nil {
		panic(err)
	}
	if checks < 1000 {
		if err := flag.Set("rapid.checks", "1000"); err != nil {
			panic(err)
		}
	}
	if flag.Lookup("rapid.seed").Value.String() == "0" {
		if err := flag.Set("rapid.seed", "2026"); err != nil {
			panic(err)
		}
	}
	os.Exit(m.Run())
}
func drawVec(t *rapid.T) geom.Vec3 {
	t.Helper()
	return geom.Vec3{rapid.Float64Range(-2, 2).Draw(t, "x"), rapid.Float64Range(-2, 2).Draw(t, "y"), rapid.Float64Range(-2, 2).Draw(t, "z")}
}
func drawRotation(t *rapid.T) geom.Rotation {
	t.Helper()
	r, err := geom.RotationFromEulerDeg(rapid.Float64Range(-180, 180).Draw(t, "roll_deg"), rapid.Float64Range(-180, 180).Draw(t, "pitch_deg"), rapid.Float64Range(-180, 180).Draw(t, "yaw_deg"))
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func closeFloat(t *rapid.T, a, b, tol float64) {
	t.Helper()
	if !testutil.AlmostEqual(a, b, tol) {
		t.Fatalf("%g != %g (tol %g)", a, b, tol)
	}
}
func closeVec(t *rapid.T, a, b geom.Vec3, tol float64) {
	t.Helper()
	for i := range a {
		closeFloat(t, a[i], b[i], tol)
	}
}
func drawTransform(t *rapid.T, target, source geom.FrameID) geom.RigidTransform {
	t.Helper()
	v, err := geom.NewRigidTransform(target, source, drawVec(t), drawRotation(t))
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func TestRapidRotations(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		r, s := drawRotation(t), drawRotation(t)
		q, err := r.Quat(geom.WXYZ)
		if err != nil {
			t.Fatal(err)
		}
		if q[0] < 0 {
			t.Fatal("noncanonical quaternion")
		}
		closeFloat(t, q[0]*q[0]+q[1]*q[1]+q[2]*q[2]+q[3]*q[3], 1, 1e-12)
		opposite, err := geom.NewRotation(-q[0], -q[1], -q[2], -q[3])
		if err != nil {
			t.Fatal(err)
		}
		for _, order := range []geom.QuatOrder{geom.WXYZ, geom.XYZW} {
			encoded, err := r.Quat(order)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := geom.RotationFromQuat(encoded, order)
			if err != nil {
				t.Fatal(err)
			}
			closeFloat(t, r.AngleTo(decoded), 0, 1e-9)
		}
		matrix := r.Matrix()
		closeFloat(t, matrix.Determinant(), 1, 1e-9)
		identity := matrix.Transpose().Mul(matrix)
		product := r.Mul(s).Matrix()
		expected := matrix.Mul(s.Matrix())
		double := opposite.Matrix()
		for i := range 3 {
			for j := range 3 {
				want := 0.0
				if i == j {
					want = 1
				}
				closeFloat(t, identity[i][j], want, 1e-9)
				closeFloat(t, product[i][j], expected[i][j], 1e-9)
				closeFloat(t, double[i][j], matrix[i][j], 1e-9)
			}
		}
		decoded, err := geom.RotationFromMatrix(matrix)
		if err != nil {
			t.Fatal(err)
		}
		closeFloat(t, r.AngleTo(decoded), 0, 1e-9)
		v := drawVec(t)
		closeVec(t, r.Inverse().Rotate(r.Rotate(v)), v, 1e-9)
		closeFloat(t, r.Rotate(v).Norm(), v.Norm(), 1e-12)
	})
}
func TestRapidTransformGroup(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		a, b, c := drawTransform(t, "d", "c"), drawTransform(t, "c", "b"), drawTransform(t, "b", "a")
		ab, err := a.Compose(b)
		if err != nil {
			t.Fatal(err)
		}
		left, err := ab.Compose(c)
		if err != nil {
			t.Fatal(err)
		}
		bc, err := b.Compose(c)
		if err != nil {
			t.Fatal(err)
		}
		right, err := a.Compose(bc)
		if err != nil {
			t.Fatal(err)
		}
		v := drawVec(t)
		p, err := geom.NewPoint("a", v[0], v[1], v[2])
		if err != nil {
			t.Fatal(err)
		}
		first, err := left.ApplyPoint(p)
		if err != nil {
			t.Fatal(err)
		}
		second, err := right.ApplyPoint(p)
		if err != nil {
			t.Fatal(err)
		}
		closeVec(t, first.CoordinatesM(), second.CoordinatesM(), 1e-9)
		inverse, err := left.Inverse()
		if err != nil {
			t.Fatal(err)
		}
		restored, err := inverse.ApplyPoint(first)
		if err != nil {
			t.Fatal(err)
		}
		closeVec(t, restored.CoordinatesM(), v, 1e-9)
		unit, err := geom.NewDirection("a", geom.Vec3{1, v[1], v[2]})
		if err != nil {
			t.Fatal(err)
		}
		direction, err := left.ApplyDirection(unit)
		if err != nil {
			t.Fatal(err)
		}
		closeFloat(t, direction.Vector().Norm(), 1, 1e-12)
		if _, err := left.ApplyPoint(first); err == nil {
			t.Fatal("frame mismatch accepted")
		} else if e, ok := gerr.As(err); !ok || e.Code != gerr.FrameMismatch {
			t.Fatal(err)
		}
		m1, err := left.Matrix()
		if err != nil {
			t.Fatal(err)
		}
		m2, err := right.Matrix()
		if err != nil {
			t.Fatal(err)
		}
		for i := range 4 {
			for j := range 4 {
				closeFloat(t, m1[i][j], m2[i][j], 1e-9)
			}
		}
	})
}
func TestRapidLinearSolve(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		r := drawRotation(t).Matrix()
		scale := geom.Mat3{{1, 0, 0}, {0, 2, 0}, {0, 0, 3}}
		a := r.Mul(scale).Mul(r.Transpose())
		// Eigenvalue input promises exact symmetry; construct both triangles identically.
		for i := range 3 {
			for j := i + 1; j < 3; j++ {
				a[j][i] = a[i][j]
			}
		}
		x := drawVec(t)
		solved, err := a.Solve(a.MulVec(x))
		if err != nil {
			t.Fatal(err)
		}
		closeVec(t, solved, x, 1e-9)
		eigen, err := a.SymmetricEigenvalues()
		if err != nil {
			t.Fatal(err)
		}
		for i := range eigen {
			closeFloat(t, eigen[i], float64(i+1), 1e-9)
		}
		u, v := drawVec(t), drawVec(t)
		closeFloat(t, u.Cross(v).Dot(u), 0, 1e-12)
		closeFloat(t, u.Dot(v), v.Dot(u), 1e-12)
		closeFloat(t, math.Abs(r.Determinant()), 1, 1e-9)
	})
}
