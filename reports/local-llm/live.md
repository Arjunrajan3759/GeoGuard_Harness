Model: `LiquidAI1.2B`; date: 2026-12-11T05:22:33Z

# GeoGuard real LLM A/B evaluation

Tasks per arm: 50; seed: 0; Gaussian noise: 0.5 px.

Git commit: `d55a0bfadd3c4f635051267c6a8ea5c64ca885ca`; working tree dirty: true.

Convention failure: position > 10 mm or orientation > 5 degrees against independent scene truth and the configured intended orientation. Rates use all tasks; position statistics use completed tasks.

| Arm | Completed | Convention errors | Position mean / median / p95 (mm) | Bad grounding caught |
|---|---:|---:|---:|---:|
| real LLM baseline | 44/50 | 44 (88.0%) | 703.085 / 680.528 / 987.141 | 0/50 (0.0%) |
| real LLM tools | 0/50 | 0 (0.0%) | 0.000 / 0.000 / 0.000 | 0/50 (0.0%) |

Failures (not correct completions):

- real LLM baseline: 6/50 (12.0%).
- real LLM tools: 50/50 (100.0%).

## Limitations

- Real LLM protocol arm; fake-server tests are infrastructure validation, not real-model measurements. No code execution or hardware actuation.
- Baseline direct numeric geometry from calibration text approximates an LLM doing its own geometry; tools arm receives semantic function schemas.
- All calibration/scenes are synthetic DEMO ONLY. Same seeded normal observations and one 60 px wrong pick per task are used in both arms.
- Failures and completions are reported separately. Convention rate counts wrong completed poses per attempted task; low completion is not evidence of correctness. Position statistics exclude failures.
- Caught rate counts explicit abstentions or geometry-gate rejections on bad-pick trials, not arbitrary grounding safety. Error-class matches are heuristic, not causal attribution.
- Token/cost reservations use conservative byte counts and user-supplied rates, not provider billing guarantees. Model variability prevents new live-run reproducibility; replay preserves the recorded run.
