// Package camera implements the pinhole optical convention: +x right, +y down,
// +z forward. Pixels are measured from the image's top-left; positions use meters.
package camera

import (
	"fmt"
	"math"
	"strings"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// Intrinsics is an immutable pinhole camera calibration; its zero value is invalid.
type Intrinsics struct {
	frame                  geom.FrameID
	distortion             Distortion
	widthPx, heightPx      int
	fxPx, fyPx, cxPx, cyPx float64
}

// NewIntrinsics validates explicit optical frame, positive image dimensions/focal
// lengths in pixels, and finite principal-point pixel coordinates.
func NewIntrinsics(frame geom.FrameID, widthPx, heightPx int, fxPx, fyPx, cxPx, cyPx float64) (Intrinsics, error) {
	if strings.TrimSpace(string(frame)) == "" {
		return Intrinsics{}, failure(gerr.UnknownFrame, fmt.Sprintf("camera frame %q is empty", frame))
	}
	for _, value := range [4]float64{fxPx, fyPx, cxPx, cyPx} {
		if !finite(value) {
			return Intrinsics{}, failure(gerr.NonFiniteInput, "intrinsics contain NaN or infinity")
		}
	}
	if widthPx <= 0 || heightPx <= 0 || fxPx <= 0 || fyPx <= 0 {
		return Intrinsics{}, failure(gerr.SchemaValidationError, "image dimensions and focal lengths must be positive")
	}
	return Intrinsics{frame: frame, widthPx: widthPx, heightPx: heightPx, fxPx: fxPx, fyPx: fyPx, cxPx: cxPx, cyPx: cyPx}, nil
}

// Frame returns the calibrated optical coordinate frame.
func (c Intrinsics) Frame() geom.FrameID { return c.frame }

// ImageSizePx returns image width and height in pixels.
func (c Intrinsics) ImageSizePx() (int, int) { return c.widthPx, c.heightPx }

// FocalLengthsPx returns horizontal and vertical focal lengths in pixels.
func (c Intrinsics) FocalLengthsPx() (float64, float64) { return c.fxPx, c.fyPx }

// PrincipalPointPx returns the optical principal point's u,v pixel coordinates.
func (c Intrinsics) PrincipalPointPx() (float64, float64) { return c.cxPx, c.cyPx }
func finite(v float64) bool                               { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func failure(code gerr.Code, message string) error {
	return &gerr.Error{Code: code, Message: message + "; try supplying valid camera geometry and calibration"}
}
func (c Intrinsics) validate() error {
	if c.frame == "" {
		return failure(gerr.SchemaValidationError, "uninitialized camera intrinsics")
	}
	return nil
}
func (c Intrinsics) validatePixel(uPx, vPx float64) error {
	if !finite(uPx) || !finite(vPx) {
		return failure(gerr.NonFiniteInput, fmt.Sprintf("pixel (%g,%g) contains NaN or infinity", uPx, vPx))
	}
	if uPx < 0 || vPx < 0 || uPx >= float64(c.widthPx) || vPx >= float64(c.heightPx) {
		return failure(gerr.PixelOutOfBounds, fmt.Sprintf("pixel (%g,%g) outside image [0,%d) x [0,%d)", uPx, vPx, c.widthPx, c.heightPx))
	}
	return nil
}

// Ray converts a bounded finite pixel to a unit direction in the optical frame.
func (c Intrinsics) Ray(uPx, vPx float64) (geom.Direction, error) {
	if err := c.validate(); err != nil {
		return geom.Direction{}, err
	}
	if err := c.validatePixel(uPx, vPx); err != nil {
		return geom.Direction{}, err
	}
	if c.distortion != (Distortion{}) {
		x, y, err := c.Undistort(uPx, vPx)
		if err != nil {
			return geom.Direction{}, err
		}
		return geom.NewDirection(c.frame, geom.Vec3{x, y, 1})
	}
	return geom.NewDirection(c.frame, geom.Vec3{(uPx - c.cxPx) / c.fxPx, (vPx - c.cyPx) / c.fyPx, 1})
}

// Project maps an optical-frame point in meters to a bounded finite pixel. Points
// at or behind the optical plane fail with NEGATIVE_DEPTH; frame mismatch is an error.
func (c Intrinsics) Project(point geom.Point) (uPx, vPx float64, err error) {
	if err = c.validate(); err != nil {
		return 0, 0, err
	}
	if point.Frame() != c.frame {
		return 0, 0, failure(gerr.FrameMismatch, fmt.Sprintf("expected camera frame %q, received %q", c.frame, point.Frame()))
	}
	p := point.CoordinatesM()
	if p[2] <= 0 {
		return 0, 0, failure(gerr.NegativeDepth, fmt.Sprintf("depth %g m is not positive", p[2]))
	}
	if c.distortion != (Distortion{}) {
		x, y := c.distortion.forward(p[0]/p[2], p[1]/p[2])
		uPx = c.fxPx*x + c.cxPx
		vPx = c.fyPx*y + c.cyPx
		if err = c.validatePixel(uPx, vPx); err != nil {
			return 0, 0, err
		}
		return uPx, vPx, nil
	}
	uPx = c.fxPx*(p[0]/p[2]) + c.cxPx
	vPx = c.fyPx*(p[1]/p[2]) + c.cyPx
	if err = c.validatePixel(uPx, vPx); err != nil {
		return 0, 0, err
	}
	return uPx, vPx, nil
}
