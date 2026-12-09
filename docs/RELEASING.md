# Releasing the editor

This repository follows the organization's release requirement, Requirement 34: one release scheme for every repository. This page is the editor's side of it. The editor's own design for builds, releases and updates is [docs/design/releases-and-updates.md](design/releases-and-updates.md); this page adds the rules of Requirement 34 to it and does not replace it. *Operator* decides and approves, *maintainer* runs the tag and release commands, *Admin* is the GitHub role.

## The scheme in short

- Versions are SemVer. The editor's tag is `vX.Y.Z` (final), `vX.Y.Z-beta.N` (feature-complete, on a test target) or `vX.Y.Z-rc.N` (frozen except fixes, every check green, evidence complete). `-alpha.N` exists but is never published. The stage is dotted (`rc.10` sorts above `rc.9`).
- The two Go modules keep their prefixed tags and their own workflows: `design/vX.Y.Z` and `kit/vX.Y.Z`. Same SemVer and stage words; their releases are never Latest.
- **The editor has no version file: its version is its tag** (design note, 1.2), and `scripts/buildinfo.ps1` stamps the build from the nearest tag. So the tag is the only place a stage appears, and **a final is the same commit as the last accepted `-rc.N`**, tagged again. A fix is a new commit and the next `-rc.N`. An accepted beta is not promoted: its commit gets `-rc.1` first.
- Tags are annotated, made on a commit that is on `main`, and never moved, renamed or deleted (a documented emergency repair approved by the operator is the one exception). A mistake is answered by a new tag.
- Only a final release of the editor is Latest, and it is set explicitly (`--latest`; a candidate is `--prerelease --latest=false`).
- Until the release workflow of the design note (section 7, issue 1565) exists, **a tag publishes nothing**: the maintainer creates the release by hand, as a draft, and the operator publishes it.

## The files

| File | What it does |
|---|---|
| `tools/release_check.py` | The tag check and the pre-tag check, the release notes from `CHANGELOG.md`, the check-run gate, and the lookup of the candidate behind a final. Standard library only; it changes nothing. |
| `tools/test_release_check.py` | Its tests, run by the `python-tools` job. |

The tag check fails unless: the tag has the right shape (`design/` and `kit/` tags are not editor tags); `CHANGELOG.md` at the commit has a non-empty `## [X.Y.Z] - YYYY-MM-DD` section; the commit is on `origin/main`; the tag is annotated and points at that commit; and, for a final tag, an annotated `-rc.N` tag of the same `X.Y.Z` points at the same commit. The pre-tag check does the same on a commit before the tag exists, and also fails when the tag name is already taken.

## Cutting a release (the maintainer)

`<FULL_SHA>` is the full 40-digit commit id of the merged release PR.

1. **Release PR** (branch `release/X.Y.Z`, own issue): in `CHANGELOG.md` move the entries under `## [X.Y.Z] - date` (the PR's merge date) and keep `## [Unreleased]` above it; link the evidence. Merge it.
2. **Pre-tag check**, on the merged commit, before any tag exists:

   ```
   git fetch origin --tags
   python3 -I tools/release_check.py check --tag vX.Y.Z-rc.1 --ref <FULL_SHA> --pre-tag
   python3 -I tools/release_check.py notes --tag vX.Y.Z-rc.1 --ref <FULL_SHA>
   gh api "repos/<OWNER>/<REPO>/commits/<FULL_SHA>/check-runs?per_page=100" --paginate > runs.json
   python3 -I tools/release_check.py checks --json runs.json --require go --require windows
   ```

   Each must print `ok` (or the notes). The last command is the check-run gate: every check run of the commit finished and succeeded, with the `go` and `windows` jobs among them (the names the `main` rule requires; use the full list there).
3. **Tag the candidate** (Admin only, once the tag ruleset is on):

   ```
   git tag -a vX.Y.Z-rc.1 <FULL_SHA> -m "tabr-tau X.Y.Z release candidate 1"
   git push origin refs/tags/vX.Y.Z-rc.1
   ```

4. **Build and test it**: `scripts/buildinfo.ps1` gives the stamp (a clean build of a tagged commit is `X.Y.Z-rc.1`); the operator's own save is the test target. Record the evidence and the operator's acceptance. Until the release workflow exists, the maintainer drafts the release by hand: `gh release create vX.Y.Z-rc.1 --draft --verify-tag --prerelease --latest=false --notes-file notes.md <exe> <checksums>` (the notes are the output of `release_check.py notes`).
5. **Promote**: the final is the same commit as the last accepted `-rc.N`.

   ```
   python3 -I tools/release_check.py check --tag vX.Y.Z --ref <FULL_SHA> --pre-tag
   git tag -a vX.Y.Z <FULL_SHA> -m "tabr-tau X.Y.Z"
   git push origin refs/tags/vX.Y.Z
   ```

   The final's release carries the candidate's exe and checksums unchanged (checked against the recorded checksums), never a rebuild, and is published with `--latest`.

A production emergency may shorten only the time a candidate spends on the test target. It never skips the `-rc.N`, the same-commit rule or the evidence, and the shortening, its reason and the operator's approval are recorded in the evidence.

## Not yet in place

- The release workflow (issue 1565; it must follow this page).
- When an `-rc.N` and the final point at the same commit, `scripts/buildinfo.ps1` uses `git describe`, which takes the newer annotated tag (the final); making that deterministic is on issue 1565.
- The tag rulesets and "Immutable releases" are repository settings that the operator owns; the maintainer applies them once the first release has worked (the JSON is in the adoption pull request). Signed tags and signing of releases follow the design note, section 6.
