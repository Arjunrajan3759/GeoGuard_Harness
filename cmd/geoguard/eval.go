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
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/eval/llmarm"
)

func runEval(ctx context.Context, args []string, output, diagnostics io.Writer) error {
	flags := flag.NewFlagSet("eval", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	tasks := flags.Int("tasks", 50, "task count, at least 50")
	seed := flags.Uint64("seed", 0, "explicit PCG scene seed")
	noise := flags.Float64("noise-px", .5, "Gaussian pixel noise standard deviation")
	prefix := flags.String("out", "reports/phase-8", "output prefix for .json and .md")
	arm := flags.String("arm", "scripted", "scripted default or explicit llm")
	replay := flags.String("replay", "", "offline transcript to re-score without network")
	transcript := flags.String("transcript", "", "new private transcript path; defaults to OUT.transcript.jsonl")
	turns := flags.Int("max-turns", 8, "maximum provider turns per trial")
	tokens := flags.Int64("max-tokens", 100000, "shared conservative token reservation cap")
	cost := flags.Float64("max-cost-usd", 1, "shared conservative USD reservation cap")
	outputTokens := flags.Int("max-output-tokens", 512, "maximum requested output tokens per turn")
	if err := parseCLIFlags(flags, args, output, diagnostics); err != nil {
		return err
	}
	if (*tasks < 50 && *replay == "") || *prefix == "" || flags.NArg() != 0 || (*arm != "scripted" && *arm != "llm") {
		return fmt.Errorf("try eval --tasks 50 --seed 0 --out reports/phase-8")
	}
	visited := make(map[string]bool)
	flags.Visit(func(f *flag.Flag) { visited[f.Name] = true })
	if (*arm == "llm" || *replay != "") && !visited["out"] {
		*prefix = "reports/real-llm"
	}
	var report eval.Report
	var err error
	if *replay != "" {
		for _, name := range []string{"tasks", "seed", "noise-px", "transcript", "max-turns", "max-tokens", "max-cost-usd", "max-output-tokens"} {
			if visited[name] {
				return fmt.Errorf("replay uses recorded settings; try only --replay and --out")
			}
		}
		report, err = replayModelEvaluation(ctx, *replay)
	} else {
		revision, dirty, provenanceErr := evaluationProvenance(ctx, *prefix)
		if provenanceErr != nil {
			return provenanceErr
		}
		options := eval.Options{Tasks: *tasks, Seed: *seed, NoisePx: *noise, GitCommit: revision, Dirty: dirty}
		if *arm == "llm" {
			report, err = runModelEvaluation(ctx, options, *prefix, *transcript, llmarm.Limits{MaxTurns: *turns, MaxTokens: *tokens, MaxCostUSD: *cost, OutputTokens: *outputTokens})
		} else {
			for _, name := range []string{"transcript", "max-turns", "max-tokens", "max-cost-usd", "max-output-tokens"} {
				if visited[name] {
					return fmt.Errorf("model options require --arm llm")
				}
			}
			report, err = eval.Run(ctx, options)
		}
	}

	if err != nil {
		return err
	}
	if *replay == "" && strings.HasPrefix(report.GitCommit, "build:") {
		report.Limitations = append(report.Limitations, "Working-tree provenance unavailable: standalone evaluation records the binary build commit; working_tree_dirty=false does not assert a clean source checkout.")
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
		if ctx.Err() != nil {
			return "", false, ctx.Err()
		}
		return "build:" + buildCommit(), false, nil
	}
	root, err := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", false, fmt.Errorf("git root: %w", err)
	}
	canonicalRoot, err := resolveReportPath(strings.TrimSpace(string(root)))
	if err != nil {
		return "", false, err
	}
	arguments := []string{"status", "--porcelain", "--untracked-files=all", "--", ":/"}
	for _, suffix := range []string{".json", ".md"} {
		absolute, err := resolveReportPath(prefix + suffix)
		if err != nil {
			return "", false, err
		}
		relative, err := filepath.Rel(canonicalRoot, absolute)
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
