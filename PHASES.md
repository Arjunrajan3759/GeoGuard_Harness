# PHASES.md — Implementation Phases (Go)

Complete phases in order. Each phase ends with its `TESTS.md` gate green (under `-race`) and a commit `phase-N: ...`.

## Phase 0 — Scaffolding, Errors & Tooling
**Build:** `go.mod`, directory layout, `Makefile`, `.golangci.yml`, `internal/gerr` (all error codes from SPECS section 8, `*Error`, `errors.As` helpers, status type), `internal/testutil` (`AlmostEqual`, golden-file loader), `tools/gen_golden/gen_golden.py` with committed first golden files (rotations, transforms), `CHANGELOG.md`, README skeleton with the conventions table.
**Output:** `make check` passes on an almost-empty module; golden vectors exist and load.

## Phase 1 — Linear Algebra & Rotation Core
**Build:** `Vec3`, `Mat3` (dot, cross, norm, normalize, matmul, transpose, determinant, solve3 via Cramer or partial-pivot Gauss, symmetric-3x3 eigenvalues closed-form). `Rotation` (validated constructor, normalization, canonical sign, `Identity`, `Inverse`, `Mul`, `Rotate`, `RotationFromQuat(order)`, `Quat(order)`, `RotationFromEulerDeg`, `Matrix`, `RotationFromMatrix`, `AngleTo`). Typed `QuatOrder` with invalid zero value.
**Output:** Rotation math verified against golden scipy vectors and gonum, including round-trips and the double-cover case.

## Phase 2 — Frame-Tagged Primitives & Rigid Transforms
**Build:** `Point`, `Direction`, `Pose`, `RigidTransform` (`Inverse`, `Compose`, `ApplyPoint`, `ApplyDirection`, 4x4 export/import). Frame mismatch returns `FRAME_MISMATCH` with both frame names.
**Output:** Transform algebra satisfying group identities over random chains.

## Phase 3 — Frame Graph
**Build:** `frames.Graph` with `Register` (auto-inverse), `Get(target, source)` (BFS shortest path), `TransformPoint/Direction/Pose`, `Frames()` (sorted), conflict detection (`CONFLICTING_TRANSFORM`), inconsistent-cycle detection, path cache with invalidation, `sync.RWMutex`.
**Output:** Any-to-any conversion on random trees and graphs with cycles; race-free under concurrent reads and registrations.

## Phase 4 — Camera Model, LookAt & Config Loader
**Build:** `camera.Intrinsics` (`Ray`, `Project`, bounds and finiteness checks, ray-to-frame via graph), `camera.LookAt(eye, target, up)` producing a proper rotation, YAML loader (`config`) for frames, cameras, workspace, thresholds, presets, backend with strict decoding, `configs/demo.yaml` labeled DEMO ONLY.
**Output:** `Project(Unproject(pixel))` round-trips; loader rejects ambiguous configs with field-path errors; demo cameras provably see the workspace.

## Phase 5 — Triangulation Kernel & Gates
**Build:** `triangulate.Intersect(rays)` (N >= 2 least squares), diagnostics (residuals, depths, pairwise angles, eigenvalue conditioning), `gates` (condition number, minimum triangulation angle, residual, positive depth). Pure functions returning typed results.
**Output:** Exact recovery noise-free; quantified degradation with noise; each gate fires on a crafted failing case and only then.

## Phase 6 — Safety, Presets & Backend Adapter
**Build:** `safety.Workspace.Validate` with axis-level violation info, `presets` loaded from config with preset + yaw composition, `backend` (typed `QuatOrder` export, rounding, `BackendCommand`), plus a test-only mock robot parser that decodes commands in a chosen order to prove the order is honored.
**Output:** Preset tool-axis directions correct; XYZW vs WXYZ verified end to end; out-of-bounds always rejected.

## Phase 7 — Tool Layer, Dispatcher & Server
**Build:** `tools` (`TriangulateObject`, `BuildMoveCommand`, `ListCapabilities`), typed requests, JSON Schema documents, strict decoder (unknown fields, trailing data, NaN/Inf, size/observation limits), dispatcher with `recover` and context, actionable error messages, `audit` JSONL writer, `cmd/geoguard serve` (stdio and HTTP, timeouts, body limit).
**Output:** Any malformed, hallucinated, or unsafe call yields a structured error and never a `BackendCommand`; a scripted "LLM" completes a pick task through the dispatcher only.

## Phase 8 — Simulation & A/B Evaluation
**Build:** `sim` (seeded scenes, `LookAt` cameras, Gaussian pixel noise, adversarial grounding errors), baseline mutants emulating typical LLM bugs (reversed transform, swapped quaternion order, wrong frame, degrees/radians), `eval` runner, Markdown + JSON report, CLI `geoguard eval --tasks 50 --seed 0`, benchmarks (`go test -bench`) for latency.
**Output:** Reproducible report with convention error rate, position error (mm), caught-bad-grounding rate for baseline vs GeoGuard.

## Phase 9 — Hardening, Docs & Release
**Build:** Expanded `rapid` properties (>= 1,000 cases per invariant), native fuzz targets (decoder, config loader, tool dispatcher), coverage thresholds, import-graph test, `-race` in CI, README quick-start, example agent loop with a function-calling schema export, limitations section, `go vet`/lint clean, version tag `v0.1.0`, optional `Dockerfile`.
**Output:** Full `TESTS.md` gate suite green; quick-start verified from a clean checkout.

## Phase 10 - Release hygiene
Build: canonical module ownership, MIT license, portable quick-start, explicit security/limitations and Windows/Linux race CI. Gate: build, no unresolved module placeholders, license, local command smoke tests, valid workflow and all previous checks.

## Phase 11 - Lens distortion
Build optional immutable Brown-Conrady intrinsics, strict YAML coefficients, bounded Newton undistortion, forward projection and OpenCV golden references. Gate: zero-model bit parity, 1000 round trips/golden cases within 1e-6 px, distorted triangulation <1e-6 m, typed failures and prior gates.

## Phase 12 - Dynamic per-capture extrinsics
Build a bounded RWMutex capture registry with injectable clock, host-only registration, optional observation capture_id, snapshot-specific extrinsics and capture audit metadata. Gate: 20 moving poses recover <1e-6 m and static assumptions fail >1 cm, expiry/mismatch/unknown typed failures never actuate, concurrency/schema/audit tests and all earlier gates.

## Phase 13 - Optional real-model evaluation infrastructure
Build Agent outcomes, opt-in OpenAI-compatible Chat Completions baseline/tools adapters, shared resource caps, redacted JSONL exchange/outcome transcripts and deterministic offline replay. Fake-server tests only; no key or real-model call is permitted during implementation, CI or default checks. Gate: both arms e2e, credential absence in artifacts/errors, cap enforcement, scored malformed outputs, replay byte parity, previous gates and enforced coverage.

## Phase 14 - Tool usability for LLM clients
Build descriptive tool/field schemas with discovery-localize-move guidance, object-only closure metadata and short actionable allowed-field/name diagnostics. Strict decoding, limits, geometry and command safety are unchanged. Gate: complete descriptions, old valid samples, rejection/message tests, unchanged fuzz targets and wording-independent replay scoring; make check under race.

## Phase 15 - Portability and release engineering
Build embedded DEMO ONLY defaults, standalone demo/serve/scripted eval, version/build metadata, config validation and schema export; six pure-Go release targets; reusable gated tag releases, archive checksums/local SBOMs, native smoke, non-root scratch container and install/release documentation. No tag, release or image publication is performed during implementation. Gate: Phase 15 in TESTS.md plus all earlier gates and make check on Windows/Linux.

## Phase 16 - MCP stdio server
Build internal/mcp and geoguard mcp: bounded newline JSON-RPC, version negotiation, tools-only discovery/calls, dual structured/text dispatcher results, annotations, processing deadlines and idle/in-flight shutdown. No kernel changes, admin operations, SDKs or new dependencies. Gate: method/error tables, full scripted session, exact MCP/stdio/in-process parity, no commands on failures, framing/idle/in-flight tests, FuzzMCPLine and three-OS binary smoke; all earlier checks remain required.

## Phase 17 - Provider adapters and guidance
Build deterministic provider schema exports from existing definitions, filtered exports with deliberate golden files, stdlib in-process Chat Completions/Messages examples, bounded conversations and fake-server correction/cap/credential tests. Document MCP clients and hosted/local providers, prompts, audit debugging and limitations honestly. Gate: Phase 17 TESTS.md, examples build, unchanged coverage thresholds, Windows/Linux make check and actionlint. No real API/client claims without actual runs; no commit/push/tag during this implementation.
