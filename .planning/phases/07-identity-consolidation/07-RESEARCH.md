# Phase 7: Identity Consolidation - Research

**Researched:** 2026-03-26
**Domain:** Multi-file string replacement — GitHub owner identity across plugin manifests, Go module path, npm packages, GoReleaser config, CI workflow
**Confidence:** HIGH

## Summary

Three different GitHub usernames are currently scattered across the repository:
`kencrema` appears in `.claude-plugin/plugin.json` and `.claude-plugin/marketplace.json`; `kenstott` appeared historically in go.mod (now resolved to `scottkw`); `scottkw` is the canonical owner confirmed by the memory file, go.mod, .goreleaser.yaml, npm packages, and all Go import paths.

The fix is purely textual: update `.claude-plugin/plugin.json` and `.claude-plugin/marketplace.json` so all `kencrema` references become `scottkw`, then update the `marketplace.json` SHA pin to a real commit in `scottkw/ui-audit-skill`. No Go code needs rewriting — the module path `github.com/scottkw/ui-audit-skill` is already correct throughout all `.go` files. No npm package names change — they are already `@scottkw/`. The GoReleaser and release workflow already use `scottkw`.

The only behavioral risk is the `claude plugin validate .` check. The validator currently passes against the `kencrema` marketplace.json. After the change it must still pass against `scottkw/ui-audit-skill`. The validator does not verify that the repo actually exists on GitHub or that the SHA resolves to a real commit (verified empirically: it returned "Validation passed" with the current stale SHA). However, correctness demands the SHA be a real commit in the canonical repo.

**Primary recommendation:** Update `.claude-plugin/plugin.json` and `.claude-plugin/marketplace.json` to replace `kencrema` with `scottkw`, update the SHA to the current HEAD of `scottkw/ui-audit-skill`, and add a `TestPluginIdentityConsistency` test in `internal/distribution/` that asserts a single owner string across both files.

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| PLUG-02 | Plugin has `marketplace.json` at `.claude-plugin/marketplace.json` for distribution | marketplace.json exists and validates; needs owner field corrected from kencrema to scottkw |
| PLUG-04 | Marketplace entry uses source pinning with ref + sha for reproducible installs | SHA pin exists but resolves to kencrema repo; must be updated to a real scottkw/ui-audit-skill commit SHA |
</phase_requirements>

## Runtime State Inventory

| Category | Items Found | Action Required |
|----------|-------------|-----------------|
| Stored data | None — no databases, no datastores, no keys referencing GitHub owner | None |
| Live service config | None — no deployed services, no SaaS configs | None |
| OS-registered state | None — no launchd plists, no cron, no Task Scheduler entries | None |
| Secrets/env vars | `HOMEBREW_TAP_TOKEN` in release.yml — references `owner: scottkw` tap repo, which is already correct; no rename needed | None |
| Build artifacts | None — no compiled binaries in repo; GoReleaser builds at release time | None |

The identity change is limited to two files in `.claude-plugin/`. All other owner references (`scottkw`) are already correct.

## Identity Map (Verified)

| Location | Current Value | Required Value | Action |
|----------|--------------|----------------|--------|
| `.claude-plugin/plugin.json` `author.url` | `https://github.com/kencrema` | `https://github.com/scottkw` | Edit |
| `.claude-plugin/plugin.json` `homepage` | `https://github.com/kencrema/ui-audit-skill` | `https://github.com/scottkw/ui-audit-skill` | Edit |
| `.claude-plugin/plugin.json` `repository` | `https://github.com/kencrema/ui-audit-skill` | `https://github.com/scottkw/ui-audit-skill` | Edit |
| `.claude-plugin/marketplace.json` `plugins[0].source.repo` | `kencrema/ui-audit-skill` | `scottkw/ui-audit-skill` | Edit |
| `.claude-plugin/marketplace.json` `plugins[0].source.sha` | `7390f2137d2d5e21b404fca573725f071ccd9d62` | current HEAD of `scottkw/ui-audit-skill` | Update |
| `go.mod` module path | `github.com/scottkw/ui-audit-skill` | already correct | No change |
| All `.go` import paths | `github.com/scottkw/ui-audit-skill/...` | already correct | No change |
| `.goreleaser.yaml` `release.github.owner` | `scottkw` | already correct | No change |
| `.goreleaser.yaml` `homebrew_casks.homepage` | `https://github.com/scottkw/ui-audit-skill` | already correct | No change |
| `.goreleaser.yaml` `homebrew_casks.repository.owner` | `scottkw` | already correct | No change |
| `npm/package.json` `name` | `@scottkw/ui-audit` | already correct | No change |
| `npm/package.json` `author` | `scottkw` | already correct | No change |
| `npm/package.json` `repository.url` | `https://github.com/scottkw/ui-audit-skill` | already correct | No change |
| `npm/platforms/*/package.json` names | `@scottkw/ui-audit-*` | already correct | No change |
| `.github/workflows/release.yml` | no owner string, inherits from GITHUB_TOKEN context | already correct | No change |

## SHA Pin Strategy

The marketplace.json SHA pin must resolve to a real commit in `scottkw/ui-audit-skill`. Two options:

**Option A (recommended):** Use the current HEAD SHA (`5ab3e4a0b8e2a88448005fc21684b534184cace1`) from `git rev-parse HEAD`. This is always a real commit in the repo being edited. The pin is documented as needing update on each release anyway (STATE.md decision: "SHA pinned to HEAD at execution time; must be updated paired with version bump on each release").

**Option B:** Use a specific tagged commit SHA once a v1.0.0 tag is created. This is more semantically correct but requires the tag to exist first.

For this phase, Option A is correct: pin to the commit that closes the identity mismatch (i.e., the HEAD after this phase's changes are committed). The plan should instruct: pin to HEAD at commit time, not a hardcoded SHA in the plan itself.

**Confidence:** HIGH — this pattern is recorded in STATE.md decisions and matches the existing marketplace.json structure.

## Claude Plugin Validate Behavior (Empirically Verified)

```
$ claude plugin validate .
Validating marketplace manifest: .claude-plugin/marketplace.json
✔ Validation passed
```

The validator:
- Checks JSON schema correctness of marketplace.json
- Does NOT verify that the GitHub repo exists
- Does NOT verify that the SHA resolves to a real commit
- Passes with the current stale `kencrema` sha

Therefore: after the identity fix, `claude plugin validate .` will still pass as long as marketplace.json remains valid JSON with the correct schema. The SHA correctness is a runtime concern (marketplace install), not a validate concern.

**Source:** Empirical — ran `claude plugin validate .` in this session against the current repo state.

## Architecture Patterns

### Pattern 1: Edit-in-Place (no sed, direct file rewrite)

These are small JSON files (plugin.json is 13 lines, marketplace.json is 23 lines). The correct approach is a full file rewrite using the Write tool, not sed or string replacement. This eliminates partial-edit risk.

### Pattern 2: Test-First Assertion

The existing `goreleaser_test.go` and `npm_test.go` already assert specific owner strings (`scottkw`) against their respective files. The same pattern should be applied to plugin.json and marketplace.json in a new test: `TestPluginIdentityConsistency` in `internal/distribution/plugin_test.go`.

The test should assert:
1. `plugin.json` author URL, homepage, and repository all contain `scottkw` (not `kencrema`)
2. `marketplace.json` `source.repo` is `scottkw/ui-audit-skill` (not `kencrema/...`)
3. `marketplace.json` `source.sha` is non-empty (not empty string)
4. `claude plugin validate .` succeeds (can be a subprocess call or skipped if claude CLI not guaranteed in CI)

### Anti-Patterns to Avoid

- **Editing go.mod or import paths:** The module is already `github.com/scottkw/ui-audit-skill`. Do not change it — that would break all Go imports.
- **Changing npm package names:** The `@scottkw/` scope is already correct. Changing npm package names after publish is not possible.
- **Hardcoding a specific SHA in the plan:** SHA should be captured at commit time (`git rev-parse HEAD` after the file edits are committed).

## Don't Hand-Roll

| Problem | Don't Build | Use Instead |
|---------|-------------|-------------|
| SHA capture | Custom script to query GitHub API | `git rev-parse HEAD` — the repo is the canonical source |
| JSON editing | jq pipelines or sed | Direct Write tool with full file content |

## Common Pitfalls

### Pitfall 1: SHA becomes stale immediately after edit

**What goes wrong:** You update the SHA to HEAD, then make another commit (e.g., adding the test). Now the SHA no longer matches HEAD.

**Why it happens:** SHA pinning and test writing happen in sequence. If they are separate commits, the SHA in marketplace.json will lag by one commit after the test commit.

**How to avoid:** Either (a) do the SHA update as the very last commit in the plan (after tests are written and passing), or (b) accept that the SHA points to the commit just before the test commit — both are real commits in `scottkw/ui-audit-skill`, which satisfies PLUG-04. The requirement is "resolves to a real commit in the canonical repo," not "resolves to the latest commit."

**Warning signs:** `git log --oneline | head -1` SHA differs from what's in marketplace.json.

### Pitfall 2: claude plugin validate targets the wrong directory

**What goes wrong:** Running `claude plugin validate` without arguments validates the current working directory. If run from a subdirectory, it won't find `.claude-plugin/`.

**How to avoid:** Always run `claude plugin validate .` from the repo root.

### Pitfall 3: Test asserts non-empty SHA without asserting it's a real format

**What goes wrong:** A test that only checks `sha != ""` will pass even if SHA is set to `"placeholder"`.

**How to avoid:** Assert that the SHA matches the hex SHA pattern (40 hex characters): `len(sha) == 40 && isHex(sha)`.

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go `testing` (stdlib) |
| Config file | none — uses `go test` directly |
| Quick run command | `go test ./internal/distribution/... -run TestPlugin -v` |
| Full suite command | `go test ./... -v` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| PLUG-02 | marketplace.json uses `scottkw/ui-audit-skill` as repo | unit | `go test ./internal/distribution/... -run TestPluginIdentityConsistency -v` | No — Wave 0 |
| PLUG-04 | marketplace.json SHA is non-empty 40-char hex string | unit | `go test ./internal/distribution/... -run TestPluginIdentityConsistency -v` | No — Wave 0 |
| PLUG-04 | `claude plugin validate .` passes after changes | smoke | `claude plugin validate .` (manual or subprocess) | No — Wave 0 |

### Sampling Rate

- **Per task commit:** `go test ./internal/distribution/... -v`
- **Per wave merge:** `go test ./... -v`
- **Phase gate:** Full suite green + `claude plugin validate .` passes before `/gsd:verify-work`

### Wave 0 Gaps

- [ ] `internal/distribution/plugin_test.go` — covers PLUG-02, PLUG-04 identity assertions

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | Tests | ✓ | (stdlib test) | — |
| `claude` CLI | `claude plugin validate .` validation | ✓ | 2.1.84 | Skip subprocess, run manually |
| git | SHA capture | ✓ | (system git) | — |

## Standard Stack

This phase has no new library dependencies. All tools are already present:

| Tool | Version | Purpose |
|------|---------|---------|
| Go `testing` stdlib | existing | Plugin identity tests |
| `claude plugin validate` | 2.1.84 | Plugin schema validation |
| git | system | SHA capture (`git rev-parse HEAD`) |

## Code Examples

### plugin.json (target state)

```json
{
  "name": "ui-audit",
  "version": "1.0.0",
  "description": "Three-phase UI/UX audit workflow — diagnose accessibility and UX issues, redesign with bold aesthetics, verify no regressions. Works for React, Vue, Electron, Tauri, Flutter, SwiftUI, and plain HTML/CSS.",
  "author": {
    "name": "Ken",
    "url": "https://github.com/scottkw"
  },
  "homepage": "https://github.com/scottkw/ui-audit-skill",
  "repository": "https://github.com/scottkw/ui-audit-skill",
  "license": "MIT",
  "keywords": ["ui", "ux", "audit", "accessibility", "frontend", "design", "react", "vue", "electron"]
}
```

### marketplace.json (target state — SHA to be captured at commit time)

```json
{
  "name": "ui-audit-skill",
  "owner": {
    "name": "Ken"
  },
  "metadata": {
    "description": "UI/UX audit tools for Claude Code"
  },
  "plugins": [
    {
      "name": "ui-audit",
      "description": "Three-phase UI/UX audit tool — diagnose, redesign, verify.",
      "source": {
        "source": "github",
        "repo": "scottkw/ui-audit-skill",
        "ref": "main",
        "sha": "<HEAD SHA AT COMMIT TIME>"
      },
      "license": "MIT",
      "keywords": ["ui", "ux", "audit", "accessibility", "frontend", "design"]
    }
  ]
}
```

### TestPluginIdentityConsistency (target test structure)

```go
// Source: pattern from internal/distribution/goreleaser_test.go
func TestPluginIdentityConsistency(t *testing.T) {
    root := repoRoot(t)

    // plugin.json must reference scottkw, not kencrema
    pluginJSON := readFile(t, filepath.Join(root, ".claude-plugin", "plugin.json"))
    assertContains(t, pluginJSON, "scottkw", "plugin.json PLUG-02: missing scottkw identity")
    assertNotContains(t, pluginJSON, "kencrema", "plugin.json PLUG-02: stale kencrema identity found")

    // marketplace.json must use scottkw/ui-audit-skill
    marketJSON := readFile(t, filepath.Join(root, ".claude-plugin", "marketplace.json"))
    assertContains(t, marketJSON, "scottkw/ui-audit-skill", "marketplace.json PLUG-04: missing canonical repo")
    assertNotContains(t, marketJSON, "kencrema", "marketplace.json PLUG-04: stale kencrema identity found")

    // SHA must be a 40-character hex string
    var market struct {
        Plugins []struct {
            Source struct{ SHA string `json:"sha"` } `json:"source"`
        } `json:"plugins"`
    }
    if err := json.Unmarshal([]byte(marketJSON), &market); err != nil {
        t.Fatalf("parse marketplace.json: %v", err)
    }
    sha := market.Plugins[0].Source.SHA
    if len(sha) != 40 {
        t.Errorf("marketplace.json PLUG-04: sha %q has length %d, want 40", sha, len(sha))
    }
    for _, c := range sha {
        if !strings.ContainsRune("0123456789abcdef", c) {
            t.Errorf("marketplace.json PLUG-04: sha %q contains non-hex character %q", sha, string(c))
            break
        }
    }
}
```

## Open Questions

1. **SHA timing: which commit to pin?**
   - What we know: The SHA should be a real commit in `scottkw/ui-audit-skill`. The plan has two natural candidates: the commit that fixes the files, or the commit that adds the test.
   - What's unclear: Whether the validator or marketplace resolver cares about recency.
   - Recommendation: Pin the SHA of the commit that updates plugin.json and marketplace.json (the first commit in the plan). The test commit immediately follows. Both are valid real commits.

2. **Does the user need to push to GitHub before validate works end-to-end?**
   - What we know: `claude plugin validate .` only validates JSON schema — it does not fetch the repo. The SHA correctness only matters when someone runs `claude plugin add` from the marketplace.
   - What's unclear: Whether CI should verify this with a network check.
   - Recommendation: No network check needed in CI. Local `claude plugin validate .` is sufficient. Document that SHA validity is a deployment-time concern.

## Sources

### Primary (HIGH confidence)

- Empirical file inspection — `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json`, `go.mod`, `.goreleaser.yaml`, `npm/package.json`, all platform sub-packages
- Empirical test run — `go test ./... -v` — all passing before changes
- Empirical validation — `claude plugin validate .` — passes with current state
- Memory file `/Users/ken/.claude/projects/-Users-ken-dev-ui-audit-skill/memory/user_github.md` — confirms `scottkw` as canonical identity
- `.planning/STATE.md` decisions — confirms `scottkw` as Go module owner and npm scope

### Secondary (MEDIUM confidence)

- `.planning/v1.0-MILESTONE-AUDIT.md` — documents the three-identity gap as GAP-2 (PLUG-02, PLUG-04)

## Metadata

**Confidence breakdown:**

- Identity mapping: HIGH — exhaustive grep of all source files, no ambiguity
- SHA strategy: HIGH — git rev-parse HEAD is the documented approach from STATE.md
- Test pattern: HIGH — directly follows existing goreleaser_test.go / npm_test.go pattern in same package
- validate behavior: HIGH — empirically verified in this session

**Research date:** 2026-03-26
**Valid until:** Stable (plugin.json schema is unlikely to change; SHA strategy is project convention)
