# SPECS.md — GeoGuard Specification (Go)

## 1. Problem
LLM agents that write raw geometry code reverse frame transforms and mix quaternion orders (XYZW vs WXYZ). Errors are silent: values stay valid, the arm moves wrongly. The source video reports 47.3%–81.8% affected calculations for earlier model cohorts (unverified; treat as "major failure mode").

## 2. Goal
A deterministic Go geometry kernel plus a tool layer so the LLM only emits **semantic intents** (camera ids, pixel coordinates, frame names, presets, offsets in meters/degrees) and receives **verified results or structured errors**.

## 3. Non-goals
- Not a perception system (pixels come from the LLM or a detector).
- Not a motion planner or IK solver.
- Not a calibration tool (it consumes calibration).
- Cannot detect wrong calibration or a consistent-but-wrong pixel pick. It reduces convention bugs; it does not eliminate all errors.

## 4. Technology decisions
| Item | Decision |
|---|---|
| Language | Go >= 1.22 |
| Kernel deps | Standard library only |
| Vectors/matrices | Custom `Vec3` (`[3]float64`), `Mat3` (`[3][3]float64`); no gonum in kernel |
| Config | YAML via `gopkg.in/yaml.v3` |
| Tool interface | In-process Go API, plus optional JSON over stdio and HTTP via `cmd/geoguard serve` |
| Test-only deps | `gonum` (parity), `rapid` (property tests), native Go fuzzing |
| Golden vectors | Generated once by Python/scipy script, committed under `testdata/golden/` |
| Concurrency | Kernel values immutable; `FrameGraph` guarded by `sync.RWMutex` |

## 5. Conventions (authoritative)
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

## 6. Core Go types (sketch; exact names may be refined in Phase 1–4, semantics may not)
```go
type FrameID string
type QuatOrder int // QuatInvalid=0, WXYZ, XYZW
type Vec3 [3]float64
type Mat3 [3][3]float64

type Rotation struct{ w, x, y, z float64 } // unexported, validated, canonical
func NewRotation(w, x, y, z float64) (Rotation, error)
func RotationFromQuat(q [4]float64, o QuatOrder) (Rotation, error)
func RotationFromEulerDeg(rollDeg, pitchDeg, yawDeg float64) (Rotation, error)
func (r Rotation) Quat(o QuatOrder) ([4]float64, error)
func (r Rotation) Matrix() Mat3
func (r Rotation) Inverse() Rotation
func (r Rotation) Mul(o Rotation) Rotation // r then o semantics documented: r*o
func (r Rotation) Rotate(v Vec3) Vec3

type Point struct{ XM, YM, ZM float64; Frame FrameID }
type Direction struct{ V Vec3; Frame FrameID } // always unit
type Pose struct{ Position Point; Rotation Rotation }

type RigidTransform struct{ /* target, source, t Vec3, rot Rotation (unexported) */ }
func NewRigidTransform(target, source FrameID, t Vec3, r Rotation) RigidTransform
func (t RigidTransform) Inverse() RigidTransform
func (t RigidTransform) Compose(other RigidTransform) (RigidTransform, error)
func (t RigidTransform) ApplyPoint(p Point) (Point, error)
func (t RigidTransform) ApplyDirection(d Direction) (Direction, error)
```

## 7. Tool API (the ONLY surface the LLM sees)
### `triangulate_object`
Input JSON: `{"observations":[{"camera_id":"head_cam","u_px":320,"v_px":240}, ...], "output_frame":"robot_base"}` (>= 2 observations; `output_frame` optional).
Ok output: `{"status":"ok","point":{"x_m":..,"y_m":..,"z_m":..,"frame_id":".."},"max_residual_m":..,"min_triangulation_angle_deg":..,"depths_m":{"head_cam":..}}`.
Error output: `{"status":"error","error_type":"..","message":"..","details":{..}}`.

### `build_move_command`
Input: `{"target_point":{"x_m":..,"y_m":..,"z_m":..,"frame_id":".."},"orientation_preset":"top_down_grasp","z_offset_m":0.05,"yaw_adjust_deg":0}`.
Ok output: `{"status":"ok","backend_command":{"frame_id":"robot_base","position_m":[x,y,z],"quaternion":[..4..],"quaternion_order":"WXYZ"}}`.
Rejected/error: `status` is `"rejected"` or `"error"`; the `backend_command` key is **absent**.

### `list_capabilities` (read-only)
Returns camera ids, frame ids, presets, workspace bounds, thresholds, and the JSON schemas of all tools.

Decoding rules: strict JSON (`DisallowUnknownFields`), reject NaN/Inf (including via string tricks), reject trailing data, max payload 64 KiB, max 16 observations.

## 8. Error taxonomy (stable codes)
`LLM_CONFIGURATION_ERROR`, `LLM_BUDGET_EXCEEDED`, `LLM_PROTOCOL_ERROR`, `LLM_TRANSPORT_ERROR`, `UNKNOWN_CAPTURE`, `STALE_CAPTURE`, `CAPTURE_CAMERA_MISMATCH`, `DISTORTION_NON_CONVERGENCE`, `INSUFFICIENT_VIEWS`, `UNKNOWN_CAMERA`, `UNKNOWN_FRAME`, `PIXEL_OUT_OF_BOUNDS`, `NON_FINITE_INPUT`, `ILL_CONDITIONED_RAYS`, `LOW_TRIANGULATION_ANGLE`, `HIGH_REPROJECTION_RESIDUAL`, `NEGATIVE_DEPTH`, `FRAME_MISMATCH`, `NO_TRANSFORM_PATH`, `CONFLICTING_TRANSFORM`, `UNKNOWN_ORIENTATION`, `WORKSPACE_VIOLATION`, `SCHEMA_VALIDATION_ERROR`, `CONFIG_ERROR`, `INTERNAL_ERROR`.
Every message states what was wrong AND what the LLM should try next.

## 9. Default thresholds (all configurable)
| Parameter | Default |
|---|---|
| `max_triangulation_residual_m` | 0.015 |
| `min_triangulation_angle_deg` | 5.0 |
| `max_condition_number` | 1e4 |
| Workspace x | [0.15, 0.85] m |
| Workspace y | [-0.50, 0.50] m |
| Workspace z | [0.02, 0.80] m |
| Rotation orthogonality tol | 1e-9 (matrix), 1e-6 (debug invariant check) |
| Position round-trip tol | 1e-9 m (noise-free) |

## 10. Orientation presets
`top_down_grasp` = roll 180 deg (tool +z points along base -z). `side_grasp_front` = roll 90 deg. Final orientation = `Rz(yaw_adjust) * preset` (yaw about base +z). Presets are config data; each is tested against its documented tool-axis direction.

## 11. Backend adapter
`backend.quaternion_order` is configuration (`WXYZ` or `XYZW`) applied only by `internal/backend` as the final step. Output is rounded there (position 4 dp, quaternion 6 dp). The command always echoes the order used.

## 12. Configuration (YAML)
Sections: `frames` (extrinsics as translation + quaternion **with explicit `order`**), `cameras` (intrinsics), `workspace`, `thresholds`, `presets`, `backend`. Loader uses strict decoding (`KnownFields(true)`), validates every field, and returns `CONFIG_ERROR` with the field path on failure. A quaternion without `order` is an error.

## 13. Audit log
One JSON line per tool call (`log/slog` JSON handler or direct JSONL writer): timestamp, tool, input (truncated if large), status, error_type, gate outcomes, duration_ms. No secrets involved.

## 14. Success metrics (only from real runs)
1. Property tests: 0 violations over >= 1,000 random cases per invariant.
2. Noise-free triangulation error < 1e-6 m; with 0.5 px Gaussian noise, median error reported in mm.
3. Bad-grounding (60 px perturbation) catch rate reported.
4. A/B ablation over >= 50 tasks: convention error rate, position error (mm), caught rate, baseline vs GeoGuard.
5. Zero `BackendCommand` for any errored or rejected call (hard 100%).
6. Tool call latency p95 < 1 ms for triangulate + command on a laptop (benchmark reported, not a correctness gate).

## 15. Release hygiene
MIT license, copyright 2026 Arjun K Rajan. Module github.com/Arjunrajan3759/GeoGuard_Harness. HTTP is unauthenticated and localhost-only by deployment policy; stdio is preferred. Phase 10 introduces no error codes.

## 16. Brown-Conrady lens model
Optional cameras[].distortion has dimensionless k1,k2,k3 (absolute value <=1) and p1,p2 (<=0.1); omitted coefficients default to zero. Invalid or nonfinite coefficients yield field-path CONFIG_ERROR at YAML boundary. Raw pixels undergo strict bounds checks. Forward radial/tangential projection and at most 30 Newton steps invert normalized coordinates to 1e-9 px residual; singular/folded/non-convergent inverses return DISTORTION_NON_CONVERGENCE. Zero models use the original arithmetic exactly. This is not fisheye/rolling-shutter correction.

## 17. Host-owned capture snapshots
internal/captures.New(capacity,maxAge,clock) creates a bounded snapshot registry. Register(captureID,cameraID,tBaseFromCam,capturedAt,validFor) is Go-only; no registration tool/admin endpoint is exposed. Transforms target robot_base and must match the calibrated optical source frame at use. Optional nonempty capture_id overrides only that observation extrinsic; absent IDs retain static behavior. Expiry is age >= min(validFor,maxAge); negative ages are stale. Oldest captured timestamp is evicted, lexicographic ID breaks ties. Evicted IDs become unknown; retained expired IDs return STALE_CAPTURE. Conflicting ID reuse is rejected. Snapshot IDs/camera IDs/age_ms used are audited; no raw transform input is added to schemas.

## 18. Opt-in model evaluation protocol
Only eval --arm llm enables the configurable Chat Completions HTTP adapter. GEOGUARD_LLM_BASE_URL, GEOGUARD_LLM_MODEL, GEOGUARD_LLM_API_KEY and explicit input/output USD-per-million rates are required. No SDK/runtime dependency is added. Baseline receives synthetic calibration text and emits explicit base-frame position and quaternion order without executing code; tools arm uses the unchanged strict dispatcher. Both score identical seeded normal/bad tasks. Turn, conservatively reserved token and configured-price cost caps stop further requests; these are not provider billing guarantees. Unsuccessful/malformed outcomes are counted separately from convention mistakes, never correct completions. Transcripts contain redacted exchanges and typed outcomes, never auth headers; offline replay re-scores outcomes with original seed/date/provenance. Error classifications are heuristic matches to scripted mutants and units scaling, not proof of causal model mistakes.

A provider reporting prompt/output usage above the conservative per-request reservation trips a session-wide budget fuse: later trials fail without more HTTP calls. Provider billing outside reported usage remains outside this guarantee. Capture snapshots do not update the static frame graph; use robot_base output for moving-camera observations.

## 19. Tool usability and diagnostic requirements
Tool descriptions explain purpose, use and call order: list_capabilities -> triangulate_object -> build_move_command. Every schema field describes its units/identifier meaning. output_frame is optional: omit unless needed, default robot_base, choose valid names from list_capabilities. Objects remain closed; leaf/array schemas omit the inapplicable additionalProperties keyword. No request previously accepted is rejected by this metadata revision.

Unknown-field SCHEMA_VALIDATION_ERROR names the field and allowed fields (sorted). Missing/wrong-type diagnostics name the field and expected type. UNKNOWN_FRAME/CAMERA give sorted configured names and a try hint. Replies omit request bodies and wrong-type scalar values; messages are bounded to 512 bytes. Short ordinary identifiers remain visible; oversized/control/credential-prefixed names are marked instead of echoed. Long configured sets are bounded with an explicit list_capabilities hint for the full set. Secret values must not be embedded in diagnostic text. Codes, statuses, limits, strict rejection and no-command-on-failure semantics do not change. Replay scoring consumes recorded typed outcomes, never prose from tool diagnostics.

## 20. Distribution (Phase 15)
Release binaries target Windows, Linux and macOS on amd64/arm64 with CGO_ENABLED=0, no source checkout or Go required. Embed a byte-verified DEMO ONLY calibration; demo/serve use it unless --config explicitly overrides. Scripted eval defaults to 50 tasks/seed 0 and procedurally generated synthetic scenes. All file paths use cwd/explicit flags. Git remains optional outside checkouts: reports identify build:COMMIT or build:unknown and disclose unavailable worktree provenance; dirty=false then makes no cleanliness claim. Checkout provenance retains exact own-output exclusions and unrelated dirt detection.

version/--version emit a stable single line containing SemVer, commit, date, Go version and OS/architecture. Linker stamps override runtime/debug build info; unavailable values are explicit (v0.0.0-dev/unknown). Build-info vcs.time means commit time. config validate --config FILE runs strict calibration validation; schema export aliases schemas. Default serving remains stdio, audit stderr, no actuation. Real calibration must be explicit. Distribution code remains outside the kernel; kernel imports/invariants do not change.

Release artifacts include binary, LICENSE, README.md and configs/demo.yaml, with SHA256 checksums and locally generated SPDX SBOMs. Releases are tag-triggered after full reusable CI, permission-scoped to the publishing job; no extra secrets/services or container registry publication. Containers use scratch, a numeric non-root user and localhost-only host port publishing; the in-container HTTP listener may bind 0.0.0.0. macOS notarization/Windows signing are not supplied.

## 21. MCP boundary (Phase 16)
geoguard mcp exposes only list_capabilities, triangulate_object and build_move_command via stdio JSON-RPC 2.0. Baseline revision 2025-06-18; one immutable newest-first supported-version list also includes 2025-03-26 and 2024-11-05. Echo supported requests, otherwise select newest. Tools-only capabilities, listChanged=false and CLI build version; no HTTP MCP/admin/registration. Tools list reuses exact schemas/descriptions and adds titles/computation-only annotations. DispatchEnvelope supplies both structuredContent and serialized JSON text; failures/rejections set isError and omit backend_command. Protocol errors use JSON-RPC codes; tool validation errors remain tool results. No actuation occurs.

Complete lines are limited to 64 KiB excluding LF/CRLF. Batches are rejected. Oversized/failed framing receives one structured error then ends the stream; bounded malformed JSON can recover on the next line. Notifications receive no response or tool execution. Config/audit/timeout defaults match serve, stdout contains only protocol JSON. EOF/cancellation is graceful even on idle stdin; accepted requests finish and audit under an independent timeout. Caller owns blocked input; cancellation does not join the reader goroutine.

## 22. Provider boundary (Phase 17)
schema export defaults remain historical json-schema/function tools. Formats openai, openai-responses, anthropic and mcp plus optional --tool derive the same schema catalog with deterministic sorted LF output and reviewed goldens. No --strict: optional omitted fields are not nullable/required; Responses tools explicitly set strict:false to avoid implicit normalization. No kernel/schema semantics change.

Examples use stdlib HTTP, typed messages and in-process DispatchEnvelope, never eval/subprocess code. Host supplies model/base URL/key (local compatible keys optional), real calibration and measured observations. DEMO ONLY defaults remain labeled. Turn/output/total conservative token reservations bound requests; no retries/redirects, bounded response bodies. Only dispatcher output is eligible for a command; errors return to the model for correction, and provider prose cannot produce success. No real provider/client validation or safety guarantee is inferred from fake-server tests.
