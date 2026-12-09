package testutil_test

import (
	"math"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/camera"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/frames"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gates"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/presets"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/safety"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/triangulate"
	"pgregory.net/rapid"
)

func TestRapidFrameGraph(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		a, b := drawTransform(t, "base", "middle"), drawTransform(t, "middle", "camera")
		graph := frames.New()
		if err := graph.Register(a); err != nil {
			t.Fatal(err)
		}
		if err := graph.Register(b); err != nil {
			t.Fatal(err)
		}
		expected, err := a.Compose(b)
		if err != nil {
			t.Fatal(err)
		}
		actual, err := graph.Get("base", "camera")
		if err != nil {
			t.Fatal(err)
		}
		closeVec(t, actual.TranslationM(), expected.TranslationM(), 1e-9)
		closeFloat(t, actual.Rotation().AngleTo(expected.Rotation()), 0, 1e-9)
		if err := graph.Register(expected); err != nil {
			t.Fatal("consistent cycle rejected", err)
		}
		inverse, err := graph.Get("camera", "base")
		if err != nil {
			t.Fatal(err)
		}
		v := drawVec(t)
		p, err := geom.NewPoint("camera", v[0], v[1], v[2])
		if err != nil {
			t.Fatal(err)
		}
		out, err := actual.ApplyPoint(p)
		if err != nil {
			t.Fatal(err)
		}
		back, err := inverse.ApplyPoint(out)
		if err != nil {
			t.Fatal(err)
		}
		closeVec(t, back.CoordinatesM(), v, 1e-9)
		bad, err := geom.NewRigidTransform("base", "camera", expected.TranslationM().Add(geom.Vec3{.01, 0, 0}), expected.Rotation())
		if err != nil {
			t.Fatal(err)
		}
		if err := graph.Register(bad); err == nil {
			t.Fatal("conflict accepted")
		}
	})
}
func TestRapidCameraTriangulationGates(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		target, err := geom.NewPoint("robot_base", rapid.Float64Range(.2, .8).Draw(t, "x_m"), rapid.Float64Range(-.4, .4).Draw(t, "y_m"), rapid.Float64Range(.1, .7).Draw(t, "z_m"))
		if err != nil {
			t.Fatal(err)
		}
		up, err := geom.NewDirection("robot_base", geom.Vec3{0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		var rays []triangulate.Ray
		for i, frame := range []geom.FrameID{"left", "right", "rear"} {
			positions := [3]geom.Vec3{{-.3, -.6, 1.5}, {1.3, -.6, 1.5}, {.5, .9, 1.5}}
			eyeM := positions[i]
			eye, err := geom.NewPoint("robot_base", eyeM[0], eyeM[1], eyeM[2])
			if err != nil {
				t.Fatal(err)
			}
			transform, err := camera.LookAt(frame, eye, target, up)
			if err != nil {
				t.Fatal(err)
			}
			inverse, err := transform.Inverse()
			if err != nil {
				t.Fatal(err)
			}
			optical, err := inverse.ApplyPoint(target)
			if err != nil {
				t.Fatal(err)
			}
			intrinsics, err := camera.NewIntrinsics(frame, 1920, 1440, 700, 700, 960, 720)
			if err != nil {
				t.Fatal(err)
			}
			u, v, err := intrinsics.Project(optical)
			if err != nil {
				t.Fatal(err)
			}
			closeFloat(t, u, 960, 1e-6)
			closeFloat(t, v, 720, 1e-6)
			direction, err := intrinsics.Ray(u, v)
			if err != nil {
				t.Fatal(err)
			}
			closeFloat(t, direction.Vector().Norm(), 1, 1e-12)
			ray, err := triangulate.NewRay(string(frame), transform, direction)
			if err != nil {
				t.Fatal(err)
			}
			rays = append(rays, ray)
		}
		result, err := triangulate.Intersect(rays)
		if err != nil {
			t.Fatal(err)
		}
		closeVec(t, result.Point().CoordinatesM(), target.CoordinatesM(), 1e-6)
		limits, err := gates.NewLimits(1e4, 5*math.Pi/180, .015)
		if err != nil {
			t.Fatal(err)
		}
		report, err := limits.Check(result)
		if err != nil || !report.Passed() {
			t.Fatal("false rejection", err)
		}
		rays[0], rays[2] = rays[2], rays[0]
		reordered, err := triangulate.Intersect(rays)
		if err != nil {
			t.Fatal(err)
		}
		closeVec(t, result.Point().CoordinatesM(), reordered.Point().CoordinatesM(), 1e-9)
		// Exercise nonprincipal pixels independently from target-centric LookAt views.
		intrinsics, err := camera.NewIntrinsics("optical", 640, 480, 500, 500, 320, 240)
		if err != nil {
			t.Fatal(err)
		}
		u, v := rapid.Float64Range(0, 639).Draw(t, "u_px"), rapid.Float64Range(0, 479).Draw(t, "v_px")
		direction, err := intrinsics.Ray(u, v)
		if err != nil {
			t.Fatal(err)
		}
		p := direction.Vector().Scale(rapid.Float64Range(.1, 10).Draw(t, "depth_m"))
		point, err := geom.NewPoint("optical", p[0], p[1], p[2])
		if err != nil {
			t.Fatal(err)
		}
		// Normalizing a boundary ray can put the represented point a few ULPs
		// outside the image. Strict Project must reject that point, not clamp it.
		rawU, rawV := 500*(p[0]/p[2])+320, 500*(p[1]/p[2])+240
		closeFloat(t, u, rawU, 1e-6)
		closeFloat(t, v, rawV, 1e-6)
		outU, outV, err := intrinsics.Project(point)
		if rawU < 0 || rawV < 0 || rawU >= 640 || rawV >= 480 {
			e, ok := gerr.As(err)
			if !ok || e.Code != gerr.PixelOutOfBounds {
				t.Fatal("represented outside point must be rejected", err)
			}
		} else {
			if err != nil {
				t.Fatal(err)
			}
			closeFloat(t, u, outU, 1e-6)
			closeFloat(t, v, outV, 1e-6)
		}
	})
}
func TestRapidWorkspaceAndPresets(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		workspace, err := safety.NewWorkspace([2]float64{.15, .85}, [2]float64{-.5, .5}, [2]float64{.02, .8})
		if err != nil {
			t.Fatal(err)
		}
		p, err := geom.NewPoint("robot_base", rapid.Float64Range(.15, .85).Draw(t, "x_m"), rapid.Float64Range(-.5, .5).Draw(t, "y_m"), rapid.Float64Range(.02, .8).Draw(t, "z_m"))
		if err != nil {
			t.Fatal(err)
		}
		if err := workspace.Validate(p); err != nil {
			t.Fatal(err)
		}
		axis := rapid.IntRange(0, 2).Draw(t, "axis")
		v := p.CoordinatesM()
		bounds := [3][2]float64{{.15, .85}, {-.5, .5}, {.02, .8}}
		v[axis] = bounds[axis][1] + 1e-6
		outside, err := geom.NewPoint("robot_base", v[0], v[1], v[2])
		if err != nil {
			t.Fatal(err)
		}
		if err := workspace.Validate(outside); err == nil {
			t.Fatal("unsafe point accepted")
		}
		preset, err := geom.RotationFromEulerDeg(180, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		registry, err := presets.New(map[string]geom.Rotation{"top": preset})
		if err != nil {
			t.Fatal(err)
		}
		r, err := registry.Resolve("top", rapid.Float64Range(-math.Pi, math.Pi).Draw(t, "yaw_rad"))
		if err != nil {
			t.Fatal(err)
		}
		closeVec(t, r.Rotate(geom.Vec3{0, 0, 1}), geom.Vec3{0, 0, -1}, 1e-9)
	})
}
