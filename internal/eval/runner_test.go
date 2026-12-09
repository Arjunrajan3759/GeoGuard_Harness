package eval

import (
	"context"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/sim"
)

func TestPhaseEightGates(t *testing.T) {
	t.Parallel()
	options := Options{Tasks: 50, Seed: 0, NoisePx: .5, GitCommit: "test-revision", Dirty: true}
	first, err := Run(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Run(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	a, err := first.JSON()
	if err != nil {
		t.Fatal(err)
	}
	b, err := second.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Fatal("seeded reports differ")
	}
	if len(first.Arms) != 5 || first.Tasks != 50 || first.GitCommit != "test-revision" {
		t.Fatal("report provenance/arms missing")
	}
	for i, arm := range first.Arms {
		t.Logf("%s: complete %d/%d errors %d caught %.1f%% position %+v", arm.Name, arm.Completed, arm.Tasks, arm.ConventionErrors, arm.CaughtRate*100, arm.Position)
		if arm.Completed != 50 || arm.Position.MeanMM < 0 || arm.Position.P95MM < arm.Position.MedianMM {
			t.Fatal("invalid completion/statistics")
		}
		if i == 0 {
			if arm.ConventionErrors != 0 || arm.CaughtRate < .95 {
				t.Fatal("GeoGuard gate failed")
			}
		} else {
			if arm.ConventionErrorRate < .90 || arm.CaughtRate != 0 {
				t.Fatal("mutant sanity failed")
			}
		}
	}
	markdown := first.Markdown()
	for _, text := range []string{"Limitations", "scripted mutants", "not a real LLM", "test-revision", "p95"} {
		if !strings.Contains(markdown, text) {
			t.Fatalf("missing %q", text)
		}
	}
	options.NoisePx = 0
	clean, err := Run(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	if clean.Arms[0].Completed != 50 || clean.Arms[0].ConventionErrors != 0 {
		t.Fatal("noise-free regression")
	}
}
func TestInvalidRunAndStatistics(t *testing.T) {
	t.Parallel()
	good := Options{Tasks: 50, GitCommit: "test"}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Run(ctx, good); err == nil {
		t.Fatal("cancel ignored")
	}
	for _, o := range []Options{{Tasks: 49, GitCommit: "test"}, {Tasks: 50}, {Tasks: 50, GitCommit: "test", NoisePx: math.Inf(1)}} {
		if _, err := Run(context.Background(), o); err == nil {
			t.Fatal("bad options accepted")
		}
	}
	if summarize(nil) != (Stats{}) {
		t.Fatal("empty statistics")
	}
	if s := summarize([]float64{4, 1, 3, 2}); s.MeanMM != 2.5 || s.MedianMM != 2.5 || s.P95MM != 4 {
		t.Fatal(s)
	}
	if s := summarize([]float64{3, 1, 2}); s.MedianMM != 2 {
		t.Fatal(s)
	}
	if _, err := (Report{NoisePx: math.NaN()}).JSON(); err == nil {
		t.Fatal("invalid JSON accepted")
	}
}
func BenchmarkTriangulateAndCommand(b *testing.B) {
	tasks, err := sim.Generate(context.Background(), 1, 0, .5)
	if err != nil {
		b.Fatal(err)
	}
	d, err := dispatcher(tasks[0])
	if err != nil {
		b.Fatal(err)
	}
	durations := make([]float64, b.N)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		start := time.Now()
		if _, err := commandPose(context.Background(), d, tasks[0]); err != nil {
			b.Fatal(err)
		}
		durations[i] = float64(time.Since(start).Nanoseconds()) / 1000
	}
	b.StopTimer()
	b.ReportMetric(summarize(durations).P95MM, "p95-us")
}
