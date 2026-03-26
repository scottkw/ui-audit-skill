# Feature Research

**Domain:** Multi-platform AI coding tool skill — Claude Code plugin + platform rule files + npm installer + Go CLI
**Researched:** 2026-03-26
**Confidence:** HIGH (Claude Code plugin schema verified against official docs; platform formats verified via official docs and live pages)

---

## Feature Landscape

### Table Stakes (Users Expect These)

Features users assume exist. Missing these = product feels incomplete.

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| Valid `plugin.json` manifest | Claude Code refuses to load plugins without it; validator blocks on missing `name` field | LOW | Only `name` is required. `version`, `description`, `author` are strongly expected for marketplace listing. kebab-case enforced. |
| Semantic versioning in plugin manifest | Claude Code uses version to detect updates — same version = no update, even if code changed | LOW | Set in `plugin.json` OR `marketplace.json`, not both. `plugin.json` silently wins if duplicated. |
| `SKILL.md` in `skills/<name>/` directory | Standard discovery path; if absent, skill is invisible | LOW | `SKILL.md` frontmatter supports `description` and `disable-model-invocation`. Supporting files (`reference.md`, `scripts/`) are optional but expected for complex skills. |
| `marketplace.json` at `.claude-plugin/marketplace.json` | Required for distribution via `/plugin marketplace add`; file must exist at exact path | LOW | Required fields: `name` (kebab-case), `owner.name`, `plugins[]` with `name` + `source` per entry. |
| Plugin source pinning | Users and teams need reproducible installs; unpinned = broken updates | LOW | Use `ref` (branch/tag) + `sha` (40-char commit) in source entries. GitHub, git URL, git-subdir, npm all support both. |
| Cursor `.cursor/rules/*.mdc` files | `.cursorrules` is deprecated as of 2025; users on current Cursor will not pick up old format | LOW | YAML frontmatter with `description`, `globs`, `alwaysApply`. Multiple composable `.mdc` files preferred over one large file. |
| Windsurf `.windsurf/rules/*.md` files | Windsurf Cascade reads rules from this directory; `.windsurfrules` is the legacy single-file path | LOW | Plain markdown. Bullet points and numbered lists parse better than prose paragraphs. XML tags can group related rules. |
| Codex `AGENTS.md` at project root | Codex reads this before doing any work. Missing = no persistent context injected | LOW | Standard markdown, no required frontmatter. Max 32 KiB by default. Codex skips empty files silently. |
| Continue.dev `.continue/rules/*.md` files | Continue reads rules from this directory; no legacy single-file path | LOW | YAML frontmatter: `name` (required), `globs`, `regex`, `description`, `alwaysApply`. Files load lexicographically — prefix with numbers for ordering control. |
| Identical report output across invocation methods | Users who mix skill + CLI invocations will diff outputs; mismatched headings break any downstream tooling built for one format | HIGH | `.ui-audit/` directory with consistent heading structure, table schemas, and field names. Must be spec'd explicitly and tested. |
| First-run API key prompt (Go CLI) | Users expect a guided setup — a bare error about a missing env var feels broken | MEDIUM | Prompt on first run, save to `~/.ui-audit/config`. `ANTHROPIC_API_KEY` env var overrides. Standard pattern in AI CLI tools. |
| Cross-platform binary distribution | Go CLI installed via `brew`, direct download, or npm wrapper must work on macOS, Windows, Linux without Go toolchain | MEDIUM | GoReleaser handles build matrix (GOOS/GOARCH), GitHub Releases hosting, checksums, Homebrew tap, Scoop manifest. |
| npm `bin` command for CLI installation | `npx ui-audit` or global `npm install -g` must work; users expect this for Node-ecosystem tools | MEDIUM | `"bin"` field in `package.json` pointing to a JS wrapper or the compiled Go binary via a postinstall download. |
| `install`, `update`, `uninstall` npm commands | Users installing via npm expect lifecycle management to mirror what Claude Code's `/plugin install` provides | MEDIUM | npm package needs explicit subcommands or postinstall + preuninstall hooks. |

### Differentiators (Competitive Advantage)

Features that set the product apart. Not required, but valuable.

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| `userConfig` prompting in `plugin.json` | Users get guided setup at plugin enable time instead of needing to edit `settings.json` manually; sensitive values go to system keychain | MEDIUM | Schema: `{ key: { description, sensitive } }`. Values injected as `${user_config.KEY}` in hook commands and MCP configs, exported as `CLAUDE_PLUGIN_OPTION_<KEY>` to subprocesses. Not available in skill content for sensitive values. |
| Glob-scoped platform rules | Cursor/Continue rules that only activate for frontend files (`**/*.tsx`, `**/*.vue`) reduce noise for unrelated work | LOW | Cursor: `globs` in `.mdc` frontmatter. Continue: `globs` + `regex` fields. Windsurf: no frontmatter glob support — rules are workspace-wide. Codex: no glob scoping in AGENTS.md format. |
| `SessionStart` hook for dependency bootstrapping | Plugin can verify and install runtime deps (e.g., node_modules) on first use rather than requiring a separate setup step | MEDIUM | Recommended pattern: `diff` bundled `package.json` against `${CLAUDE_PLUGIN_DATA}/package.json`, run `npm install` if different. `${CLAUDE_PLUGIN_DATA}` persists across plugin updates; `${CLAUDE_PLUGIN_ROOT}` does not. |
| Plugin scope targeting for team rollout | `--scope project` writes to `.claude/settings.json` (version-controlled); teams get the plugin without per-developer setup | LOW | Combined with `extraKnownMarketplaces` in `.claude/settings.json` for zero-friction team adoption. |
| Homebrew tap + Scoop manifest for Go CLI | Users on macOS/Windows who prefer package managers over raw binaries will use this as the primary install path | MEDIUM | GoReleaser generates Homebrew formula and Scoop manifest automatically from `.goreleaser.yaml`. Requires a `homebrew-tap` repo. |
| Staged install with `INSTALL-<HOST>.md` guidance | For platforms where file paths are unstable (Copilot, VS Code), staged install + instructions file is more reliable than silent write | MEDIUM | Pattern documented by spknowledge.com for agent skills distribution. Prevents silent corruption on platforms that change config file locations between releases. |
| `--list-skills` and `--list-hosts` discovery commands | Users want to know what's available before committing to an install | LOW | npm CLI pattern: `npx ui-audit --list-skills`, `npx ui-audit --list-hosts`. Low implementation cost, high discoverability value. |

### Anti-Features (Commonly Requested, Often Problematic)

Features that seem good but create problems.

| Feature | Why Requested | Why Problematic | Alternative |
|---------|---------------|-----------------|-------------|
| Postinstall script that writes config files automatically | "Zero friction" install — no manual steps | npm `postinstall` is a major security attack vector; Bun disables it by default; security-conscious teams run `npm install --ignore-scripts`. Silent writes to `~/.config/` also break on read-only CI containers. | Explicit `npx ui-audit install` subcommand that users run intentionally, or staged install with `INSTALL-<HOST>.md` guidance file. |
| Global `.cursorrules` file | Legacy single-file format is simpler to maintain | Deprecated in Cursor 2025; won't load on current Cursor versions. Multi-file `.mdc` approach is current standard. | Write `.cursor/rules/ui-audit.mdc` with proper frontmatter. |
| Single monolithic AGENTS.md / rules file per platform | Easier to maintain one file | Large files hit the 32 KiB Codex limit; hard to update individual sections; poor discoverability for users skimming the file | Separate files per concern: `AGENTS.md` for high-level context, `.cursor/rules/ui-audit.mdc` for platform-specific behavior, layered AGENTS.md in subdirectories for specialized overrides. |
| Runtime API key storage in plain text in project directory | Convenient for CI scenarios | API keys in project-level files get committed to version control accidentally | `~/.ui-audit/config` for persistent storage; `ANTHROPIC_API_KEY` env var for CI; `${CLAUDE_PLUGIN_DATA}` for plugin-scoped secrets; `plugin.json` `userConfig.sensitive: true` routes to system keychain. |
| Version field in both `plugin.json` and `marketplace.json` | Seems like belt-and-suspenders versioning | `plugin.json` silently wins — marketplace version is ignored without warning. Creates false confidence that marketplace controls the version. | Set version in `plugin.json` only. Omit from `marketplace.json` entirely for non-relative-path plugins. |
| Hooks field in `plugin.json` alongside `hooks/hooks.json` | Seems like either location should work | Claude Code v2.1+ auto-loads `hooks/hooks.json` by convention. Declaring hooks in `plugin.json` AND having `hooks/hooks.json` creates a conflict and the plugin fails to load. | Use `hooks/hooks.json` exclusively. Do not add a `hooks` field to `plugin.json`. |
| CI/CD pipeline integration in initial release | Power users want this immediately | CI usage patterns aren't known until the tool is adopted. Building pipeline integrations before the report format is stable means rework when format evolves. | Defer until CLI is stable and user patterns emerge (explicitly in PROJECT.md Out of Scope). |

---

## Feature Dependencies

```
[Valid plugin.json manifest]
    └──required by──> [Marketplace listing]
                           └──required by──> [Plugin source pinning]
                                                 └──enables──> [Team rollout via project scope]

[SKILL.md in skills/<name>/]
    └──required by──> [Three-phase audit workflow]
                           └──produces──> [.ui-audit/ report output]
                                              └──must match──> [Go CLI report output]

[First-run API key prompt]
    └──required before──> [Go CLI invocation]

[Cross-platform binary distribution]
    └──required by──> [npm bin command]
                          └──required by──> [install/update/uninstall npm commands]

[Cursor .mdc rules]
    └──uses glob scoping──> [frontend file detection]
                                └──same logic as──> [framework auto-detection in SKILL.md]

[SessionStart hook]
    └──uses──> [${CLAUDE_PLUGIN_DATA} persistence]
                   └──survives──> [plugin updates]
                                      └──decoupled from──> [${CLAUDE_PLUGIN_ROOT} (changes on update)]

[userConfig in plugin.json]
    └──sensitive values route to──> [system keychain]
    └──non-sensitive values stored in──> [settings.json pluginConfigs]
    └──both exported as──> [CLAUDE_PLUGIN_OPTION_<KEY> env vars]
```

### Dependency Notes

- **Identical report format requires explicit spec before CLI is written:** The Go CLI and SKILL.md produce `.ui-audit/` reports independently. If the format drifts, tooling built for one breaks on the other. The format contract must be written down (headings, table columns, field names) before CLI work begins.
- **Platform rule files are independent of each other:** Cursor, Windsurf, Codex, Continue.dev rules have no shared format. Each platform file can be written and tested in isolation. No sequencing requirement between them.
- **npm binary wrapper depends on Go binary being built first:** The npm package's `bin` entry either shells out to a downloaded binary or wraps a pre-built one. The Go CLI must reach a stable distribution point before the npm wrapper is useful.
- **`hooks/hooks.json` must not conflict with `plugin.json` hooks field:** These are mutually exclusive. Pick one location. `hooks/hooks.json` is the convention; do not declare hooks in `plugin.json`.

---

## MVP Definition

### Launch With (v1)

Minimum viable product — what's needed to validate the concept.

- [ ] `plugin.json` with `name`, `version`, `description`, `author`, `keywords` — required for marketplace submission and update detection
- [ ] `marketplace.json` at `.claude-plugin/marketplace.json` — required for `/plugin marketplace add ken-org/ui-audit-skill`
- [ ] `skills/ui-audit/SKILL.md` with correct frontmatter — existing, needs verification against current schema
- [ ] Plugin source pinned with `ref` + `sha` in marketplace entry — reproducible team installs
- [ ] `.cursor/rules/ui-audit.mdc` with YAML frontmatter and frontend file globs — Cursor is the largest platform
- [ ] `.windsurf/rules/ui-audit.md` — plain markdown, Windsurf is second-largest
- [ ] `AGENTS.md` at project root — Codex format, plain markdown
- [ ] `.continue/rules/ui-audit.md` with `name`, `globs`, `alwaysApply` frontmatter — Continue.dev
- [ ] Go CLI first-run prompt saving to `~/.ui-audit/config` with `ANTHROPIC_API_KEY` override
- [ ] Go CLI produces byte-compatible `.ui-audit/` report structure matching SKILL.md output
- [ ] Cross-platform binaries via GoReleaser (macOS arm64/amd64, Windows amd64, Linux amd64)
- [ ] npm package with explicit `npx ui-audit install` subcommand (not postinstall)

### Add After Validation (v1.x)

Features to add once core is working.

- [ ] `userConfig` in `plugin.json` for API key prompting at plugin enable time — add when user feedback indicates env var setup is friction
- [ ] Homebrew tap for Go CLI — add once binary distribution is stable and macOS usage is confirmed
- [ ] `SessionStart` hook for dependency checks — add if skill gains runtime dependencies
- [ ] Glob-scoped rules per framework (React vs Vue vs Tauri) — add once base rules are validated
- [ ] `--list-skills` / `--list-hosts` discovery commands in npm CLI — add after install command is used

### Future Consideration (v2+)

Features to defer until product-market fit is established.

- [ ] Scoop manifest for Windows package manager — defer; macOS Homebrew tap first
- [ ] Private registry support in npm package — defer; unnecessary until enterprise use cases emerge
- [ ] `PreToolUse` hook for live audit gating — defer; requires understanding actual usage patterns first
- [ ] CI/CD pipeline integration — explicitly out of scope per PROJECT.md until CLI is stable

---

## Feature Prioritization Matrix

| Feature | User Value | Implementation Cost | Priority |
|---------|------------|---------------------|----------|
| Valid `plugin.json` + `marketplace.json` | HIGH | LOW | P1 |
| Semantic versioning in plugin manifest | HIGH | LOW | P1 |
| Platform rule files (Cursor, Windsurf, Codex, Continue.dev) | HIGH | LOW | P1 |
| Identical report format spec (skill + CLI) | HIGH | MEDIUM | P1 |
| First-run API key prompt (Go CLI) | HIGH | MEDIUM | P1 |
| Cross-platform Go binary distribution | HIGH | MEDIUM | P1 |
| npm package with install subcommand | HIGH | MEDIUM | P1 |
| Plugin source pinning | MEDIUM | LOW | P2 |
| Glob-scoped rules per framework | MEDIUM | LOW | P2 |
| `userConfig` plugin-level prompting | MEDIUM | MEDIUM | P2 |
| Homebrew tap | MEDIUM | MEDIUM | P2 |
| `SessionStart` hook for dep bootstrapping | LOW | MEDIUM | P3 |
| `--list-skills` / `--list-hosts` discovery | LOW | LOW | P3 |
| Staged install with `INSTALL-<HOST>.md` | LOW | LOW | P3 |

**Priority key:**
- P1: Must have for launch
- P2: Should have, add when possible
- P3: Nice to have, future consideration

---

## Competitor Feature Analysis

| Feature | Similar tools (agent skill installers) | Our Approach |
|---------|----------------------------------------|--------------|
| Platform rule files | Most ship only one platform (Cursor-only or Claude-only) | Ship all four major platforms (Cursor, Windsurf, Codex, Continue.dev) from same source |
| Distribution channel | Git clone or copy-paste instructions | npm package + GoReleaser binaries + Claude marketplace — three independent install paths |
| Report persistence | Session-only context, no disk output | `.ui-audit/` directory with structured markdown files that survive session boundaries |
| Framework detection | Generic instructions, no framework awareness | Auto-detection of React, Vue, Wails, Tauri, Electron, Flutter, SwiftUI (existing in SKILL.md) |
| Audit intelligence | Bundled static rules | Orchestrates external plugins (`ui-ux-pro-max`, `frontend-design`) — no bundled design rules |

---

## Platform Format Summary

Quick reference for implementers writing rule files.

| Platform | File Location | Format | Frontmatter | Glob Scope | Notes |
|----------|--------------|--------|-------------|------------|-------|
| Claude Code | `skills/ui-audit/SKILL.md` | Markdown | `description`, `disable-model-invocation` | N/A — plugin system handles activation | Auto-discovered in `skills/` directory |
| Cursor | `.cursor/rules/*.mdc` | Markdown (.mdc extension) | `description`, `globs`, `alwaysApply` | Yes — `globs` field | `.cursorrules` deprecated 2025 |
| Windsurf | `.windsurf/rules/*.md` | Plain Markdown | None | No — workspace-wide | Bullets/numbered lists parse better than prose |
| Codex | `AGENTS.md` | Plain Markdown | None | No | Max 32 KiB; layered by directory proximity; `AGENTS.override.md` takes priority |
| Continue.dev | `.continue/rules/*.md` | Markdown | `name` (required), `globs`, `regex`, `description`, `alwaysApply` | Yes — `globs` + `regex` fields | Load lexicographically; prefix files with numbers to control order |

---

## Sources

- [Claude Code Plugins Reference — official docs](https://code.claude.com/docs/en/plugins-reference) — HIGH confidence, fetched 2026-03-26
- [Claude Code Plugin Marketplaces — official docs](https://code.claude.com/docs/en/plugin-marketplaces) — HIGH confidence, fetched 2026-03-26
- [OpenAI Codex AGENTS.md — official docs](https://developers.openai.com/codex/guides/agents-md) — HIGH confidence, fetched 2026-03-26
- [Continue.dev Rules — official docs](https://docs.continue.dev/customize/deep-dives/rules) — HIGH confidence, fetched 2026-03-26
- [Cursor .mdc format — multiple verified sources](https://www.agentrulegen.com/guides/cursor-rules-guide) — HIGH confidence (confirmed by multiple current sources)
- [Windsurf rules format — official docs + community](https://docs.windsurf.com/windsurf/cascade/workflows) — MEDIUM confidence (format confirmed, frontmatter schema not in official docs)
- [GoReleaser cross-platform distribution](https://goreleaser.com/) — HIGH confidence
- [npx installer patterns for AI skills](https://spknowledge.com/2026/03/18/from-skills-repo-to-npx-installer/) — MEDIUM confidence (one primary source, but aligns with npm security best-practice consensus)
- [npm postinstall security risks — npm security best practices](https://github.com/lirantal/npm-security-best-practices) — HIGH confidence (well-documented security pattern)

---

*Feature research for: ui-audit multi-platform AI coding tool skill*
*Researched: 2026-03-26*
