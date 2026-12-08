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
