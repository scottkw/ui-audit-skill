# Technology Stack

**Analysis Date:** 2026-03-26

## Languages

**Primary:**
- Markdown — The core skill definition (`skills/ui-audit/SKILL.md`) is a structured Markdown file consumed by Claude Code at runtime. This is the primary "source code" of the project.

**Secondary:**
- Bash — `install.sh` (macOS/Linux installer)
- PowerShell — `install.ps1` (Windows installer)
- JavaScript (ES Modules) — `install.mjs` (cross-platform Node.js installer)
- JavaScript (CommonJS, inline) — Node.js one-liners embedded in `skills/ui-audit/SKILL.md` for dependency checking and marketplace registration

## Runtime

**Environment:**
- Claude Code — The skill executes inside Claude Code's AI agent runtime. There is no standalone server or build process.
- Node.js — Required at install time (`install.mjs`) and at skill invocation time (inline `node -e` commands in `skills/ui-audit/SKILL.md` for dependency checks)
- Bash / PowerShell — Required only for installation

**Package Manager:**
- None. This project has no `package.json`, no `node_modules`, no dependency manifest. All files are standalone scripts with zero external dependencies.
- Lockfile: Not applicable

## Frameworks

**Core:**
- Claude Code Skills Framework — The project is a Claude Code skill. The `SKILL.md` file uses YAML frontmatter (`name`, `description`) and structured Markdown sections that Claude Code parses to register the skill and determine when to invoke it.

**Testing:**
- None detected. No test framework, no test files, no test scripts.

**Build/Dev:**
- None. No build step, no transpilation, no bundling. All files are source-ready.

## Key Dependencies

**Critical (Claude Code Plugins — runtime dependencies, not package dependencies):**
- `ui-ux-pro-max@ui-ux-pro-max-skill` — Provides 99 UX rules, 161 color palettes, 57 font pairings, 50+ UI styles, and a Python search script. Used in Phase 1 (Diagnose) and Phase 3 (Verify). Hosted at `github.com/nextlevelbuilder/ui-ux-pro-max-skill`.
- `frontend-design@claude-plugins-official` — Guides Claude to produce distinctive, production-grade UI code. Used in Phase 2 (Redesign). Hosted in the official Claude plugins marketplace.

**Infrastructure:**
- None. No cloud services, no databases, no external APIs.

## Configuration

**Environment:**
- No environment variables required
- No `.env` files present or expected
- The skill reads `~/.claude/settings.json` at runtime to verify plugin installation status

**Build:**
- No build configuration files
- No `tsconfig.json`, `webpack.config.*`, `vite.config.*`, or similar

**Skill Registration:**
- YAML frontmatter in `skills/ui-audit/SKILL.md` defines skill metadata
- Installation copies `SKILL.md` to `~/.claude/skills/ui-audit/SKILL.md`

## Platform Requirements

**Development:**
- Any text editor (the project is Markdown + shell scripts)
- Git for version control

**Installation:**
- One of: Bash (macOS/Linux), PowerShell (Windows), or Node.js (cross-platform)
- Write access to `~/.claude/skills/`

**Runtime (when the skill is invoked):**
- Claude Code with skills support
- Node.js available on PATH (for inline `node -e` dependency checks)
- The two required Claude Code plugins installed and enabled

---

*Stack analysis: 2026-03-26*
