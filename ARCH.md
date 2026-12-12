# ARCH.md — GeoGuard Architecture (Go)

## High-level flow
```
LLM agent (any framework)
   │  typed semantic intents (camera ids, pixels, frame names, presets, offsets)
   ▼
[B1 Tool Interface] → [B2 Schema & Strict Decoder] → [B3 Dispatcher]
                                                          │
            ┌─────────────────────────────────────────────┼──────────────────────┐
            ▼                                             ▼                      ▼
   [B8 Triangulation Engine]                     [B9 Command Builder]   [B13 Capability Registry]
            │                                             │
   ┌────────┼────────┐                         ┌──────────┼───────────┐
   ▼        ▼        ▼                         ▼          ▼           ▼
[B6 Camera][B5 Frame [B10 Geometry         [B11 Orient. [B12 Work-  [B14 Backend
  Model]    Graph]    Gates]                 Presets]    space       Adapter]
              │                                          Guard]
              ▼
      [B4 Transform Algebra]
              ▼
      [B0 Core Primitives: Vec3, Mat3, Rotation, Point, Direction, Pose]

Cross-cutting: [B7 Config Loader] [B15 Error & Result Model] [B16 Audit Logger]
Transport:     [B20 CLI & Server (stdio / HTTP)]
Offline:       [B17 Simulation Backend] [B18 Evaluation Harness] [B19 Test Suite & Golden Data]
```

## Go package map
| Block | Package | Notes |
|---|---|---|
| B15 | `internal/gerr` | Imported by everyone; no other deps |
| B0 | `internal/geom` | Vec3, Mat3, Rotation, Point, Direction, Pose |
| B4 | `internal/geom` | `RigidTransform` (same package to access unexported fields) |
| B5 | `internal/frames` | `FrameGraph` |
| B6 | `internal/camera` | Intrinsics, projection, `LookAt` |
| B8 | `internal/triangulate` | Ray intersection, diagnostics |
| B10 | `internal/gates` | Pure check functions |
| B11 | `internal/presets` | Named orientations |
| B12 | `internal/safety` | Workspace bounds |
| B14 | `internal/backend` | Quaternion order export, command struct |
| B7 | `internal/config` | YAML loading and validation |
| B1/B2/B3/B13 | `internal/tools` | Tools, schemas, strict decoding, dispatcher, capabilities |
| B16 | `internal/audit` | JSONL audit |
| B17 | `internal/sim` | Scene generator and mutants |
| B18 | `internal/eval` | A/B runner and reports |
| B20 | `cmd/geoguard` | `demo`, `eval`, `serve` |
| B19 | `*_test.go`, `internal/testutil`, `testdata/` | |

## Blocks

### Core kernel (standard library only, no I/O, no logging)
**B0 Core Primitives (`geom`)**: `Vec3` and `Mat3` fixed-size arrays with methods (dot, cross, norm, mul, transpose, solve3). Immutable `Rotation` (unexported fields, canonical `(w,x,y,z)`, normalized, `w >= 0`) with explicit `QuatOrder` import/export, Euler and matrix conversion. `Point`, `Direction`, `Pose` each carry a `FrameID`.

**B4 Transform Algebra (`geom`)**: `RigidTransform` with `TTargetFromSource` semantics: `Inverse`, `Compose`, `ApplyPoint`, `ApplyDirection`, 4x4 export. The only place `R*p + t` is written. Returns `FRAME_MISMATCH` errors.

**B5 Frame Graph (`frames`)**: Stores calibrated edges bidirectionally, finds the shortest path (BFS) between any two frames, composes automatically, detects conflicting registrations and inconsistent cycles, caches paths with invalidation. `sync.RWMutex` protected. Makes reversed-transform bugs structurally impossible.

**B6 Camera Model (`camera`)**: Pinhole `Intrinsics`, pixel to unit ray in camera frame, camera ray to any frame via the graph, `Project` (for simulator and tests), `LookAt` for building extrinsics. Validates bounds and finiteness.

**B8 Triangulation Engine (`triangulate`)**: Closed-form multi-view least-squares ray intersection via the 3x3 normal equations. Returns point, per-ray residuals, per-camera depths, pairwise angles, and eigenvalue-based conditioning.

**B10 Geometry Gates (`gates`)**: Pure, typed checks: condition number, minimum triangulation angle, max residual, positive depth in every camera. Each returns pass/fail plus diagnostics, mapped to an error code.

**B11 Orientation Presets (`presets`)**: Named, documented orientations loaded from config. Resolves preset + yaw adjustment into a canonical `Rotation`.

**B12 Workspace Guard (`safety`)**: Axis-aligned bounds and table margin in `robot_base`; reports which axis and by how much.

**B14 Backend Adapter (`backend`)**: Final-step export to the robot's convention: quaternion order, rounding, units, `BackendCommand` struct. The only package allowed to emit XYZW.

### Interface layer
**B1 Tool Interface (`tools`)**: Public functions `TriangulateObject`, `BuildMoveCommand`, `ListCapabilities`. Never return a Go error to the agent; always a `Result` whose `BackendCommand` pointer is non-nil only when `Status == ok`.

**B2 Schema & Strict Decoder (`tools`)**: Typed request structs, JSON Schema documents (handed to the LLM as function specs), strict decoding (unknown fields, trailing data, NaN/Inf, size limits rejected).

**B3 Dispatcher (`tools`)**: Maps tool name to implementation, wraps validation, error conversion, `recover` to `INTERNAL_ERROR`, timing, and audit. Single entry point for any agent framework.

**B13 Capability Registry (`tools`)**: Lists valid camera ids, frames, presets, bounds, thresholds so the LLM can discover instead of guess.

**B20 CLI & Server (`cmd/geoguard`)**: `demo` (end-to-end sample), `eval` (A/B report), `serve` (JSON tool calls over stdio and optional HTTP, with request size limits and timeouts).

### Cross-cutting
**B7 Config Loader (`config`)**: Strict YAML parsing, field-path errors, rejects ambiguous input (quaternion without order, unknown keys, missing intrinsics). Builds the `FrameGraph`, cameras, workspace, presets, thresholds.

**B15 Error & Result Model (`gerr`)**: `*Error{Code, Message, Details}` with stable codes and `errors.As` support; uniform `ok / error / rejected` status.

**B16 Audit Logger (`audit`)**: Structured JSONL record per call (inputs, outputs, gate outcomes, duration). Enables replay and failure analysis.

### Offline / validation
**B17 Simulation Backend (`sim`)**: Seeded scene generator: random objects, cameras via `LookAt`, projection with optional Gaussian noise, adversarial mutations (wrong feature pixel, reversed transform, swapped quaternion order, wrong frame, degrees/radians mix-up).

**B18 Evaluation Harness (`eval`)**: Runs baseline (scripted bug mutants emulating typical LLM errors, optionally a real LLM arm via an interface) vs GeoGuard on identical tasks; emits convention error rate, position error (mm), caught-bad-grounding rate as Markdown + JSON.

**B19 Test Suite & Golden Data**: Table-driven unit tests, `rapid` property tests, native fuzz tests, gonum parity tests, scipy-generated golden vectors, integration tests, race tests per `TESTS.md`.

## Dependency rules
- Imports point downward only. `gerr` imports nothing from the project. `geom` imports `gerr`. Higher packages import lower ones.
- Kernel packages (`gerr`, `geom`, `frames`, `camera`, `triangulate`, `gates`, `presets`, `safety`) import only the standard library and each other. Enforced by a test using `go list -deps`.
- Only `backend` knows the robot command format. Only `tools` and `cmd` know LLM-facing JSON.
- `sim` and `eval` may import everything; nothing imports them except `cmd`.

## Key design decisions
1. **Single canonical rotation**, convert at edges only, typed `QuatOrder` with invalid zero value.
2. **Frame IDs on every value**, mismatch returns an error.
3. **Graph, not hand-chained transforms**, so direction and order are never the caller's job.
4. **Gates before actuation**: the command builder cannot return a command unless all gates pass; the type system keeps `BackendCommand` nil on failure.
5. **Structured, actionable errors** so the LLM can self-correct without the robot moving.
6. **No linear-algebra dependency in the kernel**: 3x3 solves and symmetric eigenvalues are closed-form and verified against gonum in tests.

## B21 Release boundary
LICENSE, detailed limitations, portable CLI examples and dual-OS CI define deployment assumptions outside the kernel. No kernel dependencies change.

## B22 Distorted optics
internal/camera owns immutable Brown-Conrady coefficients and pure forward/inverse mapping. Config supplies validated coefficients; all tool rays call camera.Ray, so triangulation undistorts before intersection. OpenCV is manual-generation only, never a Go runtime dependency.

## B23 Host capture registry
internal/captures holds immutable per-capture transforms behind an RWMutex, bounded capacity and injected Clock. tools.NewWithCaptures injects this optional host-owned registry; New retains static-only behavior. Tool observations select snapshots without accepting transform math. audit records IDs and age for each snapshot actually used. No network/admin surface is added.

## B24 Opt-in agent evaluation
internal/eval owns Agent, typed outcomes, deterministic scoring and reporting. internal/eval/llmarm owns the optional HTTP adapter, budgets, prompts, redaction and transcript/replay adapters; it may import higher offline/tool packages but the kernel never imports it. CLI selects scripted default, explicitly enabled llm, or no-network replay. No model call occurs in package initialization or default evaluation; fake-server tests are the sole network fixtures.

## B25 Tool usability metadata
internal/tools owns a shared description catalog, descriptive request schemas and bounded deterministic allowed-field/name diagnostics. CLI and optional LLM adapters export the same descriptions. Kernel code and eval scoring are unchanged; synthetic replay tests isolate diagnostic wording from outcome scoring.

## B21 - Build and release engineering (Phase 15)
internal/assets embeds a private immutable DEMO ONLY config copy; tests compare it to configs/demo.yaml. CLI configuration loading selects embedded defaults or explicit cwd-relative paths, without kernel filesystem calls. CLI version combines linker stamps and runtime/debug metadata; standalone evaluation falls back to labeled build provenance while checkout Git pathspec logic remains intact. No new runtime dependency or promoted public package.

.goreleaser.yaml cross-builds six CGO-disabled targets, archives docs/calibration, generates SHA256 and local Syft SPDX SBOMs. tools/release_check.py backs make release-check; tools/smoke.py checks built executables from empty directories. check.yml is reusable and contains existing gates plus Linux/Windows make check, six-target compilation, native three-OS smoke, container smoke and GoReleaser snapshot checks. release.yml only handles v* tag pushes and depends on that workflow; only its final job may write release contents with GITHUB_TOKEN. Docker's multistage Go 1.22 build produces a scratch/non-root runtime; compose publishes HTTP only on host loopback. All generation/build/test tools are outside the runtime kernel.

## B26 - MCP transport (Phase 16)
internal/mcp owns bounded stdio framing and the JSON-RPC tools subset using encoding/json. CLI injects the existing dispatcher, build version and timeout, reusing serve's config/audit setup. Protocol -> DispatchEnvelope -> unchanged tools/kernel; no reverse dependency or new runtime module. Reader goroutine/unbuffered-channel shutdown retains caller ownership of stdin and completes accepted audited calls before exiting. No registration/admin operation or actuation is exposed.

## B27 - Provider catalog and example loops (Phase 17)
internal/toolcatalog derives sorted transport definitions/titles/annotations from internal/tools.Schemas and ToolDescriptions. CLI exports and MCP list share it. internal/agentloop owns stdlib HTTP/typed Chat Completions and Messages conversations, conservative budgets and credential-echo omission. examples/openai_compat and examples/anthropic are small independent main packages; internal/testutil/agenttest supplies fake-only tests. These interface packages may know JSON; the earlier rule that only tools/cmd know agent JSON now includes these explicit blocks. None imports eval or modifies the kernel. All packages remain internal and no third-party dependency is added.
