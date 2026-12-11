package camera

import (
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"math"
)

// Distortion is immutable Brown-Conrady normalized-coordinate calibration.
// Its zero value means no distortion. Coefficients are dimensionless.
type Distortion struct{ k1, k2, k3, p1, p2 float64 }

// NewDistortion validates radial magnitudes <=1 and tangential magnitudes <=0.1.
func NewDistortion(k1, k2, k3, p1, p2 float64) (Distortion, error) {
	for i, v := range [5]float64{k1, k2, k3, p1, p2} {
		limit := 1.0
		if i >= 3 {
			limit = .1
		}
		if !finite(v) || math.Abs(v) > limit {
			return Distortion{}, failure(gerr.SchemaValidationError, "distortion coefficient outside supported range; try measured radial <=1 and tangential <=0.1")
		}
	}
	return Distortion{k1, k2, k3, p1, p2}, nil
}

// Coefficients returns k1,k2,k3,p1,p2 by value, with no implicit order conversion.
func (d Distortion) Coefficients() [5]float64 { return [5]float64{d.k1, d.k2, d.k3, d.p1, d.p2} }

// WithDistortion returns calibrated intrinsics without changing the receiver.
func (c Intrinsics) WithDistortion(d Distortion) (Intrinsics, error) {
	if err := c.validate(); err != nil {
		return Intrinsics{}, err
	}
	c.distortion = d
	return c, nil
}

// Distortion returns immutable dimensionless Brown-Conrady calibration.
func (c Intrinsics) Distortion() Distortion { return c.distortion }
func (d Distortion) forward(x, y float64) (float64, float64) {
	r2 := x*x + y*y
	radial := 1 + r2*(d.k1+r2*(d.k2+r2*d.k3))
	return x*radial + 2*d.p1*x*y + d.p2*(r2+2*x*x), y*radial + d.p1*(r2+2*y*y) + 2*d.p2*x*y
}

// Undistort validates raw bounded pixels, then returns ideal normalized x,y.
// A bounded Newton solve rejects nonfinite, folded or unconverged optics.
func (c Intrinsics) Undistort(uPx, vPx float64) (float64, float64, error) {
	if err := c.validate(); err != nil {
		return 0, 0, err
	}
	if err := c.validatePixel(uPx, vPx); err != nil {
		return 0, 0, err
	}
	xd, yd := (uPx-c.cxPx)/c.fxPx, (vPx-c.cyPx)/c.fyPx
	if c.distortion == (Distortion{}) {
		return xd, yd, nil
	}
	d := c.distortion
	x, y := xd, yd
	for range 30 {
		fx, fy := d.forward(x, y)
		ex, ey := fx-xd, fy-yd
		r2 := x*x + y*y
		radial := 1 + r2*(d.k1+r2*(d.k2+r2*d.k3))
		s := d.k1 + 2*d.k2*r2 + 3*d.k3*r2*r2
		a := radial + 2*x*x*s + 2*d.p1*y + 6*d.p2*x
		b := 2*x*y*s + 2*d.p1*x + 2*d.p2*y
		e := radial + 2*y*y*s + 6*d.p1*y + 2*d.p2*x
		det := a*e - b*b
		if !finite(det) || det <= 1e-12 || a <= 0 || e <= 0 {
			break
		}
		if math.Hypot(ex*c.fxPx, ey*c.fyPx) <= 1e-9 {
			return x, y, nil
		}
		x -= (e*ex - b*ey) / det
		y -= (a*ey - b*ex) / det
		if !finite(x) || !finite(y) {
			break
		}
	}
	return 0, 0, failure(gerr.DistortionNonConvergence, "distortion inverse did not converge; try rectified pixels or recalibrate the supported lens model")
}
