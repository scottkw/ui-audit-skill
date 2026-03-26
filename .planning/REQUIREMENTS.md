# Requirements: ui-audit

**Defined:** 2026-03-26
**Core Value:** The three-phase audit cycle must work reliably end-to-end and produce useful, structured reports regardless of platform or invocation method.

## v1 Requirements

Requirements for initial release. Each maps to roadmap phases.

### Plugin Packaging

- [x] **PLUG-01**: Plugin has valid `plugin.json` manifest with name, version, description, author, keywords
- [x] **PLUG-02**: Plugin has `marketplace.json` at `.claude-plugin/marketplace.json` for distribution
- [x] **PLUG-03**: Plugin uses semantic versioning in `plugin.json` (version bump triggers update for existing users)
- [x] **PLUG-04**: Marketplace entry uses source pinning with ref + sha for reproducible installs

### Platform Rule Files

- [x] **PLAT-01**: Cursor rule file at `.cursor/rules/ui-audit.mdc` with YAML frontmatter (description, globs for frontend files)
- [x] **PLAT-02**: Windsurf rule file at `.windsurf/rules/ui-audit.md` in plain markdown (bullets/numbered lists)
- [x] **PLAT-03**: Codex rule file as `AGENTS.md` at project root in plain markdown (under 32 KiB)
- [x] **PLAT-04**: Continue.dev rule file at `.continue/rules/ui-audit.md` with frontmatter (name, globs, description)

### Report Schema

- [x] **RPT-01**: Report format spec defines exact headings, table columns, field names, and section order for all four report files
- [x] **RPT-02**: Go CLI produces `.ui-audit/` reports identical in structure to SKILL.md output
- [x] **RPT-03**: Integration tests validate report schema parity between skill template and CLI output

### Go CLI — Core

- [x] **CLI-01**: Go CLI binary with Cobra command tree (run, diagnose, redesign, verify, config subcommands)
- [x] **CLI-02**: First-run interactive prompt saves API key to `~/.ui-audit/config`
- [x] **CLI-03**: `ANTHROPIC_API_KEY` env var overrides config file when set
- [x] **CLI-04**: Framework auto-detection (React, Vue, Wails, Tauri, Electron, Flutter, SwiftUI, plain HTML)
- [x] **CLI-05**: Streaming API calls to Claude via `anthropic-sdk-go` with correct mid-stream error handling

### Go CLI — Distribution

- [x] **DIST-01**: Cross-platform binaries via GoReleaser (macOS arm64/amd64, Windows amd64, Linux amd64)
- [x] **DIST-02**: GitHub Releases with checksums and release notes
- [x] **DIST-03**: Homebrew tap for macOS installation (`brew install ui-audit`)

### npm Package

- [x] **NPM-01**: npm package with `npx ui-audit install` explicit subcommand (not postinstall)
- [x] **NPM-02**: `npx ui-audit update` checks for and applies updates
- [x] **NPM-03**: `npx ui-audit uninstall` removes installed skill/rule files
- [x] **NPM-04**: npm `bin` entry wraps Go binary for standalone CLI usage via npx

## v2 Requirements

Deferred to future release. Tracked but not in current roadmap.

### Plugin Enhancements

- **PLUG-05**: `userConfig` in plugin.json for guided API key setup at plugin enable time
- **PLUG-06**: `SessionStart` hook for runtime dependency bootstrapping

### Platform Enhancements

- **PLAT-05**: Per-framework glob scoping (separate rules for React vs Vue vs Tauri)
- **PLAT-06**: Staged install with `INSTALL-<HOST>.md` for unstable platforms

### CLI Enhancements

- **CLI-06**: `--list-skills` and `--list-hosts` discovery commands
- **DIST-04**: Scoop manifest for Windows package manager
- **DIST-05**: macOS binary notarization

## Out of Scope

Explicitly excluded. Documented to prevent scope creep.

| Feature | Reason |
|---------|--------|
| CI/CD pipeline integration | Defer until CLI is stable and user patterns emerge |
| Web dashboard or GUI for reports | Reports are markdown, viewable anywhere |
| Custom audit rule authoring | Rule set comes from ui-ux-pro-max, not this tool |
| Hosting or SaaS version | This is a local tool |
| Pre-commit hooks for audit gating | Usage patterns unknown, premature |
| `postinstall` npm scripts | Security anti-pattern; blocked by Bun/pnpm by default |
| Global `.cursorrules` file | Deprecated in Cursor 2025 |

## Traceability

Which phases cover which requirements. Updated during roadmap creation.

| Requirement | Phase | Status |
|-------------|-------|--------|
| PLUG-01 | Phase 1 | Complete |
| PLUG-02 | Phase 1 | Complete |
| PLUG-03 | Phase 1 | Complete |
| PLUG-04 | Phase 1 | Complete |
| RPT-01 | Phase 2 | Complete |
| CLI-01 | Phase 3 | Complete |
| CLI-02 | Phase 3 | Complete |
| CLI-03 | Phase 3 | Complete |
| CLI-04 | Phase 3 | Complete |
| CLI-05 | Phase 4 | Complete |
| RPT-02 | Phase 4 | Complete |
| RPT-03 | Phase 4 | Complete |
| PLAT-01 | Phase 5 | Complete |
| PLAT-02 | Phase 5 | Complete |
| PLAT-03 | Phase 5 | Complete |
| PLAT-04 | Phase 5 | Complete |
| DIST-01 | Phase 6 | Complete |
| DIST-02 | Phase 6 | Complete |
| DIST-03 | Phase 6 | Complete |
| NPM-01 | Phase 6 | Complete |
| NPM-02 | Phase 6 | Complete |
| NPM-03 | Phase 6 | Complete |
| NPM-04 | Phase 6 | Complete |

---
*Defined: 2026-03-26 from research + user scoping*
