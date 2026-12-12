# Evaluation: evidence, methodology and replay

[README summary](../README.md#evaluation) presents simulation results first and keeps the preliminary local-model rows collapsed. This guide retains the detailed methodology, provenance and replay material moved from the README and technical reference. No recorded result was changed; no new real-model run was performed.

## Contents

- [Recorded results and limits](#recorded-results-and-limits)
- [Report provenance](#report-provenance)
- [Scoring definitions](#scoring-definitions)
- [Scripted simulation and evaluation](#scripted-simulation-and-evaluation)
- [Optional real LLM evaluation (user-run only)](#optional-real-llm-evaluation-user-run-only)

## Recorded results and limits

These are **synthetic scenes**, not real-robot results. Committed reports use 50 tasks per arm, seed 0 and 0.5 px Gaussian noise. The scripted mutants deliberately inject known bugs; their results demonstrate benchmark sensitivity, not model performance.

The [committed scripted report](../reports/phase-9.md) records:

| Recorded arm | Completed | Convention errors / attempts | Bad picks caught |
|---|---:|---:|---:|
| Scripted GeoGuard | 50/50 | 0/50 (0%) | 50/50 |
| Reversed-transform mutant | 50/50 | 50/50 (100%) | 0/50 |
| Swapped-quaternion-order mutant | 50/50 | 50/50 (100%) | 0/50 |
| Wrong-frame mutant | 50/50 | 50/50 (100%) | 0/50 |
| Degrees/radians mutant | 50/50 | 50/50 (100%) | 0/50 |

GeoGuard's position mean/median/p95 were 1.123/1.097/1.956 mm. Each bug-injected baseline was wrong on 50/50 tasks. The full report retains each arm's position statistics and limitations; no baseline was filtered by its success.

The [single recorded local LiquidAI1.2B run](../reports/local-llm/live.md) exercised the pipeline against a real model server:

| Recorded arm | Completed | Convention errors / attempts | Bad picks caught |
|---|---:|---:|---:|
| Local LiquidAI1.2B baseline | 44/50 | 44/50 (88%) | 0/50 |
| Local LiquidAI1.2B tools | 0/50 | Not meaningful: no completions | 0/50 |

All 44 completed baseline predictions were wrong; six failed. The model did not follow the tool schema/protocol, and the tools arm completed 0/50 (recorded as 50 abstentions). Its zero error count and zero position statistics are **not evidence of correctness**. This run provides no evidence either way about GeoGuard's effect on model accuracy; capable-model results are pending. No capable-model comparison has been run yet.

Fake-server tests validate infrastructure, not real-model accuracy. The opt-in baseline's direct numeric geometry from calibration text approximates an LLM doing its own geometry, not code execution. Caught rates count the disclosed bad-pick outcomes, not arbitrary grounding safety; error-class matches are heuristic rather than causal attribution. See the reports' complete limitations and [deployment limitations](LIMITATIONS.md).

## Report provenance

Both committed reports record dirty working trees. The [scripted report JSON](../reports/phase-9.json) and [local-model report JSON](../reports/local-llm/live.json) retain their original Git commit and working-tree flags; the latter also retains model/date metadata. The recorded source state must not be mistaken for a verified clean checkout. Reframing the documentation does not change that provenance or constitute a new model run.

The [recorded local-model transcript](../reports/local-llm/live.transcript.jsonl) supports offline replay. Replay re-scores recorded outcomes; it is not a second stochastic conversation or a cryptographic proof of provider behavior. New live runs are stochastic. Position statistics exclude failures, so completion/failure rates must accompany comparisons.

## Scoring definitions

Convention error means position error over 10 mm **or** orientation error over 5 degrees; failure and completion are separate outcomes. Bad-pick trials perturb one observation by 60 px; catch rates apply only to that tested distribution. Failures never count as successful correct predictions.

## Scripted simulation and evaluation

Run from the repository root (Git supplies the actual revision and dirty-worktree flag):

```powershell
go run ./cmd/geoguard eval --tasks 50 --seed 0
# Optional: --noise-px 0.5 --out reports/my-evaluation
go test ./internal/eval '-run=^$' '-bench=.' -benchtime=200x -count=1
```

The evaluator writes `reports/phase-8.json` and `.md`. Every arm receives the same seeded three-camera observations. Calibration is synthetic DEMO ONLY; no real LLM or hardware runs. Baseline arms deliberately inject reversed transforms, swapped quaternion order, wrong frame labels, or degrees passed as radians after shared correct ungated triangulation. GeoGuard instead calls the dispatcher for triangulation and checked command construction, then scores the actual rounded command with its declared quaternion order. A wrong-frame prediction is scored after resolving its declared frame into robot_base.

Reports include completion counts, convention-error rates (>10 mm position OR >5 degrees orientation), mean/median/p95 position error in mm, and caught rates for paired 60 px grounding errors. Geometry rejection counts as caught; schema/bounds failures do not. An unexpected arm failure aborts evaluation rather than producing a misleading successful report. PCG scene generation always draws noise normals, preserving paired geometry across noise levels. Yaw uses the disclosed operational palette; there is no filtering by mutant success.

Seed 0 with 50 tasks and 0.5 px noise completed all tasks: GeoGuard had 0 convention errors, caught 50/50 bad-grounding trials, and position mean/median/p95 were 1.123/1.097/1.956 mm. Each scripted mutant was measurably wrong on 50/50 tasks. These deliberately injected bugs demonstrate benchmark sensitivity, not real-model performance. The report states its full limitations.

JSON excludes clock readings so repeated runs with identical parameters and Git provenance are byte-identical. Provenance excludes only the current invocation's .json/.md output files, preventing those outputs from dirtying their own next report; all other source changes remain visible. Audit timing is discarded by the offline runner. Informational end-to-end triangulation-plus-command latency is measured separately in `reports/phase-8-benchmark.txt`; its benchmark includes request encoding, dispatcher validation, audit serialization, and backend output decoding. Configuration/scene construction is outside the timed loop. Percentiles use the nearest-rank definition; medians average the two central values for even samples.


## Optional real LLM evaluation (user-run only)

Default eval remains scripted and makes no provider requests. The opt-in adapter supports an OpenAI-compatible Chat Completions base URL (ending in `/v1`), function calls, and `max_tokens`. It executes no model-generated code. Baseline receives calibration text and returns numeric poses; tools arm uses dispatcher schemas. Both receive the same seeded normal/bad observations. Failure counts accompany convention rates; incomplete arms must not be interpreted as correct. Classifications are heuristic mutant matches.

Required env vars: `GEOGUARD_LLM_BASE_URL`, `GEOGUARD_LLM_MODEL`, `GEOGUARD_LLM_API_KEY`, `GEOGUARD_LLM_INPUT_USD_PER_MILLION`, `GEOGUARD_LLM_OUTPUT_USD_PER_MILLION`. Enter actual provider rates; the application does not invent pricing. Never put keys in arguments, URLs or files. Output directories should be private. Provider auth headers are excluded and secret echoes redacted from transcripts/audits/errors.

PowerShell:

```powershell
$env:GEOGUARD_LLM_BASE_URL = Read-Host 'Compatible provider base URL ending /v1'
$env:GEOGUARD_LLM_MODEL = Read-Host 'Model name'
$env:GEOGUARD_LLM_API_KEY = [System.Net.NetworkCredential]::new('', (Read-Host 'API key' -AsSecureString)).Password
$env:GEOGUARD_LLM_INPUT_USD_PER_MILLION = Read-Host 'Input USD per million tokens'
$env:GEOGUARD_LLM_OUTPUT_USD_PER_MILLION = Read-Host 'Output USD per million tokens'
$tokenCap = Read-Host 'Maximum total reserved tokens'
$costCap = Read-Host 'Maximum total reserved USD'
$work = Join-Path ([System.IO.Path]::GetTempPath()) ('geoguard-llm-' + [guid]::NewGuid())
New-Item -ItemType Directory -Path $work | Out-Null
go run ./cmd/geoguard eval --arm llm --tasks 50 --seed 0 --max-turns 8 --max-tokens $tokenCap --max-cost-usd $costCap --out (Join-Path $work 'live')
go run ./cmd/geoguard eval --replay (Join-Path $work 'live.transcript.jsonl') --out (Join-Path $work 'replayed')
```

Bash:

```bash
read -r -p 'Compatible provider base URL ending /v1: ' GEOGUARD_LLM_BASE_URL; export GEOGUARD_LLM_BASE_URL
read -r -p 'Model name: ' GEOGUARD_LLM_MODEL; export GEOGUARD_LLM_MODEL
read -r -s -p 'API key: ' GEOGUARD_LLM_API_KEY; export GEOGUARD_LLM_API_KEY; printf '\n'
read -r -p 'Input USD per million tokens: ' GEOGUARD_LLM_INPUT_USD_PER_MILLION; export GEOGUARD_LLM_INPUT_USD_PER_MILLION
read -r -p 'Output USD per million tokens: ' GEOGUARD_LLM_OUTPUT_USD_PER_MILLION; export GEOGUARD_LLM_OUTPUT_USD_PER_MILLION
read -r -p 'Maximum total reserved tokens: ' token_cap
read -r -p 'Maximum total reserved USD: ' cost_cap
work=$(mktemp -d)
go run ./cmd/geoguard eval --arm llm --tasks 50 --seed 0 --max-turns 8 --max-tokens "$token_cap" --max-cost-usd "$cost_cap" --out "$work/live"
go run ./cmd/geoguard eval --replay "$work/live.transcript.jsonl" --out "$work/replayed"
```

Each run writes JSON/Markdown reports, a `.transcript.jsonl` and `.audit.jsonl`. Existing transcript/audit files are never overwritten: use a fresh output prefix. Replay uses recorded outcomes, seed, date and Git provenance to re-score without loading credentials or constructing an HTTP client. It reproduces JSON, not a second stochastic model conversation. Inspect transcripts to review the recorded exchanges. Defaults reserve at most 100,000 tokens / USD 1 across both arms; exhaustion becomes counted failures. Reservations conservatively charge request bytes plus overhead and requested output at your rates, not a provider billing guarantee. Set adequate explicit budgets for a complete comparison. `make check` uses only fake loopback providers, never an external model.

