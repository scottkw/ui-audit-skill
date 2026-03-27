# ui-audit

## What This Is

A multi-platform UI/UX audit tool that runs a structured diagnose-redesign-verify workflow against any frontend codebase. Ships as a Claude Code skill (and marketplace plugin), platform-specific rule files for Cursor/Windsurf/Codex/Continue.dev, an npm installer, and a standalone Go CLI that calls the Claude API directly. Produces persistent markdown reports so findings survive across sessions.

## Core Value

The three-phase audit cycle — diagnose against evidence-based UX rules, redesign with intentional aesthetics, verify no regressions — must work reliably end-to-end and produce useful, structured reports regardless of which platform or invocation method is used.

## Requirements

### Validated

- ✓ Claude Code skill (`SKILL.md`) with three-phase workflow — existing
- ✓ Dependency checking for ui-ux-pro-max and frontend-design plugins — existing
- ✓ Auto-detection of frontend frameworks (React, Vue, Wails, Tauri, Electron, Flutter, SwiftUI) — existing
- ✓ Structured markdown reports in `.ui-audit/` directory (diagnosis, redesign, verification, summary) — existing
- ✓ Installation scripts for Bash, PowerShell, and Node.js — existing
- ✓ Phase-to-phase context persistence via disk-based reports — existing

### Active

- ✓ Claude Code marketplace plugin packaging (`.claude-plugin/plugin.json`, `marketplace.json`) — Validated in Phase 01: plugin-packaging
- ✓ Platform rule files for Cursor (`.cursor/rules/`), Windsurf (`.windsurf/rules/`), Codex (`AGENTS.md`), Continue.dev (`.continue/`) — Validated in Phase 05: platform-rule-files
- ✓ npm package with install/update/uninstall commands and standalone `ui-audit` CLI — Validated in Phase 06: distribution
- ✓ Go CLI binary that calls Claude API directly for standalone usage outside AI coding tools — Validated in Phase 03: go-cli-foundation (Cobra command tree, buildable binary)
- ✓ First-run interactive setup in Go CLI (API key prompt, saved to `~/.ui-audit/config`) — Validated in Phase 03: go-cli-foundation (config package with ResolveAPIKey, Save, MaskKey)
- ✓ Report schema formalized as Go constants + golden fixtures with parity tests — Validated in Phase 02: report-schema
- ✓ Identical `.ui-audit/` report output from both skill and CLI invocations — Validated in Phase 04: go-cli-api-integration (schema-anchored prompts, parity tests)
- ✓ Cross-platform binary distribution (macOS, Windows, Linux) for Go CLI — Validated in Phase 06: distribution
- ✓ npm platform binary publishing — CI pipeline downloads GoReleaser binaries, populates platform sub-packages, publishes to npm registry — Validated in Phase 08: npm-platform-binary-publishing

### Out of Scope

- CI/CD pipeline integration — defer until CLI is stable and user patterns emerge
- Web dashboard or GUI for reports — reports are markdown, viewable anywhere
- Custom audit rule authoring — the rule set comes from ui-ux-pro-max, not from this tool
- Hosting or SaaS version — this is a local tool

## Context

- The skill orchestrates two existing Claude Code plugins: **ui-ux-pro-max** (99 UX rules, design database, searchable) and **frontend-design** (creative, opinionated UI generation)
- The skill itself contains no design intelligence — it's pure orchestration and report structure
- All workflow logic lives in a single `SKILL.md` file interpreted by Claude Code at runtime
- The Go CLI will need to replicate the orchestration logic (framework detection, audit checklist, report generation) but call the Claude API directly instead of delegating to plugins
- Target platforms for rule files: Cursor, Windsurf, Codex (OpenAI), Continue.dev — each has a different config format but the underlying audit workflow is the same
- Ken's GitHub repo will host the marketplace for Claude Code plugin distribution

## Constraints

- **Plugin format**: Must conform to Claude Code's `.claude-plugin/plugin.json` spec for marketplace submission
- **Go CLI auth**: First-run prompt saves API key to `~/.ui-audit/config`; `ANTHROPIC_API_KEY` env var overrides config file
- **Report format**: CLI and skill must produce byte-identical report structure (same headings, tables, fields) so tooling built for one works with the other
- **No runtime dependencies**: The skill must remain zero-dependency (no package.json, no node_modules). The Go CLI ships as a single binary.
- **Platform rule files**: Each platform has different syntax/conventions — Cursor uses `.mdc` files, Windsurf uses markdown rules, Codex uses `AGENTS.md`, Continue.dev uses `.continue/` config

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Go for CLI | Single binary, no runtime deps, cross-platform | Validated — Phase 04 wired streaming API calls + report generation |
| Own GitHub marketplace | Full control over publishing, no PR approval wait | Validated — Phase 01 created marketplace.json with GitHub source pinning |
| Prompt-on-first-run auth | Better UX than requiring env var setup, with env var override for CI | Validated — Phase 03 implemented ResolveAPIKey (env > file > TTY prompt) |
| Identical report format across platforms | One report schema, tooling works everywhere | Validated — Phase 02 locked schema as Go constants + golden fixtures |
| Multi-platform rule files | Maximize reach — Cursor/Windsurf/Codex/Continue have large user bases | Validated — Phase 05 created all four platform rule files |

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd:transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd:complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---
*Last updated: 2026-03-27 after Phase 09 completion (GoReleaser archive naming fix — project_name override ensures archives match release.yml download patterns)*
