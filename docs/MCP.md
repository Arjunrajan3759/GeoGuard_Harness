# Connect an MCP client

MCP lets a model client discover and call GeoGuard tools by launching the binary.
GeoGuard implements JSON-RPC 2.0 over stdio, one UTF-8 JSON object per line.
There is no MCP HTTP listener or SDK dependency.

PowerShell:

```powershell
.\geoguard.exe mcp
.\geoguard.exe mcp --config C:\robot\calibration.yaml --audit C:\robot\audit.jsonl --timeout 2s
```

Bash:

```bash
./geoguard mcp
./geoguard mcp --config /opt/robot/calibration.yaml --audit /tmp/geoguard-audit.jsonl --timeout 2s
```

The client normally owns stdin/stdout. The default calibration is embedded
**DEMO ONLY**; provide measured calibration for actual observations.

The implementation baseline is the published
[2025-06-18 revision](https://modelcontextprotocol.io/specification/2025-06-18/server/tools),
checked online during implementation, including its
[lifecycle](https://modelcontextprotocol.io/specification/2025-06-18/basic/lifecycle)
and [stdio transport](https://modelcontextprotocol.io/specification/2025-06-18/basic/transports).
The supported version list in internal/mcp/protocol.go is the sole authority:
2025-06-18, 2025-03-26, 2024-11-05, newest first. A supported requested version
is echoed; other versions get 2025-06-18. Older clients can read the text result;
structuredContent and titles are additional metadata from the baseline revision.
This is a tools-only subset, not a claim of implementing every revision feature.

## Session and tools

Send initialize with protocolVersion, capabilities:{} and clientInfo containing
name/version. Send notifications/initialized after the response. Then tools/list
returns exactly these tools, in name order:

- list_capabilities: discover configured identifiers, presets, limits and schemas.
- triangulate_object: localize using host-supplied camera pixels.
- build_move_command: validate a target and construct command data for inspection.

Input schemas and descriptions come from the existing dispatcher catalog.
Tools have titles and annotations: readOnlyHint=true, destructiveHint=false,
idempotentHint=true, openWorldHint=false. They compute data without actuation or
external-world access. Audit writes are bookkeeping. Snapshot expiry can change a
result over time; idempotence describes absence of world-changing side effects.
No capture registration, admin tool, resources, prompts or sampling is exposed.
Capabilities are tools:{listChanged:false}. Server version uses the existing
CLI build/version metadata (the repository has version.go, not a version package).

tools/call params contain name and an arguments object (omission means {}). Its
result contains the exact dispatcher JSON in structuredContent and in one text
content block. status=error or rejected sets isError=true. Feed that diagnostic
back to the model for correction. Neither status can contain backend_command.
An ok capability/localization result also has no command; only a successful
build_move_command contains one. Nothing sends a command to hardware.

Malformed JSON returns -32700/id:null; invalid JSON-RPC objects and unsupported
batches return -32600; unknown methods return -32601; invalid method params,
unknown tools or unsupported pagination cursors return -32602. Tool argument
validation remains a structured dispatcher result, not a JSON-RPC error.
Valid notifications never receive responses and do not execute tools. ping
returns {}. Lists are complete and unpaginated. No server notifications are sent.

## Operation and troubleshooting

Stdout contains only protocol messages: never add a banner or redirect stderr
into stdout. Check stderr for startup/configuration errors and JSONL audit;
--audit FILE redirects audit only. Every dispatched call uses the existing audit
boundary. Protocol errors are not tool calls and have no tool audit record.
The complete incoming JSON-RPC line is limited to 64 KiB, excluding LF/CRLF.
An oversized frame returns a structured -32600 error and ends the stream to
preserve framing. Malformed bounded lines do not end the session.

EOF stops cleanly. SIGINT/Ctrl+C and Windows Ctrl+Break stop while stdin is idle;
accepted work finishes and is audited with its own processing timeout before
shutdown. The reader goroutine uses an unbuffered channel and is not joined on
cancel; the input owner closes an otherwise blocked reader or process exit ends it.
--timeout is a processing deadline, not an idle-stdin timeout.

If a client shows no tools, check the absolute binary/config paths, execute
geoguard version, then inspect stderr. Check that the client speaks stdio MCP
rather than GeoGuard's separate serve envelope protocol. See
[provider setup](PROVIDERS.md) and [model guidance](MODEL_GUIDE.md).
Only scripted/fake sessions were tested here; real MCP clients remain unverified.
