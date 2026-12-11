package tools

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/backend"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/triangulate"
)

func (d *Dispatcher) triangulate(ctx context.Context, input []byte) (response Response) {
	var uses []audit.CaptureUse
	defer func() { response.captures = uses }()
	const name = "triangulate_object"
	request, err := decode[TriangulateRequest](input, requestSchemas()[name])
	if err != nil {
		return failed(err, name, input)
	}
	outputFrame := request.OutputFrame
	if outputFrame == "" {
		outputFrame = "robot_base"
	}
	if _, err := d.graph.Get(geom.FrameID(outputFrame), "robot_base"); err != nil {
		return d.frameFailure(err, outputFrame, name, input)
	}
	rays := make([]triangulate.Ray, 0, len(request.Observations))
	for _, observation := range request.Observations {
		if err := ctx.Err(); err != nil {
			return failed(err, name, input)
		}
		calibration, ok := d.cameras[observation.CameraID]
		if !ok {
			return failed(&gerr.Error{Code: gerr.UnknownCamera, Message: fmt.Sprintf("unknown camera %s; allowed cameras: %s; try list_capabilities and an exact camera name", diagnosticName(observation.CameraID), d.cameraNames())}, name, input)
		}
		opticalRay, err := calibration.Ray(observation.UPx, observation.VPx)
		if err != nil {
			return failed(err, name, input)
		}
		var transform geom.RigidTransform
		if observation.CaptureID != "" {
			if d.captures == nil {
				return failed(&gerr.Error{Code: gerr.UnknownCapture, Message: fmt.Sprintf("capture %q unavailable; try host re-capture and a new capture_id", observation.CaptureID)}, name, input)
			}
			var age time.Duration
			transform, age, err = d.captures.Get(observation.CaptureID, observation.CameraID)
			if err == nil {
				uses = append(uses, audit.CaptureUse{CaptureID: observation.CaptureID, CameraID: observation.CameraID, AgeMS: float64(age) / float64(time.Millisecond)})
			}
		} else {
			transform, err = d.graph.Get("robot_base", calibration.Frame())
		}
		if err != nil {
			return failed(err, name, input)
		}
		ray, err := triangulate.NewRay(observation.CameraID, transform, opticalRay)
		if err != nil {
			return failed(err, name, input)
		}
		rays = append(rays, ray)
	}
	estimate, err := triangulate.Intersect(rays)
	if err != nil {
		return failed(err, name, input)
	}
	report, err := d.limits.Check(estimate)
	outcomes := make([]audit.GateOutcome, 0, 4)
	for _, outcome := range report.Outcomes() {
		outcomes = append(outcomes, audit.GateOutcome{Code: outcome.Code(), Passed: outcome.Passed(), Measured: outcome.Measured(), Limit: outcome.Limit(), CameraID: outcome.CameraID()})
	}
	if err != nil {
		response := failed(err, name, input)
		response.gates = outcomes
		return response
	}
	point, err := d.graph.TransformPoint(geom.FrameID(outputFrame), estimate.Point())
	if err != nil {
		return failed(err, name, input)
	}
	v := point.CoordinatesM()
	depths := make(map[string]float64)
	for _, view := range estimate.Views() {
		depths[view.CameraID()] = view.DepthM()
	}
	return Response{result: OK[backend.BackendCommand](nil), point: &PointData{XM: v[0], YM: v[1], ZM: v[2], FrameID: outputFrame}, maxResidualM: estimate.MaxResidualM(), minAngleDeg: estimate.MinTriangulationAngleRad() * 180 / math.Pi, depthsM: depths, gates: outcomes}
}

func (d *Dispatcher) buildMove(ctx context.Context, input []byte) Response {
	const name = "build_move_command"
	request, err := decode[MoveRequest](input, requestSchemas()[name])
	if err != nil {
		return failed(err, name, input)
	}
	p := request.TargetPoint
	point, err := geom.NewPoint(geom.FrameID(p.FrameID), p.XM, p.YM, p.ZM)
	if err != nil {
		return d.frameFailure(err, p.FrameID, name, input)
	}
	point, err = d.graph.TransformPoint("robot_base", point)
	if err != nil {
		return d.frameFailure(err, p.FrameID, name, input)
	}
	point, err = d.workspace.OffsetAndValidate(point, request.ZOffsetM)
	if err != nil {
		return failed(err, name, input)
	}
	rotation, err := d.presets.Resolve(request.OrientationPreset, degreesToRadians(request.YawAdjustDeg))
	if err != nil {
		return failed(err, name, input)
	}
	pose, err := geom.NewPose(point, rotation)
	if err != nil {
		return failed(err, name, input)
	}
	if err := ctx.Err(); err != nil {
		return failed(err, name, input)
	}
	command, err := backend.Export(pose, d.workspace, d.order)
	if err != nil {
		return failed(err, name, input)
	}
	return Response{result: OK(command)}
}
