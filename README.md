# ui-audit

A multi-platform UI/UX audit tool that runs a structured **diagnose-redesign-verify** workflow against any frontend codebase. Available as a Claude Code skill, standalone Go CLI, platform rule files for Cursor/Windsurf/Codex/Continue.dev, and an npm package.

## What It Does

ui-audit chains two complementary AI skills into a repeatable three-phase cycle:

1. **Diagnose** — Audit the current UI against 99 evidence-based UX rules (accessibility, touch targets, performance, typography, color, animation, forms, navigation, and more)
2. **Redesign** — Fix diagnosed issues while elevating visual quality with a bold, intentional aesthetic direction
3. **Verify** — Re-audit changed components to catch regressions, looping back to redesign until clean

Each phase produces a structured markdown report in `.ui-audit/` so findings persist across sessions and context resets.

## How to Use It

There are four ways to run ui-audit, depending on your setup:

### Option 1: Claude Code Skill

If you use [Claude Code](https://docs.anthropic.com/en/docs/claude-code), install ui-audit as a skill:

```bash
# macOS / Linux
git clone https://github.com/scottkw/ui-audit-skill.git
cd ui-audit-skill && ./install.sh

# Windows (PowerShell)
git clone https://github.com/scottkw/ui-audit-skill.git
cd ui-audit-skill; .\install.ps1

# Cross-platform (Node.js)
git clone https://github.com/scottkw/ui-audit-skill.git
cd ui-audit-skill && node install.mjs
```

Then navigate to any frontend project and invoke:

```
/ui-audit
```

Or use natural language — "audit my UI", "review the UX", "diagnose and fix my UI issues".

**Dependencies:** The skill requires two Claude Code plugins ([ui-ux-pro-max](https://github.com/nextlevelbuilder/ui-ux-pro-max-skill) and [frontend-design](https://github.com/anthropics/claude-plugins-official)). On first run, it checks for both and walks you through installation if either is missing.

### Option 2: Claude Code Marketplace Plugin

Install directly from the marketplace:

```
/plugin install scottkw/ui-audit-skill
```

### Option 3: Go CLI (Standalone)

The Go CLI calls the Claude API directly — no Claude Code required.

**Homebrew (macOS):**

```bash
brew install scottkw/tap/ui-audit
```

**From source:**

```bash
go install github.com/scottkw/ui-audit-skill@latest
```

**First run** prompts for your Anthropic API key and saves it to `~/.ui-audit/config`. Set `ANTHROPIC_API_KEY` as an environment variable to skip the prompt.

```bash
# Full three-phase audit
ui-audit run

# Individual phases
ui-audit diagnose
ui-audit redesign
ui-audit verify

# Show config and detected framework
ui-audit config get
```

### Option 4: npm

```bash
# Install skill + rule files into your project
npx @scottkw/ui-audit install

# Update to latest version
npx @scottkw/ui-audit update

# Remove installed files
npx @scottkw/ui-audit uninstall

# Run CLI directly (requires API key)
npx @scottkw/ui-audit run
```

### Option 5: Platform Rule Files

Copy the appropriate rule file into your project for native AI assistant integration:

| Platform | File | Location |
|----------|------|----------|
| Cursor | `ui-audit.mdc` | `.cursor/rules/ui-audit.mdc` |
| Windsurf | `ui-audit.md` | `.windsurf/rules/ui-audit.md` |
| Codex (OpenAI) | `AGENTS.md` | Project root |
| Continue.dev | `ui-audit.md` | `.continue/rules/ui-audit.md` |

The npm installer (`npx @scottkw/ui-audit install`) copies all rule files automatically.

## Targeted Phases

You don't have to run the full cycle. Request a specific phase:

| Request | What happens |
|---------|-------------|
| "Just diagnose my UI, don't change anything" | Phase 1 only — writes `ui-audit-diagnosis.md` |
| "Redesign this component" | Phase 2 only — reads diagnosis if it exists, writes `ui-audit-redesign.md` |
| "Verify my UI changes didn't break accessibility" | Phase 3 only — reads prior reports, writes `ui-audit-verification.md` |

## Supported Frameworks

The tool auto-detects your stack:

- **Web SPAs** — React, Vue, Svelte, Next.js, Nuxt, Angular
- **Desktop apps** — Electron, Wails (Go + web), Tauri (Rust + web)
- **Mobile** — React Native, Flutter, SwiftUI
- **Static** — Plain HTML/CSS/JS, Tailwind, Astro

## Output

All reports are written to `.ui-audit/` in your project root:

| File | Phase | Contents |
|------|-------|----------|
| `ui-audit-diagnosis.md` | 1 | Every issue found — rule, file, line, current vs. required value, severity |
| `ui-audit-redesign.md` | 2 | Aesthetic direction, issues addressed, files changed, design decisions |
| `ui-audit-verification.md` | 3 | Before/after comparison table, score, regressions, PASS/FAIL verdict |
| `ui-audit-summary.md` | Final | Roll-up — counts, key changes, remaining work, links to all reports |

Reports persist to disk so context survives long sessions, context window compression, and session restarts.

Consider adding `.ui-audit/` to your `.gitignore` unless you want to track reports in version control.

## Audit Categories

Phase 1 evaluates your UI against these 10 priority categories (from the [ui-ux-pro-max](https://github.com/nextlevelbuilder/ui-ux-pro-max-skill) rule set):

| Priority | Category | Severity | Examples |
|----------|----------|----------|----------|
| 1 | Accessibility | CRITICAL | Contrast ratios, focus states, keyboard nav, ARIA labels |
| 2 | Touch & Interaction | CRITICAL | Target sizes (44px min), spacing, loading feedback |
| 3 | Performance | HIGH | Image formats, lazy loading, CLS, bundle splitting |
| 4 | Style Selection | HIGH | Visual consistency, icon systems, style mixing |
| 5 | Layout & Responsive | HIGH | Mobile-first, viewport meta, horizontal scroll |
| 6 | Typography & Color | MEDIUM | Font scale, line height, semantic color tokens |
| 7 | Animation | MEDIUM | Duration, transform-only, reduced-motion support |
| 8 | Forms & Feedback | MEDIUM | Labels, error placement, validation, empty states |
| 9 | Navigation | HIGH | Back behavior, deep linking, nav item limits |
| 10 | Charts & Data | LOW | Legends, tooltips, accessible color encoding |

## Architecture

The project has three layers:

- **Skill definition** (`skills/ui-audit/SKILL.md`) — Structured markdown that Claude Code interprets as behavioral instructions. Contains the full three-phase workflow, dependency checks, framework detection, and report templates.
- **Go CLI** (`cmd/`, `internal/`) — Standalone binary that replicates the orchestration logic but calls the Claude API directly via `anthropic-sdk-go`. Includes config management, framework detection, streaming API client, and report writing.
- **Distribution** — GoReleaser builds cross-platform binaries. GitHub Actions release workflow publishes to GitHub Releases, Homebrew tap, and npm (with platform-specific binary sub-packages).

## Release Pipeline

Pushing a version tag triggers the full release:

```bash
git tag -a v1.x.x -m "Release description"
git push origin v1.x.x
```

This runs `.github/workflows/release.yml` which:
1. Builds binaries for macOS (arm64/amd64), Linux (amd64), and Windows (amd64) via GoReleaser
2. Creates a GitHub Release with checksums
3. Updates the Homebrew tap formula
4. Downloads built binaries into npm platform sub-packages and publishes to npm

## Development

```bash
# Build locally
go build -o ui-audit .

# Run tests
go test ./...

# Snapshot build (no publish)
goreleaser build --snapshot --clean
```

## License

MIT
