# ui-audit

## What This Is

A multi-platform UI/UX audit tool that runs a structured diagnose-redesign-verify workflow against any frontend codebase. Ships as a Claude Code skill (and marketplace plugin), platform-specific rule files for Cursor/Windsurf/Codex/Continue.dev, an npm installer, and a standalone Go CLI that calls the Claude API directly. Produces persistent markdown reports so findings survive across sessions.

## Core Value

The three-phase audit cycle — diagnose against evidence-based UX rules, redesign with intentional aesthetics, verify no regressions — must work reliably end-to-end and produce useful, structured reports regardless of which platform or invocation method is used.

## Current State

**Shipped:** v1.0 MVP (2026-03-27)
**Codebase:** ~18,500 LOC across Go, Markdown, JavaScript, Bash, PowerShell
**Tech stack:** Go (Cobra CLI, anthropic-sdk-go), Claude Code Skills, GoReleaser, GitHub Actions, npm

v1.0 delivered the complete tool across all planned delivery mechanisms:
- Claude Code marketplace plugin with SHA-pinned source
- Go CLI with streaming Claude API integration and 7+ framework auto-detection
- Platform rule files for Cursor, Windsurf, Codex, and Continue.dev
- Cross-platform distribution via GoReleaser, Homebrew tap, and npm platform binary sub-packages
- End-to-end release pipeline triggered by git tag push

## Requirements

### Validated

- ✓ Claude Code skill (`SKILL.md`) with three-phase workflow — v1.0
- ✓ Dependency checking for ui-ux-pro-max and frontend-design plugins — v1.0
- ✓ Auto-detection of frontend frameworks (React, Vue, Wails, Tauri, Electron, Flutter, SwiftUI) — v1.0
- ✓ Structured markdown reports in `.ui-audit/` directory (diagnosis, redesign, verification, summary) — v1.0
- ✓ Installation scripts for Bash, PowerShell, and Node.js — v1.0
- ✓ Phase-to-phase context persistence via disk-based reports — v1.0
- ✓ Claude Code marketplace plugin packaging (`.claude-plugin/plugin.json`, `marketplace.json`) — v1.0
- ✓ Platform rule files for Cursor, Windsurf, Codex, Continue.dev — v1.0
- ✓ npm package with install/update/uninstall commands — v1.0
- ✓ Go CLI binary with streaming Claude API integration — v1.0
- ✓ First-run interactive API key setup with env var override — v1.0
- ✓ Report schema formalized as Go constants + golden fixtures — v1.0
- ✓ Identical `.ui-audit/` report output from skill and CLI — v1.0
- ✓ Cross-platform binary distribution (macOS arm64/amd64, Linux amd64, Windows amd64) — v1.0
- ✓ npm platform binary publishing via CI pipeline — v1.0

### Active

(None yet — define with `/gsd:new-milestone`)

### Out of Scope

- CI/CD pipeline integration — defer until CLI is stable and user patterns emerge
- Web dashboard or GUI for reports — reports are markdown, viewable anywhere
- Custom audit rule authoring — the rule set comes from ui-ux-pro-max, not from this tool
- Hosting or SaaS version — this is a local tool
- `postinstall` npm scripts — security anti-pattern; blocked by Bun/pnpm by default

## Context

- The skill orchestrates two existing Claude Code plugins: **ui-ux-pro-max** (99 UX rules, design database) and **frontend-design** (creative, opinionated UI generation)
- The skill itself contains no design intelligence — it's pure orchestration and report structure
- All workflow logic lives in a single `SKILL.md` file interpreted by Claude Code at runtime
- The Go CLI replicates the orchestration logic but calls the Claude API directly
- GitHub owner: **scottkw** — unified across plugin manifests, go.mod, npm packages, and GoReleaser
- marketplace.json SHA pin must be manually updated on each release

## Constraints

- **Plugin format**: Must conform to Claude Code's `.claude-plugin/plugin.json` spec
- **Go CLI auth**: First-run prompt saves API key to `~/.ui-audit/config`; `ANTHROPIC_API_KEY` env var overrides
- **Report format**: CLI and skill must produce identical report structure
- **No runtime dependencies**: Skill is zero-dependency; Go CLI ships as a single binary
- **Platform rule files**: Cursor (`.mdc`), Windsurf (markdown), Codex (`AGENTS.md`), Continue.dev (`.continue/`)

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Go for CLI | Single binary, no runtime deps, cross-platform | ✓ Good — streaming API calls + report generation working |
| Own GitHub marketplace | Full control over publishing, no PR approval wait | ✓ Good — marketplace.json with GitHub source pinning |
| Prompt-on-first-run auth | Better UX than requiring env var setup | ✓ Good — ResolveAPIKey (env > file > TTY prompt) |
| Identical report format | One schema, tooling works everywhere | ✓ Good — Go constants + golden fixtures lock format |
| Multi-platform rule files | Maximize reach across AI coding tools | ✓ Good — all four platforms supported |
| npm scoped as @scottkw/ui-audit | Unscoped `ui-audit` taken on npm | ✓ Good — consistent with GitHub identity |
| Assets populated at CI time | Avoid git duplication, ensure tagged version match | ✓ Good — npm/assets/ empty in source, populated during release |
| GoReleaser project_name override | Archive filenames must match release.yml patterns | ✓ Good — fixed naming mismatch between builds and CI |

## Known Tech Debt

- marketplace.json SHA pin requires manual update on each release (no automation)
- Phase 2 SUMMARY references stale Go module path (documentation only, live code correct)
- npm/assets/ empty in source tree — local dev `npx install` silently skips files (by design)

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
*Last updated: 2026-03-27 after v1.0 milestone*
