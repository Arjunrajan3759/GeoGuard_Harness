package triangulate_test

import (
	"math"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/triangulate"
	"gonum.org/v1/gonum/mat"
)

func TestNoiseFreeWorkspaceRecoveryAndParity(t *testing.T) {
	t.Parallel()
	// #nosec G404 -- Seeded PCG is required for reproducible triangulation tests.
	rng := rand.New(rand.NewPCG(17, 18))
	maxErrorM := 0.
	for trial := 0; trial < 500; trial++ {
		cameras := rig(t, rng)[:2+trial%3]
		target := workspacePoint(t, rng, trial)
		rays := observations(t, cameras, target, nil)
		result, err := triangulate.Intersect(rays)
		if err != nil {
			t.Fatal(err)
		}
		errorM := result.Point().CoordinatesM().Sub(target.CoordinatesM()).Norm()
		maxErrorM = math.Max(maxErrorM, errorM)
		if errorM >= 1e-6 {
			t.Fatalf("noise-free error %g m", errorM)
		}
		report, err := limits(t).Check(result)
		if err != nil || !report.Passed() {
			t.Fatalf("false rejection in scene %d: %v", trial, err)
		}
		for i := 0; i < len(rays)/2; i++ {
			rays[i], rays[len(rays)-1-i] = rays[len(rays)-1-i], rays[i]
		}
		permuted, err := triangulate.Intersect(rays)
		if err != nil {
			t.Fatal(err)
		}
		for i, v := range result.Point().CoordinatesM() {
			closeFloat(t, permuted.Point().CoordinatesM()[i], v, 1e-9)
		}
		if !reflect.DeepEqual(result.Views(), permuted.Views()) || !reflect.DeepEqual(result.PairwiseAngles(), permuted.PairwiseAngles()) {
			t.Fatal("diagnostics depend on observation order")
		}
		checkGonumParity(t, rays, result)
		for _, view := range result.Views() {
			if view.DepthM() <= 0 {
				t.Fatal("negative depth in valid scene")
			}
			closeFloat(t, view.ResidualM(), 0, 1e-9)
		}
	}
	t.Logf("500 scenes, 2-4 cameras, workspace including all corners: max error %.12g m; false rejects 0/500", maxErrorM)
}

func checkGonumParity(t *testing.T, rays []triangulate.Ray, result triangulate.Result) {
	t.Helper()
	normal := mat.NewSymDense(3, nil)
	rhs := mat.NewVecDense(3, nil)
	for _, ray := range rays {
		d := ray.Direction().Vector()
		origin := ray.Origin().CoordinatesM()
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				value := -d[i] * d[j]
				if i == j {
					value++
				}
				rhs.SetVec(i, rhs.AtVec(i)+value*origin[j])
				if j >= i {
					normal.SetSym(i, j, normal.At(i, j)+value)
				}
			}
		}
	}
	var reference mat.VecDense
	if err := reference.SolveVec(normal, rhs); err != nil {
		t.Fatal(err)
	}
	referencePoint := geom.Vec3{reference.AtVec(0), reference.AtVec(1), reference.AtVec(2)}
	if result.Point().CoordinatesM().Sub(referencePoint).Norm()/referencePoint.Norm() >= 1e-8 {
		t.Fatal("normal solve differs from gonum")
	}
	var eigen mat.EigenSym
	if !eigen.Factorize(normal, false) {
		t.Fatal("gonum eigenvalue factorization failed")
	}
	values := eigen.Values(nil)
	condition := values[2] / values[0]
	if math.Abs(result.ConditionNumber()-condition)/condition >= 1e-8 {
		t.Fatal("condition number differs from gonum")
	}
}
