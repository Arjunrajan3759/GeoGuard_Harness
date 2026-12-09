package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/eval"
)

func runEval(ctx context.Context, args []string, output, diagnostics io.Writer) error {
	flags := flag.NewFlagSet("eval", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	tasks := flags.Int("tasks", 0, "required task count, at least 50")
	seed := flags.Uint64("seed", 0, "explicit PCG scene seed")
	noise := flags.Float64("noise-px", .5, "Gaussian pixel noise standard deviation")
	prefix := flags.String("out", "reports/phase-8", "output prefix for .json and .md")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *tasks < 50 || *prefix == "" || flags.NArg() != 0 {
		return fmt.Errorf("try eval --tasks 50 --seed 0 --out reports/phase-8")
	}
	revision, err := exec.CommandContext(ctx, "git", "rev-parse", "HEAD").Output()
	if err != nil {
		return fmt.Errorf("git provenance: %w", err)
	}
	status, err := exec.CommandContext(ctx, "git", "status", "--porcelain").Output()
	if err != nil {
		return fmt.Errorf("git status: %w", err)
	}
	report, err := eval.Run(ctx, eval.Options{Tasks: *tasks, Seed: *seed, NoisePx: *noise, GitCommit: strings.TrimSpace(string(revision)), Dirty: len(status) > 0})
	if err != nil {
		return err
	}
	data, err := report.JSON()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*prefix), 0750); err != nil {
		return err
	}
	// #nosec G306 -- Reports contain synthetic public calibration and evaluation metrics only.
	if err := os.WriteFile(*prefix+".json", data, 0600); err != nil {
		return err
	}
	if err := os.WriteFile(*prefix+".md", []byte(report.Markdown()), 0600); err != nil {
		return err
	}
	_, err = fmt.Fprintf(output, "Evaluation complete: %d tasks per arm; reports %s.json and %s.md\n", report.Tasks, *prefix, *prefix)
	return err
}
