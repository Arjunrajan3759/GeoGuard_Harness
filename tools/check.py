"""Portable development checks. Run through the Makefile from the repository root."""
from pathlib import Path
import subprocess
import sys


def run(*args, capture=False):
    return subprocess.run(args, check=True, text=True, capture_output=capture).stdout


def main():
    mode = sys.argv[1]
    if mode == "fmt":
        files = sorted(str(p) for p in Path(".").rglob("*.go") if ".git" not in p.parts)
        output = run("gofmt", "-l", *files, capture=True) if files else ""
        if output.strip():
            sys.exit("Unformatted Go files:\n" + output)
    elif mode == "cover":
        run("go", "test", "./...", "-race", "-count=1", "-coverprofile=coverage.out", "-covermode=atomic")
        output = run("go", "tool", "cover", "-func=coverage.out", capture=True)
        print(output, end="")
        # Count instrumented statements per package, including uncovered files.
        totals = {}
        for line in Path("coverage.out").read_text().splitlines()[1:]:
            location, statements, count = line.split()
            package = location.rsplit("/", 1)[0].split("/internal/")[-1]
            covered, total = totals.get(package, (0, 0))
            statements = int(statements)
            totals[package] = (covered + (statements if int(count) else 0), total + statements)
        kernel = {"gerr", "geom", "frames", "camera", "triangulate", "gates", "presets", "safety"}
        covered = sum(v[0] for v in totals.values())
        total = sum(v[1] for v in totals.values())
        if not total or covered / total < .90:
            sys.exit("Overall coverage below 90%")
        for package, (covered, total) in sorted(totals.items()):
            if package in kernel and covered / total < .95:
                sys.exit(f"Kernel package {package} coverage below 95%")
    elif mode == "fuzz-short":
        packages = run("go", "list", "./...", capture=True).splitlines()
        found = False
        for package in packages:
            names = run("go", "test", package, "-list=^Fuzz", capture=True).splitlines()
            for name in names:
                if name.startswith("Fuzz"):
                    found = True
                    run("go", "test", package, "-run=^$", "-fuzz=^" + name + "$", "-fuzztime=5s")
        if not found:
            print("No fuzz targets yet; config and dispatcher fuzzing arrive in Phases 4 and 7.")
    else:
        sys.exit("Unknown check: " + mode)


if __name__ == "__main__":
    main()
