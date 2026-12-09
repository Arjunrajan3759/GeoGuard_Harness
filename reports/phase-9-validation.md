# Phase 9 validation

Candidate source: parent revision `0220dfa8c49c202503b61d324f11ca88498ab0fa`, with the Phase 9 working changes. All results below are local Windows runs, not hosted CI results.

| Gate | Result |
|---|---|
| Baseline readiness | Clean main at the Phase 8 commit; full baseline race suite passed |
| Property expansion | Six rapid groups, at least 1,000 cases per group/invariant, seed 2026; zero violations |
| Decoder fuzz | 60 seconds, race detector, 4 workers; 150,483 executions; PASS |
| Config fuzz | 60 seconds, race detector, 4 workers; 52,399 executions; PASS |
| Dispatcher fuzz | 60 seconds, race detector, 4 workers; 65,648 executions; PASS; no command on failure |
| Coverage | 91.6% overall; every kernel package >=95% |
| Race | Full suite passes on Go 1.27.4 and Go 1.22.12 |
| Debug invariants | Full debug-build race suite passes |
| Static checks | make check passes: gofmt, vet, golangci-lint (0 issues), standalone staticcheck, race tests, enforced coverage, short fuzz, build |
| Import graph | go list -deps -json proves all nonstandard kernel dependencies are in the kernel allowlist |
| Quick-start | Isolated clean candidate source export, with no .git, generated build outputs, or local configuration: demo and schema commands pass |
| Earlier phases | Entire existing suite retained and passing; evaluation CLI rerun twice with identical JSON; new clean-clone regression excludes only self-generated report files from provenance |
| File limits | Every Go source file remains below 300 lines |

Kernel statement coverage: geom 99.7%, frames 98.3%, camera 97.1%, triangulate 96.7%, presets 95.7%; gerr, gates, safety 100%. Non-kernel code is included in the overall coverage calculation.

The example demo prints:

```json
{"status":"ok","backend_command":{"frame_id":"robot_base","position_m":[0.5,0,0.46],"quaternion":[0,1,0,0],"quaternion_order":"WXYZ"}}
```

Exactly three audit JSON lines are emitted to stderr. The scripted loop performs discovery, localization, then checked command construction. It stops on failure. Schema export emits three sorted function definitions matching the actual dispatcher schemas. All calibration is DEMO ONLY; no model or hardware runs.

The clean-source check copied the exact candidate tracked/new source files to a fresh temporary directory, excluding ignored outputs and Git metadata, then ran `go run ./cmd/geoguard demo` and `go run ./cmd/geoguard schemas` there. This tests the uncommitted candidate without creating an unauthorized commit. CI repeats the quick-start from its fresh checkout after push.

Release evaluation: `go run ./cmd/geoguard eval --tasks 50 --seed 0 --out reports/phase-9`, twice. JSON SHA256: `1E138068FE356452D00082C8A6CD8EFB8CCF8870D0452A253EA7776929602753`. All arms completed 50/50 tasks. GeoGuard: zero convention errors; 50/50 grounding catches; position mean/median/p95 1.123/1.097/1.956 mm. Every scripted mutant was measurably wrong on 50/50 tasks. See phase-9.json and phase-9.md for provenance and limitations. The separate 1,000-iteration benchmark recorded 537.9 microseconds p95 (informational).

Seed corpora are included under internal/config/testdata/fuzz, internal/tools/testdata/fuzz/FuzzDecode, and internal/tools/testdata/fuzz/FuzzDispatch. A fixed exact-symmetry regression and minimized rapid boundary case preserve the exact-symmetry input requirement and strict boundary-roundoff behavior; no production tolerance or earlier test was changed. Rapid v1.2.0 is test-only, with no new runtime dependencies.

A new clean-clone regression proved and fixed a Phase 8 issue: the first report modified its own dirty-worktree provenance for the next run. Only the invocation's two report destinations are excluded by literal Git pathspecs; unrelated source changes still mark the report dirty. The test failed before the fix and passes afterward.

Release actions left to the user: review/stage the Phase 9 changes, commit on main, create annotated v0.1.0 on that commit, push main and the tag. Hosted CI has been configured, not executed from this local session. No branch, commit, tag, push, or hardware actuation was performed here. There are no remaining local test gate failures. Real calibration, arbitrary grounding accuracy, physical path safety, and real-model behavior remain outside the evidence of these synthetic tests.
