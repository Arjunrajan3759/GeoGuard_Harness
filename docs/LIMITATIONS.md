# Limitations

Scripted-mutant evaluation measures injected convention mistakes on synthetic tasks, not real LLM performance. No hardware actuation, perception, IK, collision checking or trajectory planning is provided.

All included calibration is DEMO ONLY. The harness consumes calibration and cannot establish its physical correctness. A geometrically consistent wrong pixel pick is not detectable: use at least three views, detector confirmation or human confirmation. More views do not guarantee correctness.

The calibrated pinhole model optionally supports Brown-Conrady radial k1/k2/k3 and tangential p1/p2 distortion. It does not model rolling shutter, fisheye or arbitrary noncentral optics. Supported coefficient ranges do not prove invertibility: folded, singular or non-convergent inverses are rejected. Unsupported optics require external rectification/calibration.

Static extrinsics assume a fixed camera pose. A moving wrist camera requires the host to register a measured per-capture transform at exposure time and pass the resulting capture_id with its pixels. The registry enforces identity, camera binding, capacity and age, but cannot validate measurement accuracy or clock synchronization. Omitting capture_id intentionally preserves static behavior; the harness cannot infer that a nominally static camera moved. No registration tool or admin endpoint exists.

HTTP has no authentication or TLS. Bind only to 127.0.0.1 and never expose it to a network. Prefer stdio for agents. Workspace validation does not prove physical motion safety.

GeoGuard is not a safety system: no reachability, joint limit, singularity,
collision or speed checks exist. There is no hardware actuation. Calibration is
the user's responsibility. Evaluation is synthetic only. MCP and provider adapters
do not change these limits; only fake servers and scripted clients were tested
for Phases 16/17. No live API, local model server or Claude Desktop was exercised.
Earlier real-model evaluation status is unchanged; no new performance is claimed.


## Real-model infrastructure

Implementation tests use local httptest fixtures; Phases 16/17 made no new real-model or hardware run. A prior [recorded LiquidAI1.2B evaluation](../reports/local-llm/live.md) on synthetic scenes completed 44/50 baseline tasks (all 44 convention errors) and 0/50 tool tasks (50 failures). Its zero tool convention-error count and zero position statistics do not indicate correctness: nothing completed. This was recorded with a dirty working tree and does not validate the new integrations. New live runs are stochastic; only recorded-outcome replay is deterministic. Replay re-scores typed outcomes against regenerated seeded truth, not a cryptographic proof of provider behavior. Transcripts preserve redacted supported exchanges; malformed responses may be omitted rather than risk leaking secrets.

The direct-numeric baseline is an approximation of a model doing its own geometry, not code execution. Mutant/units classifications are heuristic matches and cannot establish the actual cause of a model error. Position statistics exclude failures; inspect completion/failure rates before comparing convention rates. Caught bad-pick rates include explicit abstentions, not just verified geometry gates.

Resource caps reserve UTF-8 request bytes plus overhead and requested output tokens, using rates supplied by the user. They are conservative application request limits, not guarantees of provider tokenization or billing. Budgets are shared by both arms and exhaustion causes scored failures. No prompt, transcript or audit is intended to include credentials; keys stay in the Authorization header and echoed secrets are redacted. Use private artifact paths and inspect provider privacy/retention separately.

For capture-based localization, request robot_base output. Output-frame conversions and move target-frame resolution otherwise use the static graph; moving optical frame IDs must not be treated as static output/target frames. The capture snapshot is scoped to its observation and does not mutate the global graph.
