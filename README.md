# GeoGuard_Harness

GeoGuard is a deterministic geometry harness for LLM-controlled robots. The LLM supplies semantic intents; tested Go code owns geometry and rejects invalid requests before commands can be produced.

Module: `github.com/Arjunrajan3759/GeoGuard_Harness`.

## Current status

Phases 0 through 13 are implemented; the optional real-model arm is infrastructure tested against a fake provider only. The harness provides immutable geometry, strict semantic tools, audited command validation, stdio/HTTP serving, seeded scripted evaluation, and release checks. No hardware actuation is performed. The release tag is created manually after committing the verified source.

## Quick-start (from the repository root)

```powershell
git clone https://github.com/Arjunrajan3759/GeoGuard_Harness.git
cd GeoGuard_Harness
go run ./cmd/geoguard demo
go run ./cmd/geoguard schemas
go run ./cmd/geoguard eval --tasks 50 --seed 0
```

The demo reads `configs/demo.yaml` (synthetic **DEMO ONLY** calibration). It prints one successful response containing a command at `[0.5, 0, 0.46]` meters in `robot_base`, with explicit `WXYZ` quaternion order. Three JSONL audit records go to stderr. It computes a command for inspection; it does not send it to hardware. No Python, API key, LLM, or hardware driver is required to run these Go commands.

`cmd/geoguard/demo.go` contains the executable example agent loop: discover capabilities, supply two semantic camera observations, check localization status, then request a preset move. Every error stops the loop without returning a command. `schemas` prints three sorted function-calling definitions with `name`, `description`, and `parameters`; use these tool definitions in your chosen agent framework, dispatch its semantic arguments through the service, and give structured failures back to the agent for correction. The example is scripted, not a model integration. Only the backend adapter handles raw output quaternion order.

## Development

Requirements: Go >= 1.22, GNU Make, Python 3, golangci-lint v2, and staticcheck. Windows race tests also require a compatible MinGW-w64 compiler on PATH and `CGO_ENABLED=1`. Open a fresh terminal after installing tools.

```powershell
make check
```

This checks formatting, vet, lint, race tests, coverage (90% overall and 95% per kernel package), short fuzz targets when present, and build. `fmt` checks formatting without changing files; run `gofmt -w internal` to format changes.

Only the standard library is used by the runtime kernel. Gonum v0.15.1 is a test-only dependency for independent Phase 1 parity checks (compatible with Go 1.22). The non-kernel config loader uses the permitted gopkg.in/yaml.v3 v3.0.1 dependency. Rapid v1.2.0 is a test-only property-testing dependency. `internal/testutil` is for tests only.

## Conventions

| Item | Convention |
|---|---|
| Quaternion | `(W, X, Y, Z)`, unit, `W >= 0` canonical |
| Handedness | Right-handed |
| Transform | `TTargetFromSource`: `p_target = R p_source + t` |
| Composition | `T_C_from_A = T_C_from_B . T_B_from_A` (Go: `tCB.Compose(tBA)`) |
| Euler (LLM boundary) | roll, pitch, yaw in degrees; `R = Rz(yaw) Ry(pitch) Rx(roll)` (extrinsic XYZ) |
| Camera frame | Optical: +x right, +y down, +z forward |
| Pixel | `(u, v)`, origin top-left, u right, v down |
| Base frame | `robot_base`: +x forward, +y left, +z up, origin on table plane under base |
| Units | meters, radians internal; degrees and pixels only at boundary |


Kernel frame-tagged values use private fields and validated constructors. The error type lives in `internal/gerr`. These choices and the actual repository module path take precedence over conflicting sketches in the planning documents.

## Golden references

The checked-in JSON files contain 1,000 scipy rotation cases and 1,000 transform cases, including hand-known and near-180-degree examples. Each file starts with generator command, seed, and library versions. No calibration is represented by these mathematical fixtures.

Generate manually from the repository root (not part of tests or CI):

```powershell
python -m pip install numpy==2.4.4 scipy==1.18.1
python tools/gen_golden/gen_golden.py
```

Go tests strictly read the committed files. Future phases compare kernel outputs with these independent scipy results.

Implementation history: [Phases 0-6](docs/IMPLEMENTATION-0-6.md).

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


## Phase 8 seeded simulation and evaluation

Run from the repository root (Git supplies the actual revision and dirty-worktree flag):

```powershell
go run ./cmd/geoguard eval --tasks 50 --seed 0
# Optional: --noise-px 0.5 --out reports/my-evaluation
go test ./internal/eval '-run=^$' '-bench=.' -benchtime=200x -count=1
```

The evaluator writes `reports/phase-8.json` and `.md`. Every arm receives the same seeded three-camera observations. Calibration is synthetic DEMO ONLY; no real LLM or hardware runs. Baseline arms deliberately inject reversed transforms, swapped quaternion order, wrong frame labels, or degrees passed as radians after shared correct ungated triangulation. GeoGuard instead calls the dispatcher for triangulation and checked command construction, then scores the actual rounded command with its declared quaternion order. A wrong-frame prediction is scored after resolving its declared frame into robot_base.

Reports include completion counts, convention-error rates (>10 mm position OR >5 degrees orientation), mean/median/p95 position error in mm, and caught rates for paired 60 px grounding errors. Geometry rejection counts as caught; schema/bounds failures do not. An unexpected arm failure aborts evaluation rather than producing a misleading successful report. PCG scene generation always draws noise normals, preserving paired geometry across noise levels. Yaw uses the disclosed operational palette; there is no filtering by mutant success.

Seed 0 with 50 tasks and 0.5 px noise completed all tasks: GeoGuard had 0 convention errors, caught 50/50 bad-grounding trials, and position mean/median/p95 were 1.123/1.097/1.956 mm. Each scripted mutant was measurably wrong on 50/50 tasks. These deliberately injected bugs demonstrate benchmark sensitivity, not real-model performance. The report states its full limitations.

JSON excludes clock readings so repeated runs with identical parameters and Git provenance are byte-identical. Provenance excludes only the current invocation's .json/.md output files, preventing those outputs from dirtying their own next report; all other source changes remain visible. Audit timing is discarded by the offline runner. Informational end-to-end triangulation-plus-command latency is measured separately in `reports/phase-8-benchmark.txt`; its benchmark includes request encoding, dispatcher validation, audit serialization, and backend output decoding. Configuration/scene construction is outside the timed loop. Percentiles use the nearest-rank definition; medians average the two central values for even samples.


## Phase 9 release checks

The property suite in `internal/testutil` enforces at least 1,000 rapid cases for each of six groups (rotation, linear algebra, transform group, frame graph, camera/triangulation/gates, workspace/presets). The default seed is 2026 because rapid's seed 0 requests randomness. Both the CI command and local default are reproducible. Existing scipy/gonum parity tests remain independent references. The import-graph test runs `go list -deps -json` and rejects every nonstandard transitive kernel dependency outside the kernel allowlist; test-only dependencies are excluded from the runtime graph.

```powershell
go test ./internal/testutil -race -count=1 -rapid.checks=1000 -rapid.seed=2026
go test ./internal/tools -race '-run=^$' '-fuzz=^FuzzDecode$' -fuzztime=60s -parallel=4
go test ./internal/config -race '-run=^$' '-fuzz=^FuzzLoadConfig$' -fuzztime=60s -parallel=4
go test ./internal/tools -race '-run=^$' '-fuzz=^FuzzDispatch$' -fuzztime=60s -parallel=4
make check
```

Seed corpora live under each package's `testdata/fuzz`; a minimized rapid boundary case and a fixed exact-symmetry regression preserve the input cases. Strict pixel bounds are retained: an exactly represented point infinitesimally outside the image is rejected, even if it came from floating-point conversion of a boundary ray. No kernel clamping or tolerance relaxation is used. CI checks Go 1.22 and stable on Linux, including race/coverage, debug invariants, deterministic property seeds, short fuzzing, demo/schema/eval smoke tests, plus pinned lint tools. Hosted CI results become available after pushing; local checks do not claim a hosted run.

## Limitations

See [docs/LIMITATIONS.md](docs/LIMITATIONS.md) for the complete assumptions and unsupported cases.

This is a geometry and validation harness, not perception, calibration, IK, collision checking, trajectory planning, or a robot safety controller. Wrong calibration and consistent-but-wrong pixels can pass geometry checks. A command passing workspace bounds is not proof that its path or orientation is physically safe. Real deployment needs measured calibration and application-specific planning and safety controls.

Calibration fixtures and the demo are **DEMO ONLY**. Evaluation results measure disclosed scripted bugs on synthetic tasks; no real LLM or hardware performance is claimed. HTTP is a local tool transport with no built-in authentication/TLS; deployment access controls belong to the host application. All Go packages remain internal to this repository. Release `v0.1.0` is tagged only after the verified Phase 9 commit, using the manual commands supplied with the implementation.


## Security

`serve --http` has no authentication. Bind to **127.0.0.1 only**, never expose it to a network. Prefer stdio for agents.

## License

MIT; copyright 2026 Arjun K Rajan. See [LICENSE](LICENSE).

## Portable shell examples

PowerShell (Windows):

```powershell
go run ./cmd/geoguard demo
$work = Join-Path ([System.IO.Path]::GetTempPath()) ("geoguard-" + [guid]::NewGuid())
New-Item -ItemType Directory -Path $work | Out-Null
go run ./cmd/geoguard eval --tasks 50 --seed 0 --out (Join-Path $work "evaluation")
'{"tool":"list_capabilities","arguments":{}}' | go run ./cmd/geoguard serve --config configs/demo.yaml --audit (Join-Path $work "audit.jsonl")
```

Bash (Linux/macOS):

```bash
go run ./cmd/geoguard demo
work=$(mktemp -d)
go run ./cmd/geoguard eval --tasks 50 --seed 0 --out "$work/evaluation"
printf '%s\n' '{"tool":"list_capabilities","arguments":{}}' | go run ./cmd/geoguard serve --config configs/demo.yaml --audit "$work/audit.jsonl"
```

Detailed [limitations](docs/LIMITATIONS.md) apply to all examples.


## Lens distortion

Each camera may include `distortion: {k1: 0.08, k2: -0.01, k3: 0.001, p1: 0.002, p2: -0.001}` beside `intrinsics`. Omission means exactly zero distortion; individual omitted coefficients default to zero. Null, nonfinite or out-of-range coefficients are rejected with a CONFIG_ERROR field path. Camera rays undistort raw pixels automatically; projection applies distortion. Limits and convergence behavior are documented in SPECS.md. Generate OpenCV vectors manually with `python tools/gen_golden/gen_golden.py --distortion-only` after installing opencv-python-headless; CI only reads the checked-in data.


## Moving cameras (host API)

Create `captures.New(capacity, maxAge, clock)`, inject it with `tools.NewWithCaptures(config, auditLogger, registry)`, and call `registry.Register(captureID, cameraID, tBaseFromCam, capturedAt, validFor)` from trusted host Go code at capture time. Add `"capture_id":"snapshot-id"` to the corresponding observation. The transform source must match that camera's calibrated optical frame. Registration is not a tool, schema, capability or HTTP endpoint. Static cameras omit capture_id and retain the graph calibration. Expired, unknown or camera-mismatched snapshots fail without commands; audit records include IDs and age_ms. Configure bounds and synchronize capture clocks; see SPECS.md and detailed limitations. CLI serve remains static-only unless embedded by a host supplying the registry.


## Optional real LLM evaluation (user-run only)

Default eval remains scripted and makes no provider requests. The opt-in adapter supports an OpenAI-compatible Chat Completions base URL (ending in `/v1`), function calls, and `max_tokens`. It executes no model-generated code. Baseline receives calibration text and returns numeric poses; tools arm uses dispatcher schemas. Both receive the same seeded normal/bad observations. Failure counts accompany convention rates; incomplete arms must not be interpreted as correct. Classifications are heuristic mutant matches.

Required env vars: `GEOGUARD_LLM_BASE_URL`, `GEOGUARD_LLM_MODEL`, `GEOGUARD_LLM_API_KEY`, `GEOGUARD_LLM_INPUT_USD_PER_MILLION`, `GEOGUARD_LLM_OUTPUT_USD_PER_MILLION`. Enter actual provider rates; the application does not invent pricing. Never put keys in arguments, URLs or files. Output directories should be private. Provider auth headers are excluded and secret echoes redacted from transcripts/audits/errors.

PowerShell:

```powershell
$env:GEOGUARD_LLM_BASE_URL = Read-Host 'Compatible provider base URL ending /v1'
$env:GEOGUARD_LLM_MODEL = Read-Host 'Model name'
$env:GEOGUARD_LLM_API_KEY = [System.Net.NetworkCredential]::new('', (Read-Host 'API key' -AsSecureString)).Password
$env:GEOGUARD_LLM_INPUT_USD_PER_MILLION = Read-Host 'Input USD per million tokens'
$env:GEOGUARD_LLM_OUTPUT_USD_PER_MILLION = Read-Host 'Output USD per million tokens'
$tokenCap = Read-Host 'Maximum total reserved tokens'
$costCap = Read-Host 'Maximum total reserved USD'
$work = Join-Path ([System.IO.Path]::GetTempPath()) ('geoguard-llm-' + [guid]::NewGuid())
New-Item -ItemType Directory -Path $work | Out-Null
go run ./cmd/geoguard eval --arm llm --tasks 50 --seed 0 --max-turns 8 --max-tokens $tokenCap --max-cost-usd $costCap --out (Join-Path $work 'live')
go run ./cmd/geoguard eval --replay (Join-Path $work 'live.transcript.jsonl') --out (Join-Path $work 'replayed')
```

Bash:

```bash
read -r -p 'Compatible provider base URL ending /v1: ' GEOGUARD_LLM_BASE_URL; export GEOGUARD_LLM_BASE_URL
read -r -p 'Model name: ' GEOGUARD_LLM_MODEL; export GEOGUARD_LLM_MODEL
read -r -s -p 'API key: ' GEOGUARD_LLM_API_KEY; export GEOGUARD_LLM_API_KEY; printf '\n'
read -r -p 'Input USD per million tokens: ' GEOGUARD_LLM_INPUT_USD_PER_MILLION; export GEOGUARD_LLM_INPUT_USD_PER_MILLION
read -r -p 'Output USD per million tokens: ' GEOGUARD_LLM_OUTPUT_USD_PER_MILLION; export GEOGUARD_LLM_OUTPUT_USD_PER_MILLION
read -r -p 'Maximum total reserved tokens: ' token_cap
read -r -p 'Maximum total reserved USD: ' cost_cap
work=$(mktemp -d)
go run ./cmd/geoguard eval --arm llm --tasks 50 --seed 0 --max-turns 8 --max-tokens "$token_cap" --max-cost-usd "$cost_cap" --out "$work/live"
go run ./cmd/geoguard eval --replay "$work/live.transcript.jsonl" --out "$work/replayed"
```

Each run writes JSON/Markdown reports, a `.transcript.jsonl` and `.audit.jsonl`. Existing transcript/audit files are never overwritten: use a fresh output prefix. Replay uses recorded outcomes, seed, date and Git provenance to re-score without loading credentials or constructing an HTTP client. It reproduces JSON, not a second stochastic model conversation. Inspect transcripts to review the recorded exchanges. Defaults reserve at most 100,000 tokens / USD 1 across both arms; exhaustion becomes counted failures. Reservations conservatively charge request bytes plus overhead and requested output at your rates, not a provider billing guarantee. Set adequate explicit budgets for a complete comparison. `make check` uses only fake loopback providers, never an external model.


## Tool usability (Phase 14)

Use `list_capabilities -> triangulate_object -> build_move_command`. Tool and field descriptions explain purpose, units and call order. Triangulation accepts observations plus optional output_frame only: omit output_frame unless needed, or copy an exact configured frame from capabilities. orientation_preset and yaw_adjust_deg belong to build_move_command, not triangulate_object. Never invent camera/frame names.

Unknown-field errors now list allowed fields; missing/wrong-type errors state the expected type. Unknown frame/camera errors list valid configured names. Replies are short and omit request-body/value previews; large name sets direct clients to capabilities. Strict decoding, unknown-field rejection, bounds/limits and failed-call command suppression remain unchanged. Existing valid samples remain valid. Recorded transcripts are unchanged: replay uses typed outcomes, so revised diagnostic wording alone does not alter scoring. This is usability work, not evidence that a new real-model run performs better.


## Contributing: line endings

Git enforces LF text checkouts through .gitattributes, including Windows with core.autocrlf=true. Keep generated files LF as well. After updating an older working tree, save source files with LF or refresh the checkout after protecting local edits. The format check compares gofmt output to exact file bytes: CRLF and whitespace differences are failures, never silently ignored or rewritten. Binary exclusions remain explicit; no binary payloads are currently tracked.
