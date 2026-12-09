# GeoGuard scripted A/B evaluation

Tasks per arm: 50; seed: 0; Gaussian noise: 0.5 px.

Git commit: `0220dfa8c49c202503b61d324f11ca88498ab0fa`; working tree dirty: true.

Convention failure: position > 10 mm or orientation > 5 degrees against independent scene truth and the configured intended orientation. Rates use all tasks; position statistics use completed tasks.

| Arm | Completed | Convention errors | Position mean / median / p95 (mm) | Bad grounding caught |
|---|---:|---:|---:|---:|
| geoguard | 50/50 | 0 (0.0%) | 1.123 / 1.097 / 1.956 | 50/50 (100.0%) |
| reversed_transform | 50/50 | 50 (100.0%) | 974.207 / 994.716 / 1228.722 | 0/50 (0.0%) |
| swapped_quaternion_order | 50/50 | 50 (100.0%) | 1.122 / 1.102 / 1.914 | 0/50 (0.0%) |
| wrong_frame | 50/50 | 50 (100.0%) | 1289.503 / 1323.889 / 1735.304 | 0/50 (0.0%) |
| degrees_radians | 50/50 | 50 (100.0%) | 1.122 / 1.102 / 1.914 | 0/50 (0.0%) |

## Limitations

- These are scripted mutants, not a real LLM evaluation; no model, robot, or hardware was run.
- All calibration is synthetic DEMO ONLY: three LookAt cameras with small seeded rig jitter, targets sampled with a 0.05 m workspace margin, and yaw sampled from 30, 45, 60, 90, 120, 150 degrees.
- Baseline arms share correct ungated triangulation, then inject exactly one convention bug. They deliberately bypass production guards; they never emit backend commands.
- Each paired bad-grounding trial displaces one random observation by exactly 60 px in a random image direction. Catch rates do not generalize to all grounding failures.
- Convention errors mean position over 1 cm OR orientation over 5 degrees. Completion is reported separately; failures never count as successful correct predictions.
- JSON excludes timestamps and wall-clock latency. The separate benchmark artifact records informational triangulate-plus-command p95 latency.
