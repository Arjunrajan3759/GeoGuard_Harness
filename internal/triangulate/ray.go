// Package triangulate implements deterministic least-squares multi-view ray
// intersection in a common frame. All positions/residuals/depths use meters,
// angles use radians, and immutable results contain diagnostics rather than commands.
package triangulate

import (
	"fmt"
	"math"
	"strings"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// Ray is a calibrated optical observation represented in a common frame.
// Its zero value is invalid. The inverse extrinsic retains actual optical depth.
type Ray struct {
	id               string
	origin           geom.Point
	direction        geom.Direction
	cameraFromCommon geom.RigidTransform
}

// NewRay converts a camera-frame unit direction using TCommonFromCamera. It
// requires an explicit camera ID, matching optical frame, and forward optical ray.
func NewRay(id string, commonFromCamera geom.RigidTransform, opticalRay geom.Direction) (Ray, error) {
	if strings.TrimSpace(id) == "" {
		return Ray{}, failure(gerr.UnknownCamera, "camera ID is empty; try supplying a calibrated camera ID")
	}
	inverse, err := commonFromCamera.Inverse()
	if err != nil {
		return Ray{}, err
	}
	direction, err := commonFromCamera.ApplyDirection(opticalRay)
	if err != nil {
		return Ray{}, err
	}
	if opticalRay.Vector()[2] <= 0 {
		return Ray{}, failure(gerr.NegativeDepth, fmt.Sprintf("camera %q ray is not optical-forward; try a valid image observation", id))
	}
	translationM := commonFromCamera.TranslationM()
	origin, err := geom.NewPoint(commonFromCamera.Target(), translationM[0], translationM[1], translationM[2])
	if err != nil {
		return Ray{}, err
	}
	return Ray{id: id, origin: origin, direction: direction, cameraFromCommon: inverse}, nil
}

// CameraID returns the calibrated observation's explicit camera ID.
func (r Ray) CameraID() string { return r.id }

// Origin returns the camera origin in common-frame meters by value.
func (r Ray) Origin() geom.Point { return r.origin }

// Direction returns the common-frame unit ray direction by value.
func (r Ray) Direction() geom.Direction            { return r.direction }
func finite(value float64) bool                    { return !math.IsNaN(value) && !math.IsInf(value, 0) }
func failure(code gerr.Code, message string) error { return &gerr.Error{Code: code, Message: message} }
