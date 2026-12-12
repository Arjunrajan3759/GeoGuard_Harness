# Phases 16-17 validation

Local environment: Windows amd64, Go 1.27.4. No commit, branch, push, tag,
release or external model request was created during this implementation.

## Implementation

- MCP uses encoding/json, stdio only, a single immutable supported-version list,
  exact semantic tool schemas and the existing DispatchEnvelope/audit boundary.
- MCP tests cover protocol/error tables, version negotiation, exact three-tool
  exposure, structured/text result parity, no commands on failures, a scripted
  complete session, size/CRLF/malformed frames, idle/in-flight shutdown and fuzzing.
- Provider exports retain default bytes and optional omission semantics. Five
  reviewed LF schema goldens cover every format; --tool filters are CLI-tested.
  No --strict flag is offered; Responses tools explicitly set strict:false.
- Both examples use typed stdlib HTTP conversations and in-process tools with
  turn/output/total-reservation caps, no redirects/retries and bounded responses.
  Fake tests cover round trips, rejection/correction, caps, malformed/HTTP errors,
  key echoes including Unicode/nested arguments, and command-only completion.
- No kernel, go.mod/go.sum, geometry tolerances, coverage thresholds or earlier
  assertions changed. CLI path annotations identify existing host-controlled file
  access for the linter's G703 rule; no runtime behavior changed there.
- Prior reports/local-llm artifacts remain byte-unchanged. Documentation cites
  their recorded LiquidAI1.2B result (0/50 tool completions), without interpreting
  zero convention errors/position statistics as successful model performance.

## Local checks

Windows `make check` exited 0 on the completed source, including exact gofmt,
Python formatter regressions, go vet, golangci-lint (0 issues), staticcheck,
full tests under -race, unchanged coverage enforcement, every short fuzz target
(including FuzzMCPLine), and go build ./.... Explicit go build ./examples/...
also passed. No test or tolerance was weakened.

Overall statement coverage: 90.7% (90.6828% before rounding).

| Kernel package | Statement coverage |
|---|---:|
| gerr | 100.00% |
| geom | 99.69% |
| frames | 98.29% |
| camera | 97.60% |
| triangulate | 96.67% |
| gates | 100.00% |
| presets | 95.65% |
| safety | 100.00% |

The global 90% and per-kernel 95% gates remain unchanged.

The rebuilt CGO_ENABLED=0 Windows binary passes tools/smoke.py from an empty
working directory: version, demo, serve-stdio, schemas, evaluation and MCP
initialize/initialized/tools-list/tool-call. No stdout banners or protocol garbage.
Actionlint and git diff --check pass. All added Go/Markdown/schema files are
below 300 lines and use LF.

## Checks requiring another environment

- Linux make check: not run locally. WSL has no installed distribution and Docker
  is unavailable. Hosted full-check retains Linux and Windows make check.
- Hosted Actions execution, native macOS/Linux and ARM runtime smoke, container
  execution, release packaging/SBOMs and publishing behavior remain unverified.
  The existing three-OS Bash binary-smoke job now runs the MCP round trip.
- Go 1.22 is retained in the hosted matrix; this session used Go 1.27.4.
- No real provider, local model server or MCP client such as Claude Desktop was
  exercised for these phases. Provider recipes follow linked conventions checked
  online and explicitly ask users to verify current provider documentation.
- Shutdown is tested through context cancellation on an actively blocked pipe and
  accepted audited work; interactive Ctrl+Break was not manually exercised.

## Added files

- `cmd/geoguard/adapters_test.go`
- `cmd/geoguard/mcp_test.go`
- `docs/MCP.md`
- `docs/MODEL_GUIDE.md`
- `docs/PROVIDERS.md`
- `examples/anthropic/README.md`
- `examples/anthropic/main.go`
- `examples/anthropic/main_test.go`
- `examples/openai_compat/README.md`
- `examples/openai_compat/main.go`
- `examples/openai_compat/main_test.go`
- `internal/agentloop/anthropic.go`
- `internal/agentloop/cli.go`
- `internal/agentloop/cli_test.go`
- `internal/agentloop/client.go`
- `internal/agentloop/loop_test.go`
- `internal/agentloop/openai.go`
- `internal/agentloop/redact.go`
- `internal/mcp/lifecycle_test.go`
- `internal/mcp/methods.go`
- `internal/mcp/protocol.go`
- `internal/mcp/server_test.go`
- `internal/mcp/stdio.go`
- `internal/testutil/agenttest/fake.go`
- `internal/testutil/agenttest/fake_test.go`
- `internal/toolcatalog/catalog.go`
- `internal/toolcatalog/catalog_test.go`
- `reports/phases-16-17-validation.md`
- `testdata/schemas/anthropic.json`
- `testdata/schemas/json-schema.json`
- `testdata/schemas/mcp.json`
- `testdata/schemas/openai-responses.json`
- `testdata/schemas/openai.json`

## Changed files

- `.github/workflows/check.yml`
- `ARCH.md`
- `CHANGELOG.md`
- `PHASES.md`
- `README.md`
- `SPECS.md`
- `TESTS.md`
- `cmd/geoguard/configuration.go`
- `cmd/geoguard/demo.go`
- `cmd/geoguard/main.go`
- `docs/INSTALL.md`
- `docs/LIMITATIONS.md`
- `docs/RELEASING.md`
- `docs/TOOLS.md`
- `tools/smoke.py`
