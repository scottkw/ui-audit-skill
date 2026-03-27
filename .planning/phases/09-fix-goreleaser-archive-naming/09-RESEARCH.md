# Phase 9: Fix GoReleaser Archive Naming - Research

**Researched:** 2026-03-27
**Domain:** GoReleaser configuration, GitHub Actions release workflow
**Confidence:** HIGH

## Summary

The milestone audit confirmed a single-point configuration defect: `.goreleaser.yaml` has no `project_name:` key. GoReleaser defaults `project_name` to the GitHub repository name (`ui-audit-skill`), so every archive it produces is named `ui-audit-skill_Darwin_arm64.tar.gz` — but `release.yml` downloads `ui-audit_Darwin_arm64.tar.gz`. The four `--pattern` flags in the `gh release download` command will never match any release assets, the `test -f` guards will catch missing binaries and `exit 1`, and no npm packages will ever publish.

This is a one-line fix in `.goreleaser.yaml`: add `project_name: ui-audit` at the top level. GoReleaser v2 documentation confirms this key overrides the default repo-name derivation and is reflected in every archive filename, Homebrew cask, and checksums file produced by the release.

The fix is already validated by evidence in `dist/`: a snapshot build run without the override produced `ui-audit-skill_Darwin_arm64.tar.gz`. After adding the key, `goreleaser build --snapshot --clean` (build-only, no publish) will produce `ui-audit_darwin_arm64_v8.0/` binary directories, and `goreleaser release --snapshot --clean` will produce `ui-audit_Darwin_arm64.tar.gz` archives that match the workflow patterns exactly.

**Primary recommendation:** Add `project_name: ui-audit` as the first non-`version` key in `.goreleaser.yaml`. No changes to `release.yml` are needed; the workflow patterns already expect the correct `ui-audit_` prefix.

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| NPM-04 | npm `bin` entry wraps Go binary for standalone CLI usage via npx | The npm `bin` entry in `npm/package.json` already exists and correctly references the binary. The blocker is that GoReleaser never produces archives matching the patterns the npm-publish job downloads. Adding `project_name: ui-audit` to `.goreleaser.yaml` unblocks the full npm publish pipeline that delivers the binary the `bin` entry wraps. |
</phase_requirements>

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| GoReleaser | v2.14.3 (installed) | Cross-platform binary release automation | Already in use; `project_name` is the canonical override for archive naming |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `goreleaser build --snapshot --clean` | v2 | Build-only local test (no tag required, no publish) | Verifying archive names match expected patterns without pushing a tag |
| `goreleaser release --snapshot --clean` | v2 | Full release pipeline test (produces archives in `dist/`) | Confirming archive filenames before a real tag push |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `project_name: ui-audit` in `.goreleaser.yaml` | Update all 4 `--pattern` flags in `release.yml` to `ui-audit-skill_` | The workflow patterns already use the correct `ui-audit_` prefix. Changing the workflow to match the wrong name propagates the wrong name into npm package binary paths and is harder to audit. Fix the source (GoReleaser config), not the consumer (workflow). |

**Installation:** GoReleaser already installed at v2.14.3 via Homebrew. No installation needed.

## Architecture Patterns

### How GoReleaser Derives `project_name`

GoReleaser v2 uses the following precedence for `project_name`:

1. Explicit `project_name:` key in `.goreleaser.yaml` (highest priority)
2. Git remote repo name (e.g. `ui-audit-skill` from `github.com/scottkw/ui-audit-skill`)

`project_name` propagates to:
- Archive filename prefix: `{{ .ProjectName }}_{{ title .Os }}_...`
- Checksum file (references archive names)
- Homebrew cask install (cask name is separate — already set to `ui-audit`)
- `dist/config.yaml` (generated snapshot of resolved config — confirms `project_name: ui-audit-skill` currently)

The `dist/config.yaml` file in the repo root is the runtime-resolved config from the last `goreleaser build --snapshot` run. It shows `project_name: ui-audit-skill` — direct proof that the override is missing.

### The Name Template

Current archive `name_template` in `.goreleaser.yaml`:

```yaml
name_template: >-
  {{ .ProjectName }}_
  {{- title .Os }}_
  {{- if eq .Arch "amd64" }}x86_64
  {{- else }}{{ .Arch }}{{ end }}
```

With `project_name: ui-audit`, this produces:
- `ui-audit_Darwin_arm64.tar.gz`
- `ui-audit_Darwin_x86_64.tar.gz`
- `ui-audit_Linux_x86_64.tar.gz`
- `ui-audit_Windows_x86_64.zip`

These match exactly the `--pattern` flags in `release.yml` lines 56-59 and the `tar -xzf` extraction commands on lines 71-74.

### Pattern 1: `project_name` Override
**What:** Top-level key in `.goreleaser.yaml` that sets the string used in all archive names
**When to use:** Always when the repository name differs from the desired artifact name
**Example:**
```yaml
# Source: https://goreleaser.com/customization/project/
version: 2
project_name: ui-audit

before:
  hooks:
    - go mod tidy
```

### Anti-Patterns to Avoid
- **Editing `release.yml` download patterns to use `ui-audit-skill_`:** Propagates the wrong name into four `--pattern` flags, four extraction commands, and makes the npm package pipeline harder to read. The patterns in `release.yml` already expect the right name.
- **Relying on `dist/config.yaml` as ground truth:** This file is GoReleaser-generated and reflects the last local run. It is not the authoritative config — `.goreleaser.yaml` is.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Verifying archive name output | Shell script that parses `dist/` filenames | `goreleaser build --snapshot --clean` | GoReleaser itself produces the ground-truth output; parsing `dist/` directly tests the real behavior |
| Updating `project_name` default | Rename the GitHub repository | Add `project_name:` key to `.goreleaser.yaml` | Repository name is independently meaningful; the artifact name is a separate concern |

## Common Pitfalls

### Pitfall 1: `goreleaser build` vs `goreleaser release` for local testing

**What goes wrong:** `goreleaser build --snapshot --clean` produces binary directories in `dist/` (`ui-audit_darwin_arm64_v8.0/`) but does NOT produce `.tar.gz` archives. Archive creation requires `goreleaser release --snapshot --clean`.

**Why it happens:** `build` only compiles. `release` runs the full pipeline including archiving.

**How to avoid:** Use `goreleaser release --snapshot --clean` when verifying that archive filenames match the expected patterns. Use `goreleaser build --snapshot --clean` only to verify the binary name (`ui-audit`) inside the archive.

**Warning signs:** `dist/` contains only directories, no `.tar.gz` files — you used `build`, not `release`.

### Pitfall 2: `goreleaser release --snapshot` requires no dirty working tree

**What goes wrong:** GoReleaser exits with an error if there are uncommitted changes unless `--snapshot` is used. But even with `--snapshot`, it may complain about untracked files in some configurations.

**Why it happens:** GoReleaser checks git state to ensure reproducibility.

**How to avoid:** Stage or commit changes before running `goreleaser release --snapshot --clean`. The `--clean` flag removes the `dist/` directory before building, which avoids stale artifact confusion.

**Warning signs:** `error: git is in a dirty state`.

### Pitfall 3: Existing tests do not verify `project_name`

**What goes wrong:** `internal/distribution/goreleaser_test.go` tests DIST-01 (build matrix), DIST-02 (checksums), DIST-03 (homebrew casks) but does NOT assert that `project_name: ui-audit` is present in `.goreleaser.yaml`. A test that checks only `assertContains(content, "ui-audit")` would pass trivially because `ui-audit` appears in many places.

**Why it happens:** The test was written before the naming mismatch was discovered.

**How to avoid:** Add a test `TestGoReleaserProjectName` that asserts `assertContains(content, "project_name: ui-audit", ...)` — requiring the exact `project_name:` key/value pair, not just any occurrence of `ui-audit`.

**Warning signs:** Tests pass but `goreleaser release --snapshot --clean` still produces `ui-audit-skill_` archives.

## Code Examples

Verified patterns from GoReleaser v2 official documentation:

### Adding `project_name` to `.goreleaser.yaml`
```yaml
# Source: https://goreleaser.com/customization/project/
version: 2
project_name: ui-audit

before:
  hooks:
    - go mod tidy
# ... rest of config unchanged
```

### Test that asserts `project_name` key (Go test, internal/distribution/goreleaser_test.go)
```go
// TestGoReleaserProjectName verifies .goreleaser.yaml sets project_name to
// "ui-audit" so archive filenames match release.yml download patterns. NPM-04.
func TestGoReleaserProjectName(t *testing.T) {
    root := repoRoot(t)
    content := readFile(t, filepath.Join(root, ".goreleaser.yaml"))

    assertContains(t, content, "project_name: ui-audit", ".goreleaser.yaml NPM-04: missing project_name override")
    assertNotContains(t, content, "project_name: ui-audit-skill", ".goreleaser.yaml NPM-04: project_name must not use repo name")
}
```

### Local verification command (build + archive)
```bash
# Produces dist/ui-audit_Darwin_arm64.tar.gz etc. — confirms naming matches release.yml
goreleaser release --snapshot --clean
ls dist/*.tar.gz dist/*.zip
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| GoReleaser defaults `project_name` to repo name | Explicit `project_name:` key | GoReleaser v1+ | Without override, repo name `ui-audit-skill` leaks into all artifact names |

**Deprecated/outdated:**
- `brews:` key: Replaced by `homebrew_casks:` in GoReleaser v2. Already correct in `.goreleaser.yaml`.

## Open Questions

None. The root cause, fix, and verification approach are fully understood from direct evidence in the repository.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| GoReleaser | Local snapshot build for verification | Yes | 2.14.3 | — |
| Go | GoReleaser build | Yes | 1.26.1 | — |

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go `testing` standard library |
| Config file | none (standard `go test`) |
| Quick run command | `go test ./internal/distribution/... -run TestGoReleaserProjectName -v` |
| Full suite command | `go test ./internal/distribution/... -v` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| NPM-04 | `.goreleaser.yaml` contains `project_name: ui-audit` | unit | `go test ./internal/distribution/... -run TestGoReleaserProjectName -v` | No — Wave 0 gap |
| NPM-04 | `goreleaser release --snapshot --clean` produces `ui-audit_Darwin_arm64.tar.gz` | smoke | `goreleaser release --snapshot --clean && ls dist/ui-audit_*.tar.gz dist/ui-audit_*.zip` | No — Wave 0 gap |

### Sampling Rate
- **Per task commit:** `go test ./internal/distribution/... -run TestGoReleaserProjectName -v`
- **Per wave merge:** `go test ./internal/distribution/... -v`
- **Phase gate:** Full suite green before `/gsd:verify-work`

### Wave 0 Gaps
- [ ] `TestGoReleaserProjectName` in `internal/distribution/goreleaser_test.go` — covers NPM-04 (`project_name: ui-audit` present)
- [ ] Smoke test: `goreleaser release --snapshot --clean && ls dist/ui-audit_*.tar.gz` — covers NPM-04 end-to-end archive naming

## Sources

### Primary (HIGH confidence)
- Direct inspection of `/Users/ken/dev/ui-audit-skill/.goreleaser.yaml` — confirms `project_name:` key is absent
- Direct inspection of `/Users/ken/dev/ui-audit-skill/dist/config.yaml` — confirms GoReleaser resolved `project_name: ui-audit-skill` on last snapshot build
- Direct inspection of `/Users/ken/dev/ui-audit-skill/dist/` — confirms archive files are named `ui-audit-skill_*.tar.gz` and `ui-audit-skill_*.zip`
- Direct inspection of `/Users/ken/dev/ui-audit-skill/.github/workflows/release.yml` lines 56-59 — confirms download patterns use `ui-audit_*`
- `/Users/ken/dev/ui-audit-skill/.planning/v1.0-MILESTONE-AUDIT.md` — documents the mismatch in detail with fix options

### Secondary (MEDIUM confidence)
- GoReleaser v2 documentation at https://goreleaser.com/customization/project/ — `project_name` key behavior

### Tertiary (LOW confidence)
- None

## Metadata

**Confidence breakdown:**
- Root cause: HIGH — confirmed by direct artifact inspection
- Fix approach: HIGH — `project_name` is the documented GoReleaser override key
- Test approach: HIGH — existing test file uses established `assertContains` pattern
- Smoke test command: HIGH — GoReleaser installed locally at v2.14.3

**Research date:** 2026-03-27
**Valid until:** 2026-04-27 (GoReleaser config API is stable)
