package frames_test

import (
	"math"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/frames"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

func TestPathOverflowAndInvalidValues(t *testing.T) {
	t.Parallel()
	graph := frames.New()
	huge := math.MaxFloat64
	register(t, graph, transform(t, "b", "a", geom.Vec3{huge, 0, 0}, geom.Identity()))
	register(t, graph, transform(t, "c", "b", geom.Vec3{huge, 0, 0}, geom.Identity()))
	_, err := graph.Get("c", "a")
	requireCode(t, err, gerr.NonFiniteInput)
	// Rejection while checking an overflowing cycle path must not add its edge.
	requireCode(t, graph.Register(transform(t, "c", "a", geom.Vec3{}, geom.Identity())), gerr.NonFiniteInput)
	_, err = graph.Get("c", "a")
	requireCode(t, err, gerr.NonFiniteInput)
	register(t, graph, transform(t, "target", "a", geom.Vec3{}, geom.Identity()))
	closeTransform(t, get(t, graph, "target", "a"), transform(t, "target", "a", geom.Vec3{}, geom.Identity()))
	_, err = graph.TransformPoint("a", geom.Point{})
	requireCode(t, err, gerr.UnknownFrame)
	_, err = graph.TransformDirection("a", geom.Direction{})
	requireCode(t, err, gerr.UnknownFrame)
	_, err = graph.TransformPose("a", geom.Pose{})
	requireCode(t, err, gerr.UnknownFrame)
}

func TestCycleThresholds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name            string
		offsetM, yawRad float64
		accepted        bool
	}{
		{"translation inside", .9e-6, 0, true}, {"translation outside", 1.1e-6, 0, false},
		{"rotation inside", 0, .9e-6, true}, {"rotation outside", 0, 1.1e-6, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			graph := frames.New()
			register(t, graph, transform(t, "b", "a", geom.Vec3{}, geom.Identity()))
			register(t, graph, transform(t, "c", "b", geom.Vec3{}, geom.Identity()))
			rotation, err := geom.RotationFromEulerDeg(0, 0, tc.yawRad*180/math.Pi)
			if err != nil {
				t.Fatal(err)
			}
			err = graph.Register(transform(t, "c", "a", geom.Vec3{tc.offsetM, 0, 0}, rotation))
			if tc.accepted {
				if err != nil {
					t.Fatal(err)
				}
			} else {
				requireCode(t, err, gerr.ConflictingTransform)
			}
		})
	}
}
