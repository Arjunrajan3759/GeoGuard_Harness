// Package gates applies pure, deterministic geometry checks to triangulation
// diagnostics. Positions/residuals/depths use meters; angles use radians.
package gates

import (
	"fmt"
	"math"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/triangulate"
)

// Limits is an immutable set of explicitly configured geometry thresholds.
// Its zero value is invalid; there are no implicit calibration or threshold defaults.
type Limits struct{ maxCondition, minAngleRad, maxResidualM float64 }

// NewLimits validates a dimensionless maximum condition number >=1, a minimum
// angle in (0,pi) radians, and a positive maximum perpendicular residual in meters.
func NewLimits(maxCondition, minAngleRad, maxResidualM float64) (Limits, error) {
	if !finite(maxCondition) || !finite(minAngleRad) || !finite(maxResidualM) || maxCondition < 1 || minAngleRad <= 0 || minAngleRad >= math.Pi || maxResidualM <= 0 {
		return Limits{}, &gerr.Error{Code: gerr.SchemaValidationError, Message: "invalid geometry thresholds; try finite condition >=1, angle in (0,pi) radians and residual >0 m"}
	}
	return Limits{maxCondition: maxCondition, minAngleRad: minAngleRad, maxResidualM: maxResidualM}, nil
}

// Outcome records one check. Code identifies its units: condition is dimensionless,
// angle is radians, residual and depth are meters. An outcome cannot be mutated.
type Outcome struct {
	code            gerr.Code
	passed          bool
	measured, limit float64
	cameraID        string
}

// Code identifies the gate with its stable failure code, even when it passes.
func (o Outcome) Code() gerr.Code { return o.code }

// Passed reports whether this gate's measured diagnostic met its threshold.
func (o Outcome) Passed() bool { return o.passed }

// Measured returns the checked value, in the units documented on Outcome.
func (o Outcome) Measured() float64 { return o.measured }

// Limit returns the configured threshold, or zero meters for positive depth.
func (o Outcome) Limit() float64 { return o.limit }

// CameraID identifies the minimum-depth camera; other gate outcomes return empty.
func (o Outcome) CameraID() string { return o.cameraID }

// Report records condition, angle, residual and positive-depth checks, in that order.
// Its zero value fails closed. The triangulated point remains outside this report.
type Report struct{ outcomes [4]Outcome }

// Outcomes returns a fixed-size value copy of the four gate diagnostics.
func (r Report) Outcomes() [4]Outcome { return r.outcomes }

// Passed reports whether all four checks passed.
func (r Report) Passed() bool {
	for _, o := range r.outcomes {
		if !o.passed {
			return false
		}
	}
	return true
}
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// Check evaluates every gate and returns a complete report plus the first failure
// in condition/angle/residual/depth order. Positive depth means actual optical z
// in every calibrated camera, not distance along its observation ray.
func (l Limits) Check(result triangulate.Result) (Report, error) {
	if l.maxCondition == 0 || result.Point().Frame() == "" {
		return Report{}, &gerr.Error{Code: gerr.SchemaValidationError, Message: "uninitialized limits or triangulation result; try validated limits and a successful intersection"}
	}
	minDepthM := math.Inf(1)
	cameraID := ""
	for _, view := range result.Views() {
		if view.DepthM() < minDepthM {
			minDepthM = view.DepthM()
			cameraID = view.CameraID()
		}
	}
	condition, angle, residual := result.ConditionNumber(), result.MinTriangulationAngleRad(), result.MaxResidualM()
	report := Report{outcomes: [4]Outcome{
		{code: gerr.IllConditionedRays, passed: condition <= l.maxCondition, measured: condition, limit: l.maxCondition},
		{code: gerr.LowTriangulationAngle, passed: angle >= l.minAngleRad, measured: angle, limit: l.minAngleRad},
		{code: gerr.HighReprojectionResidual, passed: residual <= l.maxResidualM, measured: residual, limit: l.maxResidualM},
		{code: gerr.NegativeDepth, passed: minDepthM > 0, measured: minDepthM, limit: 0, cameraID: cameraID},
	}}
	for _, outcome := range report.outcomes {
		if !outcome.passed {
			hint := "try checking observation pixels and camera calibration"
			switch outcome.code {
			case gerr.IllConditionedRays, gerr.LowTriangulationAngle:
				hint = "try cameras with a wider triangulation baseline"
			case gerr.NegativeDepth:
				hint = "try correcting observation pixels or camera extrinsic direction"
			}
			return report, &gerr.Error{Code: outcome.code, Message: fmt.Sprintf("geometry gate %s: measured %g, threshold %g, camera %q; %s", outcome.code, outcome.measured, outcome.limit, outcome.cameraID, hint), Details: map[string]any{"measured": outcome.measured, "limit": outcome.limit, "camera_id": outcome.cameraID}}
		}
	}
	return report, nil
}
