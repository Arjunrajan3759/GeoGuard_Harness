# GeoGuard_Harness

GeoGuard is a deterministic geometry harness for LLM-controlled robots. The LLM supplies semantic intents; tested Go code owns geometry and rejects invalid requests before commands can be produced.

Module: `github.com/Arjunrajan3759/GeoGuard_Harness`.

## Current status

Phase 0 scaffolding only. Geometry, cameras, configuration, backend adapters, dispatcher, and CLI are not implemented. There is no hardware actuation. `go run ./cmd/geoguard demo` becomes available in later phases.

## Development

Requirements: Go >= 1.22, GNU Make, Python 3, golangci-lint v2, and staticcheck. Windows race tests also require a compatible MinGW-w64 compiler on PATH and `CGO_ENABLED=1`. Open a fresh terminal after installing tools.

```powershell
make check
```

This checks formatting, vet, lint, race tests, coverage (90% overall and 95% per kernel package), short fuzz targets when present, and build. `fmt` checks formatting without changing files; run `gofmt -w internal` to format changes.

Only the standard library is used at runtime in Phase 0. YAML, gonum, and rapid are added in their respective implementation phases, not predeclared as unused dependencies. `internal/testutil` is for tests only.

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
