package main

import (
	"context"
	"errors"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/eval"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/eval/llmarm"
	"os"
	"path/filepath"
	"time"
)

func runModelEvaluation(ctx context.Context, o eval.Options, prefix, transcriptPath string, limits llmarm.Limits) (report eval.Report, err error) {
	cfg, err := llmarm.FromEnv(ctx)
	if err != nil {
		return report, err
	}
	cfg.Limits = limits
	if transcriptPath == "" {
		transcriptPath = prefix + ".transcript.jsonl"
	}
	auditPath := prefix + ".audit.jsonl"
	for _, path := range []string{transcriptPath, auditPath} {
		if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
			return report, err
		}
	}
	// #nosec G304 -- Explicit CLI destination, never a tool/model-supplied path.
	transcript, err := os.OpenFile(transcriptPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return report, err
	}
	defer func() { err = errors.Join(err, transcript.Close()) }()
	// #nosec G304 -- Explicit CLI report prefix, not an LLM argument.
	audits, err := os.OpenFile(auditPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return report, err
	}
	defer func() { err = errors.Join(err, audits.Close()) }()
	options := eval.AgentOptions{Options: o, Model: cfg.SafeModel(), Date: time.Now().UTC().Format(time.RFC3339)}
	recorder, err := cfg.Recorder(ctx, transcript, llmarm.Metadata{Version: 1, Options: options})
	if err != nil {
		return report, err
	}
	session, err := llmarm.New(ctx, cfg, recorder, audits)
	if err != nil {
		return report, err
	}
	defer session.Close()
	return eval.RunAgents(ctx, options, session.Agent(false), session.Agent(true))
}
func replayModelEvaluation(ctx context.Context, path string) (eval.Report, error) {
	// #nosec G304 -- Explicit user-selected replay file, never a model/tool path.
	file, err := os.Open(path)
	if err != nil {
		return eval.Report{}, err
	}
	defer func() { _ = file.Close() }()
	metadata, baseline, tools, err := llmarm.LoadReplay(ctx, file)
	if err != nil {
		return eval.Report{}, err
	}
	return eval.RunAgents(ctx, metadata.Options, baseline, tools)
}
