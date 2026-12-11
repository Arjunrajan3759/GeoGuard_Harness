# Changelog

Earlier entries: [Phases 0-6](docs/CHANGELOG-0-6.md).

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

## Phase 10 - Release hygiene (2026-12-09)
Added MIT license for Arjun K Rajan, resolved the remaining module documentation placeholder, portable shell examples, security and detailed limitations. CI covers Windows/Linux and Go 1.22/stable; lint/fuzz-short remain Linux-only. No hosted result claimed. Release hygiene test failed before implementation.

Phase 10 validation: make check exit 0 (91.6% overall, kernel thresholds enforced), actionlint passes, literal grep scan empty, PowerShell and Git bash examples verified locally. No hosted CI run claimed. Archived older documentation into files below 300 lines.

## Phase 11 - Lens distortion (2026-12-09)
Added immutable Brown-Conrady calibration, bounded Newton inverse with typed DISTORTION_NON_CONVERGENCE, raw-pixel bounds and strict field-path YAML validation. Omitted models retain original arithmetic bit-for-bit. Ray formation undistorts automatically. Added 1000 seeded round trips and 1000 manually generated OpenCV 5.1.0 vectors, distorted triangulation, adversarial coefficients and inverse fuzzing. OpenCV is generator-only; runtime kernel remains stdlib-only. No earlier tolerance changed.

Phase 11 validation: make check exit 0, 91.8% overall, all kernel thresholds met; post-guard camera/config race tests also pass. New Undistort fuzz smoke, config fuzz, OpenCV parity and all older gates pass.

## Phase 12 - Dynamic captures (2026-12-09)
Added host-only bounded capture.Registry with injected Clock, age expiry, deterministic eviction, immutable duplicate semantics and RWMutex concurrency. Optional observation capture_id chooses a camera-bound snapshot; static New/observations remain unchanged. Capture provenance is audited separately; registration is not available through the tool dispatcher, schemas, capabilities or HTTP. Added three stable capture error codes and strict selector tests. Twenty moving poses recover <1e-6 m while the static ablation is >1 cm wrong. Added expiry/mismatch/unknown fail-closed, concurrency, registration-boundary and registry fuzz tests; updated limitations and host integration docs.

Phase 12 validation: make check exit 0 (92.2% overall, all kernel coverage thresholds met); registry/dispatcher fuzz smoke and every earlier gate pass under race. No network/admin registration surface was introduced.

## Phase 13 - Opt-in LLM infrastructure (2026-12-09)

Added eval.Agent, typed outcomes and shared-task scoring with explicit failure counts and heuristic convention classes reusing scripted mutants. Added stdlib-only configurable Chat Completions baseline/tools adapters, turn/token/cost reservations, private redacted JSONL exchange/outcome transcripts and no-network recorded-outcome replay. API keys have no exported config field, auth headers are never recorded and provider errors/echoes are sanitized. CLI requires --arm llm and environment configuration; default scripted eval never instantiates a provider client. Fake-server 50-task end-to-end, caps, malformed/error outputs, key grep, CLI opt-in/default isolation and byte-identical replay tests pass. Added model-output/redaction fuzz targets. No real model or key was used, and no hosted CI result is claimed.

Phase 13 validation: initial make check exit 0 with fake-only network fixtures; post-check provider-usage fuse and heuristic-class regression tests pass, lint is clean. Final combined checks and per-package coverage are recorded separately below. Auth headers/secret values are never written to artifacts.

Final Phases 10-13 validation: make check exit 0 on the completed source, including -race, coverage enforcement, all new/earlier short fuzz targets, gofmt/vet/golangci-lint/staticcheck and build. Overall statement coverage 91.3%; all kernel packages >=95%. Full Go 1.22.12 race suite also passes. actionlint and literal recursive placeholder grep pass. Complete per-package coverage and gate evidence: reports/phases-10-13-validation.md. No real-model run or hosted CI run was performed; no gate/tolerance was weakened. All changes remain uncommitted on main.

## Phase 14 - Tool usability (2026-12-11)
Added tests first for actionable field/type/name diagnostics, description completeness/object-only closure metadata, credential/value omission and command suppression. Observed the failures against the old behavior. Added shared specific tool descriptions with call order, field descriptions/units and optional output-frame guidance; CLI and LLM exports use the same catalog. Kept bool closure in the validator while omitting additionalProperties from non-object schema JSON. Strict decoding, bounds, observation/payload limits and every previous valid sample are retained.

Unknown fields list allowed fields; missing/wrong types state expected types; unknown frames/cameras list sorted configured names. Removed reply input previews, wrong-type scalar echoes and unbounded identifier text; replies are bounded and keep try hints. Geometry/kernel code, error codes/statuses and scoring logic are unchanged. A new synthetic replay fixture varies message wording only with identical status/code/outcomes and verifies report JSON parity. No recorded transcript was edited and no real model call was made.

Phase 14 validation: final make check exit 0, including full -race tests, gofmt/vet/golangci-lint/staticcheck, coverage enforcement (91.2% overall; all kernel packages >=95%), unchanged fuzz targets and build. Existing local-model transcript SHA256 remains unchanged; replay regenerated its recorded report byte-for-byte without a provider call. Source files remain below 300 lines. No tests/tolerances were weakened, kernel/scoring logic was not modified, and all changes are uncommitted on main.

## Fix - Portable LF checkouts and readers (2026-12-11)

Audit found LF policy and binary exclusions already present in HEAD, but 42 tracked working files still had CRLF. Go source blobs were already LF. The initial renormalization had no EOL-only index differences; after refreshing stale working files, a second pass removed historical CRCRLF endings from two benchmark text artifacts, preserving their metrics/content. Re-materialized working text as LF and preserved binary rules; tracked inventory contains no binary payloads. Formatting now compares exact gofmt bytes with on-disk bytes; regression tests reject CRLF/spacing without rewriting. Golden generators explicitly write UTF-8 LF on Windows. Added boundary-size stdio LF/CRLF and transcript JSONL LF/CRLF input tests with LF-only output assertions. Existing byte comparisons intentionally remain exact; filesystem paths use filepath, Git pathspecs use slash conversion, test files close before teardown, and readers use ScanLines. No unrelated reader/path/locking bug was reproduced.

Checkout validation: a CRLF copy fails the exact format check; a fresh local clone with core.autocrlf=true, the uncommitted candidate in its private index, and a forced checkout produces LF and passes exact fmt, Python formatter regressions and the complete Go race suite. No commit/ref was created. Both renormalized benchmark blobs were compared against HEAD after only EOL canonicalization; all other incidental working-tree changes are EOL-only. Hosted windows-latest was not run, and no additional Windows path/locking failure could be reproduced locally.

Final validation: make check exit 0 on Windows, including exact fmt/Python regressions, vet, golangci-lint, staticcheck, all Go tests under -race, coverage enforcement (91.2% overall; every kernel package >=95%), all existing short fuzz targets and build. The fresh-clone race suite independently passes. No tolerance or byte-comparison assertion was relaxed; no commit or push was made.


## Fix - Windows short-path evaluation provenance (2026-12-11)

Added failure-only diagnostics with exact porcelain lines, both computed dirty flags and report destinations; original assertions remain intact. Normal Windows and fresh depth-1 clones with empty HOME, no global identity, autocrlf=true and no safe.directory setting passed. Setting TEMP/TMP to an actual 8.3 alias reproduced the exact failure: first dirty=false, second dirty=true, with only the two report files modified. The longer diagnostic temp directory also required core.longpaths=true to avoid an independent clone checkout filename limit.

Product bug: Git expands the repository root to long names while Go can retain the short working-directory path. filepath.Rel then treats the outputs as outside the repository and omits their exclusion pathspecs. Resolve existing path components (including aliases) before computing relative paths, preserving nonexistent output suffixes and literal slash-normalized Git exclusions. Git handles quoting/escaping itself; provenance does not parse porcelain. No identity, history, slash comparison or case issue reproduced separately.

Added short/long Windows path regressions, nonexistent destination tests and synthetic porcelain fixtures covering forward/backslashes and quoted names on every OS. The integration test retains clean-source/report-repeatability/untracked-dirt assertions and additionally requires tracked source edits to remain dirty. The actual short-TEMP failing invocation passes after the fix. No assertions or tolerances weakened; no commit or push made. Full make check results recorded after completion below.

Validation: final make check exit 0 (exact fmt/Python regressions, vet, golangci-lint with 0 issues, staticcheck, full race suite, coverage thresholds at 91.1% overall, all short fuzz targets and build). Final targeted provenance/path race tests and CLI lint/vet/staticcheck also pass. Go 1.22.12 passes the combined shallow-clone/empty-HOME/autocrlf/short-TEMP reproduction after the fix. Added a portable symlink-alias regression alongside the Windows 8.3 regression. Hosted CI was not run.


## Fix - Consistent Bash CI commands (2026-12-11)

Set jobs.tests.defaults.run.shell to bash so Windows and Linux use the same command parser, preserving the existing Go/OS matrix, rapid counts/seed, race/debug/coverage gates and Linux-only fuzz selection. The reported hosted PowerShell failure split unquoted dotted rapid flags; the exact existing rapid command passes locally through Git Bash. Changed eval output to quoted "$RUNNER_TEMP/geoguard-eval" instead of interpolating runner.temp into shell source, preserving the destination on Linux and safely handling Windows backslashes, spaces and literal dollar signs.

Audited every run step in the sole workflow, all Makefile recipes and every subprocess in tools/check.py. Other workflow/Makefile arguments use forward-slash paths and no shell-sensitive dotted flags, variable expansion or regexes. Python passes argument arrays with shell=False by default, so its ^/$ fuzz regexes and filenames bypass PowerShell/Bash parsing; no script/Makefile edits were needed. The Ubuntu lint job keeps its existing commands and shell behavior.

Validation: actionlint and git diff --check pass. The exact seeded 1000-check rapid command passes under Windows Git Bash with --noprofile --norc -eo pipefail. The eval command writes both reports when RUNNER_TEMP is a native Windows path containing spaces and a literal dollar sign. Full make check result follows below. No tests/thresholds weakened, no runtime code changed, and no commit/push performed.

Hosted Windows can still differ in runner image and Git Bash/MSYS, Go/Python/Git/MinGW versions and PATH/CGO settings; checkout depth, Git configuration and caches; TEMP/HOME paths, 8.3 aliases, long-path support, permissions/symlink availability, antivirus/file locking and machine load. Shell parity does not reproduce these environment differences. No hosted pass is claimed.

Additional validation: the unchanged rapid command also passes through Git Bash with Go 1.22.12.

Final validation: make check exit 0, including exact fmt/Python checks, vet, golangci-lint (0 issues), staticcheck, full race tests, coverage enforcement (91.0% overall; all kernel thresholds met), every short fuzz target and build. Final actionlint and git diff --check also pass.
