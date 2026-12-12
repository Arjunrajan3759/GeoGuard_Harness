# Use GeoGuard with a model provider

Use MCP when your client supports local stdio servers; otherwise use an example
loop or export tool definitions into your own agent. All computation passes
through the same strict dispatcher. No provider SDK is required.

**Test status:** only httptest fake providers and scripted stdio clients were
tested here. OpenAI, Anthropic, llama.cpp, Ollama, LM Studio, vLLM and Claude
Desktop were not run. The recipes below follow provider conventions checked
online; verify them against your provider's current documentation and model's
tool template. There is no promise that an arbitrary model can call tools.
The prior [recorded local LiquidAI1.2B synthetic evaluation](../reports/local-llm/live.md)
is separate from these recipes; its 0/50 tool completions do not validate them.

## Claude Desktop

Install a binary, run geoguard version, then edit claude_desktop_config.json
through the client's developer settings. The conventional Windows location is
%APPDATA%\Claude\claude_desktop_config.json. Merge this entry with existing servers:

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

Replace paths with actual absolute paths. JSON Windows paths require doubled
backslashes (or forward slashes); spaces need no additional shell quotes inside
the JSON string. The audit directory must exist. Omit --config and its argument
only for embedded DEMO ONLY calibration. Restart the client and inspect its MCP
logs if the three tools do not appear. See the MCP project's
[local-server guide](https://modelcontextprotocol.io/docs/develop/connect-local-servers).

## Other MCP-capable clients

Adapt this generic stdio definition to your client's configuration format:

```json
{"command":"/opt/geoguard/geoguard","args":["mcp","--config","/opt/robot/calibration.yaml"],"transport":"stdio"}
```

On Windows use the absolute executable path from the preceding example. Do not
merge stderr into stdout. See [MCP operation](MCP.md) for negotiation and errors.

## OpenAI API

The Chat Completions example needs a tool-capable model accepting max_tokens.
Choose an available model; there is no hardcoded model name. Models requiring
Responses or different token fields need your own adapter using the exported
Responses definitions. See [OpenAI function calling](https://developers.openai.com/api/docs/guides/function-calling).

PowerShell, from the repository root:

```powershell
$env:GEOGUARD_LLM_BASE_URL = 'https://api.openai.com/v1'
$env:GEOGUARD_LLM_MODEL = Read-Host 'Tool-capable Chat Completions model'
$env:GEOGUARD_LLM_API_KEY = [System.Net.NetworkCredential]::new('', (Read-Host 'API key' -AsSecureString)).Password
go run ./examples/openai_compat --max-turns 8 --max-tokens 1024 --max-total-tokens 100000
```

Bash:

```bash
export GEOGUARD_LLM_BASE_URL=https://api.openai.com/v1
read -r -p 'Tool-capable Chat Completions model: ' GEOGUARD_LLM_MODEL; export GEOGUARD_LLM_MODEL
read -r -s -p 'API key: ' GEOGUARD_LLM_API_KEY; export GEOGUARD_LLM_API_KEY; printf '\n'
go run ./examples/openai_compat --max-turns 8 --max-tokens 1024 --max-total-tokens 100000
```

## Anthropic API

The Messages example uses x-api-key and anthropic-version:2023-06-01, tool_use
assistant blocks and matching user tool_result blocks (is_error on failure).
It implements basic text/tool use without thinking, streaming or server tools.
Check [Messages](https://platform.claude.com/docs/en/api/messages) and
[tool definitions](https://platform.claude.com/docs/en/agents-and-tools/tool-use/define-tools)
for current API/model compatibility; this example intentionally uses the stated
version header rather than assuming newer API revisions behave identically.

PowerShell:

```powershell
$env:GEOGUARD_LLM_BASE_URL = 'https://api.anthropic.com/v1'
$env:GEOGUARD_LLM_MODEL = Read-Host 'Messages tool-capable model'
$env:GEOGUARD_LLM_API_KEY = [System.Net.NetworkCredential]::new('', (Read-Host 'API key' -AsSecureString)).Password
go run ./examples/anthropic --max-turns 8 --max-tokens 1024 --max-total-tokens 100000
```

Bash:

```bash
export GEOGUARD_LLM_BASE_URL=https://api.anthropic.com/v1
read -r -p 'Messages tool-capable model: ' GEOGUARD_LLM_MODEL; export GEOGUARD_LLM_MODEL
read -r -s -p 'API key: ' GEOGUARD_LLM_API_KEY; export GEOGUARD_LLM_API_KEY; printf '\n'
go run ./examples/anthropic --max-turns 8 --max-tokens 1024 --max-total-tokens 100000
```

## Local server runner

Define this helper once, then use the provider-specific commands below. It clears
a hosted API key; local keys are optional. For authenticated gateways, set the key
from a secret prompt instead of clearing it. Run the model server in another terminal.

PowerShell:

```powershell
function Run-LocalGeoGuard([string]$BaseUrl, [string]$Model) {
  $env:GEOGUARD_LLM_BASE_URL = $BaseUrl
  $env:GEOGUARD_LLM_MODEL = $Model
  Remove-Item Env:GEOGUARD_LLM_API_KEY -ErrorAction SilentlyContinue
  go run ./examples/openai_compat --max-turns 8 --max-tokens 1024 --max-total-tokens 100000
}
```

Bash:

```bash
run_local_geoguard() {
  export GEOGUARD_LLM_BASE_URL="$1" GEOGUARD_LLM_MODEL="$2"
  unset GEOGUARD_LLM_API_KEY
  go run ./examples/openai_compat --max-turns 8 --max-tokens 1024 --max-total-tokens 100000
}
```

## llama.cpp llama-server

Start a tool-capable GGUF with its tool-use template and --jinja, for example
`llama-server -m /path/to/model.gguf --jinja --host 127.0.0.1 --port 8080`.
On Windows use `llama-server.exe -m C:\models\model.gguf --jinja --host 127.0.0.1 --port 8080`.
Some models need --chat-template-file. See
[function calling](https://github.com/ggml-org/llama.cpp/blob/master/docs/function-calling.md).
Use the model ID advertised by /v1/models:

```powershell
Run-LocalGeoGuard 'http://127.0.0.1:8080/v1' (Read-Host 'Served model ID')
```

```bash
read -r -p 'Served model ID: ' model
run_local_geoguard http://127.0.0.1:8080/v1 "$model"
```

## Ollama

Start `ollama serve`, then `ollama pull MODEL` with an actual tool-capable model
name from its catalog. Use that exact name below. Ollama provides the
[OpenAI-compatible /v1 API](https://docs.ollama.com/api/openai-compatibility).

```powershell
Run-LocalGeoGuard 'http://127.0.0.1:11434/v1' (Read-Host 'Pulled tool-capable model name')
```

```bash
read -r -p 'Pulled tool-capable model name: ' model
run_local_geoguard http://127.0.0.1:11434/v1 "$model"
```

## LM Studio

Load a tool-capable instruct model and start the local Developer server on port
1234 (or your configured port). Use the served model ID. See
[LM Studio tool use](https://lmstudio.ai/docs/developer/openai-compat/tools).

```powershell
Run-LocalGeoGuard 'http://127.0.0.1:1234/v1' (Read-Host 'Loaded model ID')
```

```bash
read -r -p 'Loaded model ID: ' model
run_local_geoguard http://127.0.0.1:1234/v1 "$model"
```

## vLLM

On a supported server host, start `vllm serve MODEL --host 127.0.0.1 --port 8000 --enable-auto-tool-choice --tool-call-parser PARSER`.
Replace MODEL and PARSER with a matched pair from the
[vLLM tool-calling guide](https://docs.vllm.ai/en/stable/features/tool_calling/).
Parser/template choice is model-specific; it cannot be inferred by GeoGuard.
A Windows client can access a separately hosted server via its configured URL.

```powershell
Run-LocalGeoGuard 'http://127.0.0.1:8000/v1' (Read-Host 'Served model ID')
```

```bash
read -r -p 'Served model ID: ' model
run_local_geoguard http://127.0.0.1:8000/v1 "$model"
```

## Export definitions for your own agent

```powershell
geoguard schema export --format openai
geoguard schema export --format openai-responses
geoguard schema export --format anthropic --tool triangulate_object
geoguard schema export --format mcp
```

The same commands work in Bash. json-schema is the unchanged default historical
function-definition array; openai gives Chat Completions tools, openai-responses
gives flat function tools, anthropic uses input_schema, mcp gives the tools array
from tools/list. Output is deterministic UTF-8/LF. Redirect using a UTF-8 writer
if your shell's default output encoding differs (notably older PowerShell).

There is no --strict flag: optional output_frame/capture_id are omitted rather
than nullable, while OpenAI strict mode requires all properties to be required.
Changing that would alter the dispatcher contract. Responses exports explicitly
set strict:false to preserve optional semantics; other exports omit strict.
See [strict-mode requirements](https://developers.openai.com/api/docs/guides/function-calling).
Always dispatch returned calls; never trust schema conformance alone.

Examples use embedded DEMO ONLY observations unless both --config FILE and
--task 'host-provided observations and intent' are supplied. They cap turns,
per-request output and total conservative token reservations, with no retries.
Reservations are application limits, not billing guarantees. Errors never print
commands; audit is stderr. See [model guidance](MODEL_GUIDE.md) and
[limitations](LIMITATIONS.md). Nothing actuates hardware.
