package triangulate_test

import (
	"math"
	"math/rand/v2"
	"sort"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/triangulate"
)

func TestNoiseDegradationAndBadMatches(t *testing.T) {
	t.Parallel()
	// #nosec G404 -- Explicit seeded PCG for reproducible Gaussian pixel noise.
	rng := rand.New(rand.NewPCG(19, 20))
	errorsTwo, errorsThree := make([]float64, 500), make([]float64, 500)
	caught := 0
	for trial := 0; trial < 500; trial++ {
		cameras := rig(t, rng)[:3]
		target := workspacePoint(t, rng, trial)
		// Every camera pair exceeds 0.3 m baseline; no scenes or errors are filtered out.
		for i, c := range cameras {
			for _, other := range cameras[i+1:] {
				if c.commonFromCamera.TranslationM().Sub(other.commonFromCamera.TranslationM()).Norm() < .3 {
					t.Fatal("baseline below 0.3 m")
				}
			}
		}
		noise := make([][2]float64, 3)
		for i := range noise {
			noise[i] = [2]float64{.5 * rng.NormFloat64(), .5 * rng.NormFloat64()}
		}
		rays := observations(t, cameras, target, noise)
		for i, count := range []int{2, 3} {
			result, err := triangulate.Intersect(rays[:count])
			if err != nil {
				t.Fatal(err)
			}
			errorM := result.Point().CoordinatesM().Sub(target.CoordinatesM()).Norm()
			if i == 0 {
				errorsTwo[trial] = errorM
			} else {
				errorsThree[trial] = errorM
			}
		}
		// Exactly 60 px, uniformly random direction, in one randomly selected view.
		badNoise := make([][2]float64, 3)
		angle := rng.Float64() * 2 * math.Pi
		badNoise[rng.IntN(3)] = [2]float64{60 * math.Cos(angle), 60 * math.Sin(angle)}
		badResult, err := triangulate.Intersect(observations(t, cameras, target, badNoise))
		if err != nil {
			t.Fatal(err)
		}
		_, err = limits(t).Check(badResult)
		if e, ok := gerr.As(err); ok && e.Code == gerr.HighReprojectionResidual {
			caught++
		}
	}
	sort.Float64s(errorsTwo)
	sort.Float64s(errorsThree)
	medianTwo := (errorsTwo[249] + errorsTwo[250]) / 2
	medianThree := (errorsThree[249] + errorsThree[250]) / 2
	t.Logf("0.5 px noise median: 2 cameras %.6f mm; 3 cameras %.6f mm; 60 px bad-match residual catch %d/500 (%.2f%%)", medianTwo*1000, medianThree*1000, caught, float64(caught)/5)
	if medianTwo >= .005 || medianThree >= .005 {
		t.Fatal("noise median exceeds 5 mm")
	}
	if medianThree >= medianTwo {
		t.Fatal("3-camera median did not improve over 2 cameras")
	}
	if caught < 475 {
		t.Fatalf("residual gate caught %d/500; need >=95%%", caught)
	}
}
