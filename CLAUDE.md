<!-- GSD:project-start source:PROJECT.md -->
## Project

**ui-audit**

A multi-platform UI/UX audit tool that runs a structured diagnose-redesign-verify workflow against any frontend codebase. Ships as a Claude Code skill (and marketplace plugin), platform-specific rule files for Cursor/Windsurf/Codex/Continue.dev, an npm installer, and a standalone Go CLI that calls the Claude API directly. Produces persistent markdown reports so findings survive across sessions.

**Core Value:** The three-phase audit cycle — diagnose against evidence-based UX rules, redesign with intentional aesthetics, verify no regressions — must work reliably end-to-end and produce useful, structured reports regardless of which platform or invocation method is used.

### Constraints

- **Plugin format**: Must conform to Claude Code's `.claude-plugin/plugin.json` spec for marketplace submission
- **Go CLI auth**: First-run prompt saves API key to `~/.ui-audit/config`; `ANTHROPIC_API_KEY` env var overrides config file
- **Report format**: CLI and skill must produce byte-identical report structure (same headings, tables, fields) so tooling built for one works with the other
- **No runtime dependencies**: The skill must remain zero-dependency (no package.json, no node_modules). The Go CLI ships as a single binary.
- **Platform rule files**: Each platform has different syntax/conventions — Cursor uses `.mdc` files, Windsurf uses markdown rules, Codex uses `AGENTS.md`, Continue.dev uses `.continue/` config
<!-- GSD:project-end -->

<!-- GSD:stack-start source:codebase/STACK.md -->
## Technology Stack

## Languages
- Markdown — The core skill definition (`skills/ui-audit/SKILL.md`) is a structured Markdown file consumed by Claude Code at runtime. This is the primary "source code" of the project.
- Bash — `install.sh` (macOS/Linux installer)
- PowerShell — `install.ps1` (Windows installer)
- JavaScript (ES Modules) — `install.mjs` (cross-platform Node.js installer)
- JavaScript (CommonJS, inline) — Node.js one-liners embedded in `skills/ui-audit/SKILL.md` for dependency checking and marketplace registration
## Runtime
- Claude Code — The skill executes inside Claude Code's AI agent runtime. There is no standalone server or build process.
- Node.js — Required at install time (`install.mjs`) and at skill invocation time (inline `node -e` commands in `skills/ui-audit/SKILL.md` for dependency checks)
- Bash / PowerShell — Required only for installation
- None. This project has no `package.json`, no `node_modules`, no dependency manifest. All files are standalone scripts with zero external dependencies.
- Lockfile: Not applicable
## Frameworks
- Claude Code Skills Framework — The project is a Claude Code skill. The `SKILL.md` file uses YAML frontmatter (`name`, `description`) and structured Markdown sections that Claude Code parses to register the skill and determine when to invoke it.
- None detected. No test framework, no test files, no test scripts.
- None. No build step, no transpilation, no bundling. All files are source-ready.
## Key Dependencies
- `ui-ux-pro-max@ui-ux-pro-max-skill` — Provides 99 UX rules, 161 color palettes, 57 font pairings, 50+ UI styles, and a Python search script. Used in Phase 1 (Diagnose) and Phase 3 (Verify). Hosted at `github.com/nextlevelbuilder/ui-ux-pro-max-skill`.
- `frontend-design@claude-plugins-official` — Guides Claude to produce distinctive, production-grade UI code. Used in Phase 2 (Redesign). Hosted in the official Claude plugins marketplace.
- None. No cloud services, no databases, no external APIs.
## Configuration
- No environment variables required
- No `.env` files present or expected
- The skill reads `~/.claude/settings.json` at runtime to verify plugin installation status
- No build configuration files
- No `tsconfig.json`, `webpack.config.*`, `vite.config.*`, or similar
- YAML frontmatter in `skills/ui-audit/SKILL.md` defines skill metadata
- Installation copies `SKILL.md` to `~/.claude/skills/ui-audit/SKILL.md`
## Platform Requirements
- Any text editor (the project is Markdown + shell scripts)
- Git for version control
- One of: Bash (macOS/Linux), PowerShell (Windows), or Node.js (cross-platform)
- Write access to `~/.claude/skills/`
- Claude Code with skills support
- Node.js available on PATH (for inline `node -e` dependency checks)
- The two required Claude Code plugins installed and enabled
<!-- GSD:stack-end -->

<!-- GSD:conventions-start source:CONVENTIONS.md -->
## Conventions

## Project Nature
- One skill definition file (Markdown with embedded code blocks)
- Three platform-specific installer scripts (Bash, PowerShell, Node.js)
- Documentation (README, LICENSE)
## File Inventory
| File | Language | Purpose |
|------|----------|---------|
| `skills/ui-audit/SKILL.md` | Markdown + embedded JS/Bash | Skill definition (the core deliverable) |
| `install.sh` | Bash | macOS/Linux installer |
| `install.ps1` | PowerShell | Windows installer |
| `install.mjs` | Node.js (ESM) | Cross-platform installer |
| `README.md` | Markdown | User-facing documentation |
| `LICENSE` | Text | MIT license |
| `ui-audit-skill-chat.txt` | Text | Development chat log (historical context) |
## Naming Patterns
- Use `kebab-case` for all files: `install.sh`, `install.mjs`, `install.ps1`, `ui-audit-skill-chat.txt`
- Skill definition files use `SKILL.md` (uppercase, Claude Code convention)
- Planning/documentation files use `UPPERCASE.md`: `README.md`, `LICENSE`
- The canonical skill name is `ui-audit` (kebab-case, no underscores)
- Use this consistently in all references, directory names, and variables
- Prefix with `ui-audit-`: `ui-audit-diagnosis.md`, `ui-audit-redesign.md`, `ui-audit-verification.md`, `ui-audit-summary.md`
- Written to `.ui-audit/` directory in target project root
- Bash: `UPPER_SNAKE_CASE` for constants (`SKILL_NAME`, `SKILLS_DIR`, `TARGET_DIR`)
- PowerShell: `PascalCase` for variables (`$SkillName`, `$SkillsDir`, `$TargetDir`)
- Node.js: `UPPER_SNAKE_CASE` for constants, `camelCase` for functions (`sourceDir`, `ask()`)
## Code Style
### Bash (`install.sh`)
- Shebang: `#!/usr/bin/env bash`
- Safety: `set -euo pipefail` (strict mode, always)
- Color output via ANSI escape codes with named variables (`RED`, `GREEN`, `YELLOW`, `CYAN`, `NC`)
- Logging functions: `info()`, `ok()`, `warn()`, `fail()` with colored prefixes
- `fail()` calls `exit 1` — use for unrecoverable errors only
- Quote all variable expansions: `"${VARIABLE}"`
- Use `[[ ]]` test syntax (Bash-specific, not POSIX `[ ]`)
- Interactive prompts via `read -rp`
### PowerShell (`install.ps1`)
- `$ErrorActionPreference = "Stop"` at top (equivalent to `set -e`)
- Logging functions: `Write-Info`, `Write-Ok`, `Write-Warn`, `Write-Fail` matching the Bash pattern
- Use `Join-Path` for all path construction (never string concatenation)
- Use `Test-Path` for existence checks
- Pipe to `Out-Null` to suppress unwanted output from `New-Item`
### Node.js (`install.mjs`)
- ESM modules (`.mjs` extension, `import` syntax)
- ANSI color via inline escape codes in helper functions: `cyan()`, `green()`, `yellow()`, `red()`
- Logging functions: `info()`, `ok()`, `warn()`, `fail()` — same pattern as Bash/PowerShell
- `fail()` calls `process.exit(1)`
- Use Node.js built-in modules only (`fs`, `path`, `os`, `url`, `readline`) — no external dependencies
- Async `main()` function pattern with top-level `main()` call
- Use `existsSync`, `mkdirSync`, `cpSync`, `rmSync` (sync APIs, not async) — appropriate for a short-lived CLI script
### SKILL.md (Markdown)
- Frontmatter block with `name` and `description` fields (YAML between `---` delimiters)
- Sections organized by workflow phase with `## Phase N: NAME` headings
- Embedded code blocks use fenced syntax with language identifiers: ` ```bash `, ` ```markdown `, ` ```dot `
- Tables for structured data (report file mapping, audit categories)
- Embedded Node.js scripts for dependency checking (runs inline via `node -e`)
- Report templates use pipe-delimited markdown tables
## Installer Parity Convention
## Documentation Standards
- Structured with clear section hierarchy: What / How / Dependencies / Installation / Usage / Output / Categories / License
- Installation instructions for all three platforms
- Usage examples include both slash-command and natural language invocations
- Tables for structured information (dependencies, output files, audit categories)
- No badges, no screenshots (skill is CLI-only)
- Step 0 (dependency check) is mandatory and runs before any phase
- Each phase specifies which external skill to invoke
- Report templates are embedded directly in the skill definition
- Graphviz `dot` diagram documents the workflow visually
- Instructions are written for Claude (the AI), not for a human developer
## Import Organization (Node.js)
## Error Handling
- Fail fast on missing `SKILL.md` (the one required file)
- Graceful handling of existing installations (prompt, don't overwrite silently)
- Post-copy verification step (check target has `SKILL.md`)
- `fail()` function provides colored error output and exits with code 1
- Dependency check exits with code 1 if plugins missing — prevents proceeding
- Explicit "STOP here" instructions when dependencies are not satisfied
- Reports persist to disk so context loss mid-workflow is recoverable
## Comments
- File header: purpose and usage (all three installers)
- Inline only for non-obvious logic (e.g., "Running from pipe — need to clone or download")
- No JSDoc/TSDoc (scripts are too simple to warrant it)
- Bash: `# Comment` with space after `#`
- PowerShell: `# Comment` with space after `#`
- Node.js: `// Comment` with space after `//`
<!-- GSD:conventions-end -->

<!-- GSD:architecture-start source:ARCHITECTURE.md -->
## Architecture

## Pattern Overview
- Pure prompt engineering -- all workflow logic is encoded as structured markdown instructions in `SKILL.md`
- Plugin chaining -- orchestrates two external Claude Code plugins (ui-ux-pro-max, frontend-design) rather than containing its own design intelligence
- Disk-based state persistence -- phases communicate via markdown report files in `.ui-audit/`, not in-memory state
- Stateless invocation -- each phase reads prior reports from disk, making the workflow resilient to context window resets
## Layers
- Purpose: Defines the three-phase workflow, dependency checks, framework detection, phase instructions, and report templates
- Location: `skills/ui-audit/SKILL.md`
- Contains: All workflow logic, report schemas, invocation patterns, dependency auto-install instructions
- Depends on: Claude Code skill system, ui-ux-pro-max plugin, frontend-design plugin
- Used by: Claude Code runtime when `/ui-audit` is invoked
- Purpose: Copy `SKILL.md` into the user's `~/.claude/skills/ui-audit/` directory
- Location: `install.sh`, `install.ps1`, `install.mjs`
- Contains: Platform-specific file copy logic with overwrite protection and verification
- Depends on: Nothing (self-contained scripts)
- Used by: End users during initial setup
- Purpose: Persistent state between phases; the shared "memory" of the audit workflow
- Location: `.ui-audit/` in the target project directory (created at runtime)
- Contains: `ui-audit-diagnosis.md`, `ui-audit-redesign.md`, `ui-audit-verification.md`, `ui-audit-summary.md`
- Depends on: Orchestration layer (defines the report schemas)
- Used by: Each subsequent phase reads prior reports to maintain continuity
## Data Flow
- No in-memory state. All inter-phase communication happens through markdown files on disk in `.ui-audit/`.
- Each phase explicitly reads prior reports from disk before starting (instruction in `SKILL.md`: "Read `.ui-audit/ui-audit-diagnosis.md` to load the full findings. Do not rely on conversation context alone.").
- This design survives context window compression, long sessions, and session restarts.
## Key Abstractions
- Purpose: The entire application is a markdown document that Claude Code interprets as behavioral instructions
- Examples: `skills/ui-audit/SKILL.md`
- Pattern: Structured markdown with embedded code blocks (bash, Node.js) that Claude executes inline. No separate runtime.
- Purpose: Markdown reports serve as the persistence layer between phases
- Examples: `.ui-audit/ui-audit-diagnosis.md`, `.ui-audit/ui-audit-redesign.md`, `.ui-audit/ui-audit-verification.md`, `.ui-audit/ui-audit-summary.md`
- Pattern: Structured markdown with tables and headers that both humans and Claude can parse. Reports include enough schema detail (column names, section headers) that Claude can reliably extract data in later phases.
- Purpose: External plugins provide the actual design intelligence and creative generation; this skill only orchestrates
- Examples: `ui-ux-pro-max` (99 UX rules, searchable design database), `frontend-design` (bold aesthetic code generation)
- Pattern: Skill invocation via Claude Code's plugin system. The orchestrator tells Claude which skill to invoke for each phase.
## Entry Points
- Location: `skills/ui-audit/SKILL.md`
- Triggers: User types `/ui-audit`, or natural language like "audit my UI", "review the UX", "diagnose and fix my UI issues"
- Responsibilities: Full workflow orchestration from dependency check through final summary
- Location: `skills/ui-audit/SKILL.md` (bottom section)
- Triggers: "Just diagnose my UI, don't change anything" (Phase 1 only), "Redesign this component" (Phase 2 only), "Verify my UI changes" (Phase 3 only)
- Responsibilities: Run a single phase, reading prior reports if they exist
- Location: `install.sh` (macOS/Linux), `install.ps1` (Windows), `install.mjs` (cross-platform Node.js)
- Triggers: User runs installer manually after cloning the repo
- Responsibilities: Copy `skills/ui-audit/` to `~/.claude/skills/ui-audit/`, verify SKILL.md exists
## Error Handling
- **Dependency check gate:** Mandatory Step 0 runs every invocation. If plugins are missing, skill provides exact commands and stops. User must restart after installing.
- **Report resilience:** If context is lost mid-workflow, the skill instructs Claude to re-read reports from disk: "If context is lost mid-workflow, re-read the reports from disk to restore state."
- **Regression loop:** Phase 3 can trigger a loop back to Phase 2 on FAIL verdict, with re-verification sections appended (not overwritten) to maintain audit trail.
## Cross-Cutting Concerns
<!-- GSD:architecture-end -->

<!-- GSD:workflow-start source:GSD defaults -->
## GSD Workflow Enforcement

Before using Edit, Write, or other file-changing tools, start work through a GSD command so planning artifacts and execution context stay in sync.

Use these entry points:
- `/gsd:quick` for small fixes, doc updates, and ad-hoc tasks
- `/gsd:debug` for investigation and bug fixing
- `/gsd:execute-phase` for planned phase work

Do not make direct repo edits outside a GSD workflow unless the user explicitly asks to bypass it.
<!-- GSD:workflow-end -->



<!-- GSD:profile-start -->
## Developer Profile

> Profile not yet configured. Run `/gsd:profile-user` to generate your developer profile.
> This section is managed by `generate-claude-profile` -- do not edit manually.
<!-- GSD:profile-end -->
