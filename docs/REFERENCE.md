# Technical reference

Preserved from the earlier README. The main [README](../README.md) is the current entry point.
Download, provider and manual-generator commands below require their stated tools/services; they were not rerun for this refresh.

[Logo](../assets/logo.svg) · [Social preview](../assets/social-preview.png).

## Contents

- [Current status](#current-status)
- [Install](#install)
- [Quick-start (from the repository root)](#quick-start-from-the-repository-root)
- [Development](#development)
- [Conventions](#conventions)
- [Golden references](#golden-references)
- [Tool service and audit](#tool-service-and-audit)
- [Phase 8 seeded simulation and evaluation](#phase-8-seeded-simulation-and-evaluation)
- [Phase 9 release checks](#phase-9-release-checks)
- [Limitations](#limitations)
- [Security](#security)
- [License](#license)
- [Portable shell examples](#portable-shell-examples)
- [Lens distortion](#lens-distortion)
- [Moving cameras (host API)](#moving-cameras-host-api)
- [Optional real LLM evaluation (user-run only)](#optional-real-llm-evaluation-user-run-only)
- [Tool usability (Phase 14)](#tool-usability-phase-14)
- [Contributing: line endings](#contributing-line-endings)

GeoGuard is a deterministic geometry harness for LLM-controlled robots. The LLM supplies semantic intents; tested Go code owns geometry and rejects invalid requests before commands can be produced.

Module: `github.com/Arjunrajan3759/GeoGuard_Harness`.

## Current status

Phases 0 through 17 are implemented locally, including stdio MCP and provider examples; cross-platform distribution validation remains in CI. New integrations were tested with fake providers/scripted clients only. A prior [recorded LiquidAI1.2B synthetic evaluation](../reports/local-llm/live.md) completed 0/50 tool tasks: its zero convention errors are not evidence of correctness. The harness provides immutable geometry, strict semantic tools, audited command validation, stdio/HTTP serving, seeded scripted evaluation, and release checks. No hardware actuation is performed. The release tag is created manually after committing the verified source.

## Install

| Option | Requirements | Command or instructions |
|---|---|---|
| Release archive | Windows, Linux or macOS; no Go or checkout | Download and verify below |
| Go install | Go 1.22+, no checkout | `go install github.com/Arjunrajan3759/GeoGuard_Harness/cmd/geoguard@latest` |
| Docker | Docker and source build context; no host Go | `docker build -t geoguard:local .` then `docker run --rm geoguard:local version` |
| Source | Go 1.22+ and Git | `git clone https://github.com/Arjunrajan3759/GeoGuard_Harness.git` then `go build -trimpath ./cmd/geoguard` inside it |

The module path is case-sensitive: preserve `Arjunrajan3759/GeoGuard_Harness`. Go 1.22+ is needed only for Go install/source builds. Add Go's bin directory to PATH for `go install`. Release archives require neither Go, Python, Git nor a checkout. Downloads below become available only after the maintainer publishes the release candidate; change the version for subsequent releases.

Windows PowerShell (choose `arm64` instead of `amd64` on Windows ARM):

```powershell
$version = '0.4.0-rc1'; $arch = 'amd64'
$base = "https://github.com/Arjunrajan3759/GeoGuard_Harness/releases/download/v$version"
$archive = "geoguard_${version}_windows_${arch}.zip"
Invoke-WebRequest "$base/$archive" -OutFile $archive
Invoke-WebRequest "$base/checksums.txt" -OutFile checksums.txt
$checksumLines = @(Get-Content checksums.txt | Where-Object { ($_ -split '\s+', 2)[1] -eq $archive })
if ($checksumLines.Count -ne 1) { throw 'Missing or duplicate checksum' }
if ((Get-FileHash -Algorithm SHA256 $archive).Hash -ne ($checksumLines[0] -split '\s+')[0]) { throw 'Checksum mismatch' }
Expand-Archive -LiteralPath $archive -DestinationPath .\geoguard-install
.\geoguard-install\geoguard.exe version
.\geoguard-install\geoguard.exe demo
```

Linux/macOS Bash (detects Intel/AMD vs ARM):

```bash
set -eu
version=0.4.0-rc1
case "$(uname -s)" in Linux) os=linux ;; Darwin) os=darwin ;; *) exit 1 ;; esac
case "$(uname -m)" in x86_64) arch=amd64 ;; aarch64|arm64) arch=arm64 ;; *) exit 1 ;; esac
base="https://github.com/Arjunrajan3759/GeoGuard_Harness/releases/download/v$version"
archive="geoguard_${version}_${os}_${arch}.tar.gz"
curl -fLO "$base/$archive"
curl -fLO "$base/checksums.txt"
awk -v file="$archive" '$2 == file {print; found=1} END {if (!found) exit 1}' checksums.txt > selected-checksum.txt
if [ "$os" = darwin ]; then shasum -a 256 -c selected-checksum.txt; else sha256sum -c selected-checksum.txt; fi
mkdir -p geoguard-install
tar -xzf "$archive" -C geoguard-install
./geoguard-install/geoguard version
./geoguard-install/geoguard demo
```

Add the extracted directory to PATH to use `geoguard version` and `geoguard demo` from anywhere. macOS archives are unsigned/not notarized; organizational Gatekeeper policy may require approval. Checksums detect corruption; they are not publisher signatures. See [installation and container details](../docs/INSTALL.md) and [release instructions](../docs/RELEASING.md).

`demo` and `serve` use embedded **DEMO ONLY** calibration by default; `--config FILE` explicitly overrides it. Real setups must supply calibrated files. `geoguard config validate --config FILE` checks a configuration without starting a server; `geoguard schema export` exports the tool schemas (`schemas` remains an alias). `geoguard eval` runs 50 scripted tasks with seed 0 and writes reports under the current directory. All explicit paths are relative to the current directory unless absolute. No executable-location paths are assumed. Outside a checkout, eval records `build:COMMIT` (or `build:unknown`) and explicitly discloses unavailable worktree provenance; its dirty=false is not a claim about source cleanliness.

## Quick-start (from the repository root)

```powershell
git clone https://github.com/Arjunrajan3759/GeoGuard_Harness.git
cd GeoGuard_Harness
go run ./cmd/geoguard demo
go run ./cmd/geoguard schemas
go run ./cmd/geoguard eval --tasks 50 --seed 0
go run ./cmd/geoguard schema export --format openai
```

The demo embeds a byte-identical copy of `configs/demo.yaml` (synthetic **DEMO ONLY** calibration). It prints one successful response containing a command at `[0.5, 0, 0.46]` meters in `robot_base`, with explicit `WXYZ` quaternion order. Three JSONL audit records go to stderr. It computes a command for inspection; it does not send it to hardware. No Python, API key, LLM, or hardware driver is required to run these Go commands.

`cmd/geoguard/demo.go` contains the executable example agent loop: discover capabilities, supply two semantic camera observations, check localization status, then request a preset move. Every error stops the loop without returning a command. `schemas` prints three sorted function-calling definitions with `name`, `description`, and `parameters`; use these tool definitions in your chosen agent framework, dispatch its semantic arguments through the service, and give structured failures back to the agent for correction. The example is scripted, not a model integration. Only the backend adapter handles raw output quaternion order.

## Development

Requirements: Go >= 1.22, GNU Make, Python 3, golangci-lint v2, and staticcheck. Windows race tests also require a compatible MinGW-w64 compiler on PATH and `CGO_ENABLED=1`. Open a fresh terminal after installing tools.

```powershell
make check
```

This checks formatting, vet, lint, race tests, coverage (90% overall and 95% per kernel package), short fuzz targets when present, and build. `fmt` checks formatting without changing files; run `gofmt -w internal` to format changes.

Only the standard library is used by the runtime kernel. Gonum v0.15.1 is a test-only dependency for independent Phase 1 parity checks (compatible with Go 1.22). The non-kernel config loader uses the permitted gopkg.in/yaml.v3 v3.0.1 dependency. Rapid v1.2.0 is a test-only property-testing dependency. `internal/testutil` is for tests only.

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


Kernel frame-tagged values use private fields and validated constructors. The error type lives in `internal/gerr`. These choices and the actual repository module path take precedence over conflicting sketches in the planning documents.

## Golden references

The checked-in JSON files contain 1,000 scipy rotation cases and 1,000 transform cases, including hand-known and near-180-degree examples. Each file starts with generator command, seed, and library versions. No calibration is represented by these mathematical fixtures.

Generate manually from the repository root (not part of tests or CI):

```powershell
python -m pip install numpy==2.4.4 scipy==1.18.1
python tools/gen_golden/gen_golden.py
```

Go tests strictly read the committed files. Tests compare kernel outputs with these independent scipy results.

Implementation history: [Phases 0-6](../docs/IMPLEMENTATION-0-6.md).

## Tool service and audit

See [tool, serving, and audit documentation](../docs/TOOLS.md). Standalone `geoguard serve` works with the embedded synthetic config; pass `--config FILE` for calibrated setups.

Use `geoguard mcp` with a stdio MCP client to discover the three existing tools.
See [MCP setup](../docs/MCP.md), [hosted/local provider recipes](../docs/PROVIDERS.md),
and the [model prompt/debugging guide](../docs/MODEL_GUIDE.md). For direct APIs,
run the stdlib [Chat Completions](../examples/openai_compat/README.md) or
[Anthropic Messages](../examples/anthropic/README.md) examples from this checkout.
Only fake providers and scripted clients were tested here; real clients/models
remain user verification. Default calibration/tasks are DEMO ONLY. No tool actuates hardware.

## Phase 8 seeded simulation and evaluation

The full methodology, commands and caveats moved to [the evaluation guide](EVALUATION.md#scripted-simulation-and-evaluation).


## Phase 9 release checks

The property suite in `internal/testutil` enforces at least 1,000 rapid cases for each of six groups (rotation, linear algebra, transform group, frame graph, camera/triangulation/gates, workspace/presets). The default seed is 2026 because rapid's seed 0 requests randomness. Both the CI command and local default are reproducible. Existing scipy/gonum parity tests remain independent references. The import-graph test runs `go list -deps -json` and rejects every nonstandard transitive kernel dependency outside the kernel allowlist; test-only dependencies are excluded from the runtime graph.

```powershell
go test ./internal/testutil -race -count=1 '-rapid.checks=1000' '-rapid.seed=2026'
go test ./internal/tools -race '-run=^$' '-fuzz=^FuzzDecode$' -fuzztime=60s -parallel=4
go test ./internal/config -race '-run=^$' '-fuzz=^FuzzLoadConfig$' -fuzztime=60s -parallel=4
go test ./internal/tools -race '-run=^$' '-fuzz=^FuzzDispatch$' -fuzztime=60s -parallel=4
make check
```

Seed corpora live under each package's `testdata/fuzz`; a minimized rapid boundary case and a fixed exact-symmetry regression preserve the input cases. Strict pixel bounds are retained: an exactly represented point infinitesimally outside the image is rejected, even if it came from floating-point conversion of a boundary ray. No kernel clamping or tolerance relaxation is used. CI checks Go 1.22 and stable on Linux, including race/coverage, debug invariants, deterministic property seeds, short fuzzing, demo/schema/eval smoke tests, plus pinned lint tools. Hosted CI results become available after pushing; local checks do not claim a hosted run.

## Limitations

See [docs/LIMITATIONS.md](../docs/LIMITATIONS.md) for the complete assumptions and unsupported cases.

This is a geometry and validation harness, not perception, calibration, IK, collision checking, trajectory planning, or a robot safety controller. Wrong calibration and consistent-but-wrong pixels can pass geometry checks. A command passing workspace bounds is not proof that its path or orientation is physically safe. Real deployment needs measured calibration and application-specific planning and safety controls.

Calibration fixtures and the demo are **DEMO ONLY**. Scripted evaluation measures disclosed injected bugs; the separately recorded local-model run also uses synthetic tasks and demonstrates failed tool completion, not hardware performance. HTTP is a local tool transport with no built-in authentication/TLS; deployment access controls belong to the host application. All Go packages remain internal to this repository. Create the next release candidate only after reviewed source and the latest CI status are green; see [release instructions](../docs/RELEASING.md).


## Security

`serve --http` has no authentication. Bind to **127.0.0.1 only**, never expose it to a network. Prefer stdio for agents.

## License

MIT; copyright 2026 Arjun K Rajan. See [LICENSE](../LICENSE).

## Portable shell examples

PowerShell (Windows):

```powershell
go run ./cmd/geoguard demo
$work = Join-Path ([System.IO.Path]::GetTempPath()) ("geoguard-" + [guid]::NewGuid())
New-Item -ItemType Directory -Path $work | Out-Null
go run ./cmd/geoguard eval --tasks 50 --seed 0 --out (Join-Path $work "evaluation")
'{"tool":"list_capabilities","arguments":{}}' | go run ./cmd/geoguard serve --config configs/demo.yaml --audit (Join-Path $work "audit.jsonl")
```

Bash (Linux/macOS):

```bash
go run ./cmd/geoguard demo
work=$(mktemp -d)
go run ./cmd/geoguard eval --tasks 50 --seed 0 --out "$work/evaluation"
printf '%s\n' '{"tool":"list_capabilities","arguments":{}}' | go run ./cmd/geoguard serve --config configs/demo.yaml --audit "$work/audit.jsonl"
```

Detailed [limitations](../docs/LIMITATIONS.md) apply to all examples.


## Lens distortion

Each camera may include `distortion: {k1: 0.08, k2: -0.01, k3: 0.001, p1: 0.002, p2: -0.001}` beside `intrinsics`. Omission means exactly zero distortion; individual omitted coefficients default to zero. Null, nonfinite or out-of-range coefficients are rejected with a CONFIG_ERROR field path. Camera rays undistort raw pixels automatically; projection applies distortion. Limits and convergence behavior are documented in SPECS.md. Generate OpenCV vectors manually with `python tools/gen_golden/gen_golden.py --distortion-only` after installing opencv-python-headless; CI only reads the checked-in data.


## Moving cameras (host API)

Create `captures.New(capacity, maxAge, clock)`, inject it with `tools.NewWithCaptures(config, auditLogger, registry)`, and call `registry.Register(captureID, cameraID, tBaseFromCam, capturedAt, validFor)` from trusted host Go code at capture time. Add `"capture_id":"snapshot-id"` to the corresponding observation. The transform source must match that camera's calibrated optical frame. Registration is not a tool, schema, capability or HTTP endpoint. Static cameras omit capture_id and retain the graph calibration. Expired, unknown or camera-mismatched snapshots fail without commands; audit records include IDs and age_ms. Configure bounds and synchronize capture clocks; see SPECS.md and detailed limitations. CLI serve remains static-only unless embedded by a host supplying the registry.


## Optional real LLM evaluation (user-run only)

The full methodology, commands and caveats moved to [the evaluation guide](EVALUATION.md#optional-real-llm-evaluation-user-run-only).


## Tool usability (Phase 14)

Use `list_capabilities -> triangulate_object -> build_move_command`. Tool and field descriptions explain purpose, units and call order. Triangulation accepts observations plus optional output_frame only: omit output_frame unless needed, or copy an exact configured frame from capabilities. orientation_preset and yaw_adjust_deg belong to build_move_command, not triangulate_object. Never invent camera/frame names.

Unknown-field errors now list allowed fields; missing/wrong-type errors state the expected type. Unknown frame/camera errors list valid configured names. Replies are short and omit request-body/value previews; large name sets direct clients to capabilities. Strict decoding, unknown-field rejection, bounds/limits and failed-call command suppression remain unchanged. Existing valid samples remain valid. Recorded transcripts are unchanged: replay uses typed outcomes, so revised diagnostic wording alone does not alter scoring. This is usability work, not evidence that a new real-model run performs better.


## Contributing: line endings

Git enforces LF text checkouts through .gitattributes, including Windows with core.autocrlf=true. Keep generated files LF as well. After updating an older working tree, save source files with LF or refresh the checkout after protecting local edits. The format check compares gofmt output to exact file bytes: CRLF and whitespace differences are failures, never silently ignored or rewritten. Binary exclusions remain explicit; PNG assets follow the binary rule in .gitattributes.
