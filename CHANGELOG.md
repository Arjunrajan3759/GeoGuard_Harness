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
