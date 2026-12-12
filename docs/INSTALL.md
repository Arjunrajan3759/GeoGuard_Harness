# Standalone installation and containers

After installation, connect a client with `geoguard mcp`: [MCP setup](MCP.md),
[provider configurations](PROVIDERS.md), and [model/audit guidance](MODEL_GUIDE.md).
`geoguard schema export --format openai` also exports definitions for direct APIs.
Source examples use Go and in-process tools; standalone MCP clients need only the binary.

The [preserved download and verification reference](REFERENCE.md#install) contains release download and SHA256 verification commands for Windows PowerShell and Linux/macOS Bash. Use the exact module path casing `github.com/Arjunrajan3759/GeoGuard_Harness/cmd/geoguard`. Release binaries do not require Go. Go 1.22+ is needed for `go install` or source builds only. `@latest` selects the latest release according to Go's version rules; to inspect the candidate use `@v0.4.0-rc1` explicitly. Put `$(go env GOPATH)/bin` (or GOBIN if configured) on PATH.

Targets: windows/linux/darwin, each amd64/arm64. Extract the binary anywhere; optional `configs/demo.yaml` is included for inspection and explicit overrides. Archives also contain LICENSE, README and installation/release docs. The DEMO ONLY calibration is synthetic and never appropriate as real robot calibration. No hardware is actuated.

Archive names are `geoguard_VERSION_windows_ARCH.zip`, `geoguard_VERSION_linux_ARCH.tar.gz`, and `geoguard_VERSION_darwin_ARCH.tar.gz`; VERSION omits the tag's leading `v` (for example, `0.4.0-rc1`) and ARCH is `amd64` or `arm64`. The release's `checksums.txt` contains SHA256 checksums. These are the names used by the download commands in REFERENCE.md.

```bash
geoguard version
geoguard demo
geoguard eval
geoguard config validate --config configs/demo.yaml
geoguard schema export
printf '%s\n' '{"tool":"list_capabilities","arguments":{}}' | geoguard serve
```

In PowerShell use `'{"tool":"list_capabilities","arguments":{}}' | geoguard serve`. If running an extracted executable directly, prefix it with `./` (Bash) or `.\` (PowerShell). Config overrides never fall back silently if invalid or missing. Demo overrides still use the demo's fixed semantic pixel observations; use serve for actual configured observations. Scripted evaluation generates its disclosed seeded calibration procedurally and does not use a deployment config.

`version` / `--version` print a single stable line with semantic version, Git commit, build date, Go version and GOOS/GOARCH. Release builds stamp version/commit/date via linker flags. Go install builds fall back to runtime build info (module version and available vcs.revision/vcs.time); vcs.time is commit time, not necessarily compile time. Unavailable fields say `unknown`, and an unversioned development binary says `v0.0.0-dev`. Eval outside a Git checkout needs no Git executable: it identifies the build commit and discloses unavailable worktree provenance. In a checkout, existing exact report exclusions and unrelated dirt detection remain in use.

## Local container image

No registry image is published by this project workflow. Docker requires the source build context once to build an image; running the built image needs neither Go nor a checkout.

```bash
git clone https://github.com/Arjunrajan3759/GeoGuard_Harness.git
cd GeoGuard_Harness
docker build -t geoguard:local .
docker run --rm geoguard:local version
docker run --rm geoguard:local demo
printf '%s\n' '{"tool":"list_capabilities","arguments":{}}' | docker run --rm -i geoguard:local serve
docker run --rm -p 127.0.0.1:8080:8080 geoguard:local serve --http 0.0.0.0:8080
```

In PowerShell, use the JSON literal pipeline shown above with `docker run --rm -i geoguard:local serve`. `docker compose up --build` uses the included compose example with the same localhost port binding. Stop with `docker compose down`.

The server listens on `0.0.0.0` **inside** the container so Docker's forwarding can reach it. Publish only to `127.0.0.1` **on the host**, because this HTTP API has no authentication. Do not use `-p 8080:8080` on an exposed host. Stdio is the default and needs no port publishing. The image is scratch, non-root UID/GID 65532, with only the binary and demo config; audit goes to stderr. No shell or CA bundle is included. Optional TLS model-provider use requires an explicitly supplied CA bundle; default demo/scripted/stdio use needs none. For real setups mount a readable calibration file and pass `--config /mounted/calibration.yaml`. Output files need an explicitly writable mount for UID 65532.

Source build commands (Bash):

```bash
CGO_ENABLED=0 go build -trimpath -o geoguard ./cmd/geoguard
./geoguard version
./geoguard demo
make release-check
```

PowerShell source build:

```powershell
$env:CGO_ENABLED = '0'
go build -trimpath -o geoguard.exe ./cmd/geoguard
.\geoguard.exe version
.\geoguard.exe demo
make release-check
```

Developers still need a C compiler for Go's race detector; distribution binaries are built with CGO_ENABLED=0. Checksums are not signatures, macOS binaries are not notarized, and neither Windows Authenticode signing nor an installer is provided. Retain platform security policy rather than globally disabling it.

## Command help

`geoguard help`, `geoguard --help` and `geoguard -h` list all seven subcommands and exit successfully. Each command accepts `-h` or `--help`; help goes to stdout. Unknown commands fail with usage on stderr. For nested commands, use `geoguard config validate --help` or `geoguard schema export --help` (the parent command's help also displays the nested command's flags).

Schema export help lists `--format` (`json-schema`, `openai`, `openai-responses`, `anthropic`, `mcp`) and the optional `--tool` filter. The default remains `json-schema`; there is no `--strict` flag. See [provider schema formats](PROVIDERS.md) and [developer setup](../CONTRIBUTING.md).
