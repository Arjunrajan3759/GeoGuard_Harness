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
`INSUFFICIENT_VIEWS`, `UNKNOWN_CAMERA`, `UNKNOWN_FRAME`, `PIXEL_OUT_OF_BOUNDS`, `NON_FINITE_INPUT`, `ILL_CONDITIONED_RAYS`, `LOW_TRIANGULATION_ANGLE`, `HIGH_REPROJECTION_RESIDUAL`, `NEGATIVE_DEPTH`, `FRAME_MISMATCH`, `NO_TRANSFORM_PATH`, `CONFLICTING_TRANSFORM`, `UNKNOWN_ORIENTATION`, `WORKSPACE_VIOLATION`, `SCHEMA_VALIDATION_ERROR`, `CONFIG_ERROR`, `INTERNAL_ERROR`.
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
