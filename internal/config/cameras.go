package config

import (
	"fmt"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/camera"
)

func (c *Config) loadCameras(specs []cameraSpec) error {
	if len(specs) == 0 {
		return bad("cameras", "at least one camera is required")
	}
	c.cameras = make(map[string]camera.Intrinsics, len(specs))
	for i, spec := range specs {
		path := fmt.Sprintf("cameras[%d]", i)
		if !nonblank(spec.ID) {
			return bad(path+".id", "camera ID is required")
		}
		if _, exists := c.cameras[spec.ID]; exists {
			return bad(path+".id", "duplicate camera ID "+spec.ID)
		}
		if _, err := c.graph.Get("robot_base", spec.FrameID); err != nil {
			return bad(path+".frame_id", err.Error())
		}
		if spec.Intrinsics == nil {
			return bad(path+".intrinsics", "intrinsics are required")
		}
		intrinsic := spec.Intrinsics
		if intrinsic.WidthPx == nil || *intrinsic.WidthPx <= 0 {
			return bad(path+".intrinsics.width_px", "positive width is required")
		}
		if intrinsic.HeightPx == nil || *intrinsic.HeightPx <= 0 {
			return bad(path+".intrinsics.height_px", "positive height is required")
		}
		paths := [4]string{"fx_px", "fy_px", "cx_px", "cy_px"}
		pointers := [4]*float64{intrinsic.FxPx, intrinsic.FyPx, intrinsic.CxPx, intrinsic.CyPx}
		var values [4]float64
		for j, value := range pointers {
			parsed, err := number(value, path+".intrinsics."+paths[j])
			if err != nil {
				return err
			}
			if j < 2 && parsed <= 0 {
				return bad(path+".intrinsics."+paths[j], "focal length must be positive")
			}
			values[j] = parsed
		}
		calibration, err := camera.NewIntrinsics(spec.FrameID, *intrinsic.WidthPx, *intrinsic.HeightPx, values[0], values[1], values[2], values[3])
		if err != nil {
			return bad(path+".intrinsics", err.Error())
		}
		c.cameras[spec.ID] = calibration
	}
	return nil
}
