package eval

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/sim"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

// Options identifies the seeded workload and caller-supplied Git provenance.
type Options struct {
	Tasks     int
	Seed      uint64
	NoisePx   float64
	GitCommit string
	Dirty     bool
}

// Run evaluates identical observations without any hardware or network access.
func Run(ctx context.Context, o Options) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	if o.Tasks < 50 || o.GitCommit == "" {
		return Report{}, fmt.Errorf("at least 50 tasks and a git revision required; try --tasks 50")
	}
	tasks, err := sim.Generate(ctx, o.Tasks, o.Seed, o.NoisePx)
	if err != nil {
		return Report{}, err
	}
	report := Report{Tasks: o.Tasks, Seed: o.Seed, NoisePx: o.NoisePx, GitCommit: o.GitCommit, Dirty: o.Dirty, Limitations: []string{
		"These are scripted mutants, not a real LLM evaluation; no model, robot, or hardware was run.",
		"All calibration is synthetic DEMO ONLY: three LookAt cameras with small seeded rig jitter, targets sampled with a 0.05 m workspace margin, and yaw sampled from 30, 45, 60, 90, 120, 150 degrees.",
		"Baseline arms share correct ungated triangulation, then inject exactly one convention bug. They deliberately bypass production guards; they never emit backend commands.",
		"Each paired bad-grounding trial displaces one random observation by exactly 60 px in a random image direction. Catch rates do not generalize to all grounding failures.",
		"Convention errors mean position over 1 cm OR orientation over 5 degrees. Completion is reported separately; failures never count as successful correct predictions.",
		"JSON excludes timestamps and wall-clock latency. The separate benchmark artifact records informational triangulate-plus-command p95 latency.",
	}}
	names := []string{"geoguard"}
	for _, kind := range sim.Kinds() {
		names = append(names, string(kind))
	}
	for _, name := range names {
		a := Arm{Name: name, Tasks: o.Tasks}
		errorsMM := make([]float64, 0, o.Tasks)
		for _, task := range tasks {
			if err := ctx.Err(); err != nil {
				return Report{}, err
			}
			var pose geom.Pose
			if name == "geoguard" {
				d, err := dispatcher(task)
				if err != nil {
					return Report{}, err
				}
				pose, err = commandPose(ctx, d, task)
				if err != nil {
					return Report{}, err
				}
				bad, err := json.Marshal(task.Bad)
				if err != nil {
					return Report{}, err
				}
				response := d.TriangulateObject(ctx, bad)
				if response.Status() != gerr.StatusOK && response.Command() != nil {
					return Report{}, fmt.Errorf("failed grounding trial emitted a command")
				}
				if response.Status() == gerr.StatusRejected && response.Failure() != nil {
					switch response.Failure().Code {
					case gerr.HighReprojectionResidual, gerr.LowTriangulationAngle, gerr.IllConditionedRays, gerr.NegativeDepth:
						a.BadGroundingCaught++
					}
				}
			} else {
				pose, err = sim.Baseline(ctx, task, sim.Kind(name))
				if err != nil {
					return Report{}, err
				}
				// Ungated baseline cannot claim to catch an accepted bad estimate.
				if _, err := sim.Estimate(ctx, task, task.Bad); err != nil {
					return Report{}, err
				}
			}
			physical, err := task.Config.Graph().TransformPose("robot_base", pose)
			if err != nil {
				return Report{}, err
			}
			rotation, err := sim.ExpectedRotation(task)
			if err != nil {
				return Report{}, err
			}
			positionErrorM := physical.Position().CoordinatesM().Sub(task.Truth.CoordinatesM()).Norm()
			if positionErrorM > .01 || physical.Rotation().AngleTo(rotation) > 5*math.Pi/180 {
				a.ConventionErrors++
			}
			errorsMM = append(errorsMM, positionErrorM*1000)
			a.Completed++
		}
		a.Position = summarize(errorsMM)
		a.ConventionErrorRate = float64(a.ConventionErrors) / float64(a.Tasks)
		a.CaughtRate = float64(a.BadGroundingCaught) / float64(a.Tasks)
		report.Arms = append(report.Arms, a)
	}
	return report, nil
}
func dispatcher(task sim.Task) (*tools.Dispatcher, error) {
	logger, err := audit.New(io.Discard)
	if err != nil {
		return nil, err
	}
	return tools.New(task.Config, logger)
}
func commandPose(ctx context.Context, d *tools.Dispatcher, task sim.Task) (geom.Pose, error) {
	data, err := json.Marshal(task.Noisy)
	if err != nil {
		return geom.Pose{}, err
	}
	response := d.TriangulateObject(ctx, data)
	if response.Status() != gerr.StatusOK {
		return geom.Pose{}, response.Failure()
	}
	point := response.Point()
	if point == nil {
		return geom.Pose{}, fmt.Errorf("successful triangulation missing point")
	}
	request := tools.MoveRequest{TargetPoint: *point, OrientationPreset: task.Preset, YawAdjustDeg: task.YawAdjustDeg}
	data, err = json.Marshal(request)
	if err != nil {
		return geom.Pose{}, err
	}
	response = d.BuildMoveCommand(ctx, data)
	if response.Status() != gerr.StatusOK {
		return geom.Pose{}, response.Failure()
	}
	command := response.Command()
	if command == nil {
		return geom.Pose{}, fmt.Errorf("successful move missing command")
	}
	v := command.PositionM()
	p, err := geom.NewPoint("robot_base", v[0], v[1], v[2])
	if err != nil {
		return geom.Pose{}, err
	}
	r, err := geom.RotationFromQuat(command.Quaternion(), command.QuaternionOrder())
	if err != nil {
		return geom.Pose{}, err
	}
	return geom.NewPose(p, r)
}
