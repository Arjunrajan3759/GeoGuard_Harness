"""Run a built binary (or local Docker image) outside the source checkout."""
import argparse
import json
from pathlib import Path
import subprocess
import tempfile


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("binary", nargs="?")
    parser.add_argument("--docker")
    args = parser.parse_args()
    if args.docker:
        command = ["docker", "run", "--rm", "-i", args.docker]
    elif args.binary:
        command = [str(Path(args.binary).resolve())]
    else:
        parser.error("provide a binary or --docker IMAGE")
    with tempfile.TemporaryDirectory(prefix="geoguard-smoke-") as directory:
        def run(*arguments, data=""):
            result = subprocess.run(command + list(arguments), cwd=directory,
                                    input=data, text=True, encoding="utf-8", capture_output=True, check=True)
            return result.stdout
        version = run("version")
        assert version.startswith("geoguard v"), version
        demo = json.loads(run("demo"))
        assert demo["status"] == "ok" and "backend_command" in demo
        response = json.loads(run("serve", data='{"tool":"list_capabilities","arguments":{}}\n'))
        assert response["status"] == "ok" and "capabilities" in response
        assert len(json.loads(run("schema", "export"))) == 3
        session = [
            {"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": {
                "protocolVersion": "2025-06-18", "capabilities": {},
                "clientInfo": {"name": "smoke", "version": "1"}}},
            {"jsonrpc": "2.0", "method": "notifications/initialized"},
            {"jsonrpc": "2.0", "id": 2, "method": "tools/list"},
            {"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": {
                "name": "list_capabilities", "arguments": {}}},
        ]
        replies = [json.loads(line) for line in run("mcp", data="".join(
            json.dumps(message) + "\n" for message in session)).splitlines()]
        assert len(replies) == 3 and [r["id"] for r in replies] == [1, 2, 3]
        assert replies[0]["result"]["protocolVersion"] == "2025-06-18"
        assert {t["name"] for t in replies[1]["result"]["tools"]} == {
            "list_capabilities", "triangulate_object", "build_move_command"}
        result = replies[2]["result"]
        assert result["structuredContent"]["status"] == "ok" and not result["isError"]
        assert json.loads(result["content"][0]["text"]) == result["structuredContent"]
        if not args.docker:
            run("eval", "--tasks", "50", "--seed", "0")
            report = json.loads((Path(directory) / "reports/phase-8.json").read_text(encoding="utf-8"))
            assert report["tasks"] == 50
            assert any("Working-tree provenance unavailable" in x for x in report["limitations"])
        print("Standalone version/demo/stdio/schema/MCP smoke passed", flush=True)


if __name__ == "__main__":
    main()
