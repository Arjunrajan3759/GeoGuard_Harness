package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/assets"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
)

func loadCLIConfig(path string) (*config.Config, error) {
	data := assets.Demo()
	if path != "" {
		var err error
		// #nosec G304 G703 -- Explicit CLI path, never an LLM input.
		data, err = os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}
	return config.Load(data)
}

func validateConfig(ctx context.Context, args []string, output, diagnostics io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(args) == 0 || args[0] != "validate" {
		return fmt.Errorf("try geoguard config validate --config FILE")
	}
	flags := flag.NewFlagSet("config validate", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	path := flags.String("config", "", "required calibration YAML file")
	if err := parseCLIFlags(flags, args[1:], output, diagnostics); err != nil {
		return err
	}
	if *path == "" || flags.NArg() != 0 {
		return fmt.Errorf("try geoguard config validate --config FILE")
	}
	if _, err := loadCLIConfig(*path); err != nil {
		return err
	}
	_, err := fmt.Fprintln(output, "Configuration valid")
	return err
}
