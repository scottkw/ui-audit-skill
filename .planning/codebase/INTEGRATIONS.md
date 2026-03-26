# External Integrations

**Analysis Date:** 2026-03-26

## APIs & External Services

**Claude Code Plugin System:**
- The skill integrates with two Claude Code plugins at runtime. These are not HTTP APIs but Claude Code's internal plugin/skill invocation mechanism.
- Plugin availability is checked via `~/.claude/settings.json` → `enabledPlugins` object

**ui-ux-pro-max Plugin:**
- Purpose: Design intelligence database — 99 UX rules, color palettes, font pairings, style catalog
- Source: GitHub marketplace at `nextlevelbuilder/ui-ux-pro-max-skill`
- Plugin ID: `ui-ux-pro-max@ui-ux-pro-max-skill`
- Invoked in: Phase 1 (Diagnose) and Phase 3 (Verify) of the workflow
- Sub-tool: `scripts/search.py` — a Python CLI that queries CSV data files within the plugin
  - Usage: `python3 <path-to-ui-ux-pro-max>/scripts/search.py "<keywords>" --design-system`
  - Requires: Python 3 on PATH (within the plugin's own runtime, not this project)

**frontend-design Plugin:**
- Purpose: Creative UI direction — guides Claude to produce bold, non-generic UI code
- Source: Official Claude plugins marketplace (`claude-plugins-official`)
- Plugin ID: `frontend-design@claude-plugins-official`
- Invoked in: Phase 2 (Redesign) of the workflow

## Data Storage

**Databases:**
- None. This project uses no databases.

**File Storage:**
- Local filesystem only
- Skill definition stored at: `~/.claude/skills/ui-audit/SKILL.md`
- Audit reports written to: `<target-project>/.ui-audit/` directory
  - `ui-audit-diagnosis.md` — Phase 1 output
  - `ui-audit-redesign.md` — Phase 2 output
  - `ui-audit-verification.md` — Phase 3 output
  - `ui-audit-summary.md` — Final roll-up

**Caching:**
- None

## Authentication & Identity

**Auth Provider:**
- Not applicable. The skill runs within Claude Code's authenticated session. No separate auth required.

## Monitoring & Observability

**Error Tracking:**
- None

**Logs:**
- No logging framework. The dependency check script uses `console.log` for status output (`DEPS_OK` or `DEPS_MISSING:...`).
- Installation scripts use colored terminal output for status messages.

## CI/CD & Deployment

**Hosting:**
- Git repository (likely GitHub based on plugin marketplace references)
- No hosted service — the skill is installed locally via shell scripts

**CI Pipeline:**
- None detected. No `.github/workflows/`, no CI configuration files.

## Environment Configuration

**Required env vars:**
- None

**Secrets location:**
- No secrets required or stored

## Webhooks & Callbacks

**Incoming:**
- None

**Outgoing:**
- None

## Integration Points Summary

| Integration | Type | Direction | Required |
|-------------|------|-----------|----------|
| Claude Code Skills Framework | Runtime platform | Bidirectional | Yes |
| `~/.claude/settings.json` | Config file read | Inbound (read) | Yes |
| ui-ux-pro-max plugin | Claude Code plugin | Invoked by skill | Yes |
| frontend-design plugin | Claude Code plugin | Invoked by skill | Yes |
| Target project filesystem | File I/O | Outbound (write reports) | Yes |
| ui-ux-pro-max `search.py` | Python CLI subprocess | Invoked during Phase 1 | Optional |

## Marketplace Registration

The skill includes inline Node.js code in `skills/ui-audit/SKILL.md` (lines 46-59) that registers the `ui-ux-pro-max-skill` custom marketplace by writing to `~/.claude/settings.json` → `extraKnownMarketplaces`. This is the only write integration with Claude Code's configuration system.

---

*Integration audit: 2026-03-26*
