// Package frames provides deterministic, concurrency-safe coordinate-frame lookup.
// Geometry uses meters and radians; transforms follow TTargetFromSource semantics.
package frames

import (
	"fmt"
	"sync"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

type pathKey struct{ target, source geom.FrameID }

// Graph stores calibrated transforms bidirectionally and caches shortest paths.
// Its zero value is ready for use. A Graph must not be copied after first use.
// All state, including cached values, is protected by its RWMutex.
type Graph struct {
	mu    sync.RWMutex
	edges map[geom.FrameID]map[geom.FrameID]geom.RigidTransform // edges[source][target]
	cache map[pathKey]geom.RigidTransform
}

// New returns an empty graph. Register an identity self-transform to name an
// isolated frame; Get never invents unknown frames, even for same-frame requests.
func New() *Graph { return &Graph{} }

// Register atomically adds TTargetFromSource and its inverse. Existing direct
// pairs must agree within 1e-9 m/rad; identical registration is a no-op. New cycles
// must agree within 1e-6 m/rad. Rejected registration leaves edges and cache intact.
// Every actual addition invalidates cached paths, including cached shorter paths.
func (g *Graph) Register(transform geom.RigidTransform) error {
	inverse, err := transform.Inverse()
	if err != nil {
		return err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	target, source := transform.Target(), transform.Source()
	if target == source {
		identity, err := geom.NewRigidTransform(target, source, geom.Vec3{}, geom.Identity())
		if err != nil {
			return err
		}
		if !agrees(transform, identity, 1e-6) {
			return conflicting(target, source)
		}
		if _, exists := g.edges[source]; exists {
			return nil
		}
		g.ensureFrame(source)
		g.cache = nil
		return nil
	}
	if existing, exists := g.edges[source][target]; exists {
		if !agrees(transform, existing, 1e-9) {
			return conflicting(target, source)
		}
		return nil
	}
	_, sourceKnown := g.edges[source]
	_, targetKnown := g.edges[target]
	if sourceKnown && targetKnown {
		existing, err := g.lookup(target, source)
		if err == nil {
			if !agrees(transform, existing, 1e-6) {
				return conflicting(target, source)
			}
		} else if structured, ok := gerr.As(err); !ok || structured.Code != gerr.NoTransformPath {
			return err
		}
	}
	g.ensureFrame(source)
	g.ensureFrame(target)
	g.edges[source][target] = transform
	g.edges[target][source] = inverse
	g.cache = nil
	return nil
}

func (g *Graph) ensureFrame(frame geom.FrameID) {
	if g.edges == nil {
		g.edges = make(map[geom.FrameID]map[geom.FrameID]geom.RigidTransform)
	}
	if g.edges[frame] == nil {
		g.edges[frame] = make(map[geom.FrameID]geom.RigidTransform)
	}
}
func agrees(a, b geom.RigidTransform, tolerance float64) bool {
	return a.TranslationM().Sub(b.TranslationM()).Norm() <= tolerance && a.Rotation().AngleTo(b.Rotation()) <= tolerance
}
func conflicting(target, source geom.FrameID) error {
	return &gerr.Error{Code: gerr.ConflictingTransform, Message: fmt.Sprintf("transform %q from %q conflicts with registered geometry; try checking calibration and transform direction", target, source)}
}

// Get returns TTargetFromSource along a shortest unweighted BFS path. Neighbors
// are traversed in sorted order. Cache hits use a read lock; misses recheck under
// an exclusive lock so a registration cannot publish stale cached geometry.
func (g *Graph) Get(target, source geom.FrameID) (geom.RigidTransform, error) {
	key := pathKey{target: target, source: source}
	g.mu.RLock()
	cached, ok := g.cache[key]
	g.mu.RUnlock()
	if ok {
		return cached, nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if cached, ok := g.cache[key]; ok {
		return cached, nil
	}
	result, err := g.lookup(target, source)
	if err != nil {
		return geom.RigidTransform{}, err
	}
	if g.cache == nil {
		g.cache = make(map[pathKey]geom.RigidTransform)
	}
	g.cache[key] = result
	return result, nil
}
