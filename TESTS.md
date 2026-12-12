# TESTS.md — Tests & Pass Criteria Per Phase (Go)

## Global rules
- Command for any phase gate: `go test ./... -race -count=1` plus `gofmt -l .` (empty output), `go vet ./...`, `golangci-lint run`.
- Each phase gate = its tests + all earlier gates.
- Tests are deterministic: seeded RNG only (`rand.New(rand.NewPCG(...))`), `rapid` run with fixed seed in CI (`-rapid.seed`), fuzz corpora committed.
- Float comparison uses `testutil.AlmostEqual` with tolerances from SPECS section 9. Never loosen a tolerance or delete a test to pass.
- Golden vectors live in `testdata/golden/` and are produced by `tools/gen_golden/gen_golden.py` (scipy). Go tests only read them.
- Parity tests may import `gonum`; kernel packages may not.

## Phase 0 — Scaffolding
| Test | Pass criteria |
|---|---|
| Build | `go build ./...` succeeds |
| Error codes | Every code in SPECS section 8 exists as a constant, is unique, and non-empty |
| Error type | `errors.As` extracts `*gerr.Error` through `fmt.Errorf("%w")` wrapping; `Code` preserved |
| Result status | Constructors yield correct `Status`; helper `HasCommand(result)` is false for error and rejected |
| Golden loader | Golden files load and contain >= 1,000 rotation cases and >= 1,000 transform cases |
| Tooling | `make check` exits 0 |

## Phase 1 — Linear Algebra & Rotation Core
| Test | Pass criteria |
|---|---|
| Vec3/Mat3 basics | dot, cross, norm, matmul, transpose, determinant match hand-computed table cases (1e-12) |
| solve3 | 1,000 random well-conditioned systems: `A*x = b` residual < 1e-9; singular matrix returns error |
| Symmetric eigenvalues | 1,000 random symmetric PSD 3x3: eigenvalues match gonum `EigenSym` (1e-9), sorted ascending |
| Normalization | Any nonzero quaternion becomes norm 1 (1e-12); zero or non-finite quaternion returns error |
| Canonical sign | `q` and `-q` yield identical `Rotation`; `W >= 0` always |
| Invalid order | `QuatOrder(0)` and out-of-range values return error from `RotationFromQuat` and `Quat` |
| Order round-trip | 1,000 random: `RotationFromQuat(Quat(o), o)` equals original for both orders |
| Order sensitivity | For a non-symmetric `q`, XYZW and WXYZ parses differ (guards the exact bug) |
| Matrix validity | 1,000 random: `R^T R = I` (1e-9), `det = +1` (1e-9) |
| Scipy parity | All golden quaternion-to-matrix cases match (1e-9) |
| Euler parity | All golden rpy cases match scipy `from_euler("xyz", degrees=True)` matrices (1e-9) |
| Composition | `(A.Mul(B)).Matrix() == A.Matrix() * B.Matrix()` (1e-9) |
| Inverse | `R.Mul(R.Inverse())` is identity (1e-9) |
| Known values | 90 deg about z maps x-axis to y-axis; 180 deg about x maps z to -z |
| From matrix | `RotationFromMatrix(R.Matrix())` equals `R` for 1,000 random including near-180-degree cases |
**Gate:** 0 violations in all property tests.

## Phase 2 — Primitives & Transforms
| Test | Pass criteria |
|---|---|
| Immutability | Exported API offers no way to mutate a `Rotation` or `RigidTransform` (compile-time: fields unexported; test by copying and modifying copies, originals unchanged) |
| Inverse identity | `T.Compose(T.Inverse())` is identity (rot 1e-9, trans 1e-9 m) for 1,000 random T |
| Associativity | `(A∘B)∘C == A∘(B∘C)` (1e-9) for 1,000 random triples |
| Point round-trip | `T.Inverse().ApplyPoint(T.ApplyPoint(p)) == p` (1e-9 m) |
| Matrix parity | 4x4 export of `T.Compose(U)` equals product of 4x4s (1e-9); golden transform cases match |
| Frame mismatch | Wrong-frame compose/apply returns `FRAME_MISMATCH`; message contains both frame names |
| Direction | `ApplyDirection` keeps norm 1 (1e-12) and ignores translation |
**Gate:** 0 violations over all random cases.

## Phase 3 — Frame Graph
| Test | Pass criteria |
|---|---|
| Direct vs inverse | `Get(B,A)` equals `Get(A,B).Inverse()` (1e-9) |
| Chain | On random trees (depth up to 8), result equals manual composition of edges (1e-9) |
| Any-to-any | For all pairs in a random 10-frame tree, point round-trip A→B→A within 1e-9 m |
| Same frame | Returns identity |
| Unknown frame | `UNKNOWN_FRAME` naming the frame |
| Disconnected | `NO_TRANSFORM_PATH` |
| Conflict | Same pair with different transform returns `CONFLICTING_TRANSFORM`; identical re-registration is a no-op |
| Cycle consistency | Consistent cycle accepted; inconsistent cycle (> 1e-6 m or > 1e-6 rad) rejected |
| Cache | After new registration, results reflect the change |
| Determinism | `Frames()` is sorted; repeated runs give identical results |
| Concurrency | 32 goroutines reading while 1 registers: no data race (`-race`), no panic |
**Gate:** 0 violations; path found for 100% of connected pairs; race detector clean.

## Phase 4 — Camera & Config
| Test | Pass criteria |
|---|---|
| Ray norm | Pixel→ray has norm 1; principal point maps to `(0,0,1)` |
| Projection round-trip | `Project(ray at depth d)` returns `(u,v)` within 1e-6 px for 1,000 random |
| Bounds | Out-of-image, NaN, Inf pixels return `PIXEL_OUT_OF_BOUNDS` / `NON_FINITE_INPUT` |
| LookAt | Target lies on camera +z axis; depth > 0; rotation proper (det +1); degenerate up vector (parallel to view) returns error |
| Demo visibility | In `demo.yaml`, workspace center projects inside every demo camera image with positive depth |
| Config valid | Demo config loads; builds a graph where all frames connect to `robot_base` |
| Config strictness | Quaternion without `order`, unknown key, missing intrinsics, negative focal length, or duplicate camera id each return `CONFIG_ERROR` with the field path |
| Config fuzz (short) | `go test -fuzz=FuzzLoadConfig -fuzztime=20s`: no panics |
**Gate:** all pass; demo config validated.

## Phase 5 — Triangulation & Gates
| Test | Pass criteria |
|---|---|
| Noise-free recovery | 500 random scenes (2–4 cameras): error < 1e-6 m |
| Workspace coverage | Points sampled across the full workspace recover within the same tolerance |
| Noise degradation | With 0.5 px Gaussian noise (seeded), median error reported; for baselines >= 0.3 m median < 5 mm; error decreases as cameras increase (3 cams median < 2 cams median) |
| Bad match | 60 px perturbation in one view: residual gate fires in >= 95% of 500 trials |
| Near-parallel | Rays below `min_triangulation_angle_deg` trigger `LOW_TRIANGULATION_ANGLE` or `ILL_CONDITIONED_RAYS` |
| Behind camera | Crafted negative-depth case triggers `NEGATIVE_DEPTH` |
| No false rejects | On noise-free valid scenes: 0% gate rejections |
| Permutation | Observation order does not change result (1e-9) |
| Gonum parity | Normal-matrix solve and condition number agree with gonum (1e-8 relative) |
**Gate:** noise-free error < 1e-6 m, bad-match catch >= 95%, false-reject rate = 0%.

## Phase 6 — Safety, Presets, Backend
| Test | Pass criteria |
|---|---|
| Workspace edges | Points exactly on bounds pass; 1e-6 m outside rejected, per axis, with axis named |
| Table guard | `z < z_min` rejected; `z_offset_m` is applied before the check |
| Preset axes | `top_down_grasp` tool +z points along base −z (1e-9); `side_grasp_front` matches documented axis |
| Yaw adjust | Yaw about base +z by θ rotates gripper heading by θ and leaves the tool axis unchanged for top-down |
| Order export | WXYZ and XYZW outputs are permutations of each other; `quaternion_order` field matches the order used |
| Opposite-parser mock | Decoding XYZW output with a WXYZ parser yields a different orientation (detected); correct parser recovers original (1e-6) |
| Rounding | Rounding applies only in `backend`; kernel results unrounded (test with value that differs at 7th decimal) |
| Unknown preset | `UNKNOWN_ORIENTATION` listing valid names |
**Gate:** 100% of out-of-bounds cases rejected; order round-trip exact.

## Phase 7 — Tool Layer & Server
| Test | Pass criteria |
|---|---|
| Strict decoding | Unknown fields, trailing data, wrong types, missing fields, < 2 observations, > 16 observations, payload > 64 KiB, NaN/Inf each yield `SCHEMA_VALIDATION_ERROR` or the specific code; never a panic |
| No actuation on failure | Over 1,000 fuzzed calls, **0** results with status != ok have a non-nil `BackendCommand` (hard 100%); JSON output has no `backend_command` key |
| Frame auto-resolve | Same physical point given in `head_cam` vs `robot_base` yields the same command (1e-6 m) |
| Actionable errors | Every error message contains the offending value and a "try" hint (regex check) |
| Capabilities | `ListCapabilities` lists exactly the configured cameras, frames, presets, bounds, thresholds |
| Schemas | Emitted JSON Schemas are valid JSON and every valid sample request validates against them |
| Panic safety | A deliberately panicking injected tool yields `INTERNAL_ERROR`; process survives |
| Context | Cancelled context returns promptly with an error result |
| Audit log | Each call writes exactly one valid JSON line with tool, status, error_type, duration_ms |
| Scripted agent e2e | Scripted LLM completes pick on 20 scenes via dispatcher only; final position error < 2 mm (noise-free) |
| Self-correction | Scripted agent receives a residual error, fixes the pixel, then succeeds |
| Server | `serve` over stdio and HTTP returns identical results to the in-process API; body limit and timeout enforced (`httptest`) |
| Stdio idle shutdown | `TestStdioShutsDownWhileIdle`: an unwritten, open `io.Pipe` is actively being read; cancellation returns nil within 1 s without waiting for or closing input |
| Stdio in-flight shutdown | An accepted request completes, emits exactly one response and matching audit before shutdown returns nil; a following request is not dispatched; per-request timeout still applies |
| Stdio framing | Reader copies scanner storage onto an unbuffered channel; EOF remains clean and oversized frames retain their structured rejection |
| Fuzz (short) | `go test -fuzz=FuzzDispatch -fuzztime=30s`: no panics, no actuation-on-failure |
**Gate:** 0 panics escape the dispatcher; 0 actuation-on-failure.

## Phase 8 — Simulation & A/B Eval
| Test | Pass criteria |
|---|---|
| Determinism | Same seed produces byte-identical report JSON across two runs |
| Mutant sanity | Each baseline mutant (reversed transform, swapped quat order, wrong frame, deg/rad) is measurably wrong (> 1 cm or > 5 deg) on >= 90% of tasks, proving the benchmark detects the bug |
| GeoGuard arm | Convention error rate = 0% over all tasks |
| Bad grounding | Caught rate >= 95% for 60 px perturbations |
| Report contents | N >= 50 tasks; per-arm convention error rate; position error mean/median/p95 (mm); caught rate; seed; git commit |
| Honesty | Report contains a limitations section stating that results come from scripted mutants unless a real LLM arm was run |
| Benchmark | `go test -bench=.` runs; triangulate + command p95 latency recorded (informational) |
**Gate:** report produced by `geoguard eval --tasks 50 --seed 0`; GeoGuard convention error = 0%.

## Phase 9 — Hardening & Release
| Test | Pass criteria |
|---|---|
| Property expansion | >= 1,000 `rapid` cases per invariant, 0 failures |
| Fuzz | Decoder, config loader, dispatcher: 60 s each locally, 0 crashes; corpora committed |
| Coverage | `go test -cover`: >= 90% overall; kernel packages >= 95% |
| Race | Entire suite passes with `-race` |
| Static | `go vet`, `staticcheck`/`golangci-lint`, `gofmt` clean |
| Import graph | `go list -deps` test proves kernel packages import only stdlib and each other |
| Quick-start | `go run ./cmd/geoguard demo` from a clean clone prints a valid backend command |
| Regression | All Phase 0–8 gates still pass |
**Gate (project done):** every gate above green; results recorded in `CHANGELOG.md`.

## Phase 10 - Release hygiene
Gate: TestReleaseHygiene verifies MIT holder/year, limitations and security text and parses the two-OS/two-Go CI matrix. Source placeholder scan is empty; go build and portable quick-start smoke pass; make check under -race passes. Hosted CI is not claimed.

## Phase 11 - Lens distortion
Require zero-distortion Ray/Project bit parity, 1000 seeded realistic Project/Undistort round trips <=1e-6 px and OpenCV golden parity <=1e-6 px. Distorted noise-free triangulation error <1e-6 m. Reject nonfinite/extreme coefficients and non-convergent inverse with typed errors, never NaN. Config field paths and config fuzz remain strict; all earlier gates pass under race.

## Phase 12 - Dynamic per-capture extrinsics
Twenty seeded moving-camera poses recover independent truth <1e-6 m using snapshots; fixed extrinsics produce >1 cm error. UNKNOWN_CAPTURE, STALE_CAPTURE and CAPTURE_CAMERA_MISMATCH never carry commands. Registration is absent from schemas/capabilities and rejected by normal dispatch. capture_id is optional, nonempty string-only. Audit includes capture ID and snapshot age. Verify bounded oldest eviction, clock injection, immutable duplicate semantics and concurrent register/read under race. All previous parity/e2e/fuzz and make check pass.

## Phase 13 - Real LLM infrastructure (fake only)
httptest fake provider must exercise baseline and tools arms, normal/bad observations, 50-task scoring and transcript replay with byte-identical JSON. Grep a fake credential across transcript, audit, reports and errors including hostile echoes. Verify turn/token/cost preflight caps, malformed/oversized/error responses, missing configuration and no commands on model/tool failures. Default eval never instantiates the HTTP adapter; make check contacts no external model service (fake loopback HTTP tests only). Real-model runs remain user-only. All earlier race, coverage, fuzz and static gates pass.

## Phase 14 - Tool usability for LLM clients
Table tests require unknown fields to name the offending field and allowed tool/object fields; missing/wrong-type fields name the expected type. UNKNOWN_FRAME/CAMERA list configured names deterministically. Error messages stay <=512 bytes, omit body/scalar-value previews and redact oversized/control/credential-like names. All schema nodes have descriptions, including units/optional output-frame guidance; exported function descriptions share the tool catalog. Only objects emit additionalProperties:false. Every earlier valid sample still validates, all invalid/type/limit cases and unchanged fuzz targets still reject without commands. A synthetic replay fixture changes diagnostic text only, keeps status/code/outcomes fixed and yields byte-identical report JSON. Recorded transcripts are never rewritten.

## Phase 15 - Portability and release engineering
| Test | Pass criterion |
|---|---|
| Embedded assets | Config loads and is byte-identical to configs/demo.yaml; caller mutation cannot alter embedded data |
| Version | Stable line under stamped/unset/build-info/devel cases; version and --version aliases; reject trailing args |
| Standalone | demo and serve capabilities succeed from an empty temp cwd; scripted eval succeeds without Git and discloses build provenance |
| Setup checks | config validate requires an explicit readable valid config; schema export matches existing schemas behavior |
| Release builds | make release-check builds windows/linux/darwin x amd64/arm64 with CGO_ENABLED=0 and -trimpath |
| CI/release | actionlint; GoReleaser v2 check and nonpublishing snapshot; all previous tests/coverage/fuzz gates and make check on Linux and Windows before release |
| Native/container smoke | Built version/demo/stdio/schema pass on Ubuntu/Windows/macOS; scratch non-root image version/demo/stdio/schema pass on Ubuntu, no image push |
| Packaging/docs | ZIP Windows/tar.gz others contain binary/license/readme/demo config; SHA256 and SPDX SBOMs; install/release commands, localhost Docker binding and immutable-tag withdrawal policy |
No gate/tolerance is weakened. Unavailable local runtimes must be disclosed; hosted execution is not claimed without a run.

## Phase 16 - MCP server
| Test | Pass criterion |
|---|---|
| Protocol | initialize/initialized/ping/tools/list/tools/call; -32700 parse, -32600 object/batch/size, -32601 method, -32602 params; no notification responses |
| Negotiation | Every supported version echoed, unknown version gets newest; tools-only capability and existing build version |
| Exposure | Exactly three semantic tools, shared descriptions/schemas, titles and computation annotations; all other names fail |
| Results | Single JSON text block equals structuredContent; status error/rejected sets isError and never includes backend_command |
| Session/parity | Scripted initialize -> initialized -> list -> three calls -> ping -> EOF; same result bytes as serve-stdio/in-process |
| Operation | LF/CRLF, full 64 KiB boundary, oversized structured failure, malformed-line recovery, clean EOF, active idle reader cancellation and completed/audited in-flight call |
| Hardening | FuzzMCPLine has no panic/garbage/command on failure; race clean; binary-smoke on Ubuntu/Windows/macOS runs tools/smoke.py MCP round trip with Bash |

## Phase 17 - Provider adapters and examples
| Test | Pass criterion |
|---|---|
| Schemas | json-schema default unchanged; openai/openai-responses/anthropic/mcp deterministic LF exports match testdata/schemas goldens; --tool filters and unknown formats/names fail |
| Contract | All formats derive existing definitions; no strict-mode semantic rewrite or new optional/null rules |
| Examples | go build ./examples/... in CI; standard library only, no eval imports/SDKs/subprocess; configurable model/base/key |
| Fake providers | Each example exercises round trip, rejection/correction, turn/token caps, malformed/HTTP errors and credential absence; only dispatcher output may supply commands |
| Documentation | MCP/provider/model-guide, PowerShell/Bash recipes, tested-vs-documented status, unchanged safety/calibration/synthetic-only limitations |
| Verification | go build ./..., Windows/Linux make check with race and unchanged 90%/95% coverage, actionlint; disclose unavailable hosted/macOS/real-client/provider checks |
