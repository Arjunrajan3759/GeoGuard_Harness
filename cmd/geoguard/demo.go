package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

// runDemo is an executable scripted agent loop. Its observations belong only to
// configs/demo.yaml (DEMO ONLY); it never contacts a model or actuates hardware.
func runDemo(ctx context.Context, args []string, output, diagnostics io.Writer) error {
	if len(args) != 0 {
		return fmt.Errorf("demo accepts no arguments; try geoguard demo from the repository root")
	}
	data, err := os.ReadFile("configs/demo.yaml")
	if err != nil {
		return err
	}
	cfg, err := config.Load(data)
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
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(args) != 0 {
		return fmt.Errorf("schemas accepts no arguments; try geoguard schemas")
	}
	schemas, err := tools.Schemas()
	if err != nil {
		return err
	}
	names := make([]string, 0, len(schemas))
	for name := range schemas {
		names = append(names, name)
	}
	sort.Strings(names)
	functions := make([]FunctionDefinition, 0, len(names))
	descriptions := map[string]string{"list_capabilities": "Discover configured cameras, frames, presets, workspace and schemas.", "triangulate_object": "Localize an object from calibrated camera pixels; reject inconsistent observations.", "build_move_command": "Validate a semantic target, preset, offset and yaw; return a command only on success."}
	for _, name := range names {
		functions = append(functions, FunctionDefinition{Type: "function", Function: FunctionSpec{Name: name, Description: descriptions[name], Parameters: schemas[name]}})
	}
	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")
	return encoder.Encode(functions)
}
