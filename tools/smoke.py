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
        if not args.docker:
            run("eval", "--tasks", "50", "--seed", "0")
            report = json.loads((Path(directory) / "reports/phase-8.json").read_text(encoding="utf-8"))
            assert report["tasks"] == 50
            assert any("Working-tree provenance unavailable" in x for x in report["limitations"])
        print("Standalone version/demo/stdio/schema smoke passed", flush=True)


if __name__ == "__main__":
    main()
