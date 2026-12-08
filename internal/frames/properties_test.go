package frames_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/frames"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
)

func TestRandomTreesAndConsistentCycles(t *testing.T) {
	t.Parallel()
	// #nosec G404 -- Seeded PCG is required for reproducible frame-graph properties.
	rng := rand.New(rand.NewPCG(11, 12))
	for trial := 0; trial < 100; trial++ {
		graph := frames.New()
		names := make([]geom.FrameID, 10)
		rootFromFrame := make([]geom.RigidTransform, 10)
		for i := range names {
			names[i] = geom.FrameID(fmt.Sprintf("f%02d", i))
		}
		rootFromFrame[0] = transform(t, names[0], names[0], geom.Vec3{}, geom.Identity())
		register(t, graph, rootFromFrame[0])
		for i := 1; i < len(names); i++ {
			parent := rng.IntN(i)
			if trial%2 == 0 && i <= 8 {
				parent = i - 1
			} // Exercise depth eight, not only shallow trees.
			r, err := geom.NewRotation(rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64())
			if err != nil {
				t.Fatal(err)
			}
			edge := transform(t, names[parent], names[i], geom.Vec3{rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64()}, r)
			register(t, graph, edge)
			rootFromFrame[i] = compose(t, rootFromFrame[parent], edge) // Explicit manual edge-chain reference.
		}
		checkAllPairs(t, graph, names, rootFromFrame)
		for range 10 {
			a, b := rng.IntN(10), rng.IntN(10)
			register(t, graph, compose(t, inverse(t, rootFromFrame[a]), rootFromFrame[b]))
		}
		checkAllPairs(t, graph, names, rootFromFrame)
	}
}

func checkAllPairs(t *testing.T, graph *frames.Graph, names []geom.FrameID, rootFromFrame []geom.RigidTransform) {
	t.Helper()
	for a, target := range names {
		for b, source := range names {
			expected := compose(t, inverse(t, rootFromFrame[a]), rootFromFrame[b])
			actual := get(t, graph, target, source)
			closeTransform(t, actual, expected)
			closeTransform(t, inverse(t, get(t, graph, source, target)), actual)
			p, err := geom.NewPoint(source, .1, .2, .3)
			if err != nil {
				t.Fatal(err)
			}
			mapped, err := graph.TransformPoint(target, p)
			if err != nil {
				t.Fatal(err)
			}
			want, err := expected.ApplyPoint(p)
			if err != nil {
				t.Fatal(err)
			}
			if mapped.Frame() != target {
				t.Fatal("point lost target frame")
			}
			for i, v := range mapped.CoordinatesM() {
				closeFloat(t, v, want.CoordinatesM()[i], 1e-9)
			}
			round, err := graph.TransformPoint(source, mapped)
			if err != nil {
				t.Fatal(err)
			}
			for i, v := range round.CoordinatesM() {
				closeFloat(t, v, p.CoordinatesM()[i], 1e-9)
			}
			direction, err := geom.NewDirection(source, geom.Vec3{1, 2, 3})
			if err != nil {
				t.Fatal(err)
			}
			rotated, err := graph.TransformDirection(target, direction)
			if err != nil {
				t.Fatal(err)
			}
			expectedDirection, err := expected.ApplyDirection(direction)
			if err != nil {
				t.Fatal(err)
			}
			if rotated.Frame() != target {
				t.Fatal("direction lost target frame")
			}
			for i, v := range rotated.Vector() {
				closeFloat(t, v, expectedDirection.Vector()[i], 1e-12)
			}
			pose, err := geom.NewPose(p, rootFromFrame[b].Rotation())
			if err != nil {
				t.Fatal(err)
			}
			targetPose, err := graph.TransformPose(target, pose)
			if err != nil {
				t.Fatal(err)
			}
			expectedPose, err := expected.ApplyPose(pose)
			if err != nil {
				t.Fatal(err)
			}
			if targetPose.Frame() != target {
				t.Fatal("pose lost target frame")
			}
			for i, v := range targetPose.Position().CoordinatesM() {
				closeFloat(t, v, expectedPose.Position().CoordinatesM()[i], 1e-9)
			}
			closeFloat(t, targetPose.Rotation().AngleTo(expectedPose.Rotation()), 0, 1e-9)
		}
	}
}
