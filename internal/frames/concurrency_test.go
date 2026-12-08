package frames_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/frames"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
)

func TestConcurrentReadsAndRegistrations(t *testing.T) {
	t.Parallel()
	graph := frames.New()
	stable := transform(t, "base", "camera", geom.Vec3{1, 2, 3}, geom.Identity())
	register(t, graph, stable)
	point, err := geom.NewPoint("camera", .1, .2, .3)
	if err != nil {
		t.Fatal(err)
	}
	direction, err := geom.NewDirection("camera", geom.Vec3{1, 0, 0})
	if err != nil {
		t.Fatal(err)
	}
	pose, err := geom.NewPose(point, geom.Identity())
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	failures := make(chan error, 33)
	var workers sync.WaitGroup
	for range 32 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			for range 100 {
				value, err := graph.Get("base", "camera")
				if err != nil {
					failures <- err
					return
				}
				if value.TranslationM() != stable.TranslationM() {
					failures <- fmt.Errorf("stable transform changed")
					return
				}
				if _, err := graph.Get("camera", "base"); err != nil {
					failures <- err
					return
				}
				if _, err := graph.TransformPoint("base", point); err != nil {
					failures <- err
					return
				}
				if _, err := graph.TransformDirection("base", direction); err != nil {
					failures <- err
					return
				}
				if _, err := graph.TransformPose("base", pose); err != nil {
					failures <- err
					return
				}
				names := graph.Frames()
				for i := 1; i < len(names); i++ {
					if names[i-1] >= names[i] {
						failures <- fmt.Errorf("unsorted frames")
						return
					}
				}
			}
		}()
	}
	workers.Add(1)
	go func() {
		defer workers.Done()
		<-start
		for i := 0; i < 100; i++ {
			value, err := geom.NewRigidTransform("base", geom.FrameID(fmt.Sprintf("new_%03d", i)), geom.Vec3{float64(i), 0, 0}, geom.Identity())
			if err != nil {
				failures <- err
				return
			}
			if err := graph.Register(value); err != nil {
				failures <- err
				return
			}
		}
	}()
	close(start)
	workers.Wait()
	close(failures)
	for err := range failures {
		t.Error(err)
	}
	if len(graph.Frames()) != 102 {
		t.Fatal("registrations lost")
	}
}
