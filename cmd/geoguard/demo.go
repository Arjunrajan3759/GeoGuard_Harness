package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/toolcatalog"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

// runDemo is an executable scripted agent loop. Its observations belong only to
// configs/demo.yaml (DEMO ONLY); it never contacts a model or actuates hardware.
func runDemo(ctx context.Context, args []string, output, diagnostics io.Writer) error {
	flags := flag.NewFlagSet("demo", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	path := flags.String("config", "", "calibration YAML override; observations remain DEMO ONLY")
	if err := parseCLIFlags(flags, args, output, diagnostics); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("try geoguard demo [--config FILE]")
	}
	cfg, err := loadCLIConfig(*path)
	if err != nil {
		return err
	}
	logger, err := audit.New(diagnostics)
	if err != nil {
		return err
	}
	dispatcher, err := tools.New(cfg, logger)
	if err != nil {
		return err
	}
	observations := tools.TriangulateRequest{Observations: []tools.Observation{{CameraID: "head_cam", UPx: 320, VPx: 240}, {CameraID: "side_cam", UPx: 320, VPx: 240}}, OutputFrame: "robot_base"}
	response, err := scriptedPick(ctx, dispatcher, observations)
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(response)
}

// scriptedPick handles only semantic values. On any error the loop stops; the
// caller receives no command. The synthetic observations identify the rig center.
func scriptedPick(ctx context.Context, d *tools.Dispatcher, observations tools.TriangulateRequest) (tools.Response, error) {
	capabilities := d.ListCapabilities(ctx)
	if capabilities.Status() != gerr.StatusOK {
		return tools.Response{}, capabilities.Failure()
	}
	data, err := json.Marshal(observations)
	if err != nil {
		return tools.Response{}, err
	}
	localized := d.TriangulateObject(ctx, data)
	if localized.Status() != gerr.StatusOK {
		return tools.Response{}, localized.Failure()
	}
	point := localized.Point()
	if point == nil {
		return tools.Response{}, fmt.Errorf("successful localization omitted point")
	}
	data, err = json.Marshal(tools.MoveRequest{TargetPoint: *point, OrientationPreset: "top_down_grasp", ZOffsetM: .05, YawAdjustDeg: 0})
	if err != nil {
		return tools.Response{}, err
	}
	command := d.BuildMoveCommand(ctx, data)
	if command.Status() != gerr.StatusOK {
		return tools.Response{}, command.Failure()
	}
	if command.Command() == nil {
		return tools.Response{}, fmt.Errorf("successful move omitted command")
	}
	return command, nil
}

// FunctionDefinition exports provider-neutral function-calling schema documents.
type FunctionDefinition struct {
	Type     string       `json:"type"`
	Function FunctionSpec `json:"function"`
}

// FunctionSpec describes a semantic tool; parameters contain no raw geometry math.
type FunctionSpec struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

func runSchemas(ctx context.Context, args []string, output io.Writer) error {
	return runSchemaExport(ctx, args, output, io.Discard)
}

func runSchemaExport(ctx context.Context, args []string, output, diagnostics io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	flags := flag.NewFlagSet("schema export", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	format := flags.String("format", "json-schema", "json-schema, openai, openai-responses, anthropic or mcp")
	filter := flags.String("tool", "", "optional semantic tool name")
	if err := parseCLIFlags(flags, args, output, diagnostics); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("try schema export [--format NAME] [--tool NAME]")
	}
	functions, err := toolcatalog.Export(*format, *filter)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")
	return encoder.Encode(functions)
}
