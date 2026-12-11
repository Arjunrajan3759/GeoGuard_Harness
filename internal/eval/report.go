// Package eval compares scripted convention mutants with the deterministic dispatcher.
package eval

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Stats summarizes completed position errors in millimeters.
type Stats struct {
	MeanMM   float64 `json:"mean_mm"`
	MedianMM float64 `json:"median_mm"`
	P95MM    float64 `json:"p95_mm"`
}

// Arm reports explicit completion counts; rates use all attempted tasks.
type Arm struct {
	Failures            int            `json:"failures,omitempty"`
	FailureRate         float64        `json:"failure_rate,omitempty"`
	ErrorClasses        map[string]int `json:"error_classes,omitempty"`
	Name                string         `json:"name"`
	Tasks               int            `json:"tasks"`
	Completed           int            `json:"completed"`
	ConventionErrors    int            `json:"convention_errors"`
	ConventionErrorRate float64        `json:"convention_error_rate"`
	Position            Stats          `json:"position_error"`
	BadGroundingCaught  int            `json:"bad_grounding_caught"`
	CaughtRate          float64        `json:"caught_bad_grounding_rate"`
}

// Report deliberately excludes clock measurements so seeded JSON is reproducible.
type Report struct {
	Kind        string   `json:"kind,omitempty"`
	Model       string   `json:"model,omitempty"`
	Date        string   `json:"date,omitempty"`
	Tasks       int      `json:"tasks"`
	Seed        uint64   `json:"seed"`
	NoisePx     float64  `json:"noise_px"`
	GitCommit   string   `json:"git_commit"`
	Dirty       bool     `json:"working_tree_dirty"`
	Arms        []Arm    `json:"arms"`
	Limitations []string `json:"limitations"`
}

// JSON returns stable indented JSON, including its terminal newline.
func (r Report) JSON() ([]byte, error) {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// Markdown renders the same measured counts and explicitly states limitations.
func (r Report) Markdown() string {
	var b strings.Builder
	if r.Kind != "" {
		fmt.Fprintf(&b, "Model: `%s`; date: %s\n\n", r.Model, r.Date)
	}
	title := "scripted A/B"
	if r.Kind != "" {
		title = r.Kind + " A/B"
	}
	fmt.Fprintf(&b, "# GeoGuard %s evaluation\n\nTasks per arm: %d; seed: %d; Gaussian noise: %g px.\n\nGit commit: `%s`; working tree dirty: %t.\n\n", title, r.Tasks, r.Seed, r.NoisePx, r.GitCommit, r.Dirty)
	b.WriteString("Convention failure: position > 10 mm or orientation > 5 degrees against independent scene truth and the configured intended orientation. Rates use all tasks; position statistics use completed tasks.\n\n| Arm | Completed | Convention errors | Position mean / median / p95 (mm) | Bad grounding caught |\n|---|---:|---:|---:|---:|\n")
	for _, a := range r.Arms {
		fmt.Fprintf(&b, "| %s | %d/%d | %d (%.1f%%) | %.3f / %.3f / %.3f | %d/%d (%.1f%%) |\n", a.Name, a.Completed, a.Tasks, a.ConventionErrors, 100*a.ConventionErrorRate, a.Position.MeanMM, a.Position.MedianMM, a.Position.P95MM, a.BadGroundingCaught, a.Tasks, 100*a.CaughtRate)
	}
	if r.Kind != "" {
		b.WriteString("\nFailures (not correct completions):\n\n")
		for _, a := range r.Arms {
			fmt.Fprintf(&b, "- %s: %d/%d (%.1f%%).\n", a.Name, a.Failures, a.Tasks, 100*a.FailureRate)
		}
	}
	b.WriteString("\n## Limitations\n\n")
	for _, s := range r.Limitations {
		fmt.Fprintf(&b, "- %s\n", s)
	}
	return b.String()
}
func summarize(values []float64) Stats {
	if len(values) == 0 {
		return Stats{}
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	sum := 0.0
	for _, v := range sorted {
		sum += v
	}
	n := len(sorted)
	median := sorted[n/2]
	if n%2 == 0 {
		median = (sorted[n/2-1] + median) / 2
	}
	return Stats{sum / float64(n), median, sorted[int(math.Ceil(.95*float64(n)))-1]}
}
