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
	revision, dirty, err := evaluationProvenance(ctx, *prefix)
	if err != nil {
		return err
	}
	report, err := eval.Run(ctx, eval.Options{Tasks: *tasks, Seed: *seed, NoisePx: *noise, GitCommit: revision, Dirty: dirty})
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

// evaluationProvenance excludes only this invocation's output files, so writing
// reports cannot change their own provenance. All other repository dirt remains
// visible, including untracked files and changes outside the current directory.
func evaluationProvenance(ctx context.Context, prefix string) (string, bool, error) {
	revision, err := exec.CommandContext(ctx, "git", "rev-parse", "HEAD").Output()
	if err != nil {
		return "", false, fmt.Errorf("git provenance: %w", err)
	}
	root, err := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", false, fmt.Errorf("git root: %w", err)
	}
	arguments := []string{"status", "--porcelain", "--untracked-files=all", "--", ":/"}
	for _, suffix := range []string{".json", ".md"} {
		absolute, err := filepath.Abs(prefix + suffix)
		if err != nil {
			return "", false, err
		}
		relative, err := filepath.Rel(strings.TrimSpace(string(root)), absolute)
		if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			continue
		}
		arguments = append(arguments, ":(top,exclude,literal)"+filepath.ToSlash(relative))
	}
	status, err := exec.CommandContext(ctx, "git", arguments...).Output()
	if err != nil {
		return "", false, fmt.Errorf("git status: %w", err)
	}
	return strings.TrimSpace(string(revision)), len(status) > 0, nil
}
