# GeoGuard_Harness

GeoGuard is a deterministic geometry harness for LLM-controlled robots. The LLM supplies semantic intents; tested Go code owns geometry and rejects invalid requests before commands can be produced.

Module: `github.com/Arjunrajan3759/GeoGuard_Harness`.

## Current status

Phases 0 and 1 are implemented: scaffolding, errors, and the linear algebra and rotation core. Frame-tagged primitives, transforms, cameras, configuration, backend adapters, dispatcher, and CLI are not implemented. There is no hardware actuation. `go run ./cmd/geoguard demo` becomes available in later phases.

## Development

Requirements: Go >= 1.22, GNU Make, Python 3, golangci-lint v2, and staticcheck. Windows race tests also require a compatible MinGW-w64 compiler on PATH and `CGO_ENABLED=1`. Open a fresh terminal after installing tools.

```powershell
make check
```

This checks formatting, vet, lint, race tests, coverage (90% overall and 95% per kernel package), short fuzz targets when present, and build. `fmt` checks formatting without changing files; run `gofmt -w internal` to format changes.

Only the standard library is used by the runtime kernel. Gonum v0.15.1 is a test-only dependency for independent Phase 1 parity checks (compatible with Go 1.22). YAML and rapid will be added when their implementation phases use them. `internal/testutil` is for tests only.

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


Kernel frame-tagged values will use private fields and validated constructors. The error type lives in `internal/gerr`. These choices and the actual repository module path take precedence over conflicting sketches in the planning documents.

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

`internal/tools.Result[C]` is a minimal typed container with private fields. Failed and rejected constructors cannot receive a command; its zero value fails closed. The generic command slot avoids importing a future backend into the kernel. Typed backend integration and tool JSON serialization belong to Phases 6 and 7. No command builder or dispatcher exists yet.

See [PHASES.md](PHASES.md), [TESTS.md](TESTS.md), [ARCH.md](ARCH.md), and [SPECS.md](SPECS.md) for the full plan. This harness is not perception, calibration, motion planning, or IK, and cannot detect every consistent-but-wrong observation or calibration.

## Phase 1 algebra and rotations

`internal/geom` provides value-based `Vec3` and `Mat3`, partial-pivot linear solves, closed-form symmetric eigenvalues, and immutable canonical rotations. Vectors and matrices are untagged algebra building blocks; frame-tagged primitives arrive in Phase 2. Raw arithmetic follows IEEE 754; normalization, solve, eigenvalue, and rotation import boundaries reject invalid inputs with typed errors.

`RotationFromQuat` and `Quat` always require an explicit typed order, `geom.WXYZ` or `geom.XYZW`; zero and unknown orders fail. Internal storage is WXYZ with nonnegative W. At exact W=0 the first nonzero vector component is positive, resolving the 180-degree double cover. Signed zeros are canonicalized. A zero-value `Rotation` deliberately denotes identity; an explicitly supplied zero quaternion is rejected.

`a.Mul(b)` means matrix product A*B: b acts first on column vectors. Euler import is boundary roll/pitch/yaw in degrees with Rz*Ry*Rx; `AngleTo` returns radians. Rotation imports validate inputs, while group operations preserve the invariant without rechecking SO(3) matrices in release hot paths.

For a full race-tested debug run with extra internal rotation matrix invariants:

```powershell
$env:CGO_ENABLED = "1"
go test -tags debug ./... -race -count=1
```

Phase 1 tests compare all 1,000 scipy rotation fixtures, 1,000 seeded rotation property cases, 1,000 well-conditioned solves, and 1,000 PSD eigenvalue cases with independent gonum results. A further 1,000 seeded bases test repeated and closely spaced eigenvalues in four spectra per basis. The eigensolver refines its isolated cubic root through an algebraic 2x2 projection to retain accuracy near repeated eigenvalues; it uses no iterative solver or external runtime library.
