# Anthropic Messages tool loop

Set GEOGUARD_LLM_BASE_URL=https://api.anthropic.com/v1, GEOGUARD_LLM_MODEL to
your chosen tool-capable model and GEOGUARD_LLM_API_KEY from a secret prompt.
There is no default model. See [provider recipes](../../docs/PROVIDERS.md) for
copy-paste PowerShell and Bash configuration. From the repository root:

```bash
go run ./examples/anthropic --max-turns 8 --max-tokens 1024 --max-total-tokens 100000
```

This command also works in PowerShell. The example sends x-api-key and
anthropic-version:2023-06-01, preserves assistant text/tool_use blocks and sends
matching user tool_result blocks with is_error for failed/rejected calls. It
does not enable streaming, thinking or provider-side tools.

Calibration/task are DEMO ONLY by default. Supply --config FILE together with
--task 'measured observations and intent' for custom calibration. Tools execute
in-process through the strict audited dispatcher. Audit goes to stderr, keys
are not printed, errors go back to the model for correction, and stdout contains
only a dispatcher result or structured error. Nothing actuates hardware.

The loop uses stdlib only, 30-second HTTP deadlines, bounded responses, no
redirects/retries and conservative token reservations. Caps are application
limits, not provider billing guarantees. Only fake-server tests were run:

```bash
go test ./examples/anthropic -race
go build ./examples/...
```
