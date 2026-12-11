package captures_test

import (
	"fmt"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/captures"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"sync"
	"testing"
	"time"
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }
func TestRegistryLifecycle(t *testing.T) {
	t.Parallel()
	c := &clock{time.Unix(100, 0)}
	r, err := captures.New(2, time.Second, c)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := geom.NewRigidTransform("robot_base", "optical", geom.Vec3{}, geom.Identity())
	if err != nil {
		t.Fatal(err)
	}
	register := func(id string) {
		t.Helper()
		if err := r.Register(id, "cam", tr, c.now, time.Second*2); err != nil {
			t.Fatal(err)
		}
	}
	register("a")
	register("a")
	if err := r.Register("a", "other", tr, c.now, time.Second); err == nil {
		t.Fatal("duplicate conflict")
	}
	if _, _, err := r.Get("a", "other"); err == nil {
		t.Fatal("camera mismatch")
	}
	if _, _, err := r.Get("missing", "cam"); err == nil {
		t.Fatal("unknown")
	}
	c.now = c.now.Add(time.Second)
	if _, _, err := r.Get("a", "cam"); err == nil {
		t.Fatal("max age ignored")
	} else if e, ok := gerr.As(err); !ok || e.Code != gerr.StaleCapture {
		t.Fatal(err)
	}
	register("b")
	register("c")
	if r.Len() != 2 {
		t.Fatal("unbounded")
	}
	if _, _, err := r.Get("a", "cam"); err == nil {
		t.Fatal("oldest retained")
	}
	c.now = c.now.Add(-time.Second * 2)
	if _, _, err := r.Get("b", "cam"); err == nil {
		t.Fatal("future snapshot")
	}
	for _, tc := range []struct {
		id    string
		tr    geom.RigidTransform
		at    time.Time
		valid time.Duration
	}{{"", tr, c.now, time.Second}, {"x", geom.RigidTransform{}, c.now, time.Second}, {"x", tr, c.now.Add(time.Hour), time.Second}, {"x", tr, c.now, 0}, {"x", tr, time.Time{}, time.Second}} {
		if err := r.Register(tc.id, "cam", tc.tr, tc.at, tc.valid); err == nil {
			t.Fatal("invalid registration")
		}
	}
	if err := r.Register("x", "", tr, c.now, time.Second); err == nil {
		t.Fatal("empty camera")
	}
	if _, err := captures.New(0, time.Second, c); err == nil {
		t.Fatal("capacity")
	}
	if _, err := captures.New(1, 0, c); err == nil {
		t.Fatal("max age")
	}
	if _, err := captures.New(1, time.Second, nil); err != nil {
		t.Fatal(err)
	}
}
func TestConcurrentRegistry(t *testing.T) {
	t.Parallel()
	c := &clock{time.Unix(100, 0)}
	r, err := captures.New(8, time.Second, c)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := geom.NewRigidTransform("robot_base", "optical", geom.Vec3{}, geom.Identity())
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				id := fmt.Sprintf("%d-%d", g, i)
				if err := r.Register(id, "cam", tr, c.now, time.Second); err != nil {
					t.Error(err)
				}
				_, _, _ = r.Get(id, "cam")
				if r.Len() > 8 {
					t.Error("capacity")
				}
			}
		}(g)
	}
	wg.Wait()
}

func TestUninitializedAndWallClock(t *testing.T) {
	t.Parallel()
	var zero captures.Registry
	tr, err := geom.NewRigidTransform("robot_base", "optical", geom.Vec3{}, geom.Identity())
	if err != nil {
		t.Fatal(err)
	}
	if err := zero.Register("x", "cam", tr, time.Now(), time.Second); err == nil {
		t.Fatal("zero registry")
	}
	if _, _, err := zero.Get("x", "cam"); err == nil {
		t.Fatal("zero lookup")
	}
	r, err := captures.New(1, time.Second, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Register("live", "cam", tr, time.Now(), time.Second); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.Get("live", "cam"); err != nil {
		t.Fatal(err)
	}
}
func FuzzCaptureRegistry(f *testing.F) {
	f.Add("capture", "camera", int64(-100), int64(1000000000))
	f.Add("", "", int64(0), int64(0))
	f.Fuzz(func(t *testing.T, id, cameraID string, age, lifetime int64) {
		c := &clock{time.Unix(100, 0)}
		r, err := captures.New(2, time.Second, c)
		if err != nil {
			t.Fatal(err)
		}
		tr, err := geom.NewRigidTransform("robot_base", "optical", geom.Vec3{}, geom.Identity())
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Register(id, cameraID, tr, c.now.Add(time.Duration(age)), time.Duration(lifetime)); err != nil {
			return
		}
		pose, elapsed, err := r.Get(id, cameraID)
		if err == nil && (pose.Target() != "robot_base" || elapsed < 0 || elapsed >= time.Second) {
			t.Fatal("invalid snapshot escaped")
		}
	})
}
