package agentloop

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/assets"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

// CLI runs a demo-only provider loop unless --config and --task are supplied.
// Credentials are read from environment and are never printed in diagnostics.
func CLI(ctx context.Context, api string, args []string, out, diagnostics io.Writer) error {
	flags := flag.NewFlagSet("provider example", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	path := flags.String("config", "", "calibrated YAML; default DEMO ONLY")
	task := flags.String("task", "DEMO ONLY synthetic target: head_cam (320,240) and side_cam (320,240). Discover, triangulate, then build top_down_grasp with z_offset_m=0.01 and yaw_adjust_deg=0. Never actuate.", "task with actual host-supplied observations")
	turns := flags.Int("max-turns", 8, "maximum provider requests")
	tokens := flags.Int("max-tokens", 1024, "maximum output tokens per request")
	total := flags.Int("max-total-tokens", 100000, "total conservative token reservations")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments")
	}
	if *path != "" {
		specified := false
		flags.Visit(func(f *flag.Flag) {
			if f.Name == "task" {
				specified = true
			}
		})
		if !specified {
			return fmt.Errorf("--config requires --task with measured observations")
		}
	}
	data := assets.Demo()
	if *path != "" {
		var err error
		data, err = os.ReadFile(*path)
		if err != nil {
			return fmt.Errorf("cannot read calibration file")
		}
	}
	cfg, err := config.Load(data)
	if err != nil {
		return fmt.Errorf("invalid calibration file")
	}
	logger, err := audit.New(diagnostics)
	if err != nil {
		return err
	}
	d, err := tools.New(cfg, logger)
	if err != nil {
		return err
	}
	settings := Config{os.Getenv("GEOGUARD_LLM_BASE_URL"), os.Getenv("GEOGUARD_LLM_MODEL"), os.Getenv("GEOGUARD_LLM_API_KEY"), *turns, *tokens, *total}
	return Run(ctx, settings, api, d, *task, out)
}

// PrintFailure emits a structured failure without a backend_command or secrets.
func PrintFailure(out io.Writer, err error) error {
	return json.NewEncoder(out).Encode(struct {
		Status    string `json:"status"`
		ErrorType string `json:"error_type"`
		Message   string `json:"message"`
	}{"error", "LLM_PROTOCOL_ERROR", err.Error()})
}
