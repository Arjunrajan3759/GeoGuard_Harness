// Package captures stores host-measured, time-bounded camera poses. Registration
// is never an LLM tool; transforms use meters and TBaseFromCamera semantics.
package captures

import (
	"fmt"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"strings"
	"sync"
	"time"
)

// Clock supplies capture age without global time dependencies in tests.
type Clock interface{ Now() time.Time }
type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

type snapshot struct {
	cameraID   string
	transform  geom.RigidTransform
	capturedAt time.Time
	validFor   time.Duration
}

// Registry is safe for concurrent registration/lookup; do not copy after use.
type Registry struct {
	mu       sync.RWMutex
	entries  map[string]snapshot
	capacity int
	maxAge   time.Duration
	clock    Clock
}

// New requires positive count/age bounds; a nil clock selects wall-clock time.
func New(capacity int, maxAge time.Duration, clock Clock) (*Registry, error) {
	if capacity < 1 || maxAge <= 0 {
		return nil, &gerr.Error{Code: gerr.ConfigError, Message: "capture bounds invalid; try positive capacity and maximum age"}
	}
	if clock == nil {
		clock = systemClock{}
	}
	return &Registry{entries: make(map[string]snapshot), capacity: capacity, maxAge: maxAge, clock: clock}, nil
}

// Register stores an immutable, host-measured camera snapshot in robot_base.
// Oldest capturedAt is evicted at capacity; ID lexicographic order breaks ties.
func (r *Registry) Register(captureID, cameraID string, tBaseFromCam geom.RigidTransform, capturedAt time.Time, validFor time.Duration) error {
	if err := r.validate(); err != nil {
		return err
	}
	if strings.TrimSpace(captureID) == "" || strings.TrimSpace(cameraID) == "" || capturedAt.IsZero() || validFor <= 0 || capturedAt.After(r.clock.Now()) {
		return &gerr.Error{Code: gerr.SchemaValidationError, Message: fmt.Sprintf("capture %q metadata invalid; try a new capture_id, camera ID, past timestamp and positive lifetime", captureID)}
	}
	if tBaseFromCam.Target() != "robot_base" || tBaseFromCam.Source() == "" {
		return &gerr.Error{Code: gerr.FrameMismatch, Message: fmt.Sprintf("capture %q transform target %q invalid; try TBaseFromCamera with calibrated optical source", captureID, tBaseFromCam.Target())}
	}
	value := snapshot{cameraID, tBaseFromCam, capturedAt, validFor}
	r.mu.Lock()
	defer r.mu.Unlock()
	if old, ok := r.entries[captureID]; ok {
		if old.cameraID == cameraID && old.transform == tBaseFromCam && old.capturedAt.Equal(capturedAt) && old.validFor == validFor {
			return nil
		}
		return &gerr.Error{Code: gerr.ConflictingTransform, Message: fmt.Sprintf("capture %q already registered differently; try re-capture with a new capture_id", captureID)}
	}
	r.entries[captureID] = value
	if len(r.entries) > r.capacity {
		oldest := ""
		for id, v := range r.entries {
			if oldest == "" || v.capturedAt.Before(r.entries[oldest].capturedAt) || (v.capturedAt.Equal(r.entries[oldest].capturedAt) && id < oldest) {
				oldest = id
			}
		}
		delete(r.entries, oldest)
	}
	return nil
}

// Get returns a copied TBaseFromCamera and its age, never a stale transform.
func (r *Registry) Get(captureID, cameraID string) (geom.RigidTransform, time.Duration, error) {
	if err := r.validate(); err != nil {
		return geom.RigidTransform{}, 0, err
	}
	r.mu.RLock()
	value, ok := r.entries[captureID]
	r.mu.RUnlock()
	if !ok {
		return geom.RigidTransform{}, 0, &gerr.Error{Code: gerr.UnknownCapture, Message: fmt.Sprintf("capture %q unknown or evicted; try re-capture and use the new capture_id", captureID)}
	}
	age := r.clock.Now().Sub(value.capturedAt)
	if value.cameraID != cameraID {
		return geom.RigidTransform{}, age, &gerr.Error{Code: gerr.CaptureCameraMismatch, Message: fmt.Sprintf("capture %q belongs to camera %q, not %q; try re-capture with the correct camera", captureID, value.cameraID, cameraID)}
	}
	if age < 0 || age >= value.validFor || age >= r.maxAge {
		return geom.RigidTransform{}, age, &gerr.Error{Code: gerr.StaleCapture, Message: fmt.Sprintf("capture %q age %s is stale; try re-capture and use the new capture_id", captureID, age)}
	}
	return value.transform, age, nil
}

// Len returns the current bounded entry count, including retained expired entries.
func (r *Registry) Len() int { r.mu.RLock(); defer r.mu.RUnlock(); return len(r.entries) }

func (r *Registry) validate() error {
	if r == nil || r.clock == nil || r.capacity < 1 || r.entries == nil {
		return &gerr.Error{Code: gerr.ConfigError, Message: "uninitialized capture registry; try captures.New with explicit limits"}
	}
	return nil
}
