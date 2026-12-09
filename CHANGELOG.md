# Changelog

## Phase 0 ? Scaffolding, Errors & Tooling (2026-12-09)

Implemented the module `github.com/Arjunrajan3759/GeoGuard_Harness`, planned directory placeholders, portable Makefile checks, golangci-lint v2 configuration, and README conventions and development instructions.

Added all 17 stable specification error codes, `*gerr.Error`, wrapped extraction, and result statuses in `internal/gerr`. Added a minimal typed result foundation in `internal/tools`: private fields, success-only command attachment, no command for errors or rejections, and defensive value copies. This is the minimum foundation required by the Phase 0 result-status gate; backend commands, JSON serialization, tool dispatch, and geometry remain later-phase work.

Added test-only finite absolute comparison and strict golden loading. Manually generated and checked 1,000 scipy rotation cases and 1,000 transform cases, with seed, generator command, and NumPy/SciPy versions embedded in JSON metadata. Fixtures include independent hand-known vectors, exact and near-180-degree rotations, inverse matrices, and composition references. Go tests only read these files.

Validation performed on Windows/amd64 with Go 1.27.4 and GCC 16.2.0:

- `make check`: exit 0, including `go build ./...`, formatting, `go vet`, golangci-lint (0 issues), standalone staticcheck, fresh race tests, coverage enforcement, and short-fuzz discovery.
- Phase 0 gates: all 17 codes match SPECS section 8 and are unique/nonempty; wrapped errors preserve identity and code; result constructors and zero value preserve command safety; both golden files load with at least 1,000 cases each.
- Statement coverage: 100.0% in each of `internal/gerr`, `internal/testutil`, and `internal/tools`; 100.0% overall for implemented Go packages.
- Manual golden regeneration: SHA-256 hashes unchanged for both files.
- Short fuzz: no targets exist in Phase 0; the target explicitly reports this. Config and dispatcher fuzz tests belong to Phases 4 and 7.

Decisions and open items:

- User-approved actual repository module name replaces the placeholder in AGENTS.md; the error package follows ARCH.md and TESTS.md. Future frame-tagged kernel values will use private fields and validated constructors rather than mutable sketch fields.
- `Details map[string]any` follows the expressly required error diagnostic model; it is the documented exception to the kernel typed-API restriction. Generic result payloads live outside the kernel.
- Runtime kernel dependencies remain standard library only. No unused YAML, gonum, or rapid dependencies are declared in Phase 0; they will be added when their phases use them.
- `floatcompare` is unavailable in golangci-lint 2.15.0 and is optional under AGENTS.md; every other requested linter is enabled.
- Gosec G304 is narrowly annotated on the test-only golden loader: paths come from trusted Go tests, never agent input. No linter is disabled for the package.
- The Codex process inherited `CGO_ENABLED=0`; checks explicitly used `CGO_ENABLED=1`. The Windows Makefile exports 1 so its race gate does not depend on that inherited setting; the compiler must be on PATH.
- No demo, eval report, or later-phase correctness/performance metrics are claimed. No commit or push performed; the user will do those manually.

## Phase 1 ? Linear Algebra & Rotation Core (2026-12-09)

Read AGENTS.md, PHASES.md, TESTS.md, SPECS.md, and ARCH.md; confirmed a clean main branch at the Phase 0 commit and reran the Phase 0 gate successfully before implementation. Stayed on main without committing or pushing, as requested.

Implemented `internal/geom` only for Phase 1: fixed-size Vec3 and Mat3 operations, overflow-resistant normalization, scaled partial-pivot Solve, and sorted closed-form symmetric 3x3 eigenvalues. Added immutable unit Rotation with validated WXYZ constructor, explicit typed QuatOrder import/export (invalid zero), canonical sign including an exact-pi tie-break and signed zeros, identity, inverse, Hamilton composition, active rotation, matrix import/export, extrinsic XYZ Euler-degree import, and stable angular separation in radians. The zero-value Rotation is intentionally identity; a zero quaternion supplied to a constructor remains an error.

Matrix imports enforce proper rotation at the existing 1e-9 tolerance. Release operations do not recheck SO(3) matrices on the hot path; `debug` builds add 1e-6 internal matrix invariant checks. The only new panics identify impossible internal invariant violations under that explicit debug tag, as documented in code.

Added tests first/alongside implementation, with independent scipy and gonum references:

- All 1,000 existing scipy rotation fixtures: quaternion matrices, active vector rotations, Euler convention, both component orders, and matrix round-trips, including near-pi cases.
- 1,000 seeded rotation cases: normalization to 1e-12, canonical double-cover equality, both order round-trips, orthogonality/determinant, composition, inverse, and matrix round-trips; composition and vector rotation also agree with gonum quaternions.
- 1,000 seeded well-conditioned linear systems: residual < 1e-9 and gonum solution parity.
- 1,000 seeded PSD eigenvalue cases: sorted values and gonum EigenSym parity at 1e-9.
- 1,000 additional seeded bases with four repeated/clustered or indefinite spectra each, compared with gonum at 1e-9. These tests exposed acos loss of precision near repeated roots in the initial formula; fixed with an algebraic isolated-eigenvector/2x2 projection refinement, without relaxing tolerances or adding runtime dependencies.
- Hand-calculated algebra, known 90/180-degree vectors, order sensitivity, zero/non-finite/overflow inputs, typed failures, singular systems, pivot swaps, reflections, shears, exact-pi sign ties, and extreme finite normalization/Euler inputs.

Validation results:

- `make check`: exit 0, including all earlier gates, gofmt, vet, golangci-lint (0 issues), standalone staticcheck, fresh race tests, coverage enforcement, fuzz discovery, and build.
- `go test -tags debug ./... -race -count=1`: exit 0.
- Statement coverage: geom 99.6%; all three earlier packages 100.0%; overall 99.6%. Required overall 90% and kernel-package 95% thresholds passed.
- Inspected `go list -deps ./internal/geom`: only standard-library packages and internal/gerr; no gonum in runtime imports.

Dependencies and open items:

- Added gonum v0.15.1 exclusively in test imports, preserving Go 1.22 compatibility; go.sum records checksums. No new runtime dependency.
- Gosec G404 is narrowly annotated at deterministic seeded-PCG test sources, as explicitly required by AGENTS.md; no security linter is disabled.
- No earlier implementation was refactored and no golden data or tolerances were changed. No Phase 2 frame-tagged values/transforms or later features were implemented.
- Existing optional floatcompare availability and later-phase fuzz/CLI/eval work remain as documented in Phase 0. No remaining Phase 1 gate failures.

## Phase 2 ? Frame-Tagged Primitives & Rigid Transforms (2026-12-09)

Re-read AGENTS.md, PHASES.md, TESTS.md, SPECS.md, and ARCH.md. Confirmed a clean main branch at Phase 1 commit 9dd3490 and reran all Phase 0?1 gates successfully. Stayed on main without committing or pushing, as requested.

Implemented immutable FrameID-tagged Point, Direction, and Pose with private fields and validated constructors. Points use finite meter coordinates; directions normalize nonzero finite inputs; pose position and orientation share a frame derived from the point. Accessors return values without aliases. Empty/blank frame IDs and uninitialized frame-tagged values fail with typed errors.

Implemented immutable RigidTransform using TTargetFromSource semantics, validated construction, inverse, frame-checked composition, point/direction/pose application, and homogeneous 4x4 import/export. Frame mismatches include both names and a retry hint. Directions ignore translation and retain unit norm. Matrix imports reject non-finite entries, improper rotations, and non-affine bottom rows. Arithmetic overflow returns NON_FINITE_INPUT; kernel results remain unrounded.

API decisions: Inverse and Matrix return `(value, error)` so zero-value transforms and inversion overflow cannot silently succeed; this refines the planning sketches while following the hard no-silent-failure rule. Pose carries its frame through its private Point rather than duplicating potentially inconsistent tags. The only earlier Go file changed is the geom package comment, updated to describe the now-implemented frame-tagged values; no earlier implementation was refactored.

Tests written first/alongside implementation:

- 1,000 seeded random transform chains: inverse identity (rotation 1e-9, translation 1e-9 m), associativity (1e-9), point round-trip (1e-9 m), composition vs independently multiplied 4x4 matrices (1e-9), matrix import/export, direction unit length (1e-12), and translation independence.
- The same 1,000 cases also verify pose position/orientation transformation and round-trip, and the resulting frame tags.
- All 1,000 scipy transform golden cases: export matrices, inverse matrices, transformed points, composition matrices, and imports agree at 1e-9.
- Immutability: all fields of Rotation, RigidTransform, Point, Direction, and Pose are unexported; copied accessor values and arrays cannot mutate originals.
- Wrong-frame composition and point/direction/pose application return FRAME_MISMATCH with both frame IDs.
- Invalid/zero values, zero directions, NaN/Inf coordinates and matrix cells, malformed bottom rows, reflections/scales, and overflowing point/pose/composition/inverse arithmetic are rejected with the expected typed codes.

Validation:

- `make check`: exit 0, including every Phase 0?2 gate, formatting, vet, golangci-lint (0 issues), standalone staticcheck, fresh race tests, coverage enforcement, short-fuzz discovery, and build.
- `go test -tags debug ./... -race -count=1`: exit 0.
- `golangci-lint run --build-tags debug`: 0 issues.
- Statement coverage: geom 99.7%, all earlier packages 100.0%, overall 99.7%; every newly added Phase 2 function has 100.0% statement coverage. Coverage thresholds passed.
- All Go source files remain below 300 lines; git diff whitespace check passed.

No dependencies, golden fixtures, or tolerances changed. No Phase 3 graph/cache/concurrency implementation or later features added. Existing later-phase fuzz/CLI/eval work remains outstanding; no Phase 2 gate failures remain. The user will commit and push manually.

## Phase 3 ? Frame Graph (2026-12-09)

Re-read AGENTS.md, PHASES.md, TESTS.md, SPECS.md, and ARCH.md. Confirmed clean main at Phase 2 commit 09d756b and reran the earlier phase gates successfully. Stayed on main; no commit or push performed.

Implemented internal/frames.Graph with a usable zero value and New constructor, atomic bidirectional Register, sorted-neighbor shortest-path BFS Get(target, source), identity for known same-frame lookups, sorted independent Frames output, and automatic point/direction/pose transformation. Traversal discovers the path before composing geometry so an unrelated overflowing branch does not affect a valid route. Composition errors propagate as typed wrapped errors.

Added sync.RWMutex protection for all graph and cache state, read-locked cache hits, and exclusive miss rechecks to avoid publishing stale paths during registration. Every actual edge/frame addition invalidates the cache; rejected registrations and identical duplicates do not mutate it. Registration precomputes the inverse before acquiring the graph lock and checks conflicts/cycles before publishing either edge.

Direct duplicates must agree within the existing 1e-9 meter/radian geometry tolerance; new cycle closures must agree within TESTS.md's 1e-6 meter/radian bounds. Self-registration checks identity and can establish a disconnected frame. Invalid transforms, inverse overflow, unknown frames, disconnected paths, conflicting duplicates, and inconsistent cycles fail with typed actionable errors. No replacement/update API was added.

Tests written first/alongside implementation:

- Direct/inverse equality and known same-frame identity.
- 100 seeded random ten-frame trees, including chains of depth eight; manual edge-composition references for every ordered frame pair, before and after ten consistent-cycle registrations per tree (20,000 pair checks total). All connected pairs resolved, and point round-trips were within 1e-9 m. Direction and pose conversion, unit norms, orientation, and target-frame labels also checked.
- Unknown frames name the offending ID; disconnected paths name both frames. Zero and overflowing registrations leave state unchanged.
- Identical/reverse duplicate registrations are no-ops; differing direct pairs and translation/rotation-inconsistent cycles are rejected. Separate threshold cases check either side of 1e-6 m/rad.
- Cached composed paths are replaced by a newly registered shorter direct path; connecting a previously disconnected component makes paths reachable.
- 100 graphs with varied insertion order and slightly differing within-tolerance cycles choose the same sorted equal-length BFS route on every lookup; Frames is sorted and cannot alias internal state.
- 32 concurrent readers perform 100 iterations each while one writer registers 100 frames, exercising lookups, caches, value transforms, and sorted frame listing without races, panics, or lost registrations.
- Overflowing path composition propagates NON_FINITE_INPUT and does not allow a failed cycle registration to alter the graph.

Validation:

- `make check`: exit 0, including all Phase 0?3 gates, gofmt, vet, golangci-lint (0 issues), standalone staticcheck, fresh race tests, coverage enforcement, short-fuzz discovery, and build.
- `go test -tags debug ./... -race -count=1`: exit 0.
- `golangci-lint run --build-tags debug`: 0 issues.
- Statement coverage: frames 98.3%, geom 99.7%, earlier support packages 100.0%, overall 99.4%. Required per-kernel 95% and overall 90% thresholds passed.
- Inspected package imports: fmt, sort, sync, internal/geom, and internal/gerr only. All new Go files are below 300 lines; diff whitespace checks passed.

No earlier implementation, dependencies, fixtures, or tolerances were changed. No camera/config or other Phase 4+ features were implemented. Later-phase fuzz/CLI/evaluation work remains outstanding; no Phase 3 gate failures remain. The user will commit and push manually.

## Phase 4 ? Camera Model, LookAt & Config Loader (2026-12-09)

Re-read AGENTS.md, PHASES.md, TESTS.md, SPECS.md, and ARCH.md. Confirmed clean main at Phase 3 commit 5636ac6, with earlier gates passing before implementation. Stayed on main without committing or pushing.

Implemented immutable camera.Intrinsics with validated optical frame, image dimensions, finite focal/principal-point calibration, bounded finite pixel-to-unit-ray conversion, positive-depth projection, and graph-based ray/origin conversion using one transform snapshot. Camera convention is +x right, +y down, +z forward; position units are meters and pixel-boundary names carry Px. Added LookAt from framed eye/target/up, proper right-handed rotation, and typed rejection of degeneracy/frame mismatch.

Implemented non-kernel config.Load with typed YAML structs, KnownFields(true), exact nested field-path diagnostics, required explicit calibration fields, explicit quaternion order, finite/range validation, duplicate camera/preset detection, calibrated graph registration/connectivity checks, workspace/threshold/preset/backend validation, and defensive collection copies. Degree thresholds convert to radians and Euler presets convert to canonical rotations at import. Workspace limits, thresholds, presets, and backend order remain configuration data; their Phase 5/6 runtime behavior is not implemented.

The strict loader additionally rejects duplicate keys, aliases, custom tags, incorrect scalar types, wrong array lengths, trailing documents, and input above 1 MiB. A bounded schema traversal precedes decoding to provide precise field paths and avoid alias expansion. All failures return CONFIG_ERROR and a nil configuration.

Added configs/demo.yaml with DEMO ONLY labeling, generated manually by camera.LookAt through tools/gen_demo/main.go. This development utility is intentionally outside internal under tools and excluded from normal package builds, like the existing manual golden-data generator. It writes only the synthetic fixture; it is not a CLI or real calibration source.

Tests first/alongside implementation:

- Principal point gives optical (0,0,1); 1,000 seeded pixels/depths round-trip within 1e-6 px, with unit ray norm within 1e-12. Independent hand-calculated projection verifies optical signs.
- Bounds, NaN/Inf, invalid/zero intrinsics, frame mismatch, zero/negative depth, and arithmetic overflow return typed errors.
- LookAt verifies target on optical +z at positive depth and proper det +1; rejects parallel up/view, coincident points, invalid frames, and empty camera frame. An additional 1,000 seeded viewpoints verify optical-axis and down-direction conventions.
- Graph-based rays verify camera origin and world direction, plus nil/unknown graph and invalid pixel errors.
- Demo config loads with every frame connected to robot_base; workspace center projects to (320,240) inside both images with positive depth. File rotations agree with freshly constructed LookAt extrinsics.
- Strict config tests cover all required Phase 4 rejection cases: missing quaternion order, unknown key, missing intrinsics, negative focal length, and duplicate camera ID, each with CONFIG_ERROR and a precise field path. Additional malformed, missing, duplicate, wrong-type, non-finite, disconnected, conflicting, range, alias, and trailing-document cases are rejected.
- Both quaternion orders, SI conversions, preset data, and defensive config accessors verified.
- FuzzLoadConfig with checked-in demo/malformed seed corpus: final race-enabled 20-second run with four workers completed 39,254 executions with no panic or invalid success. The earlier 20-second run also passed.

Validation:

- `make check`: exit 0, including all earlier gates, gofmt, vet, golangci-lint (0 issues), standalone staticcheck, fresh race tests, coverage enforcement, native short fuzz, and build. Its 5-second fuzz smoke run completed 139,202 executions with no crash.
- The first complete coverage run found camera at 94.5%, below 95%. Simplified camera-origin conversion to use transform translation directly, removing redundant zero-vector rotation/validation while retaining error propagation; no thresholds or tests were weakened.
- Final statement coverage: camera 97.1%, config 96.1%, frames 98.3%, geom 99.7%, support packages 100.0%, overall 98.2%. Kernel 95% and overall 90% thresholds passed.
- `go test -tags debug ./... -race -count=1` and `golangci-lint run --build-tags debug`: exit 0 / 0 issues.
- Demo regeneration SHA-256 unchanged; `go mod verify` passed. Camera imports only standard-library and kernel packages; YAML is confined to non-kernel config.

Added the permitted runtime config dependency gopkg.in/yaml.v3 v3.0.1; no kernel dependency added. All new Go files remain below 300 lines. No earlier implementation, golden fixtures, or tolerances changed. No triangulation, safety enforcement, preset resolver, backend adapter, dispatcher, or CLI implemented. No Phase 4 gate failures remain; the user will commit and push manually.

## Phase 5 ? Triangulation Kernel & Gates (2026-12-09)

Re-read AGENTS.md, PHASES.md, TESTS.md, SPECS.md, and ARCH.md, including the exact Phase 5 criteria. Confirmed clean main at Phase 4 commit a07c8fe and reran earlier gates successfully. Stayed on main without committing or pushing.

Implemented internal/triangulate calibrated immutable Ray, Intersect, and immutable diagnostics. NewRay validates distinct-view identity at construction/use boundaries, common-frame conversion, and forward optical direction; it retains the inverse extrinsic for actual optical z depths. Intersect validates at least two distinct camera IDs and matching common frames, sorts a copy of observations for deterministic accumulation, forms the symmetric 3x3 normal system, computes conditioning with the existing closed-form eigenvalues, and uses a centered partial-pivot solve. Result diagnostics include point, per-ray perpendicular residuals, optical depths, every pair's acute line angle, minimum angle, maximum residual, and eigenvalue condition number. Slices are defensively copied. Singular/non-finite/overflowing calculations fail with typed errors.

Implemented internal/gates explicit immutable Limits, Outcome, and Report. Every Check evaluates condition, minimum angle, maximum residual, and strictly positive optical depth for every camera, returning all outcomes plus the first typed failure in that deterministic order. Thresholds use SI units; zero values fail closed and invalid limits are rejected. Error diagnostics include measurement, threshold, camera ID where applicable, and a retry hint. No backend command type or actuation behavior was added.

Tests written first/alongside implementation:

- 500 seeded random scenes with 2?4 synthetic cameras, independent ground-truth targets, all 27 workspace min/mid/max combinations plus random samples across the full workspace. Maximum noise-free error was 3.5548814218e-15 m (<1e-6 m), with zero gate rejections out of 500.
- 500 paired trials with 0.5 px Gaussian noise and all baselines >=0.3 m: median position error 1.565949 mm for two cameras and 1.117257 mm for three cameras. Both are below 5 mm and adding the third view improves the median.
- 500 three-camera bad-match trials: one randomly selected observation perturbed by exactly 60 px in a uniformly random image-plane direction. HIGH_REPROJECTION_RESIDUAL caught 500/500 (100%), above the required 95%. No failed scenes were filtered out.
- Normal-matrix solve and eigenvalue condition number compared independently with gonum for every noise-free scene, passing 1e-8 relative tolerance.
- Observation permutation, independent hand-calculated intersection/condition/angle/depth, input-slice preservation, private fields, and defensive diagnostic accessors verified.
- Near-parallel and antiparallel degeneracy, including an antiparallel pair inside a nonsingular three-view system; mismatched frames; duplicate/unknown cameras; insufficient views; invalid rays; and overflowing arithmetic return the expected typed errors.
- Each gate fails on its own crafted case, including negative and zero optical depth; inclusive condition/angle/residual threshold boundaries and all-report outcome consistency verified. Optical depth is verified separately from along-ray distance.
- A limitation regression explicitly shows a wrong two-view match on the epipolar line can intersect in front of both cameras and pass geometry gates. The three-camera catch metric does not imply universal grounding detection.

Validation:

- `make check`: exit 0, including all Phase 0?5 tests, formatting, vet, golangci-lint (0 issues), standalone staticcheck, fresh race tests, coverage enforcement, the existing config short-fuzz target, and build.
- `go test -tags debug ./... -race -count=1`: exit 0. `golangci-lint run --build-tags debug`: 0 issues.
- The first full coverage run found triangulate at 94.4%, below 95%. Added meaningful finite-input optical-depth/residual overflow tests, retaining all checks and tolerances. Final triangulate coverage is 96.7%, gates 100.0%, overall 98.0%; all kernel packages remain above 95%. Final earlier-package coverage: camera 97.1%, config 96.1%, frames 97.4%, geom 99.7%, support packages 100.0%.
- All new Go files are below 300 lines. Formatting and diff whitespace checks passed. Package imports inspected: standard library and kernel packages only; gonum remains test-only.

No dependencies, earlier implementation, fixtures, or tolerances changed. Synthetic rig/noise helpers are test-only; no Phase 8 simulation package was implemented. No Phase 6 safety/preset/backend behavior, dispatcher, CLI, or other later-phase features added. No remaining Phase 5 gate failures. The user will commit and push manually.

## Phase 6 ? Safety, Presets & Backend Adapter (2026-12-09)

Re-read AGENTS.md, PHASES.md, TESTS.md, SPECS.md, and ARCH.md, including the exact Phase 6 gate. Confirmed clean main at Phase 5 commit b70ffd1 and reran earlier gates successfully. Stayed on main; no commit or push performed.

Implemented immutable safety.Workspace with explicit finite/increasing inclusive meter bounds in robot_base, table clearance through minimum Z, per-axis violation diagnostics, frame mismatch errors, and OffsetAndValidate applying base-Z offset before containment checks. There is no tolerance expansion or rounding in the kernel. Failed offsets return an invalid zero point; non-finite/overflowing offsets are rejected.

Implemented immutable presets.Registry copied from config rotations, deterministic sorted names, unknown-name errors listing choices, and finite-radian base-Z yaw composition Rz(yaw)*preset. No orientation data is hardcoded. Verified the documented axes: top_down_grasp tool +Z -> base -Z, side_grasp_front roll 90 degrees tool +Z -> base -Y. Non-finite yaw, empty maps, and blank names fail.

Implemented backend.Export and immutable BackendCommand with explicit typed QuatOrder, exact WXYZ/XYZW component permutation, final position rounding to 4 decimal places, quaternion rounding to 6, canonical output zero signs, and robot-format JSON echoing the order. Raw and rounded positions both undergo workspace checks; post-rounding checks prevent crossing arbitrary configured bounds. Export returns nil on every failure. Invalid zero commands cannot serialize. Large finite positions do not overflow solely due to multiplication by the decimal rounding scale. No hardware action or driver exists.

Tests written first/alongside implementation:

- All eight workspace corners and every exact min/max face pass. Points 1e-6 m beyond every axis/side are rejected with axis and excess_m diagnostics. Wrong frames, invalid bounds, zero workspace, and non-finite/overflowing offsets are rejected.
- Table/offset ordering: a below-table point raised into the workspace passes; crossing the minimum Z or ceiling after offset fails; exact table-clearance height passes.
- Presets are loaded from the checked-in config, with defensive map/name copies. Top-down/side axes match their documented directions to 1e-9; positive/negative/full-turn/large finite yaw acts about base +Z, with top-down tool axis unchanged and heading rotated correctly. Unknown-name errors list sorted valid choices.
- Backend output honors both explicit component orders and echoes each wire label. A test-only robot parser configured for the opposite order recovers a different orientation; the correct parser recovers the original within 1e-6. An exactly representable nonsymmetric unit quaternion isolates ordering from quantization. Arbitrary-rotation rounding is tested separately; order permutation is exact on wire components.
- Position input with seventh-decimal differences and arbitrary quaternion input remain unchanged in the kernel; only backend output is rounded. Getter copies cannot mutate the command; negative zero does not leak into output.
- 1,000 seeded positions outside different axis/side bounds were all rejected with nil BackendCommand. Existing tools.Rejected[backend.BackendCommand] never carries a command. Invalid order/frame/workspace also yields nil command.
- Post-rounding crossing of a non-decimal-aligned bound is rejected; an already-unsafe target cannot be rescued by rounding. Large finite values can be exported without numeric overflow from decimal scaling.
- Integration through loaded demo settings, base-Z offset, named preset/yaw, and backend export succeeds; typed success retains its command and both orders export all exact workspace corners.

Validation:

- `make check`: exit 0, covering every Phase 0?6 gate, gofmt, vet, golangci-lint (0 issues), standalone staticcheck, fresh race tests, coverage enforcement, config fuzz smoke test, and build.
- `go test -tags debug ./... -race -count=1`: exit 0; `golangci-lint run --build-tags debug`: 0 issues.
- Statement coverage: safety 100.0%, presets 95.7%, backend 94.3% (non-kernel), overall 98.0%. All kernel packages meet >=95%, and overall exceeds 90%. Earlier coverage: camera 97.1%, config 96.1%, frames 98.3%, gates 100.0%, geom 99.7%, triangulate 96.7%, other support packages 100.0%.
- Runtime imports inspected: standard library and existing kernel packages only. All new Go files remain below 300 lines; formatting and diff whitespace checks passed.
- One narrow revive naming annotation preserves the specification-mandated BackendCommand name on its declaration; no security linter or package-wide rule was disabled.

No dependencies, earlier implementation, calibration fixtures, or tolerances changed. No Phase 7 dispatcher/schema/server/audit or command-building flow added. Backend commands are data only, and triangulation gate approval remains a separate prerequisite for the future tool layer. No remaining Phase 6 gate failures. The user will commit and push manually.

## Phase 7 ? Tool Layer, Dispatcher & Server (2026-12-09)

Re-read AGENTS.md, PHASES.md, TESTS.md, SPECS.md, and ARCH.md, including all Phase 7 gates. Confirmed clean main at Phase 6 commit 050e8bb. Work survived interrupted turns/server restart; checked the saved state before continuing. All earlier gates pass in the final full regression. Stayed on main; no commit or push performed.

Added tools.Dispatcher with context-first named tools, typed semantic request structs, self-contained JSON Schemas, exact-key/duplicate/required/type/finite validation followed by DisallowUnknownFields, no trailing data, valid UTF-8, 64 KiB payload cap, and 2?16 observations. No raw quaternion/matrix/transform inputs are exposed. Schema numbers cannot be supplied as strings/null/bools. All move intent fields are explicit, including zero offset/yaw when unused; output_frame is optional for triangulation.

Wired triangulation, extrinsic graph lookup, geometry gates, and requested output-frame conversion; wired move frame resolution, base-Z offset before workspace check, preset/base-yaw resolution, and backend export. The new Response wraps the unchanged Phase 0 typed Result foundation. Private fields and serialization omit commands and successful geometry payloads on every error/rejection. Cancellation is checked at entry, within work, before export, and after handler completion. Dispatcher recovery converts injected tool panics to INTERNAL_ERROR and audits once. Internal serialization errors and audit sink failures also discard commands.

Added sorted capability discovery for configured cameras, frames, presets, bounds, thresholds, and tool schemas. Added concurrency-safe audit.Logger JSONL output with timestamp, bounded input, output, status, error_type, gate outcomes, and duration. A healthy writer receives exactly one line per dispatcher call. Failed/partial writes are not retried; broken audit sinks cannot guarantee their own persistence and fail closed at the API.

Added cmd/geoguard serve with required explicit --config, optional --audit, stdio JSON-lines protocol, and optional POST / HTTP transport. Both route through DispatchEnvelope. HTTP has body limits, processing deadlines with structured timeout errors, read/header/write/idle timeouts, and bounded shutdown. Stdio bounds frames and terminates after an oversized unterminated frame; processing timeout begins once a complete line is supplied. Stdout carries only responses, with audit on stderr by default or an explicit append-only file.

Phase 7 gate evidence:

- Strict invalid/unknown/missing/wrong-type/null/duplicate/case-mismatched/trailing/non-finite/oversized/observation-limit inputs yield structured errors with offending input/field/value and a try hint. Unknown cameras, pixels, presets, tools, frames, and workspace violations cannot produce a command.
- 1,000 seeded adversarial JSON mutations: zero commands on failed results; failed/rejected JSON omits backend_command. Native FuzzDispatch 30s with -race and four workers: 92,611 executions, no escaped panics or actuation-on-failure. Seed corpus committed in the working changes.
- Same physical point expressed in robot_base vs a test-only explicitly registered head_cam optical alias yields byte-identical commands. Demo native head optical frame remains head_optical; no runtime alias/calibration was invented.
- Capabilities match configured names/bounds/thresholds exactly. All three emitted schemas are valid JSON with their dialect and valid sample requests pass an independent validator of the emitted keyword subset.
- Injected tool panic, already-cancelled and late-cancelled handler contexts, audit error/panic, invalid initialization, and an internally unserializable command fail closed. The serialization test identified and fixed INTERNAL_ERROR classification inside the new dispatcher, without changing earlier code.
- Each healthy-sink call produces exactly one valid audit record; 32 simultaneous audit writes remain separate valid JSON lines.
- Scripted agent completes 20 independent noise-free pick scenes via dispatcher only, each command position error <2 mm. A 60px wrong pixel triggers a residual error, is corrected, and then succeeds. These are scripted fixtures, not a real LLM run.
- Stdio/HTTP/in-process parity verified for success/discovery/errors; HTTP body limit and timeout verified with httptest, along with method/path/read errors. CLI config errors, stdio stream limits/output errors, audit-file output, and HTTP shutdown exercised.

Validation: make check exit 0, including all Phase 0?7 gates, gofmt, vet, golangci-lint (0 issues), standalone staticcheck, fresh race tests, coverage enforcement, config/dispatcher short fuzz, and build. Debug -race suite and debug lint also pass. Overall statement coverage 95.8%; tools 91.1%, audit 100.0%, CLI 89.5%, every kernel package >=95% (camera 97.1%, frames 97.4%, geom 99.7%, gerr/gates/safety 100.0%, presets 95.7%, triangulate 96.7%). A real go run stdio smoke performed capability discovery plus a valid move (Z=0.45 m), producing exactly two audit lines; its unique temporary audit file was removed afterward.

All new Go files remain below 300 lines. Formatting and whitespace checks passed. No dependencies, earlier implementation, calibration fixtures, or tolerances changed. Narrow lint annotations document the intentional nil-context negative test and trusted CLI/test filesystem paths. No Phase 8 simulation/eval or Phase 9 demo/release features added. No remaining Phase 7 gate failures. The user will commit and push manually.


## Phase 8 - Seeded simulation and scripted A/B evaluation (2026-12-09)

Implemented explicit PCG-seeded three-camera LookAt scenes, independently sampled target truth, Gaussian pixel noise, and paired 60 px grounding perturbations in internal/sim. Added four deliberate baseline convention mutants and internal/eval with completion counts, per-arm convention errors, position mean/median/p95 in mm, caught-grounding rates, Git provenance, and honest limitations. CLI eval writes Markdown and deterministic JSON; no model, network, or hardware arm is implied. No runtime dependencies were added. Earlier implementation changes are limited to routing the new eval CLI subcommand.

Validation: make check exit 0 (format, vet, lint, race suite, enforced coverage, short fuzz, build). Overall coverage 93.1%, with every kernel package still meeting its >=95% threshold. The Phase 8 tests verify seeded scene pairing, independent noise-free truth recovery, all four mutant sanity gates, invalid inputs/cancellation, report contents, statistics, JSON reproducibility, and actual CLI output. All new Go files are below 300 lines; no tolerances or earlier tests were weakened.

The required go run ./cmd/geoguard eval --tasks 50 --seed 0 ran twice: JSON SHA256 DC6E9224D9AA758977010695684EA4BBA11F110DE480F32CBD34E82422B45469 matched. All five arms completed 50/50 tasks. GeoGuard: zero convention errors, 50/50 bad-grounding catches, position mean/median/p95 1.123/1.097/1.956 mm. Each baseline mutant was wrong on 50/50 tasks and caught 0/50 bad-grounding trials. Reports retain actual parent Git revision c186c4a75e8535272ea168e953fc781f2a5234e9 with working_tree_dirty=true; they describe this uncommitted implementation honestly.

The separate benchmark artifact records 1,000 triangulate-plus-command iterations on this Windows i5-1235U laptop: p95 530.8 microseconds (informational). No timing or timestamps enter deterministic report JSON. Earlier native fuzz gates rerun under -race: config 20 seconds / 14,215 executions; dispatcher 30 seconds / 48,802 executions; both passed without crashes. Standalone staticcheck and the full debug-build race suite also passed. The baseline make check was green before implementation as well.

Open limitations: synthetic DEMO ONLY calibration and a disclosed yaw palette; scripted injected bugs are not measurements of real LLM performance; grounding catches do not prove arbitrary grounding safety. Phase 9 demo/release/hardening remains pending. No commits, branches, or pushes were created; the user will commit manually on main.


## Phase 9 - Hardening, quick-start and release preparation (2026-12-09)

Added test-only rapid v1.2.0: six property groups enforce at least 1,000 cases each, deterministic default seed 2026, and cover rotations, linear algebra, transforms, frame graphs, camera/triangulation/gates, workspace and presets. Added a direct strict-decoder fuzz target with checked-in seeds, a minimized rapid boundary case and a fixed exact-symmetry regression, and transitive kernel isolation verified using go list -deps -json. Existing coverage enforcement and earlier tests/tolerances are unchanged. Test construction accounts for exact matrix symmetry and strict represented pixel bounds without clamping kernel results.

Implemented CLI demo and schemas, plus an executable scripted agent loop: capability discovery, localization, checked move; any failure stops without returning a command. DEMO ONLY calibration is read from configs/demo.yaml. Schema export emits the actual three tool schemas as sorted function definitions. Updated quick-start, examples and limitations. Added read-only GitHub Actions CI for Go 1.22/stable race/coverage, explicit property seed, debug invariants, fuzz smoke, CLI smoke/build, and pinned lint tools. No kernel implementation changed. Earlier CLI changes are limited to routing the new commands and the regression-proven evaluation provenance fix described below. No new runtime dependencies.

Validation: make check exit 0; gofmt, vet, golangci-lint (0 issues), standalone staticcheck, fresh race suite, enforced coverage, short fuzz, and build pass. Debug race suite passes. The full race suite also passes on downloaded Go 1.22.12, in addition to the workspace Go 1.27.4. Overall coverage 91.6%; each kernel package >=95%. All Go source files remain <300 lines.

Local 60-second fuzz runs under -race with four workers each: decoder 150,483 executions, config 52,399, dispatcher 65,648; all PASS with no crashes and no actuation-on-failure. Seed corpora are included for manual staging. Six rapid groups pass >=1,000 cases each with zero violations. The import graph gate passes.

Quick-start passed from an isolated clean export of the exact uncommitted candidate source, excluding ignored outputs and .git: demo prints a valid WXYZ robot_base command at [0.5,0,0.46] m and three audit lines; schemas prints three matching function definitions. Hosted CI will repeat the quick-start from a fresh checkout after push; no hosted run is claimed locally.

Release evaluation ran twice: reports/phase-9.json is byte-identical (SHA256 1E138068FE356452D00082C8A6CD8EFB8CCF8870D0452A253EA7776929602753). All arms complete 50/50 tasks; GeoGuard convention errors 0%, grounding catch 100%, position mean/median/p95 1.123/1.097/1.956 mm. Each scripted mutant is wrong on 100% of tasks. Benchmark p95 537.9 microseconds over 1,000 iterations is informational. Reports retain actual parent revision 0220dfa8c49c202503b61d324f11ca88498ab0fa and dirty=true. Detailed gate evidence is in reports/phase-9-validation.md.

Final clean-clone regression uncovered a Phase 8 provenance bug: writing the first report dirtied the worktree, changing the second report despite identical source/seed. The new regression failed before the fix. The evaluator now excludes only its own .json/.md destinations using literal Git pathspecs; unrelated source dirtiness remains visible. The clean-clone repeatability test and existing evaluation tests pass after the fix. No tolerance changed.

No remaining local gate failures. Limitations are documented: synthetic calibration, scripted mutants, no real LLM/hardware evidence, no guarantees for wrong calibration, consistent wrong pixels, planning or physical safety. Commit, annotated v0.1.0 tag, and pushes are deliberately left to the user so the tag can point to the completed Phase 9 commit. No branches or Git history were changed.


## Fix - Cancellation-safe stdio shutdown (2026-12-09)

Reproduced idle stdio shutdown hanging on scanner.Scan with stdin open after a console interrupt. Added TestStdioShutsDownWhileIdle with an io.Pipe that is neither written nor closed before asserting a nil return within one second, plus an in-flight audit barrier test. Both tests failed before the fix. Reading now runs in a separate goroutine that sends copied frames over an unbuffered channel and selects on cancellation. The main loop selects on frames and cancellation, returns nil on shutdown, and never joins the reader. Pending sends are cancelled on any server return; caller-owned blocked input is not closed and can outlive the server until its owner closes it or the process exits.

An accepted request retains context values and its configured processing timeout, finishes dispatch/audit/response writing independently of shutdown cancellation, then the loop stops before dispatching a following frame. EOF, oversize/read-error rejection, and response-write errors retain their existing behavior. The existing pre-cancelled stdio test now requires nil, matching the explicitly requested clean-shutdown contract; other existing assertions and tolerances remain unchanged. Added a copied-scanner-storage regression. Added framing regressions confirming oversized input and read errors retain SCHEMA_VALIDATION_ERROR and a single audit even with a 1 ns request timeout. Updated TESTS.md Phase 7 and README with the lifecycle contract.

Real race-instrumented process tests now pass: console interrupt with stdin open exits 0, 20 stdio pick flows (45 requests/audit records), 100 concurrent HTTP pick flows (207 requests/audit records), active-request HTTP shutdown, CLI demo/schema/evaluation and expected startup failures. No leftover test processes. No branches, commits, tags, or pushes were created.

Validation: final make check exit 0, including gofmt, go vet, golangci-lint (0 issues), staticcheck, full -race tests, coverage enforcement (91.7% overall; every kernel package >=95%), all short fuzz targets, and build. Focused stdio tests also passed 20 consecutive runs under -race. No existing float tolerance or unrelated behavior changed.
