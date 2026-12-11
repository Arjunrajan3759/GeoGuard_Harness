package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/camera"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/captures"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/frames"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gates"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/presets"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/safety"
)

type handler func(context.Context, []byte) Response

// Dispatcher is an immutable configured tool service. Its graph and audit sink
// provide their own synchronization. Construct with New; zero value fails closed.
type Dispatcher struct {
	captures   *captures.Registry
	graph      *frames.Graph
	cameras    map[string]camera.Intrinsics
	workspace  safety.Workspace
	presets    presets.Registry
	limits     gates.Limits
	thresholds config.Thresholds
	order      geom.QuatOrder
	logger     *audit.Logger
	handlers   map[string]handler
}

// New constructs tool orchestration from validated configuration and an explicit
// audit sink. Initialization errors are Go errors; agent calls always return Response.
func New(cfg *config.Config, logger *audit.Logger) (*Dispatcher, error) {
	if cfg == nil || cfg.Graph() == nil || logger == nil {
		return nil, &gerr.Error{Code: gerr.ConfigError, Message: "nil/uninitialized config or audit sink; try supplying a loaded config and audit writer"}
	}
	bounds := cfg.Workspace()
	workspace, err := safety.NewWorkspace(bounds.XM, bounds.YM, bounds.ZM)
	if err != nil {
		return nil, err
	}
	registry, err := presets.New(cfg.Presets())
	if err != nil {
		return nil, err
	}
	thresholds := cfg.Thresholds()
	limits, err := gates.NewLimits(thresholds.MaxConditionNumber, thresholds.MinTriangulationAngleRad, thresholds.MaxTriangulationResidualM)
	if err != nil {
		return nil, err
	}
	d := &Dispatcher{graph: cfg.Graph(), cameras: cfg.Cameras(), workspace: workspace, presets: registry, limits: limits, thresholds: thresholds, order: cfg.BackendOrder(), logger: logger}
	d.handlers = map[string]handler{"triangulate_object": d.triangulate, "build_move_command": d.buildMove, "list_capabilities": d.capabilities}
	return d, nil
}

// Dispatch validates and executes one named semantic tool, logging exactly once.
// Panic, cancellation, audit failure, and every rejected call discard any command.
func (d *Dispatcher) Dispatch(ctx context.Context, name string, input []byte) Response {
	return d.dispatch(ctx, name, input, nil)
}

// Reject audits transport validation errors through the same fail-closed boundary.
func (d *Dispatcher) Reject(ctx context.Context, input []byte, err error) Response {
	return d.dispatch(ctx, "<transport>", input, err)
}

// DispatchEnvelope decodes {"tool":name,"arguments":object} with a complete 64KiB limit.
func (d *Dispatcher) DispatchEnvelope(ctx context.Context, input []byte) Response {
	schema := object(map[string]Schema{"tool": stringSchema(), "arguments": {}}, "tool", "arguments")
	request, err := decode[envelope](input, schema)
	if err != nil {
		return d.dispatch(ctx, "<envelope>", input, err)
	}
	return d.Dispatch(ctx, request.Tool, request.Arguments)
}
func (d *Dispatcher) dispatch(ctx context.Context, name string, input []byte, preError error) (response Response) {
	started := time.Now()
	defer func() {
		if value := recover(); value != nil {
			response = failed(&gerr.Error{Code: gerr.InternalError, Message: fmt.Sprintf("panic %v; try correcting tool %q or its configuration", value, name)}, name, input)
		}
		if ctx != nil && ctx.Err() != nil {
			response = failed(ctx.Err(), name, input)
		}
		output, err := json.Marshal(response)
		if err != nil {
			response = failed(&gerr.Error{Code: gerr.InternalError, Message: fmt.Sprintf("response serialization failed (%v); try checking tool %q implementation", err, name)}, name, input)
			output, err = json.Marshal(response)
			if err != nil {
				output = []byte("null")
			}
		}
		record := audit.Record{Timestamp: started.UTC(), Tool: name, Input: preview(input, 4096), Output: output, Status: response.Status(), DurationMS: float64(time.Since(started).Nanoseconds()) / 1e6, Gates: response.gates, Captures: response.captures}
		if e := response.Failure(); e != nil {
			record.ErrorType = e.Code
		}
		if err := d.writeAudit(record); err != nil {
			response = failed(fmt.Errorf("audit failure: %w", err), name, input)
		}
	}()
	if d == nil || d.handlers == nil {
		return failed(fmt.Errorf("dispatcher uninitialized; try constructing it with New"), name, input)
	}
	if ctx == nil {
		return failed(schemaError("context is nil"), name, input)
	}
	if err := ctx.Err(); err != nil {
		return failed(err, name, input)
	}
	if preError != nil {
		return failed(preError, name, input)
	}
	if len(input) > MaxPayloadBytes {
		return failed(schemaError(fmt.Sprintf("payload exceeds %d bytes", MaxPayloadBytes)), name, input)
	}
	handle, ok := d.handlers[name]
	if !ok {
		return failed(schemaError(fmt.Sprintf("unknown tool %s; allowed tools: list_capabilities, triangulate_object, build_move_command", diagnosticName(name))), name, input)
	}
	return handle(ctx, input)
}

// writeAudit recovers only at the dispatcher boundary, including a broken injected writer.
func (d *Dispatcher) writeAudit(record audit.Record) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = fmt.Errorf("audit writer panic %v", value)
		}
	}()
	if d == nil {
		return fmt.Errorf("nil dispatcher audit sink")
	}
	return d.logger.Write(record)
}

// TriangulateObject routes a semantic JSON triangulation request through Dispatch.
func (d *Dispatcher) TriangulateObject(ctx context.Context, input []byte) Response {
	return d.Dispatch(ctx, "triangulate_object", input)
}

// BuildMoveCommand routes a semantic JSON move request through Dispatch.
func (d *Dispatcher) BuildMoveCommand(ctx context.Context, input []byte) Response {
	return d.Dispatch(ctx, "build_move_command", input)
}

// ListCapabilities returns the configured discovery data and tool schemas, audited once.
func (d *Dispatcher) ListCapabilities(ctx context.Context) Response {
	return d.Dispatch(ctx, "list_capabilities", []byte("{}"))
}
func degreesToRadians(deg float64) float64 { return math.Remainder(deg, 360) * (math.Pi / 180) }
