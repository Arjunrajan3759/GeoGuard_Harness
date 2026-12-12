"""Execute the workflow's real Bash guards with offline git/gh fixtures."""
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest


ROOT = Path(__file__).resolve().parent.parent
WORKFLOW = ROOT / ".github/workflows/release.yml"


def step_body(name):
    lines = WORKFLOW.read_text(encoding="utf-8").splitlines()
    start = lines.index("      - name: " + name)
    end = next((i for i in range(start + 1, len(lines))
                if lines[i].startswith("      - ")), len(lines))
    step = lines[start:end]
    first = step.index("        run: |") + 1
    return "\n".join(line[10:] for line in step[first:]) + "\n"


def bash_path():
    if os.name == "nt":
        # System32/bash.exe is WSL, which may have no installed distribution.
        git_bash = Path(os.environ.get("ProgramFiles", "C:/Program Files")) / "Git/bin/bash.exe"
        if git_bash.is_file():
            return str(git_bash)
    found = shutil.which("bash")
    if not found:
        raise RuntimeError("Bash is required to test release guards")
    return found


class ReleaseGuardTests(unittest.TestCase):
    def execute(self, name, **settings):
        fixtures = '''git() {
  [[ "$*" == 'tag --points-at HEAD --list v*' ]] || return 99
  printf '%s' "$FAKE_TAGS"
  return "${FAKE_GIT_EXIT:-0}"
}
gh() {
  [[ "$*" == 'release view v0.3.0 --repo owner/repo --json assets --jq .assets | length' ]] || return 99
  printf '%s' "$FAKE_ASSETS"
  printf '%s' "$FAKE_GH_ERROR" >&2
  return "$FAKE_GH_EXIT"
}
'''
        environment = dict(os.environ, RELEASE_TAG="v0.3.0", GH_REPO="owner/repo",
                           FAKE_TAGS="v0.3.0\n", FAKE_ASSETS="0\n",
                           FAKE_GH_ERROR="", FAKE_GH_EXIT="0")
        environment.update(settings)
        with tempfile.TemporaryDirectory(prefix="release guards ") as directory:
            script = Path(directory) / "guard.sh"
            script.write_text(fixtures + step_body(name), encoding="utf-8", newline="\n")
            return subprocess.run([bash_path(), "--noprofile", "--norc", "-eo", "pipefail",
                                   script.as_posix()], env=environment, capture_output=True,
                                  text=True, check=False)

    def test_one_tag_per_commit(self):
        for tags, exit_code, passes in [("v0.3.0\n", "0", True),
                                       ("v0.3.0\nv0.3.0-rc3\n", "0", False),
                                       ("", "0", False), ("v0.3.0-rc3\n", "0", False),
                                       ("v0.3.0\n", "1", False)]:
            with self.subTest(tags=tags, exit_code=exit_code):
                result = self.execute("Require one release tag at HEAD",
                                      FAKE_TAGS=tags, FAKE_GIT_EXIT=exit_code)
                self.assertEqual(result.returncode == 0, passes, result.stdout + result.stderr)
                if not passes and exit_code == "0":
                    self.assertIn("one v* tag", result.stdout + result.stderr)

    def test_existing_assets_and_lookup_failures(self):
        for assets, error, exit_code, passes in [
                ("0\n", "", "0", True), ("2\n", "", "0", False),
                ("", "release not found\n", "1", True),
                ("", "HTTP 403: forbidden\n", "1", False),
                ("", "connection refused\n", "1", False),
                ("", "", "1", False), ("invalid", "", "0", False)]:
            with self.subTest(assets=assets, error=error):
                result = self.execute("Refuse existing release assets", FAKE_ASSETS=assets,
                                      FAKE_GH_ERROR=error, FAKE_GH_EXIT=exit_code)
                self.assertEqual(result.returncode == 0, passes, result.stdout + result.stderr)
                if assets == "2\n":
                    self.assertIn("already has assets", result.stdout + result.stderr)

    def test_tag_pin_and_step_order(self):
        workflow = WORKFLOW.read_text(encoding="utf-8")
        for name in ["Validate GoReleaser configuration", "Publish release artifacts"]:
            step = workflow.split("      - name: " + name, 1)[1].split("      - ", 1)[0]
            self.assertIn("GORELEASER_CURRENT_TAG: ${{ github.ref_name }}", step)
        self.assertLess(workflow.index("Require one release tag at HEAD"),
                        workflow.index("Publish release artifacts"))
        self.assertLess(workflow.index("Refuse existing release assets"),
                        workflow.index("Publish release artifacts"))
        self.assertIn("group: release-${{ github.repository }}-${{ github.ref_name }}", workflow)
        self.assertIn("cancel-in-progress: false", workflow)
        checks = (ROOT / ".github/workflows/check.yml").read_text(encoding="utf-8")
        snapshot = checks.split("      - name: Build release snapshot", 1)[1]
        self.assertIn("GORELEASER_CURRENT_TAG: ${{ github.ref_type == 'tag' && github.ref_name || '' }}",
                      snapshot)


if __name__ == "__main__":
    unittest.main()
