# OpenAI-compatible tool loop

From the repository root, configure GEOGUARD_LLM_BASE_URL (ending /v1),
GEOGUARD_LLM_MODEL and optionally GEOGUARD_LLM_API_KEY. Local servers may omit
the key. Then run:

```bash
go run ./examples/openai_compat --max-turns 8 --max-tokens 1024 --max-total-tokens 100000
```

The same command works in PowerShell. See [provider recipes](../../docs/PROVIDERS.md)
for both shells and OpenAI, llama.cpp (--jinja), Ollama, LM Studio and vLLM.
Compatible gateways use the same variables. Models must support function tools
and max_tokens. Responses-only models require a separate adapter.

Default task/calibration are synthetic DEMO ONLY. To use measured inputs, pass
both --config FILE and --task 'observations and intent'. Audit goes to stderr;
stdout prints only a dispatcher-produced result or structured error. A failed
tool result goes back to the model for correction and cannot release a command.
Provider prose is never treated as a command. No hardware is actuated.

The stdlib-only loop calls the dispatcher in-process, with no subprocess, SDK or
eval dependency. It reserves request bytes+overhead+output tokens before every
request, limits provider output to 1 MiB and turns to at most 32, and rejects
redirects. Caps do not guarantee provider billing. Tests use httptest only:

```bash
go test ./examples/openai_compat -race
go build ./examples/...
```
