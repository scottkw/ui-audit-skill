# Project Research Summary

**Project:** ui-audit-skill
**Domain:** Multi-platform AI coding tool skill — Claude Code plugin + Go CLI + platform rule files + npm distribution
**Researched:** 2026-03-26
**Confidence:** HIGH

## Executive Summary

The ui-audit-skill is a multi-delivery AI audit tool that must work across five surfaces simultaneously: the Claude Code marketplace (as a plugin wrapping an existing SKILL.md), a standalone Go CLI, and native rule files for Cursor, Windsurf, OpenAI Codex, and Continue.dev. The core technical challenge is not building any single one of these — each is straightforward in isolation — but ensuring that all entry points produce identical structured output (`.ui-audit/` reports) and that the workflow logic does not drift between the skill definition and the four platform rule files. The recommended approach is to designate `SKILL.md` as the canonical workflow document, define a strict report schema in Go constants before writing a single API call, and use SKILL.md-derived content for all platform rule files rather than maintaining them independently.

The Go CLI is the most complex new artifact. It calls the Anthropic API directly (not via Claude Code), uses Go with Cobra + Viper + the official anthropic-sdk-go SDK, must always stream (never non-streaming) to avoid mid-audit TCP timeouts, and must ship as CGO-free cross-platform binaries via GoReleaser. The npm distribution layer wraps the Go binary using the optionalDependencies pattern (not a postinstall download script, which is disabled in corporate environments). The Claude Code plugin layer requires only a `plugin.json` manifest and correct directory structure — the skill itself already exists.

The top risks are report format drift between the skill and CLI (invisible until downstream tooling breaks), npm binary distribution failures in ignore-scripts environments, streaming error handling that silently produces incomplete reports (mid-stream SSE errors arrive after HTTP 200), and plugin cache staleness from missing version bumps. All four are preventable with upfront contracts: define the report schema first, establish CI validation early, and test the npm package with `--ignore-scripts` before release.

## Key Findings

### Recommended Stack

The Go CLI is built on Go 1.23+ with Cobra (CLI structure), Viper (config/env precedence), and the official `anthropic-sdk-go@v1.27.1` SDK. GoReleaser OSS handles cross-platform binary builds (macOS arm64/amd64, Linux amd64/arm64, Windows amd64) with `CGO_ENABLED=0` enforced from day one. npm distribution uses the optionalDependencies + pre-bundled binary model (the esbuild pattern), not postinstall downloads. The Claude Code plugin layer needs only a `plugin.json` manifest — the existing `skills/` directory structure is already in place.

**Core technologies:**
- **Go 1.23+**: CLI binary — single static binary, zero runtime deps, cross-compiles from CI without CGO
- **anthropic-sdk-go v1.27.1**: Official Anthropic SDK with streaming, retries, context cancellation
- **Cobra v1.9.x + Viper v1.20.x**: CLI structure and config/env precedence chain (standard for Go CLIs)
- **GoReleaser OSS v2.x + goreleaser-npm-publisher**: Cross-platform binary builds and npm packaging, fully free
- **optionalDependencies npm pattern**: Pre-bundled platform binaries (`@ui-audit/darwin-arm64`, etc.) — reliable across pnpm/corporate npm

### Expected Features

See [FEATURES.md](.planning/research/FEATURES.md) for full feature analysis.

**Must have (table stakes):**
- Valid `plugin.json` with kebab-case name, semantic version, description, author — required for marketplace and update detection
- `marketplace.json` at `.claude-plugin/marketplace.json` — required for `/plugin marketplace add`
- Platform rule files for all four targets: `.cursor/rules/ui-audit.mdc`, `.windsurf/rules/ui-audit.md`, `AGENTS.md`, `.continue/rules/ui-audit.md`
- Identical `.ui-audit/` report schema across the skill and Go CLI — spec must be written before CLI is built
- Go CLI first-run API key prompt writing to `~/.ui-audit/config` with `ANTHROPIC_API_KEY` env override
- Cross-platform Go binaries via GoReleaser (macOS, Windows, Linux)
- npm package with explicit `npx ui-audit install` subcommand (not postinstall hook)

**Should have (competitive):**
- Plugin source pinned with `ref` + `sha` for reproducible team installs
- Glob-scoped Cursor/Continue rules (activate only for frontend files — `**/*.tsx`, `**/*.vue`, etc.)
- `userConfig` in `plugin.json` for API key at plugin-enable time
- Homebrew tap for Go CLI once binary distribution is stable

**Defer (v2+):**
- Scoop manifest (Windows package manager) — Homebrew first
- `PreToolUse` hook for live audit gating — needs real usage patterns
- CI/CD pipeline integration — explicitly out of scope until CLI format is stable
- Private npm registry support — no enterprise use cases identified yet

### Architecture Approach

The architecture uses a layered model: all entry points (skill, CLI, platform rule files) share a single workflow contract expressed through the `.ui-audit/` report schema and three-phase sequence (diagnose / redesign / verify). The Go CLI isolates `internal/report/schema.go` as the canonical source of truth for all report headings, table columns, and section names — both the writer and tests import from this file. The Claude API client is dependency-injected into audit logic, keeping framework detection and phase orchestration testable without network calls. Platform rule files are static markdown maintained in sync with SKILL.md by convention and enforced by CI diff checks.

See [ARCHITECTURE.md](.planning/research/ARCHITECTURE.md) for full structure diagrams and build order.

**Major components:**
1. `SKILL.md` in `skills/ui-audit/` — canonical workflow document; entry point for Claude Code users
2. `.claude-plugin/plugin.json` — manifest for marketplace distribution; wraps existing skill
3. `cli/` — Go CLI source tree with Cobra commands, Anthropic API client, report writer, framework detector
4. `internal/report/schema.go` — shared report schema constants; the enforcement mechanism for output parity
5. `platform-rules/` — static rule files for Cursor, Windsurf, Codex, Continue.dev
6. `package.json` — npm wrapper with optionalDependencies platform packages for binary distribution

### Critical Pitfalls

See [PITFALLS.md](.planning/research/PITFALLS.md) for all 14 pitfalls with prevention and recovery strategies.

1. **Plugin version not bumped on release** — Treat version bump as mandatory in every release; add CI check that fails if plugin files changed without version increment. Stale cache is silent and invisible to users.
2. **Streaming mid-stream errors invisible after HTTP 200** — Parse every SSE event's `type` field; never use HTTP status code alone as success signal. Partial reports are written silently when this is missed.
3. **Report format drift between skill and CLI** — Define `internal/report/schema.go` constants before writing any prompt code; add snapshot tests that diff heading structure between skill and CLI output.
4. **npm postinstall disabled, binary never downloaded** — Use optionalDependencies with pre-bundled binaries as primary mechanism; provide postinstall fallback; detect missing binary at runtime with actionable error.
5. **CGO breaks cross-compilation** — Build with `CGO_ENABLED=0` from day one; add build tags `netgo osusergo`; verify all three platforms in CI before first release.

## Implications for Roadmap

Based on research, suggested phase structure:

### Phase 1: Plugin Packaging and Marketplace Registration

**Rationale:** The plugin manifest, marketplace.json, and plugin structure have multiple silent failure modes (version placement, kebab-case enforcement, directory structure, relative paths) that are cheapest to get right first. The SKILL.md already exists; this phase wraps it correctly. Zero new code, maximum distribution reach.

**Delivers:** Working `/plugin marketplace add` installation, version-bumping CI check, `claude plugin validate` passing in CI.

**Addresses:** Plugin manifest (table stakes), marketplace.json, plugin source pinning (P1-P2 features).

**Avoids:** Pitfalls 1-5 — all five plugin-packaging pitfalls (version not bumped, dual version field, kebab-case rejection, wrong directory structure, relative paths).

**Research flag:** Standard patterns — no deeper research needed. All plugin mechanics are documented in official Claude Code docs.

---

### Phase 2: Report Schema and SKILL.md Verification

**Rationale:** The report schema must be defined before the Go CLI is written. This is the contract between all delivery mechanisms. Starting CLI work before the schema is locked guarantees drift. This phase also validates SKILL.md against current plugin schema requirements.

**Delivers:** `internal/report/schema.go` with all heading constants and table column definitions; SKILL.md verified against current Claude Code plugin schema; fixture report files that serve as test oracles.

**Addresses:** Identical report output across invocation methods (the highest-complexity table-stakes feature).

**Avoids:** Pitfall 14 — report format divergence; discovered post-release this has HIGH recovery cost.

**Research flag:** Standard patterns — SKILL.md schema already researched; Go constant pattern is well-understood.

---

### Phase 3: Go CLI — Foundation (Config, Framework Detection, Report Writing)

**Rationale:** Bottom-up build order from the dependency graph. `schema.go` and config/first-run setup have no dependencies and enable all subsequent testing. Framework detection has no API calls — fully unit-testable. Build these before touching the Anthropic API so that API tests start from a known-good foundation.

**Delivers:** Working `ui-audit config set/get`, first-run API key prompt (writing to `~/.ui-audit/config` with `0600` permissions), framework detection for React/Vue/Electron/Tauri/Flutter, and `report.Write()` function wired to schema constants.

**Addresses:** First-run API key prompt, config with env-override precedence chain.

**Avoids:** Pitfall 8 — API key world-readable (`0644` default); Pitfall 11 — CGO cross-compilation (enforce `CGO_ENABLED=0` from the first `go.mod`).

**Research flag:** Standard patterns — Cobra/Viper integration is well-documented; no research-phase needed.

---

### Phase 4: Go CLI — Anthropic API Integration (Streaming Audit Phases)

**Rationale:** This is the highest-risk phase technically. Streaming SSE error handling is non-obvious and has two distinct failure modes (mid-stream errors after HTTP 200, TCP timeout on non-streaming large requests). Build and test this in isolation before wiring to the three-phase workflow.

**Delivers:** Streaming Anthropic API client with correct SSE error parsing; exponential backoff with jitter on 429s; TCP keepalive on dialer; three-phase audit orchestration (diagnose, redesign, verify) writing to `.ui-audit/`; non-zero exit on partial report.

**Addresses:** Go CLI full audit run (P1); phase-isolated invocation pattern.

**Avoids:** Pitfall 6 — streaming SSE errors invisible; Pitfall 7 — non-streaming TCP timeouts.

**Research flag:** Deeper research recommended for the SSE event parsing implementation — the Anthropic streaming protocol has subtleties (confirmed SDK bug where `status_code=200` on mid-stream errors) that warrant careful verification against the current API docs before implementation.

---

### Phase 5: Platform Rule Files

**Rationale:** Rule files are authored last because the SKILL.md workflow (the canonical source) must be stable before translating it into four different platform syntaxes. Writing them earlier means rewriting when the workflow evolves.

**Delivers:** `.cursor/rules/ui-audit.mdc` (with glob scoping, no `alwaysApply` conflict), `.windsurf/rules/ui-audit.md`, `AGENTS.md`, `.continue/rules/ui-audit.md`; CI diff check that fails if SKILL.md changes without platform files being updated.

**Addresses:** All four platform rule files (P1 table stakes); glob-scoped rules (P2 differentiator).

**Avoids:** Pitfall 12 — Cursor `alwaysApply` + `globs` conflict; Pitfall 13 — rule files drift across platforms.

**Research flag:** Standard patterns — all four platform formats are researched and documented in FEATURES.md and STACK.md. No additional research needed.

---

### Phase 6: Cross-Platform Binary Distribution and npm Package

**Rationale:** Distribution comes after the CLI is functionally complete and the report format is stable. Building distribution infrastructure before the binary is stable wastes effort. The npm package's value depends on the Go CLI existing and working.

**Delivers:** GoReleaser `.goreleaser.yaml` building macOS/Linux/Windows binaries with `CGO_ENABLED=0`; GitHub Actions release pipeline; npm wrapper package with `@ui-audit/darwin-arm64` etc. optionalDependencies; explicit `npx ui-audit install` subcommand; runtime binary-missing error with actionable message; post-release smoke test (download binary, run `--version`, verify executable bit).

**Addresses:** Cross-platform binary distribution (P1); npm package with install subcommand (P1).

**Avoids:** Pitfall 9 — npm postinstall disabled; Pitfall 10 — executable bit lost in GitHub Actions; Pitfall 11 — CGO in release pipeline.

**Research flag:** Standard patterns — GoReleaser is thoroughly documented; optionalDependencies npm pattern is documented with esbuild as reference implementation.

---

### Phase Ordering Rationale

- Plugin packaging first because it has no code dependencies and multiple invisible failure modes — getting the structure wrong after the CLI is built costs a full re-release cycle.
- Report schema second because every subsequent phase depends on it — the schema is the contract, not an implementation detail.
- CLI foundation before API integration because testable pure logic (config, detection, report writing) must be solid before introducing network complexity.
- Platform rule files after SKILL.md stabilizes — translating unstable content into four formats guarantees rework.
- Distribution last because it packages what exists — building release infrastructure around an incomplete or unstable binary is wasted effort.

### Research Flags

Phases needing deeper research during planning:
- **Phase 4 (Anthropic API integration):** SSE event parsing and mid-stream error handling have confirmed SDK issues (status_code=200 on stream errors). Verify current streaming protocol behavior against live Anthropic API docs before implementation. The anthropic-sdk-go streaming interface may have changed since the researched version.

Phases with standard patterns (skip research-phase):
- **Phase 1 (Plugin packaging):** Fully covered by official Claude Code plugin docs. All edge cases documented.
- **Phase 2 (Report schema):** Go constants pattern is established. No new domain knowledge needed.
- **Phase 3 (CLI foundation):** Cobra/Viper/config patterns are well-documented with multiple reference implementations.
- **Phase 5 (Platform rule files):** All four formats researched with official sources. No unknowns.
- **Phase 6 (Binary distribution):** GoReleaser and esbuild npm pattern are thoroughly documented.

## Confidence Assessment

| Area | Confidence | Notes |
|------|------------|-------|
| Stack | HIGH | All core choices verified against official sources. Go 1.23 requirement confirmed. anthropic-sdk-go v1.27.1 confirmed. GoReleaser free stack verified as sufficient. Only the goreleaser-npm-publisher action is MEDIUM (community tool, actively maintained). |
| Features | HIGH | Claude Code plugin schema verified against official docs. Platform rule formats verified via official Cursor, Continue.dev, and Codex docs. Windsurf format is MEDIUM (no official frontmatter schema doc, confirmed behaviorally). |
| Architecture | HIGH | Existing codebase analyzed directly. Build order derived from real component dependency graph. Report schema pattern is standard Go. Claude API client injection pattern is well-established. |
| Pitfalls | HIGH | 13 of 14 pitfalls verified against official docs or confirmed SDK issues. Cursor `alwaysApply` + `globs` conflict is MEDIUM (community forum, consistent with Cursor behavior). |

**Overall confidence:** HIGH

### Gaps to Address

- **Windsurf rule frontmatter schema:** Windsurf docs confirm the `.windsurf/rules/` directory but do not publish a formal frontmatter schema. Current guidance is "plain markdown, bullet points parse better than prose." Validate by testing a rule file in Windsurf before shipping Phase 5.
- **goreleaser-npm-publisher action maturity:** This is a community GitHub Action. Validate it handles all five target platforms (darwin-arm64, darwin-x64, linux-x64, linux-arm64, win32-x64) correctly in CI before committing to it in Phase 6. Have the manual npm publish approach as a fallback.
- **anthropic-sdk-go streaming interface:** The confirmed Python SDK bug (status_code=200 on mid-stream errors) may or may not affect the Go SDK the same way. Test the Go SDK's streaming error behavior with a mock before relying on it in Phase 4.
- **Model name deprecation:** Research recommends avoiding hardcoding `claude-sonnet-4-6`. The CLI default model must be overridable via config/flag from day one. Validate the current recommended model name against Anthropic's supported models list when Phase 4 begins.

## Sources

### Primary (HIGH confidence)

- [Claude Code Plugins Reference](https://code.claude.com/docs/en/plugins-reference) — plugin manifest schema, caching, path variables, validation
- [Claude Code Plugin Marketplaces](https://code.claude.com/docs/en/plugin-marketplaces) — marketplace schema, strict mode, version warnings
- [Anthropic API Errors](https://platform.claude.com/docs/en/api/errors) — HTTP error codes, streaming error behavior, TCP keepalive
- [Anthropic API Streaming](https://platform.claude.com/docs/en/api/messages-streaming) — SSE event types, streaming vs non-streaming tradeoffs
- [anthropic-sdk-go](https://github.com/anthropics/anthropic-sdk-go) — v1.27.1, Go 1.23 minimum requirement confirmed
- [GoReleaser](https://goreleaser.com/) — cross-platform build, npm publishing, CGO cross-compilation
- [Continue.dev Rules](https://docs.continue.dev/customize/deep-dives/rules) — `.continue/rules/` format, frontmatter fields
- [OpenAI Codex AGENTS.md](https://developers.openai.com/codex/guides/agents-md) — format and discovery order
- [anthropic-sdk-python issue #1258](https://github.com/anthropics/anthropic-sdk-python/issues/1258) — confirmed mid-stream SSE errors get status_code=200
- [Existing codebase analysis](../codebase/ARCHITECTURE.md) — direct analysis of current project structure

### Secondary (MEDIUM confidence)

- [goreleaser-npm-publisher-action](https://github.com/evg4b/goreleaser-npm-publisher-action) — free npm publishing for GoReleaser
- [Sentry Engineering — Publishing binaries on npm](https://sentry.engineering/blog/publishing-binaries-on-npm) — optionalDependencies binary pattern
- [Cursor Community Forum — optimal .mdc structure](https://forum.cursor.com/t/optimal-structure-for-mdc-rules-files/52260) — alwaysApply + globs conflict
- [npx installer patterns for AI skills](https://spknowledge.com/2026/03/18/from-skills-repo-to-npx-installer/) — explicit install subcommand pattern
- [EveryDev.ai — AI rule files fragmentation](https://www.everydev.ai/p/blog-ai-coding-agent-rules-files-fragmentation-formats-and-the-push-to-standardize) — format drift risks

---
*Research completed: 2026-03-26*
*Ready for roadmap: yes*
