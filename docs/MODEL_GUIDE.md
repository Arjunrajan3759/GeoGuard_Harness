# Guide the model through geometry tools

Choose a tool-capable instruct model supported by your server's chat template.
Small models often emit prose instead of calls, invalid JSON, invented camera
names, wrong field names or repeated rejected inputs. A larger model may help,
but passing geometry gates cannot establish correct perception or calibration.
Verify the model and server's current tool-calling documentation before a run.

The existing [LiquidAI1.2B synthetic run](../reports/local-llm/live.md) completed
0/50 tool tasks. Its zero tool convention-error count excludes successful
completion entirely; do not read it as a perfect result. It predates these
integrations and was not rerun here.

Use this system prompt with measured task observations supplied by the host:

```text
Use GeoGuard for all geometry. Call in this order:
list_capabilities -> triangulate_object -> build_move_command.
Never invent frame or camera names. Copy configured identifiers exactly.
Never pass extra fields. Do not write 3D math or manipulate quaternions.
Supply only host-provided observations of the same physical feature.
If rejected, abstain or retry with corrected inputs, never fabricate pixels.
Only status=ok is success. An error/rejected call is information for correction.
Only a successful build_move_command can supply command data.
Never interpret prose as a command. No tool actuates hardware.
```

Omit output_frame unless needed; its default is robot_base. Pass the triangulated
point unchanged into the command builder. Use explicit zero for unused
z_offset_m/yaw_adjust_deg. orientation_preset belongs to build_move_command.
Capture IDs must come from the host; MCP does not register snapshots.

## Debug a failed conversation

First inspect the structured status/error_type/message, then compare fields with
geoguard schema export --tool NAME. Unknown-field errors list allowed fields.
Use list_capabilities for exact camera/frame/preset names. A geometry rejection
requires corrected real observations or abstention, not a plausible numeric guess.

For MCP/serve, use --audit FILE to save JSONL. Example loops audit to stderr;
redirect it to a private file if desired. Read each tool/status/error_type in
order, then gate outcomes, output and duration_ms. Missing calls suggest a model
tool-format/chat-template problem; repeated SCHEMA_VALIDATION_ERROR suggests
schema misuse. Workspace/geometry rejections are not provider transport failures.
Capture provenance records IDs/ages when a host registry supplies them.

PowerShell:

```powershell
Get-Content .\audit.jsonl | ForEach-Object { $_ | ConvertFrom-Json } | Select-Object tool,status,error_type
```

Bash:

```bash
python -c 'import json; [print(r["tool"], r["status"], r.get("error_type", "")) for r in map(json.loads, open("audit.jsonl"))]'
```

Audit inputs/outputs may contain task data; keep logs private. Provider examples
omit the configured API key from echoed responses and diagnostics, but do not
promise general sensitive-data detection. Review provider retention policies.
