package gates_test

import (
	"math"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gates"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/triangulate"
)

func ray(t *testing.T, id string, origin, vector geom.Vec3) triangulate.Ray {
	t.Helper()
	transform, err := geom.NewRigidTransform("base", geom.FrameID(id), origin, geom.Identity())
	if err != nil {
		t.Fatal(err)
	}
	direction, err := geom.NewDirection(geom.FrameID(id), vector)
	if err != nil {
		t.Fatal(err)
	}
	value, err := triangulate.NewRay(id, transform, direction)
	if err != nil {
		t.Fatal(err)
	}
	return value
}
func intersect(t *testing.T, rays []triangulate.Ray) triangulate.Result {
	t.Helper()
	result, err := triangulate.Intersect(rays)
	if err != nil {
		t.Fatal(err)
	}
	return result
}
func limits(t *testing.T, condition, angleRad, residualM float64) gates.Limits {
	t.Helper()
	l, err := gates.NewLimits(condition, angleRad, residualM)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestEachGateAndReport(t *testing.T) {
	t.Parallel()
	good := intersect(t, []triangulate.Ray{ray(t, "a", geom.Vec3{-.5, 0, 0}, geom.Vec3{.5, 0, 1}), ray(t, "b", geom.Vec3{.5, 0, 0}, geom.Vec3{-.5, 0, 1})})
	skew := intersect(t, []triangulate.Ray{ray(t, "a", geom.Vec3{-.5, 0, 0}, geom.Vec3{.5, 0, 1}), ray(t, "b", geom.Vec3{.5, 0, 0}, geom.Vec3{-.5, 0, 1}), ray(t, "c", geom.Vec3{0, -.5, 0}, geom.Vec3{.2, .5, 1})})
	behind := intersect(t, []triangulate.Ray{ray(t, "a", geom.Vec3{-.5, 0, 0}, geom.Vec3{-.5, 0, 1}), ray(t, "b", geom.Vec3{.5, 0, 0}, geom.Vec3{.5, 0, 1})})
	atOrigin := intersect(t, []triangulate.Ray{ray(t, "a", geom.Vec3{}, geom.Vec3{0, 0, 1}), ray(t, "b", geom.Vec3{}, geom.Vec3{1, 0, 1})})
	cases := []struct {
		name   string
		result triangulate.Result
		limits gates.Limits
		code   gerr.Code
	}{
		{"pass", good, limits(t, 1e4, 5*math.Pi/180, .015), ""},
		{"condition", good, limits(t, 1, 5*math.Pi/180, .015), gerr.IllConditionedRays},
		{"angle", good, limits(t, 1e4, 1, .015), gerr.LowTriangulationAngle},
		{"residual", skew, limits(t, 1e4, 5*math.Pi/180, .015), gerr.HighReprojectionResidual},
		{"negative depth", behind, limits(t, 1e4, 5*math.Pi/180, .015), gerr.NegativeDepth},
		{"zero depth", atOrigin, limits(t, 1e4, 5*math.Pi/180, .015), gerr.NegativeDepth},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			report, err := tc.limits.Check(tc.result)
			if tc.code == "" {
				if err != nil || !report.Passed() {
					t.Fatalf("valid result rejected: %v", err)
				}
			} else {
				e, ok := gerr.As(err)
				if !ok || e.Code != tc.code || report.Passed() {
					t.Fatalf("want %s got %v", tc.code, err)
				}
				if e.Details["measured"] == nil {
					t.Fatal("missing failure diagnostics")
				}
			}
			failed := 0
			for _, outcome := range report.Outcomes() {
				if !outcome.Passed() {
					failed++
				}
				if outcome.Code() == "" || !testutil.AlmostEqual(outcome.Measured(), outcome.Measured(), 0) {
					t.Fatal("missing or non-finite report")
				}
				if outcome.Code() == gerr.NegativeDepth {
					if outcome.CameraID() == "" || outcome.Limit() != 0 {
						t.Fatal("missing optical depth diagnostics")
					}
				} else if outcome.Limit() <= 0 {
					t.Fatal("missing gate threshold")
				}
			}
			if (failed == 0) != report.Passed() {
				t.Fatal("individual outcomes disagree with overall report")
			}
			copyOutcomes := report.Outcomes()
			copyOutcomes[0] = gates.Outcome{}
			if report.Outcomes()[0].Code() == "" {
				t.Fatal("report accessor aliases state")
			}
		})
	}
	// Inclusive upper/lower threshold comparisons on nonzero residuals.
	equal := limits(t, skew.ConditionNumber(), skew.MinTriangulationAngleRad(), skew.MaxResidualM())
	if report, err := equal.Check(skew); err != nil || !report.Passed() {
		t.Fatalf("values exactly on thresholds rejected: %v", err)
	}
}

func TestLimitsValidationAndZeroValues(t *testing.T) {
	t.Parallel()
	for _, tc := range [][3]float64{{0, .1, .01}, {1, 0, .01}, {1, math.Pi, .01}, {1, .1, 0}, {math.NaN(), .1, .01}, {1, math.Inf(1), .01}, {1, .1, math.NaN()}} {
		if _, err := gates.NewLimits(tc[0], tc[1], tc[2]); err == nil {
			t.Fatal("invalid limits accepted")
		}
	}
	for _, l := range []gates.Limits{{}, limits(t, 1e4, .1, .015)} {
		report, err := l.Check(triangulate.Result{})
		e, ok := gerr.As(err)
		if !ok || e.Code != gerr.SchemaValidationError || report.Passed() {
			t.Fatal("zero limits/result did not fail closed")
		}
	}
}
