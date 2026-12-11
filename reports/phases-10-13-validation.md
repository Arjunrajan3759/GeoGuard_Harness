# Phases 10-13 validation

Local Windows validation of the uncommitted candidate. Each phase passed make check before the next phase began. No branch, commit, tag or push was created. No real model/API key was used; all model calls in tests targeted httptest loopback fixtures. Hosted CI has been configured, not run here.

## Phase gates

- Phase 10: MIT copyright 2026 Arjun K Rajan; canonical module references; literal recursive placeholder grep empty; Go build; PowerShell and Git bash quick-start examples verified locally; actionlint workflow validation passes. Matrix contains Ubuntu/Windows and Go 1.22/stable, with Linux-only lint/fuzz-short. Native Linux/macOS execution is left to their environments/CI.
- Phase 11: zero-distortion bit parity; 1000 seeded round trips and 1000 independently generated OpenCV 5.1.0 references within 1e-6 px; distorted noise-free recovery <1e-6 m; raw pixel bounds; typed inverse failure; strict field-path config tests and inverse/config fuzz. OpenCV is manual-generation only, not a Go or CI dependency.
- Phase 12: 20 seeded moving poses recover <1e-6 m, while fixed-extrinsic ablation exceeds 1 cm; camera binding, expiry/unknown IDs, no commands on failure, deterministic capacity/eviction, clock injection, concurrent access under race, optional/string-only capture schema, host registration isolation and capture ID/age audit tests pass. Registry fuzz passes. Use robot_base output for capture-based scenes; snapshots do not mutate static graph/output-frame semantics.
- Phase 13: fake-provider 50-task baseline/tools scoring, paired bad picks, scored malformed outcomes, mutant/units classification, strict numeric parsing, provider-error/secret-echo redaction, turn/token/cost caps, provider-usage fuse, replay byte parity and CLI default/opt-in isolation pass. Config/error/transcript/audit/report fake-key greps pass. Default scripted evaluation makes no provider requests. Tests intentionally use local fake HTTP; no external model is contacted.

## Final regression

Final make check completed with exit 0, including all new/previous fuzz targets and build. All local gates passed without relaxed tolerances. No required local gate remains blocked. Real-model execution and hosted CI are deliberately not claimed.

Full race suite passes on Go 1.27.4 and Go 1.22.12. Gofmt, vet, golangci-lint and staticcheck pass. Every source/documentation file remains below 300 lines (machine-generated baseline data/log artifacts are not source files). Existing tolerances/tests were not weakened; the stable error-code enumeration was extended for the new documented codes. New fuzz seeds are included in testdata directories for manual staging.

## Coverage

| Package | Statement coverage |
|---|---:|
| audit | 100.0% |
| backend | 94.3% |
| camera | 97.6% |
| captures | 100.0% |
| cmd/geoguard | 81.1% |
| config | 95.6% |
| eval | 81.6% |
| eval/llmarm | 89.7% |
| frames | 98.3% |
| gates | 100.0% |
| geom | 99.7% |
| gerr | 100.0% |
| presets | 95.7% |
| safety | 100.0% |
| sim | 76.2% |
| testutil | 100.0% |
| tools | 92.3% |
| triangulate | 96.7% |
| **Overall** | **91.3%** |

All kernel packages meet >=95%; overall exceeds 90%. Captures and llmarm are host/offline packages, not geometry-kernel imports. The import-graph test continues to enforce the kernel allowlist. No new runtime dependencies were added.

## User-only execution

README documents both PowerShell and bash setup, private temporary output paths, actual provider pricing configuration, explicit caps and offline replay. Real model performance, physical calibration correctness, native Linux/macOS runtime and hosted CI results are not claimed. Replay re-scores recorded outcomes; it is not a new model conversation or cryptographic authenticity proof. Resource reservations are application caps based on user rates, not a provider billing guarantee.
