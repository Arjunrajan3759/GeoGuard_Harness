package llmarm

import (
	"context"
	"encoding/json"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/eval"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
	"sort"
)

type calibrationText struct {
	CameraID     string     `json:"camera_id"`
	Frame        string     `json:"optical_frame"`
	TranslationM [3]float64 `json:"base_from_optical_translation_m"`
	Quaternion   [4]float64 `json:"base_from_optical_quaternion_wxyz"`
	Focal        [2]float64 `json:"focal_px"`
	Principal    [2]float64 `json:"principal_px"`
	Distortion   [5]float64 `json:"distortion_k1_k2_k3_p1_p2"`
}
type taskPrompt struct {
	TaskID           int                 `json:"task_id"`
	Observations     []tools.Observation `json:"observations"`
	Preset           string              `json:"orientation_preset"`
	YawDeg           float64             `json:"yaw_adjust_deg"`
	Calibration      []calibrationText   `json:"calibration,omitempty"`
	PresetQuaternion *[4]float64         `json:"preset_quaternion_wxyz,omitempty"`
}

func prompt(ctx context.Context, task eval.AgentTask, useTools bool) ([]message, []functionDefinition, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	observations := task.Scene.Noisy.Observations
	if task.BadGrounding {
		observations = task.Scene.Bad.Observations
	}
	value := taskPrompt{TaskID: task.Scene.ID, Observations: observations, Preset: task.Scene.Preset, YawDeg: task.Scene.YawAdjustDeg}
	system := "Localize the target in robot_base from supplied pixels, then build a move with the named orientation preset and base yaw. z_offset_m=0. Use only the advertised semantic tools. Discover capabilities if necessary. Do not execute code or supply raw transforms/quaternions. If geometry rejects observations, abstain; do not invent replacement pixels."
	var functions []functionDefinition
	if useTools {
		schemas, err := tools.Schemas()
		if err != nil {
			return nil, nil, err
		}
		names := make([]string, 0, len(schemas))
		for name := range schemas {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			functions = append(functions, functionDefinition{Type: "function", Function: functionSpec{Name: name, Description: "GeoGuard semantic geometry tool; errors never carry commands.", Parameters: schemas[name]}})
		}
	} else {
		system = "Synthetic offline baseline: do geometry yourself from the calibration text, without code execution or tools. TBaseFromOptical means p_base=R*p_optical+t; optical +z forward. Radial/tangential order is k1,k2,k3,p1,p2. Final orientation is base Rz(yaw_adjust_deg) times the preset. Return ONLY JSON: {\"status\":\"ok\",\"frame_id\":\"robot_base\",\"position_m\":[x,y,z],\"quaternion\":[a,b,c,d],\"quaternion_order\":\"WXYZ\"}; order may explicitly be XYZW. If observations are inconsistent return {\"status\":\"rejected\"}."
		cameras := task.Scene.Config.Cameras()
		ids := make([]string, 0, len(cameras))
		for id := range cameras {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			c := cameras[id]
			transform, err := task.Scene.Config.Graph().Get("robot_base", c.Frame())
			if err != nil {
				return nil, nil, err
			}
			q, err := transform.Rotation().Quat(geom.WXYZ)
			if err != nil {
				return nil, nil, err
			}
			fx, fy := c.FocalLengthsPx()
			cx, cy := c.PrincipalPointPx()
			value.Calibration = append(value.Calibration, calibrationText{CameraID: id, Frame: string(c.Frame()), TranslationM: transform.TranslationM(), Quaternion: q, Focal: [2]float64{fx, fy}, Principal: [2]float64{cx, cy}, Distortion: c.Distortion().Coefficients()})
		}
		q, err := task.Scene.Config.Presets()[task.Scene.Preset].Quat(geom.WXYZ)
		if err != nil {
			return nil, nil, err
		}
		value.PresetQuaternion = &q
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, nil, err
	}
	return []message{{Role: "system", Content: system}, {Role: "user", Content: string(data)}}, functions, nil
}
