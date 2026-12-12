# Releasing GeoGuard

Release preparation is local. Never publish from an unreviewed working tree. No automated change here creates a tag, release or registry image until a maintainer explicitly pushes a `v*` tag.

## Prepare and test

1. Review changes, update CHANGELOG.md with measured results, and choose a SemVer version. The next suggested candidate is `v0.4.0-rc1`.
2. Run `make check` on Windows and Linux; `make release-check` cross-compiles all six CGO_ENABLED=0 targets. The Go race detector requires a host C compiler, although distribution builds do not use cgo.
3. Run `actionlint`, `goreleaser check`, and `goreleaser release --snapshot --clean` with GoReleaser v2 and Syft installed. Syft creates local SPDX JSON SBOMs; no account, secret or service is required. Snapshot builds do not publish. `dist/` is ignored and `--clean` removes its previous contents.
4. Inspect each archive: binary, LICENSE, README.md, configs/demo.yaml and install/release docs. Verify SHA256 in checksums.txt, inspect SPDX SBOMs, run the binary from an empty directory (`version`, `demo`, `eval`, and a stdio capabilities request). A snapshot version is not a released tag.
5. Build/test Docker locally (`docker build -t geoguard:local .` and `python tools/smoke.py --docker geoguard:local`). This does not push an image.
6. Commit reviewed changes yourself, and push the source branch. Wait for its CI to pass. Do not tag a dirty worktree. Use exactly one `v*` release tag per commit, including release candidates. Check `git tag --points-at HEAD --list 'v*'` before tagging: it must print nothing. Never reuse or move a tag.

## Create the next candidate

From the reviewed commit on main, after all changes have been committed:

```bash
git status --short
git push origin main
git tag -a v0.4.0-rc1 -m "GeoGuard v0.4.0-rc1"
git push origin refs/tags/v0.4.0-rc1
```

The first command must print nothing; stop otherwise. Confirm `git log -1` is the intended reviewed commit and wait for main CI before running the tag commands. Check the green status icon on the latest run for that exact commit before tagging. The workflow triggers only for `v*` tag pushes, calls the reusable existing check workflow, and waits for the full Go/OS matrix, Linux/Windows make check, six-target build, three-OS native smoke, container smoke and snapshot/config validation. Only the dependent release job has contents:write, using GITHUB_TOKEN. It checks out complete history, stamps version/commit/date, builds pure-Go binaries, creates Windows ZIP and other tar.gz archives, generates local SPDX SBOMs via Syft, and uploads archives/SBOMs/SHA256 checksums to GitHub Releases. Candidate tags become prereleases automatically. No registry images are pushed.

CI invokes GoReleaser through `goreleaser/goreleaser-action@v6` for each command: a separate `args: check` step, then `args: release --snapshot --clean` in checks or `args: release --clean` in publishing. It does not assume the action adds a CLI executable to PATH. Both jobs install Syft before these steps, verify the action's executable output and add its directory to GITHUB_PATH; the configured local SPDX archive scan needs no extra credential or service and remains a required artifact-generation step.

The publishing job pins `GORELEASER_CURRENT_TAG` to `github.ref_name` for both
GoReleaser check and release. This uses the documented
[current-tag override](https://goreleaser.com/resources/cookbooks/set-a-custom-git-tag/)
instead of relying on Git tag discovery. Tag-triggered snapshots also pin that
tag; branch/PR snapshots leave the override empty and retain normal discovery.
Neither a branch name nor a PR ref is passed as a release version.

Before publication, guards require exactly one `v*` tag at HEAD matching the
trigger and use [gh release view](https://cli.github.com/manual/gh_release_view)
to reject an existing release containing any assets, including a partial or draft
release. Lookup/authentication/connectivity failures stop publication; only the
explicit `release not found` result permits absence. An existing assetless
release may proceed. Publishing jobs are serialized per repository/tag without
cancelling an in-progress publication. These guards prevent the known collision
and asset-reuse failure; uploads are not transactional and a later failure can
still leave partial assets. No guard deletes tags, releases or assets.

Check the Actions logs and GitHub prerelease assets; a pushed tag is not itself evidence of passing tests. Download `checksums.txt` and the correct archive, use the [download verification commands](REFERENCE.md#install), inspect its `version` output against the tag's full commit SHA, then run `demo` and stdio discovery. Repeat on Windows, Linux and macOS (including native ARM where available). macOS signing/notarization and Windows Authenticode signing are not provided. SBOM/checksum presence is not a signature or attestation.

After reviewing the candidate artifacts, promote by making a **new commit**, even
if it changes only CHANGELOG.md. Run/wait for its checks, confirm it has no `v*`
tag, and put the new `v0.4.0` tag on that commit. Never put the final tag on the
candidate's commit, reuse a tag name or move the candidate tag. For example:

```bash
# After reviewing and editing CHANGELOG.md for the final release:
git add CHANGELOG.md
git commit -m "release: prepare v0.4.0"
git push origin main
# Wait for the latest CI run on this new commit to be green, then:
git tag --points-at HEAD --list 'v*'
# Stop if the preceding command prints any tag.
git tag -a v0.4.0 -m "GeoGuard v0.4.0"
git push origin refs/tags/v0.4.0
```

The Go module path is case-sensitive: `github.com/Arjunrajan3759/GeoGuard_Harness`.
`go install ...@latest` normally selects a final release ahead of prereleases;
pin `@v0.4.0-rc1` to test the candidate.

## Recover from a failed release run

1. Inspect the failed run before retrying. Compare its triggering tag, logged
   current tag, archive version and GitHub release/assets. For the v0.3.0 failure,
   inspect both v0.3.0 and v0.3.0-rc3: they shared a commit and GoReleaser selected
   rc3, so its uploads collided with existing rc3 assets. Keep the existing rc3
   release intact; do not overwrite its assets to repair the final release.
2. Inspect the intended release with `gh release view vFAILED --json tagName,isDraft,assets`.
   A failed command alone does not prove absence: authenticate and resolve lookup
   errors first, and check GitHub for draft/published releases.
3. If **any release exists**, keep its tag, even when that release has no assets.
   For partial/bad releases, mark them withdrawn as described below. Do not resume
   uploads over existing assets or force-move tags to repaired source.
4. Only when **no release exists** may a maintainer optionally delete the failed
   tag locally/remotely. This is cleanup, not permission to reuse its name:

```bash
# Only after confirming that no draft or published release exists for this tag:
failed_tag=vFAILED
git tag -d "$failed_tag"
git push origin ":refs/tags/$failed_tag"
```

Fix forward: make a new commit, use a new release-candidate version (for example
v0.4.0-rc2), pass CI, and tag that new commit. Treat every failed/deleted tag name
as consumed. Never recreate it against the same or different source. If a final
version such as v0.3.0 failed, choose a new patch/candidate version rather than
reusing v0.3.0. The workflow does not perform recovery deletion automatically.

## Withdraw a bad release

Mark the GitHub release title/body as withdrawn and explain the defect. If downloads must stop, delete the GitHub release/assets using the GitHub UI (or `gh release delete vBAD --yes`); do not pass `--cleanup-tag`, do not delete/force-move the Git tag, and do not reuse its version. Publish a new fixed version and link it in the advisory. Consumers may retain previously downloaded files.

Go module proxy caches make fetched versions effectively immutable: deleting GitHub assets or changing a tag cannot recall a cached module. Add `retract vBAD // reason` to go.mod in a subsequent fixed release when appropriate (see https://go.dev/ref/mod#go-mod-file-retract). Retraction discourages selection; it does not erase cached content or prevent an explicitly pinned install. Use a new candidate such as `v0.4.0-rc2`, or a new final patch version, to fix mistakes. Never retry a partially published release against different source under the same tag.

## Local availability limitations

A local Windows cross-build verifies compilation, not native Linux/macOS execution. Linux/macOS smoke, Docker execution, GoReleaser packaging and artifact upload must be verified in suitable environments or hosted CI if those tools/runtimes are unavailable locally. No hosted pass is implied by local configuration validation.
