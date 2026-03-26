# Stack Research

**Domain:** Multi-platform AI coding tool skill — Claude Code plugin + Go CLI + platform rule files + npm distribution
**Researched:** 2026-03-26
**Confidence:** HIGH (all core recommendations verified against official sources)

## Recommended Stack

### Core Technologies

| Technology | Version | Purpose | Why Recommended |
|------------|---------|---------|-----------------|
| Go | 1.23+ | CLI binary | Single static binary, zero runtime deps, cross-compiles to macOS/Windows/Linux from one machine. The only viable choice for `ui-audit` as a standalone tool given the "no runtime dependencies" constraint. |
| anthropic-sdk-go | v1.27.1 | Claude API calls from CLI | Official Anthropic SDK (not a community wrapper). Idiomatic Go, streaming support, automatic retries, context-based cancellation. Requires Go 1.23+. |
| Cobra | v1.9.x | CLI command structure | De facto standard for Go CLI tools. Used by kubectl, Hugo, Docker CLI. Provides subcommands, flags, help generation, and shell completions out of the box. |
| Viper | v1.20.x | Config file management | Pairs with Cobra for config-file + env-var + flag precedence. Handles `~/.ui-audit/config` reading and `ANTHROPIC_API_KEY` env-var override in one pass. |
| GoReleaser OSS | v2.x | Cross-platform binary release | Free, open-source. Builds for all OS/arch combinations from CI, creates GitHub releases with checksums, generates changelogs. The npm publishing feature requires GoReleaser Pro (paid) — see alternatives. |

### Claude Code Plugin Layer

| Component | Spec | Purpose | Notes |
|-----------|------|---------|-------|
| `.claude-plugin/plugin.json` | Anthropic marketplace schema | Plugin identity and metadata | Required file. Contains `name`, `description`, `source`, `category`, `author`, `version`, `keywords`. |
| `marketplace.json` (in target registry repo) | `https://anthropic.com/claude-code/marketplace.schema.json` | Registry entry pointing to the plugin | Lives in the marketplace repo (Ken's GitHub), not in this repo. References this repo via `git-subdir` source type. |
| `skills/` directory | Claude Code skill format | The `SKILL.md` skill definition | Already exists. Plugin wraps it. |

### Platform Rule Files

| Platform | Location | Format | Key Fields |
|----------|----------|--------|------------|
| Cursor | `.cursor/rules/*.mdc` | Markdown + YAML frontmatter | `description`, `globs` (array), `alwaysApply` (bool). Old `.cursorrules` root file is deprecated. |
| Windsurf | `.windsurf/rules/rules.md` | Plain Markdown | No frontmatter required. Project-level rules file. |
| OpenAI Codex | `AGENTS.md` | Plain Markdown | Placed at project root or in subdirectories. Codex reads nearest file in directory tree. Also checks `AGENTS.override.md`, `.agents.md`, `TEAM_GUIDE.md`. |
| Continue.dev | `.continue/rules/*.md` | Markdown + YAML frontmatter | `name`, `globs` (array or string), `regex`, `alwaysApply` (bool), `description`. Files loaded lexicographically — prefix with numbers to control order. |

### npm Package Distribution

| Component | Approach | Why |
|-----------|----------|-----|
| Main npm package (`ui-audit`) | Wrapper script that downloads platform binary on postinstall OR optionalDependencies pattern | Two patterns exist — see Stack Patterns below |
| Platform packages (`@ui-audit/darwin-arm64`, etc.) | Each contains the pre-compiled Go binary for that OS/arch | Follows the esbuild model: declared as `optionalDependencies`, npm skips packages that don't match `os`/`cpu` fields |
| Binary delivery | Go binary embedded in each platform package | No download at install time — binary is inside the npm tarball |

### Development Tools

| Tool | Purpose | Notes |
|------|---------|-------|
| GoReleaser OSS | Cross-platform binary builds and GitHub releases | Free. Configure `.goreleaser.yaml`. For npm, use goreleaser-npm-publisher as a separate step (GoReleaser Pro NPM feature is paid). |
| goreleaser-npm-publisher | Builds npm packages from GoReleaser artifacts | Free GitHub Action at `evg4b/goreleaser-npm-publisher-action`. Generates platform packages + wrapper automatically. |
| GitHub Actions | CI/CD for builds, releases, plugin registry submission | Standard. Trigger on tag push. |
| `go fmt` + `golangci-lint` | Code quality | Required by CLAUDE.md conventions. |

## Installation

```bash
# Go CLI dependencies
go get github.com/anthropics/anthropic-sdk-go@v1.27.1
go get github.com/spf13/cobra@v1.9.1
go get github.com/spf13/viper@v1.20.1

# Dev tools
go install github.com/goreleaser/goreleaser/v2@latest
```

```bash
# npm distribution (end user)
npm install -g ui-audit
# or
npx ui-audit --help
```

## Alternatives Considered

| Recommended | Alternative | When to Use Alternative |
|-------------|-------------|-------------------------|
| `anthropic-sdk-go` (official) | `liushuangls/go-anthropic` (community) | Never for this project. Official SDK is maintained by Anthropic, has streaming, retries, and matches the API exactly. Community wrappers lag behind API updates. |
| Cobra + Viper | `urfave/cli` | If the CLI were extremely simple (single command, no config). Cobra's overhead is justified here by multi-phase subcommands (diagnose, redesign, verify) and config file needs. |
| GoReleaser OSS + goreleaser-npm-publisher | GoReleaser Pro (paid, $15/mo) | If the team budget allows and wants native macOS `.pkg` and Windows NSIS installers. For an open-source tool, the free stack is sufficient. |
| optionalDependencies npm pattern | postinstall-download pattern | postinstall scripts are blocked by default in recent pnpm versions and some corporate npm configs. The optionalDependencies + pre-bundled binary approach (esbuild model) is more reliable. |
| `.cursor/rules/*.mdc` (new format) | `.cursorrules` root file (legacy) | Only if targeting Cursor versions before 0.45. The legacy format is deprecated. |
| `AGENTS.md` (OpenAI Codex) | Custom Codex skill config | AGENTS.md is now stewarded by the Agentic AI Foundation under Linux Foundation and is the cross-tool standard also recognized by Amp, Jules (Google), and Factory. No custom format needed. |

## What NOT to Use

| Avoid | Why | Use Instead |
|-------|-----|-------------|
| `unfunco/anthropic-sdk-go` (unofficial) | Unmaintained community fork, will diverge from official API. No streaming support parity. | `github.com/anthropics/anthropic-sdk-go` |
| `.cursorrules` root file | Deprecated by Cursor. Does not support glob scoping or multiple focused rule files. | `.cursor/rules/*.mdc` with frontmatter |
| GoReleaser Pro npm feature | Paid feature ($15/mo subscription). The free stack covers all requirements. | GoReleaser OSS + `evg4b/goreleaser-npm-publisher-action` |
| postinstall-download (curl binary at install time) | Blocked by pnpm by default, corporate npm configs, and air-gapped environments. Also fragile if GitHub releases URL changes. | optionalDependencies with pre-bundled platform binaries |
| `spf13/viper` global singleton (`viper.GetString()`) | Global state makes testing difficult and causes subtle bugs in multi-command CLIs. | Instantiate a `*viper.Viper` and pass it explicitly. |
| `.windsurfrules` root file | Older convention. The `.windsurf/rules/` directory is the current location. | `.windsurf/rules/rules.md` |

## Stack Patterns by Variant

**For the Go CLI first-run setup:**
- Use `viper.SetConfigFile(filepath.Join(os.UserHomeDir(), ".ui-audit", "config"))` + `viper.BindEnv("api_key", "ANTHROPIC_API_KEY")`
- On first run, if `api_key` is empty after Viper resolution, prompt interactively with `bufio.Scanner` and write config file to `~/.ui-audit/config`
- Env var override happens automatically because Viper checks env before config file in the priority chain

**For npm platform package structure:**
- Publish `@ui-audit/darwin-arm64`, `@ui-audit/darwin-x64`, `@ui-audit/linux-x64`, `@ui-audit/linux-arm64`, `@ui-audit/win32-x64` with `"os"` and `"cpu"` fields in each `package.json`
- Main `ui-audit` package lists all five as `optionalDependencies` and contains a JS shim in `bin/ui-audit` that resolves the right binary at runtime via `process.platform` + `process.arch`
- Reference implementation: esbuild's npm package structure

**For the Claude Code plugin registry:**
- This repo gets referenced from the marketplace repo (Ken's GitHub) via a `marketplace.json` entry using `"source": { "source": "git-subdir", "url": "owner/repo", "path": ".", "ref": "main", "sha": "<commit>" }`
- The `sha` field must be updated on each release — a GitHub Action can automate this via PR to the marketplace repo

**For platform rule files as distributable assets:**
- Ship the rule files as templates in this repo under `rules/` (e.g., `rules/cursor.mdc`, `rules/windsurf.md`, `rules/AGENTS.md`, `rules/continue.md`)
- The install script (Bash/PowerShell/Node.js) copies them to the correct project-relative locations
- Do NOT hardcode project-specific paths in the rule files — use relative references

## Version Compatibility

| Package | Compatible With | Notes |
|---------|-----------------|-------|
| `anthropic-sdk-go@v1.27.1` | Go 1.23+ | Official docs state Go 1.23 minimum (GitHub README says 1.22; official docs page says 1.23 — use 1.23 to be safe) |
| `cobra@v1.9.x` | Go 1.18+ | No known compatibility issues |
| `viper@v1.20.x` | Go 1.18+ | v1.20 switches to `mapstructure` v2; ensure you don't pin `mapstructure` v1 elsewhere |
| GoReleaser v2 | Go 1.21+ (toolchain) | v2 dropped support for the old `.goreleaser.yml` v1 schema; use `version: 2` in `.goreleaser.yaml` |

## Sources

- `github.com/anthropics/anthropic-sdk-go` — version v1.27.1 confirmed, Go 1.23 requirement confirmed
- [platform.claude.com/docs/en/api/sdks/go](https://platform.claude.com/docs/en/api/sdks/go) — streaming API, tool calling, retry behavior — HIGH confidence
- [github.com/anthropics/claude-plugins-official](https://github.com/anthropics/claude-plugins-official) — `marketplace.json` schema, plugin directory structure — HIGH confidence
- [developers.openai.com/codex/guides/agents-md](https://developers.openai.com/codex/guides/agents-md) — AGENTS.md format and discovery order — HIGH confidence
- [docs.continue.dev/customize/deep-dives/rules](https://docs.continue.dev/customize/deep-dives/rules) — `.continue/rules/` format, frontmatter fields — HIGH confidence
- [prpm.dev/blog/cursor-rules](https://prpm.dev/blog/cursor-rules) — Cursor `.mdc` frontmatter fields, deprecation of `.cursorrules` — MEDIUM confidence (third-party blog, consistent with official Cursor behavior)
- [goreleaser.com/customization/npm/](https://goreleaser.com/customization/npm/) — npm publishing mechanism, postinstall pattern — HIGH confidence (official docs)
- [github.com/evg4b/goreleaser-npm-publisher-action](https://github.com/evg4b/goreleaser-npm-publisher-action) — free alternative for npm publishing — MEDIUM confidence (community tool, actively maintained)
- [sentry.engineering/blog/publishing-binaries-on-npm](https://sentry.engineering/blog/publishing-binaries-on-npm) — optionalDependencies binary pattern — MEDIUM confidence
- [github.com/spf13/cobra](https://github.com/spf13/cobra), [github.com/spf13/viper](https://github.com/spf13/viper) — active, no deprecation signals — HIGH confidence

---
*Stack research for: multi-platform AI coding tool skill (Claude Code plugin + Go CLI + platform rule files + npm)*
*Researched: 2026-03-26*
