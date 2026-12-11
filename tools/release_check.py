"""Build all six pure-Go release targets without publishing or changing Go env."""
from pathlib import Path
import os
import subprocess
import tempfile

TARGETS = [(goos, arch) for goos in ("windows", "linux", "darwin")
           for arch in ("amd64", "arm64")]


def main():
    with tempfile.TemporaryDirectory(prefix="geoguard-release-") as directory:
        for goos, arch in TARGETS:
            env = dict(os.environ, CGO_ENABLED="0", GOOS=goos, GOARCH=arch)
            # The graph check also forbids cgo source dependencies, not just linking.
            packages = subprocess.check_output(
                ["go", "list", "-deps", "-f", "{{if .CgoFiles}}{{.ImportPath}}{{end}}",
                 "./cmd/geoguard"], env=env, text=True)
            if packages.strip():
                raise SystemExit("cgo dependency: " + packages)
            output = Path(directory) / (goos + "-" + arch)
            subprocess.run(["go", "build", "-trimpath", "-o", str(output),
                            "./cmd/geoguard"], env=env, check=True)
            print("PASS CGO_ENABLED=0 " + goos + "/" + arch, flush=True)


if __name__ == "__main__":
    main()
