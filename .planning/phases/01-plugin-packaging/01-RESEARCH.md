# Phase 1: Plugin Packaging - Research

**Researched:** 2026-03-26
**Domain:** Claude Code plugin manifest, marketplace distribution, plugin validation
**Confidence:** HIGH (all schema details verified against official Claude Code docs at code.claude.com, fetched 2026-03-26)

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| PLUG-01 | Plugin has valid `plugin.json` manifest with name, version, description, author, keywords | Schema verified — `name` is the only required field; all others are strongly expected for marketplace listing |
| PLUG-02 | Plugin has `marketplace.json` at `.claude-plugin/marketplace.json` for distribution | Location and schema verified — required for `/plugin marketplace add` and `/plugin install` workflows |
| PLUG-03 | Plugin uses semantic versioning in `plugin.json` (version bump triggers update for existing users) | Version field confirmed as the sole update-detection key — same version = no update even if code changed |
| PLUG-04 | Marketplace entry uses source pinning with ref + sha for reproducible installs | `ref` + `sha` fields on `github` source type confirmed; 40-char SHA required for exact-commit pinning |
</phase_requirements>

---

## Summary

Phase 1 wraps the existing `skills/ui-audit/SKILL.md` — which already works as a standalone skill — as a proper Claude Code marketplace plugin. This involves creating two new files: `.claude-plugin/plugin.json` (the plugin manifest) and `.claude-plugin/marketplace.json` (the distribution catalog). No workflow logic changes; this is pure packaging.

The official Claude Code plugin system (v2.1.84 confirmed installed) has a clear, well-documented schema. The only required field in `plugin.json` is `name` (kebab-case). All other metadata fields (`version`, `description`, `author`, `keywords`) are strongly expected for marketplace listing and update detection. The `skills/` directory must remain at the plugin root — NOT inside `.claude-plugin/` — which matches the existing project structure perfectly.

Source pinning uses the `github` source type with both `ref` (branch/tag) and `sha` (full 40-character commit hash) fields in the marketplace plugin entry. This is a direct field addition to the existing source object in `marketplace.json`. Version bumping is the only mechanism for Claude Code to detect and deliver updates to existing users — this must be in `plugin.json`, not `marketplace.json` (or in one place only; `plugin.json` silently wins if both are set).

**Primary recommendation:** Create `.claude-plugin/plugin.json` with name/version/description/author/keywords, and `.claude-plugin/marketplace.json` with a `github` source entry pinned via `ref` + `sha`. Validate with `claude plugin validate .` before committing. The existing `skills/ui-audit/` structure is already correct and requires no changes.

---

## Project Constraints (from CLAUDE.md)

### From project CLAUDE.md (ui-audit-skill)

- **Plugin format**: Must conform to Claude Code's `.claude-plugin/plugin.json` spec for marketplace submission
- **No runtime dependencies**: The skill must remain zero-dependency (no package.json, no node_modules)
- **GSD workflow**: Use `/gsd:quick` or `/gsd:execute-phase` before making repo edits
- **Naming**: Use `kebab-case` for all files; skill canonical name is `ui-audit`
- **File naming convention**: Report files use prefix `ui-audit-`; planning files use UPPERCASE.md

### From global CLAUDE.md

- **Virtual environment**: Always use venv for Python (not applicable to this phase — no Python)
- **pnpm preferred**: Node package manager preference (not applicable — no package.json in this project)
- **LSP over grep**: Use LSP tools for code navigation when available

---

## Standard Stack

### Core
| File | Location | Purpose | Required |
|------|----------|---------|---------|
| `plugin.json` | `.claude-plugin/plugin.json` | Plugin manifest — metadata, version, component paths | Yes (for marketplace) |
| `marketplace.json` | `.claude-plugin/marketplace.json` | Distribution catalog — lists plugins and their sources | Yes (for `/plugin install`) |
| `SKILL.md` | `skills/ui-audit/SKILL.md` | Skill definition — already exists and is correct | Yes (existing) |

### No installation needed

This phase involves only JSON and Markdown files. No packages to install. No build tools. No dependencies.

```bash
# Validate after creating files:
claude plugin validate .
```

### Current project state
The project currently has:
- `skills/ui-audit/SKILL.md` — exists and correct
- `install.sh`, `install.ps1`, `install.mjs` — existing scripts, untouched by this phase
- `.claude-plugin/` — does NOT exist yet, must be created

---

## Architecture Patterns

### Recommended Plugin Structure

```
ui-audit-skill/                     # plugin root (= repo root)
├── .claude-plugin/                 # metadata directory — ONLY plugin.json lives here
│   ├── plugin.json                 # plugin manifest (PLUG-01)
│   └── marketplace.json            # distribution catalog (PLUG-02)
├── skills/                         # skills directory — at plugin root (NOT in .claude-plugin/)
│   └── ui-audit/                   # skill name becomes /ui-audit-skill:ui-audit
│       └── SKILL.md                # existing — no changes needed
├── install.sh                      # existing installer — untouched
├── install.mjs                     # existing installer — untouched
├── install.ps1                     # existing installer — untouched
└── README.md                       # existing docs — untouched
```

### Pattern 1: Minimal Valid plugin.json

**What:** The smallest valid manifest that satisfies PLUG-01 and PLUG-03.

**When to use:** Always — this is the canonical starting point.

```json
// Source: https://code.claude.com/docs/en/plugins-reference (fetched 2026-03-26)
{
  "name": "ui-audit",
  "version": "1.0.0",
  "description": "Three-phase UI/UX audit tool — diagnose, redesign, verify. Works for React, Vue, Electron, Tauri, Flutter, and any frontend codebase.",
  "author": {
    "name": "Ken",
    "url": "https://github.com/ken"
  },
  "keywords": ["ui", "ux", "audit", "accessibility", "frontend", "design"]
}
```

**Key rules enforced by official docs:**
- `name` is the ONLY required field
- `name` must be kebab-case (lowercase, digits, hyphens only) — enforced at marketplace sync, not at local install; `claude plugin validate` catches this
- `version` is the update-detection key — Claude Code uses this to decide whether to deliver an update to existing users
- Set version in `plugin.json` OR `marketplace.json` — NOT both. `plugin.json` silently wins if both are set.

### Pattern 2: marketplace.json with GitHub source pinning

**What:** The distribution catalog satisfying PLUG-02 and PLUG-04.

**When to use:** Required for `/plugin marketplace add` and `/plugin install` workflows.

```json
// Source: https://code.claude.com/docs/en/plugin-marketplaces (fetched 2026-03-26)
{
  "name": "ui-audit-skill",
  "owner": {
    "name": "Ken"
  },
  "plugins": [
    {
      "name": "ui-audit",
      "description": "Three-phase UI/UX audit tool — diagnose, redesign, verify.",
      "source": {
        "source": "github",
        "repo": "owner/ui-audit-skill",
        "ref": "main",
        "sha": "a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0"
      },
      "keywords": ["ui", "ux", "audit", "accessibility", "frontend", "design"],
      "license": "MIT"
    }
  ]
}
```

**Key rules enforced by official docs:**
- `name` (marketplace name): required, kebab-case, must NOT be a reserved name (e.g., `claude-plugins-official` is reserved)
- `owner.name`: required
- `plugins[].name`: required, kebab-case
- `plugins[].source`: required — use `github` source type for the project's GitHub repo
- `ref`: branch or tag name (e.g., `"main"`, `"v1.0.0"`)
- `sha`: full 40-character commit hash (NOT shortened) for reproducible exact-commit pinning (PLUG-04)
- Do NOT set `version` in marketplace entry if `plugin.json` already declares it

**Critical note on relative paths vs github source:**
The project description says "own GitHub marketplace" (from STATE.md decisions). Use `github` source type in the marketplace.json plugins entry, NOT a relative path like `"./"`  — relative paths fail when users add the marketplace via a direct URL rather than via git clone. The `github` source type works for both URL-based and git-based marketplace adds.

### Pattern 3: Skill namespace behavior

Plugin name determines how the skill appears to users. The plugin `name` field creates a namespace prefix:
- Plugin name: `"ui-audit"` → skill invoked as `/ui-audit:ui-audit` (plugin:skill)
- Plugin name: `"ui-audit-skill"` → skill invoked as `/ui-audit-skill:ui-audit`

**The existing SKILL.md invocation section says `/ui-audit`.** Standalone (non-plugin) skills use short names like `/ui-audit`. Plugin skills use namespaced names like `/ui-audit:ui-audit`.

**Decision needed (Claude's discretion):** The planner must choose the plugin `name` field. Options:
1. Name the plugin `"ui-audit"` → namespaced invocation: `/ui-audit:ui-audit` (redundant)
2. Name the plugin `"ui-audit-skill"` (matches repo name) → invocation: `/ui-audit-skill:ui-audit`
3. Keep invocation familiar by naming the skill something else (but SKILL.md frontmatter `name` is separate)

The marketplace install command format is: `/plugin install ui-audit@ui-audit-skill` (plugin-name@marketplace-name). The marketplace `name` field should also be kebab-case and descriptive.

### Anti-Patterns to Avoid

- **Components in .claude-plugin/:** Placing `skills/`, `commands/`, or `agents/` inside `.claude-plugin/` instead of the plugin root. Plugin loads with no error but skills are invisible.
- **Version in both files:** Setting `version` in both `plugin.json` AND marketplace entry. `plugin.json` silently wins; marketplace version is ignored. Creates false confidence that marketplace controls the version.
- **Non-kebab-case name:** Using underscores, spaces, or uppercase in `name` field. Local install works fine but Claude.ai marketplace sync silently rejects it.
- **Relative path source in marketplace.json:** Using `"source": "./"` points to a local path that only works when users add the marketplace via git clone. URL-based marketplace adds silently fail.
- **SHA shorter than 40 characters:** Using a short commit hash (e.g., `b099665`) in the `sha` field. Must be the full 40-character SHA.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Plugin validation | Custom JSON schema checker | `claude plugin validate .` | Official validator catches kebab-case warnings, structural errors, hooks.json issues — all the non-obvious failure modes |
| Version tracking | Custom changelog parser | Semantic version in `plugin.json` + CHANGELOG.md | Claude Code reads `plugin.json` directly; no custom tracking needed |
| Source pinning logic | Custom hash management | `ref` + `sha` fields in marketplace source entry | Built-in feature; Claude Code handles cache invalidation |
| Plugin testing locally | Deploy to GitHub to test | `claude --plugin-dir ./` flag | Load plugin in-place for development without installing |

**Key insight:** This phase is nearly all configuration authoring. The Claude Code tooling handles validation, caching, update detection, and installation. The only "code" to write is two JSON files and a test run of `claude plugin validate .`.

---

## Common Pitfalls

### Pitfall 1: Plugin Version Not Bumped — Silent Cache Miss
**What goes wrong:** Existing users never see updates because Claude Code uses the version string to determine whether the local cache is stale. Same version string = no update, even if code changed.
**Why it happens:** `version` looks like cosmetic metadata. Easy to forget in quick fixes.
**How to avoid:** Treat version bump as mandatory in every release. Start at `1.0.0`.
**Warning signs:** User reports bug you fixed is still occurring after `/plugin update`.

### Pitfall 2: Version Set in Both Files
**What goes wrong:** `plugin.json` silently wins. The marketplace version is ignored without any warning. Version displayed in UI may differ from what marketplace advertises.
**Why it happens:** Schema allows both; the "silently wins" behavior isn't obvious.
**How to avoid:** Set version in `plugin.json` only. Omit `version` from marketplace plugin entries.
**Warning signs:** Bumping version in `marketplace.json` has no effect on client installs.

### Pitfall 3: Plugin Name Not Kebab-Case — Marketplace Sync Rejection
**What goes wrong:** Plugin installs fine locally but is silently rejected during Claude.ai marketplace sync. `claude plugin validate` reports a warning (non-blocking), not an error.
**Why it happens:** Claude Code accepts non-kebab-case at install time but the sync enforces stricter rules.
**How to avoid:** Use only lowercase letters, digits, and hyphens. Run `claude plugin validate .` before every push.
**Warning signs:** Plugin doesn't appear in public marketplace listing after submission.

### Pitfall 4: Skills Directory Inside .claude-plugin/
**What goes wrong:** Plugin loads without errors but `/ui-audit:ui-audit` is never available. `claude --debug` shows no skills registered.
**Why it happens:** `.claude-plugin/` feels like "the plugin folder" so everything ends up inside it. Only `plugin.json` belongs there.
**How to avoid:** `skills/` must be at the plugin root. Current project structure is already correct — don't move anything.
**Warning signs:** Plugin installs, no error, but skill doesn't appear in `/help`.

### Pitfall 5: Relative Path Source for Marketplace Entry
**What goes wrong:** Users who add the marketplace via a direct URL to `marketplace.json` get "path not found" errors. Only git-based adds work.
**Why it happens:** URL-based marketplace distribution downloads only `marketplace.json` — relative paths can't resolve without the full repo.
**How to avoid:** Use `github` source type in the plugin entry. Works for both URL-based and git-based adds.
**Warning signs:** Users report plugin install failures when adding via URL but not via `owner/repo` shorthand.

### Pitfall 6: Reserved Marketplace Name
**What goes wrong:** Marketplace creation fails or is blocked if the `name` field uses a reserved identifier.
**Why it happens:** Anthropic reserves common names to prevent impersonation.
**Reserved names (confirmed from docs):** `claude-code-marketplace`, `claude-code-plugins`, `claude-plugins-official`, `anthropic-marketplace`, `anthropic-plugins`, `agent-skills`, `knowledge-work-plugins`, `life-sciences`
**How to avoid:** Use a project-specific name like `ui-audit-skill` (matches repo name).

---

## Code Examples

Verified from official Claude Code docs (code.claude.com, 2026-03-26):

### Complete plugin.json for ui-audit
```json
{
  "name": "ui-audit",
  "version": "1.0.0",
  "description": "Three-phase UI/UX audit workflow — diagnose accessibility and UX issues, redesign with bold aesthetics, verify no regressions. Works for React, Vue, Electron, Tauri, Flutter, SwiftUI, and plain HTML/CSS.",
  "author": {
    "name": "Ken",
    "url": "https://github.com/kencrema"
  },
  "homepage": "https://github.com/kencrema/ui-audit-skill",
  "repository": "https://github.com/kencrema/ui-audit-skill",
  "license": "MIT",
  "keywords": ["ui", "ux", "audit", "accessibility", "frontend", "design", "react", "vue", "electron"]
}
```

### Complete marketplace.json for ui-audit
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
        "repo": "kencrema/ui-audit-skill",
        "ref": "main",
        "sha": "FULL_40_CHAR_SHA_HERE"
      },
      "license": "MIT",
      "keywords": ["ui", "ux", "audit", "accessibility", "frontend", "design"]
    }
  ]
}
```

### Local development test command
```bash
# Source: https://code.claude.com/docs/en/plugins (fetched 2026-03-26)
# Test plugin without installing — loads from current directory
claude --plugin-dir .

# Then inside Claude Code:
# /reload-plugins        (pick up changes without restarting)
# /ui-audit:ui-audit     (invoke the namespaced skill)
# /help                  (verify skill appears in listing)
```

### Validate before pushing
```bash
# Source: https://code.claude.com/docs/en/plugin-marketplaces (fetched 2026-03-26)
claude plugin validate .
```

### Get current git SHA for pinning
```bash
git rev-parse HEAD
# Returns: full 40-character SHA to use in marketplace.json "sha" field
```

### Install sequence for users (end state)
```bash
# User adds the marketplace:
/plugin marketplace add kencrema/ui-audit-skill

# User installs the plugin:
/plugin install ui-audit@ui-audit-skill

# Plugin installed to user scope by default (~/.claude/settings.json)
# Project-scoped install (shared via version control):
claude plugin install ui-audit@ui-audit-skill --scope project
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `.claude/commands/` standalone skills with short names like `/ui-audit` | Plugin skills with namespaced names like `/ui-audit:ui-audit` | Skills vs plugins distinction established in Claude Code | Skills installed to `~/.claude/skills/` still work with short names; marketplace plugins require namespaced invocation |
| `.cursorrules` single file | `.cursor/rules/*.mdc` files with frontmatter | Cursor 2025 | Old format deprecated and will not load |
| No validation tooling | `claude plugin validate .` official CLI command | Available in Claude Code 1.0.33+ | Catches structural and schema errors before distribution |

**Deprecated/outdated:**
- `skills/` as a direct install to `~/.claude/skills/`: still functional for manual installs; NOT how the marketplace plugin system works. This project supports BOTH (manual install via install.sh AND marketplace plugin install). They are separate workflows.

---

## Open Questions

1. **Plugin `name` field vs skill invocation UX**
   - What we know: Plugin `name` becomes the namespace prefix. A plugin named `"ui-audit"` makes the skill invocable as `/ui-audit:ui-audit` (redundant-looking). A plugin named `"ui-audit-skill"` makes it `/ui-audit-skill:ui-audit`.
   - What's unclear: The existing README and SKILL.md document `/ui-audit` as the invocation. The plugin system changes this to a namespaced form. This is a UX change for existing users who installed via the manual script.
   - Recommendation: Name the plugin `"ui-audit"` for the most natural feel. The skill invocation `/ui-audit:ui-audit` is slightly redundant but consistent. Alternatively, the planner could explore if there is a way to alias, but the official docs don't mention aliasing.

2. **Marketplace name collision risk**
   - What we know: The marketplace `name` field must be unique and not impersonate official Anthropic marketplaces. Reserved names are listed.
   - What's unclear: Whether `"ui-audit-skill"` (the proposed marketplace name matching the repo name) is available or blocked. It is not in the reserved list.
   - Recommendation: Use `"ui-audit-skill"` — not in the reserved list, matches repo name, clearly not an impersonation.

3. **SHA update workflow**
   - What we know: The `sha` field in `marketplace.json` must be updated every time the main branch advances. Otherwise, the pinned install doesn't get the latest code even after a version bump.
   - What's unclear: Whether there is a CI-based automation pattern for keeping SHA in sync, or whether this is a manual step.
   - Recommendation: Treat SHA update + version bump as a paired operation in every release. Document this in CHANGELOG.md or a release checklist. This is a process concern, not a technical blocker for Phase 1.

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| `claude` CLI | `claude plugin validate .`, local plugin testing | Yes | 2.1.84 | None needed |
| git | SHA extraction (`git rev-parse HEAD`), source pinning | Yes | system git | None needed |

No missing dependencies. This phase is pure file creation + validation.

---

## Validation Architecture

### Test Framework

No automated test framework applies to this phase. All validation is via the Claude Code CLI.

| Property | Value |
|----------|-------|
| Framework | `claude plugin validate` (official CLI, not a test framework) |
| Config file | None — validator reads `.claude-plugin/` and `skills/` directly |
| Quick run command | `claude plugin validate .` |
| Full suite command | `claude plugin validate . && claude --plugin-dir . --print "list skills"` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | Notes |
|--------|----------|-----------|-------------------|-------|
| PLUG-01 | `plugin.json` has valid name, version, description, author, keywords | Validation | `claude plugin validate .` | Catches missing fields, invalid name format |
| PLUG-02 | `marketplace.json` exists at correct path and is valid | Validation | `claude plugin validate .` | Validates marketplace schema |
| PLUG-03 | Version bump in `plugin.json` triggers update for existing users | Manual smoke test | Install plugin at v1.0.0, bump to v1.0.1, run `/plugin update` | Cannot automate without two separate Claude Code sessions |
| PLUG-04 | Marketplace entry has `ref` + `sha` source pinning | Validation + manual | `claude plugin validate .` + inspect marketplace.json | Verify `sha` is 40 chars and matches a real commit: `git rev-parse HEAD` |

### Sampling Rate
- **Per task commit:** `claude plugin validate .`
- **Phase gate:** `claude plugin validate .` with zero warnings + `claude --plugin-dir .` (skill appears in `/help`)

### Wave 0 Gaps

None — no test framework setup needed. The validator is the installed Claude Code CLI (already available at v2.1.84).

---

## Sources

### Primary (HIGH confidence)
- `https://code.claude.com/docs/en/plugins-reference` — Complete plugin manifest schema, all fields, component paths, environment variables, version management rules (fetched 2026-03-26)
- `https://code.claude.com/docs/en/plugin-marketplaces` — Complete marketplace.json schema, all source types (github, git-subdir, url, npm), `ref`+`sha` pinning, reserved names, strict mode, troubleshooting (fetched 2026-03-26)
- `https://code.claude.com/docs/en/plugins` — Plugin creation walkthrough, directory structure rules, "only plugin.json in .claude-plugin/" warning (fetched 2026-03-26)
- `.planning/research/FEATURES.md` — Prior project research on plugin packaging (fetched from project, 2026-03-26)
- `.planning/research/PITFALLS.md` — Prior project research on plugin distribution pitfalls (fetched from project, 2026-03-26)
- `claude --version` — Confirmed v2.1.84 installed on this machine; `claude plugin validate --help` confirmed command exists

### Secondary (MEDIUM confidence)
- `.planning/codebase/STACK.md`, `ARCHITECTURE.md` — Project-specific context on existing skill structure and zero-dependency constraint

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — two JSON files, official schema verified from docs
- Architecture: HIGH — directory structure rules confirmed from official docs, current project structure already compliant
- Pitfalls: HIGH — all major pitfalls confirmed from official docs and prior project research

**Research date:** 2026-03-26
**Valid until:** 2026-06-26 (stable Claude Code plugin spec; check if major Claude Code version released)
