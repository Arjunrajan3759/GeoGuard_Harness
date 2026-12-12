# Tool service and audit

For MCP stdio discovery/calls use [geoguard mcp](MCP.md). For hosted/local model
APIs use [provider exports and examples](PROVIDERS.md). Both retain this dispatcher boundary.

## Phase 7 tools, audit, and serving

`tools.New(config, auditLogger)` constructs the service. `Dispatch(ctx, toolName, argumentsJSON)` is the single call boundary; `TriangulateObject`, `BuildMoveCommand`, and `ListCapabilities` route through it. `DispatchEnvelope(ctx, bytes)` accepts the transport envelope `{"tool":"NAME","arguments":{...}}`. All public calls return structured Response values, with no Go error exposed to the agent. A failed/rejected response has no command pointer and no `backend_command` JSON key.

Only semantic inputs are advertised. The decoder enforces exact case-sensitive field names, duplicate-key rejection, required fields, finite numeric types, no unknown fields/trailing data, valid UTF-8, 2?16 observations, and a 64 KiB complete transport payload. Typed decoding uses DisallowUnknownFields after token validation. Move requests explicitly require target_point, orientation_preset, z_offset_m, and yaw_adjust_deg; specify zero for an unused offset/yaw. Triangulation output_frame is optional and defaults to robot_base. Frame names must be configured frame IDs: the demo head camera's ID is head_cam and its optical frame is head_optical.

Triangulation resolves extrinsics through the graph, intersects rays in robot_base, runs all four geometry gates, and converts the approved point to the requested output frame. Moves resolve a point into robot_base, apply the base-Z offset before workspace validation, resolve the configured preset with boundary degrees converted to radians, then call the checked backend exporter. Schema failures, geometry rejection, cancellation, recovered panics, response-serialization errors, and audit write failures discard commands. Runtime code does not chain transforms or expose raw quaternion inputs to the LLM.

Capability output contains sorted camera/frame/preset names, workspace bounds, thresholds, and complete self-contained JSON Schemas under `capabilities`. Schemas use the draft 2020-12 dialect and a small typed keyword subset; tests independently validate the advertised sample requests against that emitted subset.

One healthy-sink JSONL record is written per dispatcher call with UTC timestamp, tool, bounded input preview, output, status, error_type, gate outcomes, and duration_ms. Audit input previews are limited to 4 KiB. The audit writer is mutex-protected; writer failures/panics fail closed instead of releasing a command. A broken destination cannot guarantee persistence of its failed/partial write and is not retried as a duplicate event.

From the repository root, use explicit calibration (the following file is synthetic DEMO ONLY):

```powershell
'{"tool":"list_capabilities","arguments":{}}' | go run ./cmd/geoguard serve --config configs/demo.yaml --audit "$env:TEMP/geoguard-audit.jsonl"
```

Stdio is one JSON envelope per line, one JSON response per line; stdout is reserved for responses. Oversized unterminated lines receive a structured rejection and end the stream to preserve framing. The processing timeout defaults to two seconds and is configurable; it does not impose a deadline on a user who has not yet supplied a complete stdin line. Stdio cancellation (including console interrupts) returns cleanly even with stdin open and idle. An already-accepted request finishes with its own processing timeout, emits its audit record and response, then the server stops without dispatching another request. The reader passes copied lines over an unbuffered channel. Shutdown does not wait for a reader blocked in caller-owned input or close that input; the reader can remain blocked until the input owner closes it or the process exits.

HTTP accepts POST / with the same envelope and response shape:

```powershell
go run ./cmd/geoguard serve --config configs/demo.yaml --http 127.0.0.1:8080 --timeout 2s --audit "$env:TEMP/geoguard-audit.jsonl"
```

HTTP enforces the body limit (413), processing deadlines (503 with a structured error), and server read/header/write/idle timeouts. Incorrect methods/paths are rejected. Audit defaults to stderr if --audit is omitted. Ctrl+C triggers bounded HTTP shutdown. No hardware actuation is performed by either transport.

Run the Phase 7 native fuzz gate:

```powershell
$env:CGO_ENABLED = "1"
go test ./internal/tools -race -run='^$' -fuzz=FuzzDispatch -fuzztime=30s -parallel=4
```

Checked-in dispatcher fuzz seeds are under internal/tools/testdata/fuzz/FuzzDispatch. Verification covers 1,000 seeded adversarial requests, a 20-scene scripted pick through the dispatcher only (<2 mm command position error), residual-error self-correction, exact audit count, frame auto-resolution, panic/cancellation/audit-failure safety, schema samples, and stdio/HTTP parity and limits. These are scripted tests, not a real LLM or hardware trial. The final 30-second race fuzz run completed 92,611 executions with no escaping panic or command on failure.


