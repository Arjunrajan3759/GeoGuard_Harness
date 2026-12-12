<p align="center"><img src="assets/logo.svg" alt="GeoGuard logo" width="420"></p>

<p align="center"><strong>A deterministic geometry harness for LLM agents to prepare robot commands without writing their own 3D math.</strong></p>

<p align="center">
  <a href="https://github.com/Arjunrajan3759/GeoGuard_Harness/actions/workflows/check.yml"><img src="https://github.com/Arjunrajan3759/GeoGuard_Harness/actions/workflows/check.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/Arjunrajan3759/GeoGuard_Harness/releases"><img src="https://img.shields.io/github/v/release/Arjunrajan3759/GeoGuard_Harness?include_prereleases&amp;sort=semver" alt="Latest release, including prereleases"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-D4AF37" alt="License: MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.22 or newer"></a>
  <a href="docs/INSTALL.md"><img src="https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20macOS-555" alt="Build targets: Windows, Linux, macOS"></a>
  <a href="docs/MCP.md"><img src="https://img.shields.io/badge/MCP-supported-D4AF37" alt="MCP supported"></a>
  <a href="#limitations-and-safety"><img src="https://img.shields.io/badge/Status-beta-D4AF37" alt="Status: beta"></a>
</p>

<p align="center">
  <a href="#why-geoguard">Why</a> · <a href="#quick-start">Quick start</a> · <a href="#tools">Tools</a> · <a href="#mcp">MCP</a> · <a href="docs/PROVIDERS.md">Providers</a> · <a href="#evaluation">Evaluation</a> · <a href="#limitations-and-safety">Limitations</a> · <a href="#documentation">Docs</a> · <a href="#development">Development</a> · <a href="#license">License</a>
</p>

---

## Why GeoGuard

A reversed frame transform or an XYZW/WXYZ quaternion mix-up can produce valid-looking numbers and a wrong robot command. Asking a model to write more geometry code leaves those conventions in the conversation.

GeoGuard puts geometry in deterministic, tested Go code. The agent supplies camera IDs, pixels, frame names and orientation presets; the dispatcher returns verified data or a structured error. It constructs command data for inspection, without actuating hardware.

## How it works

```mermaid
flowchart TD
    A["LLM agent"] --> T["Semantic tools<br/>list_capabilities<br/>triangulate_object<br/>build_move_command"]
    T --> S["Strict schema + dispatcher"]
    S --> F["Frame graph"]
    S --> D["Capabilities"]
    F -->|observations| C["Camera model"]
    C --> R["Triangulation + gates"]
    R --> P["Verified point"]
    F -->|target + preset| W["Workspace guard"]
    W --> B["Backend adapter"]
    B --> O["Command data"]
    S --> E["Structured error"]
    F --> E
    C --> E
    R --> E
    W --> E
    B --> E
```

Call `list_capabilities → triangulate_object → build_move_command`. Copy configured names and the returned point; the model never supplies raw matrices or quaternions.

| Gate | What it catches |
|---|---|
| Condition number | Numerically unstable ray intersections |
| Triangulation angle | Views with insufficient angular separation |
| Residual | Rays that disagree on a common point, measured in meters |
| Positive depth | A reconstructed point behind any observing camera |
| Workspace bounds | A target outside the configured box, after the Z offset |
| Strict schema | Unknown/missing fields, wrong types and oversized requests |

**Failed or rejected tool calls never carry a robot command.** Passing these checks does not establish physical motion safety.

## Quick start

Choose an installation route. Release downloads, Go install and Docker commands were **not tested here**; the source commands below were run on Windows and in Git Bash.

| Route | Get started |
|---|---|
| Release binary; no Go needed | [Download Windows/Linux/macOS archives](https://github.com/Arjunrajan3759/GeoGuard_Harness/releases), then [verify SHA256](docs/REFERENCE.md#install) |
| Go install; network required | `go install github.com/Arjunrajan3759/GeoGuard_Harness/cmd/geoguard@latest` |
| Docker; Docker required | From a checkout: `docker build -t geoguard:local .` |
| From source; Go 1.22+ | Use either block below from this repository's root |

The source path needs no model, API key or hardware. Dependencies must already be cached for a fully offline build. Calibration and observations are synthetic **DEMO ONLY**.

### PowerShell

```powershell
go build -trimpath -o geoguard.exe ./cmd/geoguard
.\geoguard.exe version
.\geoguard.exe demo
'{"tool":"list_capabilities","arguments":{}}' | .\geoguard.exe serve
```

### Bash

```bash
go build -trimpath -o geoguard ./cmd/geoguard
./geoguard version
./geoguard demo
printf '%s\n' '{"tool":"list_capabilities","arguments":{}}' | ./geoguard serve
```

An installed binary on PATH uses the same subcommands: `geoguard version`, `geoguard demo`, `geoguard serve`. [Installation details](docs/INSTALL.md) cover downloads, containers and configuration.

Local version output (the version, commit, date and platform vary by build):

```text
geoguard v0.4.0-rc1+dirty commit=acbd44b956aa9182445fc770b7c2b7fec81e864e date=2026-12-12T16:08:15Z go=go1.27.4 target=windows/amd64
```

Demo stdout, copied from an actual run:

```json
{"status":"ok","backend_command":{"frame_id":"robot_base","position_m":[0.5,0,0.46],"quaternion":[0,1,0,0],"quaternion_order":"WXYZ"}}
```

Capabilities response excerpt, retaining only status and camera IDs:

```json
{"status":"ok","capabilities":{"camera_ids":["head_cam","side_cam"]}}
```

Audit JSONL goes to stderr, or a file selected with `--audit`. Use `--config FILE` for measured calibration; the embedded demo is not real robot calibration.

## Tools

| Tool | Purpose |
|---|---|
| `list_capabilities` | Discover configured cameras, frames, presets, limits and schemas |
| `triangulate_object` | Recover a framed point from calibrated camera pixels, subject to geometry gates |
| `build_move_command` | Validate a target and preset, then construct command data |

<details>
<summary>Minimal JSON examples from actual DEMO ONLY runs</summary>

Each line is a complete `serve` envelope; send it to stdin. The move copies the localization result and adds a configured preset and meter offset.

```json
{"tool":"list_capabilities","arguments":{}}
{"tool":"triangulate_object","arguments":{"observations":[{"camera_id":"head_cam","u_px":320,"v_px":240},{"camera_id":"side_cam","u_px":320,"v_px":240}]}}
{"tool":"build_move_command","arguments":{"target_point":{"x_m":0.5,"y_m":4.930380657631324e-32,"z_m":0.41000000000000014,"frame_id":"robot_base"},"orientation_preset":"top_down_grasp","z_offset_m":0.05,"yaw_adjust_deg":0}}
```

</details>

Never invent frame/camera names, extra fields or pixels. Feed errors back for correction or abstain. Capture registration is host-only. See [tool schemas and audit](docs/TOOLS.md).

## Use it from any model

The interfaces are provider-independent; the model still needs reliable tool calling. **These integrations were tested with fake servers and scripted clients only.** The following client/provider recipes are documented conventions, **untested here with real clients or providers**. The older local-model evaluation below is separate.

### MCP

Merge this entry into Claude Desktop's configuration, replacing the absolute paths with your own. Windows JSON paths require doubled backslashes; the audit directory must exist.

```json
{
  "mcpServers": {
    "geoguard": {
      "command": "C:\\Tools\\GeoGuard\\geoguard.exe",
      "args": ["mcp", "--config", "C:\\robot\\calibration.yaml", "--audit", "C:\\robot\\audit.jsonl"]
    }
  }
}
```

MCP exposes exactly the three tools above over stdio. Results include the dispatcher's JSON as text and `structuredContent`; errors/rejections set `isError`. See [MCP operation](docs/MCP.md) and [other MCP clients](docs/PROVIDERS.md#other-mcp-capable-clients).

### OpenAI-compatible APIs and local servers

Bash example for an already-running Ollama server; local API keys are optional. For OpenAI or an authenticated gateway, configure its base URL and key using the [provider recipes](docs/PROVIDERS.md). llama.cpp needs tool calling enabled with `--jinja`; LM Studio and vLLM need a suitable model/template/parser.

```bash
export GEOGUARD_LLM_BASE_URL=http://127.0.0.1:11434/v1
unset GEOGUARD_LLM_API_KEY
read -r -p 'Served tool-capable model ID: ' GEOGUARD_LLM_MODEL; export GEOGUARD_LLM_MODEL
go run ./examples/openai_compat --max-turns 8 --max-tokens 1024
```

### Anthropic API

Bash example; choose a Messages tool-capable model rather than assuming a default:

```bash
export GEOGUARD_LLM_BASE_URL=https://api.anthropic.com/v1
read -r -p 'Model ID: ' GEOGUARD_LLM_MODEL; export GEOGUARD_LLM_MODEL
read -r -s -p 'API key: ' GEOGUARD_LLM_API_KEY; export GEOGUARD_LLM_API_KEY; printf '\n'
go run ./examples/anthropic --max-turns 8 --max-tokens 1024
```

Both examples call the dispatcher in-process, cap turns/tokens and return failed tool results to the model. They use DEMO ONLY tasks unless given custom calibration and measured observations. [Provider setup, including PowerShell](docs/PROVIDERS.md) · [Model choice, system prompt and audit debugging](docs/MODEL_GUIDE.md).

## Evaluation

### Simulation results

These are **synthetic scenes**, not real-robot results. Committed reports use 50 tasks per arm, seed 0 and 0.5 px Gaussian noise.

| Recorded arm | Completed | Convention errors / attempts | Bad picks caught | Median / p95 position error (mm) |
|---|---:|---:|---:|---:|
| Scripted GeoGuard | 50/50 | 0/50 (0%) | 50/50 | 1.097 / 1.956 |

The four bug-injected baselines (reversed transform, swapped quaternion order, wrong frame, degrees/radians) were each wrong on 50/50 tasks (100%): the benchmark detects every injected bug class in this recorded run. The mutants deliberately inject known bugs; this demonstrates benchmark sensitivity, not model performance. [Scripted A/B report](reports/phase-9.md).

### Real-model testing (preliminary)

A first run with a 1.2B local model verified the request/response pipeline against a real model server, but the model could not follow the tool-call schema: the tools arm completed 0/50 tasks, recorded as abstentions. It therefore provides no evidence either way about GeoGuard's effect on model accuracy; capable-model results are pending. **No capable-model comparison has been run yet.**

<details>
<summary>Recorded LiquidAI1.2B results and caveats</summary>

| Recorded arm | Completed | Convention errors / attempts | Bad picks caught |
|---|---:|---:|---:|
| Local LiquidAI1.2B baseline | 44/50 | 44/50 (88%) | 0/50 |
| Local LiquidAI1.2B tools | 0/50 | Not meaningful: no completions | 0/50 |

All 44 completed baseline predictions were wrong; six failed. The tools arm's zero error count and zero position statistics are **not evidence of correctness**. [Single local 1.2B run](reports/local-llm/live.md).

</details>

[Evaluation methodology, provenance and replay](docs/EVALUATION.md) preserves the per-arm definitions, tested-distribution limits and report caveats.

To run the default scripted evaluator offline after dependencies are cached:

```bash
go run ./cmd/geoguard eval --tasks 50 --seed 0 --out reports/readme-evaluation
```

## Limitations and safety

> [!WARNING]
> GeoGuard is **not a safety system**. It has no reachability, joint-limit, singularity, collision or speed checks, and performs no hardware actuation. You own calibration; consistent-but-wrong pixel picks can pass geometry checks. HTTP mode has no authentication: bind to localhost only. Release binaries are unsigned (macOS is not notarized). See [all limitations](docs/LIMITATIONS.md).

### Security

Prefer stdio for agents. Keep audit/task data private and provide application-specific planning and physical safeguards before any real deployment.

## Documentation

| Document | Read it for |
|---|---|
| [Install](docs/INSTALL.md) | Binaries, source builds, containers and configuration paths |
| [Technical reference](docs/REFERENCE.md) | Preserved conventions, golden data and shell examples |
| [Evaluation](docs/EVALUATION.md) | Recorded results, provenance, per-arm methodology and replay |
| [Tools](docs/TOOLS.md) | Strict semantic requests, results, serving and audit records |
| [MCP](docs/MCP.md) | Protocol versions, tool discovery, stdio lifecycle and troubleshooting |
| [Providers](docs/PROVIDERS.md) | Hosted APIs, local servers and MCP client configuration |
| [Model guide](docs/MODEL_GUIDE.md) | Tool-capable models, recommended prompt and audit debugging |
| [Limitations](docs/LIMITATIONS.md) | Calibration, perception, geometry and deployment limits |
| [Releasing](docs/RELEASING.md) | One tag per commit, release checks and failure recovery |
| [Implementation 0-6](docs/IMPLEMENTATION-0-6.md) | Kernel APIs and early implementation details |
| [Changelog 0-6](docs/CHANGELOG-0-6.md) | Archived decisions and measured early-phase validation |

## Development

Go 1.22+, Git/Bash, GNU Make, Python 3.10+, golangci-lint v2 and staticcheck are required. Windows race tests also require MinGW-w64 and `CGO_ENABLED=1`. The kernel is stdlib-only; runtime YAML loading and test-only dependencies are listed in [go.mod](go.mod).

```bash
go build ./...
python tools/check_readme.py
make check
actionlint
go test ./internal/mcp -race '-run=^$' '-fuzz=^FuzzMCPLine$' -fuzztime=5s -parallel=2
```

`make check` includes documentation/format checks, vet/lint, race tests, coverage gates and all short fuzz targets. Other targets include `FuzzDispatch`, `FuzzDecode` and `FuzzLoadConfig`; see [TESTS.md](TESTS.md). Run the same development commands in PowerShell.

```text
cmd/geoguard/     CLI: demo, eval, serve, mcp, schema, config, version
internal/        Geometry kernel, tools, transports and evaluation
configs/         DEMO ONLY calibration
examples/        In-process provider loops
assets/          SVG logo and social preview
testdata/        Independent golden vectors and schema fixtures
docs/            Guides and technical reference
```

[Phases](PHASES.md) · [Gates](TESTS.md) · [Architecture](ARCH.md) · [Specification](SPECS.md) · [Agent rules](AGENTS.md). Use LF endings. Give each release tag its own commit; never move or reuse tags. See [release instructions](docs/RELEASING.md).

The CLI currently has no top-level help page; no subcommand or top-level help returns an error. Subcommand `-h` may print usage and exits nonzero; schema export suppresses its flag listing. [Reference](docs/REFERENCE.md) keeps detailed options and examples.

## License

[MIT](LICENSE) · Copyright · 2026 Arjun K Rajan.
