package triangulate

import (
	"fmt"
	"math"
	"sort"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// Intersect minimizes summed squared perpendicular distances to N>=2 calibrated
// ray lines in one common frame. Distinct camera IDs are required. It sorts a copy
// of observations before accumulation, preserving input and permutation invariance.
// Singular/non-finite solves fail; finite estimates still require geometry gates.
func Intersect(observations []Ray) (Result, error) {
	if len(observations) < 2 {
		return Result{}, failure(gerr.InsufficientViews, fmt.Sprintf("received %d views; try supplying at least two distinct cameras", len(observations)))
	}
	rays := append([]Ray(nil), observations...)
	sort.Slice(rays, func(i, j int) bool { return rays[i].id < rays[j].id })
	frame := rays[0].origin.Frame()
	for i, ray := range rays {
		if ray.id == "" {
			return Result{}, failure(gerr.UnknownCamera, "uninitialized ray; try constructing a calibrated ray")
		}
		if i > 0 && ray.id == rays[i-1].id {
			return Result{}, failure(gerr.SchemaValidationError, fmt.Sprintf("duplicate camera ID %q; try supplying distinct cameras", ray.id))
		}
		if ray.origin.Frame() != frame {
			return Result{}, failure(gerr.FrameMismatch, fmt.Sprintf("ray frame %q differs from %q; try transforming all observations into one frame", ray.origin.Frame(), frame))
		}
	}
	anchorM := rays[0].origin.CoordinatesM()
	var normal geom.Mat3
	var rhs geom.Vec3
	for _, ray := range rays {
		d := ray.direction.Vector()
		deltaM := ray.origin.CoordinatesM().Sub(anchorM)
		var projection geom.Mat3
		for i := range projection {
			for j := range projection[i] {
				value := -d[i] * d[j]
				if i == j {
					value++
				}
				projection[i][j] = value
				normal[i][j] += value
			}
		}
		rhs = rhs.Add(projection.MulVec(deltaM))
	}
	eigenvalues, err := normal.SymmetricEigenvalues()
	if err != nil {
		return Result{}, err
	}
	if eigenvalues[0] <= 0 {
		return Result{}, failure(gerr.IllConditionedRays, "ray normal matrix is singular; try wider camera baselines")
	}
	condition := eigenvalues[2] / eigenvalues[0]
	if !finite(condition) {
		return Result{}, failure(gerr.IllConditionedRays, "ray condition number is not finite; try wider camera baselines")
	}
	offsetM, err := normal.Solve(rhs)
	if err != nil {
		return Result{}, fmt.Errorf("intersect rays: %w", err)
	}
	coordinatesM := anchorM.Add(offsetM)
	point, err := geom.NewPoint(frame, coordinatesM[0], coordinatesM[1], coordinatesM[2])
	if err != nil {
		return Result{}, err
	}
	result := Result{point: point, conditionNumber: condition, minAngleRad: math.Pi / 2}
	for i, ray := range rays {
		residualM := coordinatesM.Sub(ray.origin.CoordinatesM()).Cross(ray.direction.Vector()).Norm()
		optical, err := ray.cameraFromCommon.ApplyPoint(point)
		if err != nil {
			return Result{}, err
		}
		if !finite(residualM) {
			return Result{}, failure(gerr.NonFiniteInput, "ray residual overflowed; try finite, consistently scaled calibration")
		}
		result.views = append(result.views, ViewDiagnostic{id: ray.id, residualM: residualM, depthM: optical.CoordinatesM()[2]})
		result.maxResidualM = math.Max(result.maxResidualM, residualM)
		for _, other := range rays[i+1:] {
			a, b := ray.direction.Vector(), other.direction.Vector()
			angle := math.Atan2(a.Cross(b).Norm(), math.Abs(a.Dot(b)))
			result.angles = append(result.angles, PairAngle{first: ray.id, second: other.id, angleRad: angle})
			result.minAngleRad = math.Min(result.minAngleRad, angle)
		}
	}
	return result, nil
}
