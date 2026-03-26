# Architecture Research

**Domain:** Multi-platform AI audit tool — Claude Code skill + Go CLI + platform rule files
**Researched:** 2026-03-26
**Confidence:** HIGH (existing codebase analyzed, official docs verified)

## Standard Architecture

### System Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                     Entry Points Layer                           │
├──────────────┬──────────────┬──────────────┬────────────────────┤
│ Claude Code  │  Go CLI      │  Platform    │  npm package       │
│  Skill       │  Binary      │  Rule Files  │  (install wrapper) │
│  /ui-audit   │  ui-audit    │  Cursor /    │                    │
│  (SKILL.md)  │  run ...     │  Windsurf /  │                    │
│              │              │  AGENTS.md / │                    │
│              │              │  Continue    │                    │
├──────────────┴──────────────┴──────────────┴────────────────────┤
│                     Shared Workflow Contract                      │
│        (report schema, phase sequence, audit checklist)          │
├─────────────────────────────────────────────────────────────────┤
│                     Report Layer (.ui-audit/)                     │
│  ui-audit-diagnosis.md  │  ui-audit-redesign.md                  │
│  ui-audit-verification.md  │  ui-audit-summary.md                │
└─────────────────────────────────────────────────────────────────┘
                              │
                     Claude API (Anthropic)
                (direct for Go CLI; via Claude Code
                  plugin system for skill)
```

### Component Responsibilities

| Component | Responsibility | Implementation |
|-----------|---------------|----------------|
| SKILL.md | Orchestrate three-phase workflow inside Claude Code; delegate to ui-ux-pro-max and frontend-design plugins | Single markdown file interpreted at runtime |
| Go CLI (`cmd/`) | Accept user commands, load config, invoke audit workflow, write reports | Cobra command tree — `run`, `diagnose`, `redesign`, `verify`, `config` |
| Go `internal/audit/` | Framework detection, audit phase logic, report generation | Pure Go — no AI model calls; only orchestration |
| Go `internal/claude/` | Anthropic API client — send prompts, handle streaming, parse responses | Go HTTP client wrapping the Anthropic messages API |
| Go `internal/config/` | Load/save `~/.ui-audit/config` (API key, defaults), env var override | File-based JSON config with `ANTHROPIC_API_KEY` override |
| Go `internal/report/` | Write and read `.ui-audit/*.md` in the canonical report schema | Shared format constants — single source of truth for headings/tables |
| Platform rule files | Deliver the audit workflow as native rules for Cursor, Windsurf, AGENTS.md, Continue.dev | Static markdown/MDC files — no code, just formatted instructions |
| Claude Code plugin package | Wrap the skill in `.claude-plugin/plugin.json` for marketplace distribution | Manifest file pointing at `skills/ui-audit/SKILL.md` |
| npm package | Distribute installer and Go CLI binary for `npx`/`npm install -g` users | `package.json` with postinstall that fetches platform binary |

## Recommended Project Structure

```
ui-audit-skill/
├── skills/
│   └── ui-audit/
│       └── SKILL.md                    # Existing — Claude Code skill
│
├── .claude-plugin/                     # NEW — Claude Code marketplace plugin
│   └── plugin.json                     # Manifest: name, version, skills path
│
├── cli/                                # NEW — Go CLI source
│   ├── cmd/
│   │   ├── root.go                     # Root cobra command, global flags
│   │   ├── run.go                      # `ui-audit run` — full three-phase
│   │   ├── diagnose.go                 # `ui-audit diagnose` — Phase 1 only
│   │   ├── redesign.go                 # `ui-audit redesign` — Phase 2 only
│   │   ├── verify.go                   # `ui-audit verify` — Phase 3 only
│   │   └── config.go                   # `ui-audit config set/get`
│   ├── internal/
│   │   ├── audit/
│   │   │   ├── detect.go               # Framework detection (package.json etc.)
│   │   │   ├── phases.go               # Three-phase orchestration logic
│   │   │   └── checklist.go            # UX audit categories and rules
│   │   ├── claude/
│   │   │   ├── client.go               # Anthropic API client
│   │   │   └── prompts.go              # Phase-specific prompt templates
│   │   ├── config/
│   │   │   ├── config.go               # Load/save ~/.ui-audit/config
│   │   │   └── firstrun.go             # Interactive first-run API key setup
│   │   └── report/
│   │       ├── schema.go               # Report format constants (headings, tables)
│   │       ├── writer.go               # Write .ui-audit/*.md
│   │       └── reader.go               # Read prior reports for phase continuity
│   ├── main.go                         # Entry point: cobra Execute()
│   ├── go.mod
│   └── go.sum
│
├── platform-rules/                     # NEW — per-platform rule files
│   ├── cursor/
│   │   └── .cursor/rules/
│   │       └── ui-audit.mdc            # Cursor MDC format with YAML frontmatter
│   ├── windsurf/
│   │   └── .windsurf/rules/
│   │       └── ui-audit.md             # Windsurf markdown rules
│   ├── codex/
│   │   └── AGENTS.md                   # OpenAI Codex / multi-tool standard
│   └── continue/
│       └── .continue/prompts/
│           └── ui-audit.md             # Continue.dev prompt format
│
├── package.json                        # NEW — npm package for binary distribution
├── install.sh                          # Existing
├── install.ps1                         # Existing
├── install.mjs                         # Existing
├── README.md
└── LICENSE
```

### Structure Rationale

- **`cli/` as a subdirectory, not the root:** The project has multiple distribution artifacts (skill, CLI, plugin, platform rules). Co-locating them in one repo avoids split repo complexity while keeping Go module isolated under `cli/`.
- **`cmd/` per sub-command:** Standard Go CLI pattern (cobra-cli generates this). One file per command keeps commands independently navigable.
- **`internal/report/schema.go` as canonical format source:** The report schema (headings, table columns, section names) lives here and is imported by both the CLI writer and test suite. This is the enforcement mechanism that ensures CLI and skill output stays identical. If the schema drifts, tests catch it.
- **`internal/claude/` isolated from `internal/audit/`:** Audit logic (framework detection, rule categories, phase sequencing) must be testable without network calls. The Claude client is injected as a dependency, not called directly from audit logic.
- **Platform rules as static files, not generated:** Each platform's syntax is different enough that templating them from a single source creates more friction than it saves. Maintain them independently; keep workflow content consistent via code review convention.
- **`.claude-plugin/` at repo root:** Claude Code plugin spec requires `.claude-plugin/plugin.json` at the repo root. The `skills/` directory is already where it belongs.

## Architectural Patterns

### Pattern 1: Report Schema as Shared Contract

**What:** A single Go file (`internal/report/schema.go`) defines all report headings, table column names, and section markers as string constants. The CLI writer uses these constants; tests assert output matches them exactly.

**When to use:** Whenever two delivery mechanisms (skill + CLI) must produce identical output. Without a canonical source, schema drift is invisible until something downstream breaks.

**Trade-offs:** Adds a dependency on a shared package within the CLI, but this is internal — not a public API. Small cost, eliminates a whole class of drift bugs.

**Example:**
```go
// internal/report/schema.go
package report

const (
    DiagnosisHeading    = "# UI Audit — Diagnosis Report"
    FindingsSection     = "## Findings by Priority"
    SeverityColHeader   = "| # | Rule | File | Line | Current | Required | Severity |"
    FilesScannedSection = "## Files Scanned"
)
```

### Pattern 2: Config with Env-Override Precedence Chain

**What:** Viper's standard precedence chain: default < config file < environment variable < CLI flag. The config file lives at `~/.ui-audit/config` (JSON). `ANTHROPIC_API_KEY` environment variable overrides the file. A `--api-key` flag overrides both.

**When to use:** Any CLI that calls an external API with credentials. This pattern is well-understood by developers (same as AWS CLI, GitHub CLI, etc.).

**Trade-offs:** Viper adds ~400KB to the binary. Acceptable for a CLI tool. Alternatively, implement directly with `os.UserHomeDir()` and a simple JSON marshal — viable for the small config surface.

**Example:**
```go
// internal/config/config.go
func Load() (*Config, error) {
    viper.SetConfigName("config")
    viper.SetConfigType("json")
    viper.AddConfigPath("~/.ui-audit/")
    viper.AutomaticEnv()
    viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
    // ANTHROPIC_API_KEY in env maps to anthropic.api_key in config
    viper.BindEnv("anthropic.api_key", "ANTHROPIC_API_KEY")
    _ = viper.ReadInConfig() // not an error if missing — first-run creates it
    return unmarshalConfig()
}
```

### Pattern 3: Phase-Isolated Invocation (Stateless via Disk)

**What:** Each CLI sub-command (diagnose / redesign / verify) reads prior phase reports from `.ui-audit/` before executing, executes its phase, and writes its own report. No in-memory state is passed between phases. The Go CLI mirrors the same disk-based state design already in SKILL.md.

**When to use:** Any multi-phase workflow where phases can be run individually or in sequence. Disk-as-state makes individual phase commands first-class, not afterthoughts.

**Trade-offs:** Slightly more file I/O. In exchange: phases are independently invocable, the workflow survives interruptions, and the report format is the implicit test of the data contract.

## Data Flow

### Go CLI — Full Run Flow

```
User: ui-audit run [project-dir]
    |
    v
cmd/run.go
    |-- Load config (internal/config)
    |-- First-run check: no API key? -> firstrun.go prompts, saves to ~/.ui-audit/config
    |
    v
internal/audit/detect.go
    |-- Scan project dir for framework markers
    |-- Return: detected frameworks, UI source file paths
    |
    v
internal/audit/phases.go -- Phase 1: DIAGNOSE
    |-- Build diagnosis prompt (internal/claude/prompts.go)
    |-- Send to Anthropic API (internal/claude/client.go)
    |-- Parse response
    |-- internal/report/writer.go -> .ui-audit/ui-audit-diagnosis.md
    |
    v
[User presented with summary; confirms scope for redesign]
    |
    v
internal/audit/phases.go -- Phase 2: REDESIGN
    |-- internal/report/reader.go reads ui-audit-diagnosis.md
    |-- Build redesign prompt with findings context
    |-- Send to Anthropic API
    |-- Apply file changes to project
    |-- internal/report/writer.go -> .ui-audit/ui-audit-redesign.md
    |
    v
internal/audit/phases.go -- Phase 3: VERIFY
    |-- internal/report/reader.go reads both prior reports
    |-- Build verification prompt
    |-- Send to Anthropic API
    |-- internal/report/writer.go -> .ui-audit/ui-audit-verification.md
    |-- Verdict: PASS -> write ui-audit-summary.md
    |            FAIL -> loop back to Phase 2
```

### Claude Code Skill — Full Run Flow

```
User: /ui-audit
    |
    v
SKILL.md loaded by Claude Code runtime
    |-- Step 0: inline Node.js reads ~/.claude/settings.json
    |           checks enabledPlugins -> DEPS_OK or DEPS_MISSING
    |
    v
Claude scans project (framework detection instructions in SKILL.md)
    |
    v
Phase 1: Claude invokes ui-ux-pro-max plugin
    |-- Audits against 10 UX categories
    |-- Writes .ui-audit/ui-audit-diagnosis.md (report schema from SKILL.md)
    |
    v
[User scoping gate — same as CLI]
    |
    v
Phase 2: Claude invokes frontend-design plugin
    |-- Reads ui-audit-diagnosis.md from disk
    |-- Implements changes; writes .ui-audit/ui-audit-redesign.md
    |
    v
Phase 3: Claude invokes ui-ux-pro-max plugin
    |-- Reads both prior reports from disk
    |-- Writes .ui-audit/ui-audit-verification.md
    |-- PASS -> writes ui-audit-summary.md
```

### Key Data Flows

1. **API key resolution (Go CLI):** `--api-key` flag > `ANTHROPIC_API_KEY` env var > `~/.ui-audit/config` file > first-run interactive prompt
2. **Phase-to-phase context:** All three phases write and read `.ui-audit/*.md` files — same directory, same schema, regardless of entry point (skill or CLI)
3. **Plugin dependency resolution (skill):** Inline Node.js reads `~/.claude/settings.json`; writes `extraKnownMarketplaces` if needed; halts for user to run `/plugin install`
4. **Marketplace distribution:** `plugin.json` at repo root + `skills/ui-audit/SKILL.md` — user installs via `/plugin install ui-audit@<marketplace>`

## Scaling Considerations

This is a local developer tool, not a multi-user service. The relevant "scaling" questions are binary distribution and maintenance surface.

| Concern | Approach |
|---------|----------|
| Cross-platform binary | GoReleaser with `goos: [darwin, linux, windows]` + `goarch: [amd64, arm64]` matrix in GitHub Actions |
| Platform rule file maintenance | Each platform file is independent markdown; changes to audit workflow require manual sync across 4 files |
| Report schema drift (skill vs CLI) | `internal/report/schema.go` constants + integration test that generates a report and asserts headings match expected |
| npm binary distribution | `package.json` postinstall script downloads platform-specific binary from GitHub Releases |
| Plugin cache invalidation | Claude Code handles plugin versioning; bump `version` in `plugin.json` on each release |

## Anti-Patterns

### Anti-Pattern 1: Duplicating Audit Logic in Every Entry Point

**What people do:** Copy the UX checklist, phase instructions, and report template into SKILL.md, the Go CLI, and each of the four platform rule files separately.

**Why it's wrong:** Five copies of the same checklist. When you add a rule category or change a report field, you must update all five. They will drift within one release cycle.

**Do this instead:** Treat SKILL.md as the canonical workflow document. The Go CLI embeds its prompts as string templates that reference the same UX category structure. Platform rule files are thin wrappers that invoke the same workflow by describing it in platform-specific syntax — they do not re-define the rules.

### Anti-Pattern 2: Generating Reports with String Concatenation

**What people do:** Build report markdown using `fmt.Sprintf` scattered across phase functions, each hardcoding their own heading strings and table formats.

**Why it's wrong:** The CLI must produce byte-identical reports to the skill. String formatting spread across functions is impossible to audit for correctness and will silently produce different output.

**Do this instead:** All report writing flows through `internal/report/writer.go` using constants from `schema.go`. Tests assert the output matches expected fixtures. The fixture files serve as living documentation of the report format.

### Anti-Pattern 3: Making the Go CLI Depend on Claude Code

**What people do:** Have the Go CLI invoke `claude` binary or call the Claude Code plugin API to run the skill.

**Why it's wrong:** The CLI's entire value proposition is standalone operation outside AI coding tools. Depending on Claude Code being installed defeats this. It also makes the CLI untestable in environments without Claude Code.

**Do this instead:** The CLI calls the Anthropic API directly (`api.anthropic.com/v1/messages`). It replaces what the plugins do (ui-ux-pro-max's rules, frontend-design's aesthetic direction) with prompts it constructs itself. The reports it produces must match the skill's output format — that's the contract, not the implementation path.

### Anti-Pattern 4: Single `plugin.json` Defining Skills via Absolute Paths

**What people do:** Reference skill files with absolute or `~`-prefixed paths in `plugin.json`.

**Why it's wrong:** Claude Code copies plugins to a cache directory (`~/.claude/plugins/cache/`). Paths that assume installation location break after caching.

**Do this instead:** Use `${CLAUDE_PLUGIN_ROOT}` for any path reference inside `plugin.json`. For skills, relative paths from the plugin root work natively — the `skills/` directory is discovered automatically.

## Integration Points

### External Services

| Service | Integration Pattern | Notes |
|---------|---------------------|-------|
| Anthropic Messages API | Go HTTP client with `Authorization: x-api-key` header | Used only by Go CLI; skill uses Claude Code's built-in model access |
| Claude Code plugin system | `plugin.json` manifest + `.claude-plugin/` directory structure | Reads `~/.claude/settings.json` for dep checks; writes `extraKnownMarketplaces` |
| GitHub Releases | GoReleaser uploads binaries; npm postinstall fetches them | Binary URLs follow `github.com/owner/repo/releases/download/vX.Y.Z/ui-audit_OS_ARCH` |
| npm registry | Optional — `package.json` wraps binary download | Enables `npx ui-audit` and `npm install -g ui-audit` workflows |

### Internal Boundaries

| Boundary | Communication | Notes |
|----------|---------------|-------|
| `cmd/` <-> `internal/audit/` | Direct function calls; audit returns structured results | cmd layer formats output; audit layer is pure logic |
| `internal/audit/` <-> `internal/claude/` | Interface injection — `audit.Executor` interface with `claude.Client` implementation | Enables unit testing audit logic with a mock client |
| `internal/audit/` <-> `internal/report/` | `report.Write(phase, data)` function calls | Audit never builds markdown strings directly |
| Go CLI <-> `.ui-audit/` reports | File I/O only — write on phase complete, read on phase start | Same directory contract as the SKILL.md skill |
| SKILL.md <-> `plugin.json` | None at runtime — plugin.json is a manifest, not executable | Skills are discovered by directory convention, not referenced in plugin.json |
| SKILL.md <-> platform rule files | None — they are independent deployments of the same workflow | Maintained in sync by convention; no automated sync mechanism |

## Build Order Implications

**Component dependency graph:**

```
internal/report/schema.go     (no dependencies — build first)
    |
    v
internal/report/writer.go + reader.go
    |
    v
internal/claude/client.go     (no audit dependency)
    |
    +---> internal/audit/detect.go
    +---> internal/audit/checklist.go
    |
    v
internal/audit/phases.go      (depends on claude/ and report/)
    |
    v
cmd/*.go                      (depends on audit/ and config/)
    |
    v
.claude-plugin/plugin.json    (no code deps — created alongside SKILL.md changes)
platform-rules/**             (no code deps — authored in parallel with SKILL.md)
```

**Phase build order recommendation:**

1. `internal/report/schema.go` — define report constants first; every other component depends on them
2. `internal/claude/client.go` — API plumbing with no business logic; independently testable
3. `internal/config/` — auth flow; needed before any real API call can be made
4. `internal/audit/detect.go` + `checklist.go` — framework detection and rule structure; no API calls
5. `internal/audit/phases.go` — integrates claude client + report writer; integration tests here
6. `cmd/` commands — thin wrappers; test via CLI invocation against a fixture project
7. `.claude-plugin/plugin.json` — manifest only; can be authored in any phase
8. Platform rule files — translate SKILL.md workflow into platform-specific syntax; do last since workflow is stable by then

## Sources

- Claude Code Plugin Marketplace docs: https://code.claude.com/docs/en/plugin-marketplaces (HIGH confidence — official docs, verified 2026-03-26)
- Go CLI structure patterns: https://www.bytesizego.com/blog/structure-go-cli-app (MEDIUM confidence — community best practices, aligns with cobra-cli scaffold)
- Cobra + Viper integration: https://www.glukhov.org/post/2025/11/go-cli-applications-with-cobra-and-viper/ (MEDIUM confidence — recent, multi-source corroboration)
- GoReleaser cross-platform: https://goreleaser.com/ (HIGH confidence — official site)
- Platform rule file formats: https://cursor.com/docs/context/rules (Cursor .mdc), AGENTS.md Linux Foundation standard (MEDIUM confidence — WebSearch corroborated by multiple sources)
- Existing codebase analysis: `/Users/ken/dev/ui-audit-skill/.planning/codebase/ARCHITECTURE.md` (HIGH confidence — direct analysis)

---
*Architecture research for: multi-platform AI audit tool (Claude Code skill + Go CLI + platform rules)*
*Researched: 2026-03-26*
