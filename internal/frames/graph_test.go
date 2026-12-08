package frames_test

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/frames"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

func TestGraphBasicsAndErrors(t *testing.T) {
	t.Parallel()
	var graph frames.Graph // The zero value must be usable, including empty Frames().
	if len(graph.Frames()) != 0 {
		t.Fatal("new graph is not empty")
	}
	_, err := graph.Get("missing", "missing")
	requireCode(t, err, gerr.UnknownFrame)
	rotation, err := geom.RotationFromEulerDeg(10, 20, 30)
	if err != nil {
		t.Fatal(err)
	}
	tBaseFromCamera := transform(t, "base", "camera", geom.Vec3{1, 2, 3}, rotation)
	register(t, &graph, tBaseFromCamera)
	closeTransform(t, get(t, &graph, "base", "camera"), tBaseFromCamera)
	closeTransform(t, get(t, &graph, "camera", "base"), inverse(t, tBaseFromCamera))
	closeTransform(t, get(t, &graph, "base", "base"), transform(t, "base", "base", geom.Vec3{}, geom.Identity()))
	if !reflect.DeepEqual(graph.Frames(), []geom.FrameID{"base", "camera"}) {
		t.Fatal("frames are not sorted")
	}
	names := graph.Frames()
	names[0] = "changed"
	if graph.Frames()[0] != "base" {
		t.Fatal("Frames aliases graph state")
	}
	for _, pair := range [][2]geom.FrameID{{"ghost", "base"}, {"base", "ghost"}} {
		_, err := graph.Get(pair[0], pair[1])
		requireCode(t, err, gerr.UnknownFrame)
		if !strings.Contains(err.Error(), "ghost") {
			t.Fatal("unknown ID missing")
		}
	}
	register(t, &graph, transform(t, "island", "island", geom.Vec3{}, geom.Identity()))
	_, err = graph.Get("island", "camera")
	requireCode(t, err, gerr.NoTransformPath)
	if !strings.Contains(err.Error(), "island") || !strings.Contains(err.Error(), "camera") {
		t.Fatal("disconnected frames missing")
	}
	requireCode(t, graph.Register(geom.RigidTransform{}), gerr.UnknownFrame)
	overflowRotation, err := geom.RotationFromEulerDeg(0, 0, 45)
	if err != nil {
		t.Fatal(err)
	}
	overflow := transform(t, "overflow", "new", geom.Vec3{math.MaxFloat64, math.MaxFloat64, 0}, overflowRotation)
	before := graph.Frames()
	requireCode(t, graph.Register(overflow), gerr.NonFiniteInput)
	if !reflect.DeepEqual(before, graph.Frames()) {
		t.Fatal("failed registration changed graph")
	}
}

func TestConflictCyclesAndCacheInvalidation(t *testing.T) {
	t.Parallel()
	graph := frames.New()
	tBaseFromCamera := transform(t, "base", "camera", geom.Vec3{1, 0, 0}, geom.Identity())
	tCameraFromObject := transform(t, "camera", "object", geom.Vec3{2, 0, 0}, geom.Identity())
	register(t, graph, tBaseFromCamera)
	register(t, graph, tCameraFromObject)
	before := get(t, graph, "base", "object") // Populate a composed path in the cache.
	closeFloat(t, before.TranslationM()[0], 3, 1e-9)
	register(t, graph, tBaseFromCamera) // Identical duplicate must not replace data.
	register(t, graph, inverse(t, tBaseFromCamera))
	requireCode(t, graph.Register(transform(t, "base", "camera", geom.Vec3{1 + 1e-7, 0, 0}, geom.Identity())), gerr.ConflictingTransform)
	requireCode(t, graph.Register(transform(t, "base", "object", geom.Vec3{3.01, 0, 0}, geom.Identity())), gerr.ConflictingTransform)
	rotation, err := geom.RotationFromEulerDeg(0, 0, .01)
	if err != nil {
		t.Fatal(err)
	}
	requireCode(t, graph.Register(transform(t, "base", "object", geom.Vec3{3, 0, 0}, rotation)), gerr.ConflictingTransform)
	closeTransform(t, get(t, graph, "base", "object"), before)
	// A within-tolerance cycle adds a shorter direct path; cache must not retain the old chain.
	shortcut := transform(t, "base", "object", geom.Vec3{3 + 5e-7, 0, 0}, geom.Identity())
	register(t, graph, shortcut)
	closeTransform(t, get(t, graph, "base", "object"), shortcut)
	closeTransform(t, get(t, graph, "object", "base"), inverse(t, shortcut))
	// Connecting a formerly disconnected component must make its paths reachable.
	register(t, graph, transform(t, "separate", "separate", geom.Vec3{}, geom.Identity()))
	_, err = graph.Get("base", "separate")
	requireCode(t, err, gerr.NoTransformPath)
	register(t, graph, transform(t, "object", "separate", geom.Vec3{}, geom.Identity()))
	closeFloat(t, get(t, graph, "base", "separate").TranslationM()[0], 3+5e-7, 1e-9)
	// Self-edges establish isolated frames only when consistent with identity.
	requireCode(t, graph.Register(transform(t, "bad", "bad", geom.Vec3{.01, 0, 0}, geom.Identity())), gerr.ConflictingTransform)
	register(t, graph, transform(t, "base", "base", geom.Vec3{}, geom.Identity()))
}

func TestDeterministicShortestPaths(t *testing.T) {
	t.Parallel()
	// Two equally short paths differ only inside the cycle tolerance. Sorted BFS
	// must always choose a over z, regardless of insertion or map iteration order.
	edges := []geom.RigidTransform{
		transform(t, "a", "source", geom.Vec3{}, geom.Identity()),
		transform(t, "z", "source", geom.Vec3{}, geom.Identity()),
		transform(t, "target", "a", geom.Vec3{1, 0, 0}, geom.Identity()),
		transform(t, "target", "z", geom.Vec3{1 + 5e-7, 0, 0}, geom.Identity()),
	}
	for trial := 0; trial < 100; trial++ {
		graph := frames.New()
		for i := range edges {
			index := i
			if trial%2 == 1 {
				index = len(edges) - 1 - i
			}
			register(t, graph, edges[index])
		}
		for range 10 {
			closeFloat(t, get(t, graph, "target", "source").TranslationM()[0], 1, 1e-9)
		}
	}
}
