# Contributing

Use Go 1.22+, Git/Bash, GNU Make, Python 3.10+, golangci-lint v2 and staticcheck. Install actionlint to validate GitHub Actions workflows. Match the lint versions configured in [CI](.github/workflows/check.yml); newer lint tools may require a newer Go toolchain than the module minimum. Dependencies must be cached for offline builds.

## Build and checks

Run from the source checkout, in Bash or PowerShell:

```bash
go build ./...
python tools/check_readme.py
make check
actionlint
```

`make check` runs documentation/link and formatting checks, Python fixture tests, vet, golangci-lint, staticcheck, race tests, coverage gates, all short fuzz targets and a build. Coverage thresholds remain 90% overall and 95% per kernel package; see [test gates](TESTS.md). Formatting checks do not rewrite files; use `gofmt -w` on changed Go files.

The runtime kernel is standard-library-only. The YAML loader and test-only dependencies are listed in [go.mod](go.mod). Do not add dependencies or change kernel conventions without following [AGENTS.md](AGENTS.md).

## Windows race tests

Install a compatible MinGW-w64 compiler and put it on PATH. Open a fresh terminal after installing tools. Go's race detector needs a C compiler and `CGO_ENABLED=1`; the Makefile sets this on Windows. Distribution binaries use `CGO_ENABLED=0` and do not require cgo at runtime. This race-test requirement does not add cgo to the kernel.

## Fuzzing

`make check` discovers every native Go fuzz target and runs each for five seconds. For a focused MCP run:

```bash
go test ./internal/mcp -race '-run=^$' '-fuzz=^FuzzMCPLine$' -fuzztime=5s -parallel=2
```

Other targets include `FuzzDispatch`, `FuzzDecode` and `FuzzLoadConfig`. Committed seed corpora and longer test recipes are described in the [technical reference](docs/REFERENCE.md#development). Never weaken tolerances or tests to make a check pass.

## Changes and releases

Use LF endings. Keep Go files below 300 lines. Add tests before or alongside code, and update [CHANGELOG.md](CHANGELOG.md) with verification and open issues. Read [architecture](ARCH.md), [specification](SPECS.md), [phases](PHASES.md) and [test gates](TESTS.md) before implementation.

Give each release tag its own commit, including when promoting an RC. Never move or reuse tags. Follow [release instructions](docs/RELEASING.md) for checks and failure recovery; publishing is a maintainer action.
