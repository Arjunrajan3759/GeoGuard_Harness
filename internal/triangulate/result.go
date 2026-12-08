package triangulate

import "github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"

// ViewDiagnostic records line residual and actual camera optical z depth in meters.
type ViewDiagnostic struct {
	id                string
	residualM, depthM float64
}

// CameraID identifies the observation associated with these diagnostics.
func (v ViewDiagnostic) CameraID() string { return v.id }

// ResidualM returns perpendicular distance from the estimate to this ray line.
func (v ViewDiagnostic) ResidualM() float64 { return v.residualM }

// DepthM returns optical z depth, which can be negative before geometry gating.
func (v ViewDiagnostic) DepthM() float64 { return v.depthM }

// PairAngle records the acute angle between two observation lines, in radians.
// Nearly antiparallel directions therefore have nearly zero triangulation angle.
type PairAngle struct {
	first, second string
	angleRad      float64
}

// CameraIDs returns the pair in lexicographic order.
func (p PairAngle) CameraIDs() (string, string) { return p.first, p.second }

// AngleRad returns the acute line angle in [0,pi/2].
func (p PairAngle) AngleRad() float64 { return p.angleRad }

// Result is an immutable estimate plus diagnostics. It has not passed safety
// gates until internal/gates approves it. Its zero value is invalid.
type Result struct {
	point                                      geom.Point
	views                                      []ViewDiagnostic
	angles                                     []PairAngle
	conditionNumber, minAngleRad, maxResidualM float64
}

// Point returns the estimated common-frame position in meters.
func (r Result) Point() geom.Point { return r.point }

// Views returns independent diagnostics sorted by camera ID.
func (r Result) Views() []ViewDiagnostic { return append([]ViewDiagnostic(nil), r.views...) }

// PairwiseAngles returns independent angle diagnostics in sorted camera-pair order.
func (r Result) PairwiseAngles() []PairAngle { return append([]PairAngle(nil), r.angles...) }

// ConditionNumber returns max/min eigenvalue of the symmetric 3x3 normal matrix.
func (r Result) ConditionNumber() float64 { return r.conditionNumber }

// MinTriangulationAngleRad returns the minimum acute pairwise line angle in radians.
func (r Result) MinTriangulationAngleRad() float64 { return r.minAngleRad }

// MaxResidualM returns the largest perpendicular ray-line residual in meters.
func (r Result) MaxResidualM() float64 { return r.maxResidualM }
