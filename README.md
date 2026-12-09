# GeoGuard_Harness

GeoGuard is a deterministic geometry harness for LLM-controlled robots. The LLM supplies semantic intents; tested Go code owns geometry and rejects invalid requests before commands can be produced.

Module: `github.com/Arjunrajan3759/GeoGuard_Harness`.

## Current status

Phases 0 through 9 are implemented. The harness provides immutable geometry, strict semantic tools, audited command validation, stdio/HTTP serving, seeded scripted evaluation, and release checks. No hardware actuation is performed. The release tag is created manually after committing the verified source.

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

## Phase 0 result foundation

`internal/gerr` defines all 17 stable error codes, wrapped-error extraction, and statuses. Diagnostic `Details map[string]any` is the explicit error-model exception to typed kernel APIs.

`internal/tools.Result[C]` is a minimal typed container with private fields. Failed and rejected constructors cannot receive a command; its zero value fails closed. The generic command slot keeps backend commands out of the kernel. The Phase 7 Response wraps this foundation for typed tool payloads and JSON serialization; failed/rejected output never includes backend_command.

See [PHASES.md](PHASES.md), [TESTS.md](TESTS.md), [ARCH.md](ARCH.md), and [SPECS.md](SPECS.md) for the full plan. This harness is not perception, calibration, motion planning, or IK, and cannot detect every consistent-but-wrong observation or calibration.

## Phase 1 algebra and rotations

`internal/geom` provides value-based `Vec3` and `Mat3`, partial-pivot linear solves, closed-form symmetric eigenvalues, and immutable canonical rotations. Vectors and matrices are untagged algebra building blocks; use the Phase 2 frame-tagged primitives for positions, directions, and poses. Raw arithmetic follows IEEE 754; normalization, solve, eigenvalue, and rotation import boundaries reject invalid inputs with typed errors.

`RotationFromQuat` and `Quat` always require an explicit typed order, `geom.WXYZ` or `geom.XYZW`; zero and unknown orders fail. Internal storage is WXYZ with nonnegative W. At exact W=0 the first nonzero vector component is positive, resolving the 180-degree double cover. Signed zeros are canonicalized. A zero-value `Rotation` deliberately denotes identity; an explicitly supplied zero quaternion is rejected.

`a.Mul(b)` means matrix product A*B: b acts first on column vectors. Euler import is boundary roll/pitch/yaw in degrees with Rz*Ry*Rx; `AngleTo` returns radians. Rotation imports validate inputs, while group operations preserve the invariant without rechecking SO(3) matrices in release hot paths.

For a full race-tested debug run with extra internal rotation matrix invariants:

```powershell
$env:CGO_ENABLED = "1"
go test -tags debug ./... -race -count=1
```

Phase 1 tests compare all 1,000 scipy rotation fixtures, 1,000 seeded rotation property cases, 1,000 well-conditioned solves, and 1,000 PSD eigenvalue cases with independent gonum results. A further 1,000 seeded bases test repeated and closely spaced eigenvalues in four spectra per basis. The eigensolver refines its isolated cubic root through an algebraic 2x2 projection to retain accuracy near repeated eigenvalues; it uses no iterative solver or external runtime library.

## Phase 2 frame-tagged geometry

`Point`, `Direction`, `Pose`, and `RigidTransform` have private fields, validated constructors, and value-returning accessors. `NewPoint(frame, xM, yM, zM)` takes finite meter coordinates. `NewDirection(frame, vector)` normalizes a finite nonzero vector. `NewPose(point, rotation)` derives the common frame from the point; its rotation maps object-local axes into that frame. Empty/blank frame IDs and uninitialized framed values are rejected by operations.

`NewRigidTransform(target, source, translationM, rotation)` constructs TTargetFromSource: p_target = R*p_source + t. `Compose(other)` applies other first and requires its target to equal the receiver's source. `ApplyPoint`, `ApplyDirection`, and `ApplyPose` require source-frame inputs and return target-frame values. Frame mismatches return `FRAME_MISMATCH` with both IDs and a retry hint. Directions ignore translation.

Constructors, `Inverse`, `Compose`, apply methods, `Matrix`, and `RigidTransformFromMatrix` return errors where validation or finite-range arithmetic can fail. In particular, `Inverse` and `Matrix` use `(value, error)` signatures rather than the no-error planning sketches, so an invalid zero-value transform cannot silently become usable geometry. A zero-value `Rotation` remains a valid identity, as established in Phase 1.

Homogeneous matrices are fixed-size `[4][4]float64` arrays acting on column vectors, with translations in meters. Imports require explicit target/source IDs, finite entries, proper rotation at the existing 1e-9 tolerance, and an exact bottom row `[0,0,0,1]`. No kernel output is rounded.

Phase 2 tests check 1,000 seeded random chains and all 1,000 scipy transform fixtures, including inverse/composition matrices, transformed points, direction invariants, pose transformations, immutable accessors, and typed rejection of mismatched frames, invalid inputs, and overflow. The Phase 3 graph resolves paths between these frame-tagged values automatically.

## Phase 3 frame graph

`internal/frames.Graph` stores calibrated transforms and their inverses atomically. Use `frames.New()` or a zero-value Graph; do not copy the graph after first use. `Register(tTargetFromSource)` rejects conflicting direct pairs and inconsistent cycles before mutating graph state. An identity self-transform can establish an isolated frame.

`Get(target, source)` returns TTargetFromSource via shortest unweighted BFS. Sorted neighbors make equal-length path selection deterministic. Known same-frame queries return identity; unknown frames return `UNKNOWN_FRAME`, and disconnected frames return `NO_TRANSFORM_PATH`. The graph never invents frame IDs. `Frames()` returns a sorted independent copy.

`TransformPoint(target, point)`, `TransformDirection(target, direction)`, and `TransformPose(target, pose)` resolve their input frame automatically and reuse the tested rigid-transform operations. Positions remain in meters; directions remain unit vectors and ignore translation.

A `sync.RWMutex` protects adjacency and path caches. Cache hits use a read lock; misses recheck under an exclusive lock, preventing publication of stale paths during registration. All successful additions invalidate cached paths. Failed registrations and identical duplicates leave graph state unchanged. Direct duplicates are compared at 1e-9 meters/radians; new cycle edges must agree within the TESTS.md 1e-6 meters/radians bounds. No transform-replacement API is provided.

Phase 3 tests cover 100 seeded ten-frame trees (including depth eight), all frame pairs before and after consistent cycle additions, deterministic equal-length path choices, cache invalidation on shorter paths and component connections, typed failures, and 32 concurrent readers while one writer adds 100 transforms under the race detector.

## Phase 4 cameras and configuration

`camera.NewIntrinsics(frame, widthPx, heightPx, fxPx, fyPx, cxPx, cyPx)` creates immutable pinhole intrinsics. `Ray(uPx, vPx)` returns an optical-frame unit direction; `Project(point)` returns pixel coordinates for a positive-depth point in that optical frame. The valid image domain is `[0,widthPx) x [0,heightPx)`; out-of-image and non-finite input return typed errors. `RayInFrame(graph, target, uPx, vPx)` returns the camera origin in target-frame meters and its unit ray using one graph transform snapshot.

`camera.LookAt(cameraFrame, eye, target, up)` constructs TWorldFromCamera from frame-tagged meter positions and a world-up direction. Optical +z faces the target, +x points right, and +y points down. It rejects coincident eye/target, parallel up/view, and mismatched frames.

Read a YAML file outside the kernel, then pass its bytes to `config.Load`. See [configs/demo.yaml](configs/demo.yaml) for the complete schema. Required sections are `frames`, `cameras`, `workspace`, `thresholds`, `presets`, and `backend`. Camera IDs and preset names must be unique; all frames must connect to `robot_base`. Frame quaternions require explicit `order: WXYZ` or `order: XYZW` and four `values`. Calibration is never inferred from defaults.

The loader uses typed decoding with `KnownFields(true)` plus a schema pass that reports precise field paths, such as `cameras[0].intrinsics.fx_px`. It rejects missing values, unknown/duplicate keys, incorrect scalar types, non-finite numbers, trailing documents, aliases, and custom YAML tags. Input is capped at 1 MiB with a 64-level schema traversal bound. Failure returns a nil config and `CONFIG_ERROR`. Threshold degrees and preset Euler degrees are converted to SI/canonical rotations on import; the Phase 5 gates consume explicit SI thresholds, and Phase 6 safety/preset/backend components consume the validated settings. Phase 7 provides the tool-layer orchestration.

The synthetic **DEMO ONLY** extrinsics are generated by tested Go LookAt code, never used as real calibration:

```powershell
go run tools/gen_demo/main.go
```

This manual generator is excluded from ordinary package builds. Tests load the checked-in YAML and verify that the workspace center has positive depth and lands at `(320,240)` in both images. The fixture's rotations also match fresh LookAt constructions. Regeneration is byte-identical.

Run the Phase 4 configuration fuzz gate explicitly:

```powershell
$env:CGO_ENABLED = "1"
go test ./internal/config -race -run='^$' -fuzz=FuzzLoadConfig -fuzztime=20s -parallel=4
```

Seed corpus files are checked in under `internal/config/testdata/fuzz/FuzzLoadConfig`. `make check` discovers this target and runs its shorter smoke test automatically.

## Phase 5 triangulation and gates

`triangulate.NewRay(cameraID, tCommonFromCamera, opticalDirection)` validates an observation and retains the inverse extrinsic for true optical-depth diagnostics. Build the optical direction with the calibrated camera's `Ray`, and resolve the extrinsic through the frame graph. Every observation must use the same common output frame, with a distinct camera ID.

`triangulate.Intersect(rays)` solves the multi-view least-squares line intersection for two or more rays. It uses the symmetric 3x3 normal matrix, the existing closed-form eigenvalue solver for conditioning, and a centered partial-pivot solve. A sorted copy of the rays makes accumulation and diagnostics independent of input order. Invalid, singular, or overflowing geometry returns typed errors.

The immutable result contains a framed meter point, condition number, perpendicular per-line residuals in meters, actual camera optical z depths in meters, and acute pairwise line angles in radians. Nearly antiparallel rays therefore have near-zero triangulation angle. Diagnostic slices are copied on access. A finite intersection is an estimate, not a gate approval.

Create `gates.NewLimits(maxConditionNumber, minAngleRad, maxResidualM)` using the loaded configuration's SI thresholds, then call `limits.Check(result)`. It evaluates all four gates and returns an immutable report plus the first failure in condition/angle/residual/positive-depth order. Gate errors contain the measured value, threshold, and retry hint; depth errors identify the camera. The default specification values are 1e4, 5 degrees converted to radians, and 0.015 m, supplied explicitly rather than silently assumed.

The Phase 5 test runs produced these results with fixed PCG seeds:

| Test | Measured result |
|---|---|
| Noise-free, 500 scenes with 2?4 cameras | Maximum error 3.5548814218e-15 m; 0 false rejects |
| 0.5 px Gaussian noise, 500 paired trials | Median 1.565949 mm with 2 cameras; 1.117257 mm with 3 |
| Exactly 60 px perturbation in one random view, 500 three-camera trials | Residual gate caught 500/500 |
| Gonum normal solve and eigenvalue conditioning parity | Passed 1e-8 relative tolerance |

Noise trials use synthetic wide-baseline rigs with every baseline >=0.3 m; noise-free scenes include all workspace corners and other boundary points. The three-view catch result applies to that tested distribution. A separate passing limitation test demonstrates that a wrong two-view epipolar match can produce consistent, positive-depth geometry and evade these gates. Geometry cannot validate semantic feature identity or consistently wrong calibration.

Run the measured Phase 5 tests directly:

```powershell
$env:CGO_ENABLED = "1"
go test ./internal/triangulate ./internal/gates -race -count=1 -v
```

Synthetic scene/noise generation exists only in `_test.go` files; Phase 8 simulation/evaluation and release CLI demo and A/B evaluation remain later-phase work.

## Phase 6 safety, presets, and backend export

Construct `safety.NewWorkspace(xM, yM, zM)` from the loaded workspace's three `[2]float64` bounds. It validates an inclusive axis-aligned box in `robot_base`, with the configured minimum Z acting as table clearance. `Validate(point)` rejects wrong frames and any out-of-bounds coordinate without rounding or tolerance expansion. A `WORKSPACE_VIOLATION` identifies the axis, limit, and excess in meters when representable.

`OffsetAndValidate(point, zOffsetM)` applies the meter offset along base +Z before checking the workspace. Resolve other frames through the graph first. A point below the table can be raised into the valid workspace; an offset that crosses the table or ceiling is rejected. Failure returns an invalid zero point.

Construct `presets.New(cfg.Presets())` to copy configured canonical rotations into an immutable registry. `Resolve(name, yawRad)` returns Rz(yaw)*preset, with yaw explicitly in radians about base +Z. Names and unknown-name error suggestions are sorted. As specified by the configuration, `top_down_grasp` (roll 180 degrees) points tool +Z along base -Z; `side_grasp_front` (roll 90 degrees) points tool +Z along base -Y. Yaw preserves the top-down tool axis while changing its heading.

`backend.Export(pose, workspace, cfg.BackendOrder())` requires an explicit typed order and a pose already in `robot_base`. It returns an immutable `*BackendCommand`, or nil with a typed error. It validates the precise position, rounds position to four decimal places and quaternion components to six, then checks the rounded position as well. A target cannot be rounded back into acceptance, and a rounded coordinate cannot cross a non-decimal-aligned workspace bound.

Only the backend rounds geometry. Wire quaternion components are quantized and are not renormalized after rounding; the test robot parser normalizes them when interpreting rotation. Tests isolate component-order recovery using exactly representable nonsymmetric components, and separately verify arbitrary-rotation quantization. WXYZ/XYZW outputs are exact permutations, and JSON always echoes the selected `quaternion_order`. The invalid zero command cannot serialize as valid geometry. There are no hardware drivers or actuation calls.

The adapter performs workspace checks but does not replace triangulation gates or tool schema validation. Phase 7 orchestrates those checks, frame resolution, offsets, preset selection, status handling, and export. Existing typed tool-result constructors were tested with BackendCommand: failed/rejected results carry no command.

Phase 6 verification includes all eight workspace corners, 1e-6 m violations on every axis/side, 1,000 seeded unsafe-target rejections with nil backend commands, table-offset ordering, preset axes/base yaw, unknown presets, explicit order and opposite-parser checks, quantization, rounded-boundary rejection, and the configured demo data flowing through the separate components.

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

This is a geometry and validation harness, not perception, calibration, IK, collision checking, trajectory planning, or a robot safety controller. Wrong calibration and consistent-but-wrong pixels can pass geometry checks. A command passing workspace bounds is not proof that its path or orientation is physically safe. Real deployment needs measured calibration and application-specific planning and safety controls.

Calibration fixtures and the demo are **DEMO ONLY**. Evaluation results measure disclosed scripted bugs on synthetic tasks; no real LLM or hardware performance is claimed. HTTP is a local tool transport with no built-in authentication/TLS; deployment access controls belong to the host application. All Go packages remain internal to this repository. Release `v0.1.0` is tagged only after the verified Phase 9 commit, using the manual commands supplied with the implementation.
