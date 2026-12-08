package frames

import (
	"fmt"
	"sort"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// lookup requires the graph lock. It discovers a path before composing geometry,
// so overflow on an unrelated branch cannot prevent lookup of a valid path.
func (g *Graph) lookup(target, source geom.FrameID) (geom.RigidTransform, error) {
	for _, frame := range []geom.FrameID{target, source} {
		if _, exists := g.edges[frame]; !exists {
			return geom.RigidTransform{}, &gerr.Error{Code: gerr.UnknownFrame, Message: fmt.Sprintf("frame %q is not registered; try registering its calibrated transform first", frame)}
		}
	}
	identity, err := geom.NewRigidTransform(source, source, geom.Vec3{}, geom.Identity())
	if err != nil {
		return geom.RigidTransform{}, err
	}
	if target == source {
		return identity, nil
	}
	queue := []geom.FrameID{source}
	visited := map[geom.FrameID]bool{source: true}
	parents := make(map[geom.FrameID]geom.FrameID)
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		for _, next := range sortedNeighbors(g.edges[current]) {
			if visited[next] {
				continue
			}
			visited[next] = true
			parents[next] = current
			if next == target {
				return g.composePath(target, source, parents, identity)
			}
			queue = append(queue, next)
		}
	}
	return geom.RigidTransform{}, &gerr.Error{Code: gerr.NoTransformPath, Message: fmt.Sprintf("no transform path from %q to %q; try registering calibration connecting these frames", source, target)}
}

func (g *Graph) composePath(target, source geom.FrameID, parents map[geom.FrameID]geom.FrameID, result geom.RigidTransform) (geom.RigidTransform, error) {
	var reversed []geom.RigidTransform
	for node := target; node != source; node = parents[node] {
		reversed = append(reversed, g.edges[parents[node]][node])
	}
	for i := len(reversed) - 1; i >= 0; i-- {
		var err error
		result, err = reversed[i].Compose(result)
		if err != nil {
			return geom.RigidTransform{}, fmt.Errorf("compose registered path: %w", err)
		}
	}
	return result, nil
}

func sortedNeighbors(values map[geom.FrameID]geom.RigidTransform) []geom.FrameID {
	keys := make([]geom.FrameID, 0, len(values))
	for frame := range values {
		keys = append(keys, frame)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	return keys
}

// Frames returns a sorted value copy of every registered frame ID.
func (g *Graph) Frames() []geom.FrameID {
	g.mu.RLock()
	defer g.mu.RUnlock()
	keys := make([]geom.FrameID, 0, len(g.edges))
	for frame := range g.edges {
		keys = append(keys, frame)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	return keys
}
