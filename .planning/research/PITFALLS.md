# Pitfalls Research

**Domain:** Multi-platform AI tool distribution — Claude Code plugin, Go CLI, npm distribution, platform rule files
**Researched:** 2026-03-26
**Confidence:** HIGH (all major claims verified against official Claude Code docs, Anthropic API docs, or official SDK issue trackers)

---

## Critical Pitfalls

### Pitfall 1: Plugin Version Not Bumped — Silent Stale Cache

**What goes wrong:**
Plugin code is updated and pushed to GitHub but the `version` field in `plugin.json` is not incremented. Existing users never receive the update because Claude Code uses the version string to determine whether the local cache is stale. The plugin appears installed and up-to-date but runs the old code.

**Why it happens:**
Developers treat `version` as cosmetic metadata rather than a cache-bust key. It is easy to forget a version bump, especially when making small fixes.

**How to avoid:**
Treat the version bump as a mandatory step in every release. Add a pre-push check or CI step that fails if the commit touches plugin files but `plugin.json` version is unchanged. Start version at `1.0.0`, increment `PATCH` for every release.

**Warning signs:**
- User reports that a bug you fixed is still occurring after they ran `/plugin update`
- `claude --debug` shows "plugin already at version X.Y.Z, skipping"
- Two refs in the marketplace point to plugins with the same `version` string

**Phase to address:** Plugin Packaging (Claude Code marketplace phase)

---

### Pitfall 2: Version Set in Both `plugin.json` and `marketplace.json`

**What goes wrong:**
When `version` appears in both the plugin manifest and the marketplace entry, `plugin.json` silently wins. The marketplace entry's version is ignored. This causes the displayed version to differ from what the marketplace advertises, and release channels cannot be managed via the marketplace alone.

**Why it happens:**
Developers add version to both places because the schema allows it and the documentation warning is easy to miss.

**How to avoid:**
Pick one authoritative location and use it exclusively. For plugins distributed through a GitHub marketplace, set version only in `plugin.json`. Remove the `version` field from marketplace entries entirely unless the plugin has no `plugin.json` (manifest-free mode).

**Warning signs:**
- Bumping version in `marketplace.json` has no visible effect on client installs
- Version shown in `/plugin` UI differs from git tag

**Phase to address:** Plugin Packaging (Claude Code marketplace phase)

---

### Pitfall 3: Plugin Name Not Kebab-Case — Claude.ai Sync Rejection

**What goes wrong:**
The plugin loads and installs successfully via `/plugin install` locally but is silently rejected during Claude.ai marketplace sync. The validator logs a warning ("Plugin name is not kebab-case") rather than a hard error, so local testing passes while sync fails.

**Why it happens:**
Claude Code accepts non-kebab-case names at the install level but the marketplace sync enforces stricter rules. Developers test locally, see it works, and ship.

**How to avoid:**
Use only lowercase letters, digits, and hyphens in `name` fields in both `plugin.json` and `marketplace.json`. Run `claude plugin validate .` as part of every CI pipeline — it catches this warning explicitly.

**Warning signs:**
- Plugin installs fine locally but does not appear in the public marketplace listing
- `claude plugin validate` outputs a warning about plugin name format

**Phase to address:** Plugin Packaging (Claude Code marketplace phase)

---

### Pitfall 4: Component Directories Inside `.claude-plugin/` Instead of Plugin Root

**What goes wrong:**
`commands/`, `agents/`, `skills/`, and `hooks/` directories are placed inside `.claude-plugin/` alongside `plugin.json`. Claude Code scans for components at the plugin root only. The plugin loads (no error) but has no visible commands, agents, or skills.

**Why it happens:**
The `.claude-plugin/` directory is the "metadata" folder, so it feels natural to put everything there. The constraint that only `plugin.json` belongs there is non-obvious.

**How to avoid:**
Remember the rule: `.claude-plugin/` contains only `plugin.json`. All components live at the plugin root. Verify with `claude --debug` after restructuring — the debug output lists which component directories were found.

**Warning signs:**
- Plugin installs without errors but `/ui-audit` command is not available
- `claude --debug` output shows no commands or skills registered for the plugin
- `claude plugin validate` returns warning: "No commands found in plugin"

**Phase to address:** Plugin Packaging (Claude Code marketplace phase)

---

### Pitfall 5: Relative Paths in Marketplace Entry Break URL-Based Distribution

**What goes wrong:**
Plugin sources use relative paths (`"./plugins/ui-audit"`) in `marketplace.json`. If any user adds the marketplace via a direct URL to `marketplace.json` rather than via a git clone, the relative paths cannot resolve and installation silently fails with a "path not found" error. Only git-based marketplace adds work.

**Why it happens:**
URL-based marketplace distribution downloads only the `marketplace.json` file — it does not clone the repository. Relative paths reference files that were never downloaded.

**How to avoid:**
Use `github` or `git-subdir` source types in marketplace entries rather than relative paths. This works for both URL-based and git-based marketplace adds, and is required if any user may add the marketplace via `/plugin marketplace add https://...`.

**Warning signs:**
- Users who add the marketplace via a URL report plugin installation failures
- Users who add via `owner/repo` shorthand work fine

**Phase to address:** Plugin Packaging (Claude Code marketplace phase)

---

### Pitfall 6: Streaming SSE Errors After HTTP 200 Are Invisible to Status-Code Handlers

**What goes wrong:**
The Go CLI starts an SSE stream and gets HTTP 200. Midway through the stream, the API sends an `error` event (e.g., `overloaded_error`, `rate_limit_error`). Code that checks HTTP status codes to decide whether to retry sees 200 and concludes the request succeeded. The stream silently truncates. The `.ui-audit/` report is written with partial or empty content.

**Why it happens:**
This is a fundamental property of SSE: the HTTP handshake completes before the response body starts. Any error that occurs after stream start arrives as an SSE event in the body, not as an HTTP error code. The Anthropic Python SDK has a confirmed bug where `status_code` is 200 on mid-stream errors instead of the actual code (529, 429, etc.).

**How to avoid:**
In the Go SSE parser, inspect every event's `type` field. The Anthropic streaming protocol sends an explicit `event: error` line with a JSON body containing `type` and `message`. Treat this as fatal and retry or surface the error regardless of HTTP status. Never use HTTP status alone as the success signal for streaming requests.

**Warning signs:**
- Reports generated by the CLI are shorter than expected or contain placeholder sections
- CLI exits with code 0 but the report is incomplete
- No error logged despite a missing `## Verification` section in the summary report

**Phase to address:** Go CLI — API integration phase

---

### Pitfall 7: Non-Streaming Requests With Large `max_tokens` Time Out on Idle Connections

**What goes wrong:**
The Go CLI makes a non-streaming `POST /v1/messages` with `max_tokens: 8192`. Some networks drop idle TCP connections after 30–90 seconds. The request reaches Anthropic, the model starts generating, but the connection is silently dropped mid-response. The HTTP client receives an EOF, returns an error, and the CLI retries — potentially consuming multiple rate-limit slots.

**Why it happens:**
Long generation requests produce no bytes for seconds or minutes while the model thinks. Network proxies and load balancers have idle connection timeouts that predate large-context LLMs.

**How to avoid:**
Always use streaming (`"stream": true`) for requests that may produce more than a few hundred tokens. For the Go HTTP client, set TCP keepalive on the connection: `net.Dialer{KeepAlive: 30 * time.Second}`. Never rely on non-streaming requests for full audit runs.

**Warning signs:**
- Intermittent `EOF` or `connection reset` errors from the HTTP client
- Errors occur only on office/VPN networks, not on home networks
- Error rate correlates with model response length

**Phase to address:** Go CLI — API integration phase

---

### Pitfall 8: API Key Stored in World-Readable Config File

**What goes wrong:**
The first-run setup writes the Anthropic API key to `~/.ui-audit/config` with default file permissions (`0644`). Any process or user on the machine can read the key. On shared developer machines or CI environments, this leaks credentials.

**Why it happens:**
Go's `os.WriteFile` creates files with the umask-modified permissions — often `0644`. Credential storage requires explicit `0600` permission setting.

**How to avoid:**
Write config files with `os.WriteFile(path, data, 0600)`. On first run, warn the user that the key is being stored locally. Respect `ANTHROPIC_API_KEY` environment variable as an override so CI/CD pipelines never need to touch the config file at all.

**Warning signs:**
- `ls -la ~/.ui-audit/config` shows `-rw-r--r--` instead of `-rw-------`
- Security scanners flag the file during CI

**Phase to address:** Go CLI — First-run setup phase

---

### Pitfall 9: npm Postinstall Script Disabled, Binary Never Downloaded

**What goes wrong:**
The npm package uses a `postinstall` script to download the correct Go binary for the user's platform. Corporate environments and security-conscious setups run `npm install --ignore-scripts`. The package installs silently with no binary present. Running `ui-audit` produces "command not found" with no explanation.

**Why it happens:**
`npm install --ignore-scripts` is widely recommended as a supply chain attack mitigation. Any npm package depending solely on `postinstall` for binary setup will fail in these environments.

**How to avoid:**
Use the dual-mechanism approach: ship platform-specific sub-packages as `optionalDependencies` (e.g., `@ui-audit/cli-darwin-arm64`) AND a `postinstall` fallback that downloads if the optional package is absent. The CLI entry point (`bin`) should detect missing binary and print a clear error with manual install instructions, not a cryptic stack trace.

**Warning signs:**
- `npm install ui-audit` succeeds but `ui-audit --version` fails with "command not found"
- Users behind corporate proxies report installation success followed by runtime failure

**Phase to address:** npm package and distribution phase

---

### Pitfall 10: Executable Bit Lost During GitHub Actions Binary Upload

**What goes wrong:**
The Go binary is built with correct permissions, uploaded as a GitHub Actions artifact with `actions/upload-artifact`, then downloaded in a later step and attached to the release. The download step strips the executable bit. The released binary requires `chmod +x` before it runs. Users on macOS/Linux download the binary, run it, and get "Permission denied".

**Why it happens:**
`actions/upload-artifact` v3 and earlier do not preserve Unix file permissions. The artifact is stored as a zip, and the extraction restores permissions based on the zip metadata, which may be absent.

**How to avoid:**
Use GoReleaser to build and publish releases rather than manual upload/download artifact steps. GoReleaser handles permissions correctly. If using raw GitHub Actions, set the executable bit explicitly after download: `chmod +x ./ui-audit-*`. Add a release verification step that downloads the released binary and runs `ui-audit --version` to confirm it is executable.

**Warning signs:**
- CI release steps succeed but testers report "Permission denied" on downloaded binaries
- `file ./ui-audit` returns a valid ELF/Mach-O but it is not executable

**Phase to address:** Go CLI — Cross-platform distribution phase

---

### Pitfall 11: CGO Dependency Breaks Cross-Compilation

**What goes wrong:**
The Go CLI inadvertently imports a package that pulls in CGO (e.g., `net` resolves to CGO DNS on some platforms, `os/user` uses CGO). Cross-compilation for Linux/Windows from a macOS GitHub Actions runner fails because there is no C cross-compiler in PATH.

**Why it happens:**
Go's standard library uses CGO for `net` and `os/user` on some platforms by default. A developer working on macOS may not notice because CGO is enabled locally. Cross-compilation disables CGO automatically (`CGO_ENABLED=0`) but if the code depends on CGO features this causes a silent linker failure or missing functionality.

**How to avoid:**
Build with `CGO_ENABLED=0` from day one. Use build tags `osusergo` and `netgo` to force pure-Go implementations: `go build -tags 'netgo osusergo' -ldflags '-extldflags "-static"'`. Verify all three platforms (macOS, Linux, Windows) in the CI matrix before the first release.

**Warning signs:**
- Cross-compilation succeeds locally (where CGO is available) but fails in CI
- Linux binary requires `libc.so.6` when run on Alpine Linux
- `ldd ./ui-audit` on Linux shows dynamic library dependencies

**Phase to address:** Go CLI — Cross-platform distribution phase

---

### Pitfall 12: Cursor `.mdc` Rule File — `alwaysApply` + `globs` Conflict

**What goes wrong:**
The Cursor rule file for ui-audit sets both `alwaysApply: true` and a `globs` pattern. The `globs` field is silently ignored when `alwaysApply: true` is set. If the intent was to scope the rule to certain files, it instead fires on every context, potentially injecting large rule content into unrelated conversations and consuming context budget.

**Why it happens:**
The two fields appear orthogonal in the `.mdc` frontmatter schema, but Cursor treats `alwaysApply: true` as overriding glob-based scoping entirely. This is not prominently documented.

**How to avoid:**
Never set both `alwaysApply: true` and `globs` in the same `.mdc` file. Decide: either the rule always applies (set `alwaysApply: true`, no globs) or it scopes to specific files (set globs, no `alwaysApply`). For ui-audit, the rule should probably scope to frontend codebases using globs, not always-apply.

**Warning signs:**
- The audit rule fires during non-frontend tasks (e.g., editing Go files)
- Context window is quickly consumed in Cursor sessions unrelated to UI work

**Phase to address:** Platform rule files phase

---

### Pitfall 13: Rule Files Drift Across Platforms — Windsurf/Cursor/AGENTS.md Diverge

**What goes wrong:**
The audit workflow is documented in four different formats (`.cursor/rules/`, `.windsurf/rules/`, `AGENTS.md`, `.continue/`). Over time the Claude Code skill (`SKILL.md`) is updated but only one or two of the platform files receive the update. Six months later, Windsurf users and Cursor users get different behavior from the same tool.

**Why it happens:**
There is no single source of truth for the workflow logic. Each file is edited independently. Reviewers do not check all four files when approving a PR that changes audit behavior.

**How to avoid:**
Treat the Claude Code `SKILL.md` as the canonical source. Generate or derive the other platform files from it rather than maintaining them independently. In CI, add a diff check: if `SKILL.md` changes, the PR must also update all platform files or fail. Document this requirement in `CONTRIBUTING.md`.

**Warning signs:**
- Platform file tests produce different audit section counts than the skill test
- A bug reported by Cursor users cannot be reproduced with the Claude Code skill
- Git blame shows `SKILL.md` updated 3 commits after the platform files

**Phase to address:** Platform rule files phase

---

### Pitfall 14: Inconsistent Report Output Between Skill and CLI

**What goes wrong:**
The Claude Code skill produces reports with slightly different heading levels or table columns than the Go CLI. Tooling built to parse `.ui-audit/` reports (grep patterns, summary scripts) works with skill output but silently fails or produces garbage with CLI output, or vice versa.

**Why it happens:**
The skill delegates to Claude (which follows the SKILL.md prompt) while the Go CLI constructs its own prompt. Small wording differences in the prompts lead to different markdown structure. This is not detected until a user tries to use both outputs together.

**How to avoid:**
Define a report schema document (a markdown template with exact headings and table columns) before building either the skill or the CLI. Both implementations must conform to this schema. Add a snapshot test that runs both and diffs the structural skeleton (headings, table headers, section names) — not the AI-generated content, but the scaffolding.

**Warning signs:**
- `grep "## Redesign Recommendations"` matches skill output but not CLI output
- Summary report has different field count depending on invocation path
- CLI-generated reports fail to render correctly in a tooling script written against skill output

**Phase to address:** Go CLI — Report parity phase; also validate during plugin packaging phase

---

## Technical Debt Patterns

| Shortcut | Immediate Benefit | Long-term Cost | When Acceptable |
|----------|-------------------|----------------|-----------------|
| Single postinstall script for binary download | Simple npm package structure | Fails in `--ignore-scripts` environments; supply chain risk | Never for public distribution |
| Hard-code model name (`claude-sonnet-4-6`) in Go CLI | No config needed | Model is deprecated; all users get errors at the same time | Only as a fallback default — must be overridable via flag or config |
| Copy workflow prose into each platform rule file | Fast to ship | Divergence guaranteed within 3 months | Never — use canonical source derivation |
| Non-streaming API calls | Simpler HTTP code | Timeouts on long generations, no incremental output | Never for full audit runs (may be acceptable for short classification calls) |
| Skip `claude plugin validate` in CI | Faster pipeline | Format regressions reach users | Never |

---

## Integration Gotchas

| Integration | Common Mistake | Correct Approach |
|-------------|----------------|------------------|
| Anthropic Messages API (streaming) | Check HTTP status code to detect errors | Parse every SSE event's `type` field; handle `event: error` regardless of HTTP status |
| Anthropic rate limits | Retry immediately on 429 | Use exponential backoff with jitter; note the API uses token-bucket (continuous replenishment), not fixed windows |
| npm `optionalDependencies` | Assume optional dep always installs | Provide postinstall fallback; detect missing binary at runtime and print actionable error |
| GitHub Actions artifact upload | Expect executable bit preserved | Set `chmod +x` explicitly after download or use GoReleaser |
| Claude Code plugin cache | Reference files with `../shared` paths | All cross-plugin dependencies must use symlinks inside the plugin directory; paths outside the plugin root are not copied to cache |
| `plugin.json` + `marketplace.json` versioning | Set version in both | Set version in exactly one place; `plugin.json` silently wins if both are set |

---

## Performance Traps

| Trap | Symptoms | Prevention | When It Breaks |
|------|----------|------------|----------------|
| Requesting full audit in one non-streaming call | Random EOF errors, CLI hangs for 2+ minutes | Always stream; set TCP keepalive on dialer | Any network with <90s idle timeout |
| SKILL.md file over 500 lines | Claude skips sections or truncates audit phases | Keep SKILL.md under 500 lines; split detail into `reference.md` loaded on demand | Context window exhaustion during multi-phase audit |
| Sending full codebase as context to each audit phase | Slow, expensive, hits 32 MB request limit | Let Claude discover files incrementally; don't dump entire repo as input | Projects with >500 source files |

---

## Security Mistakes

| Mistake | Risk | Prevention |
|---------|------|------------|
| Config file written with `0644` permissions | API key readable by all local users | Explicitly write with `os.WriteFile(path, data, 0600)` |
| Binary downloaded in postinstall without integrity check | Supply chain attack — malicious binary substituted | Verify SHA-256 of downloaded binary against a checksum published in the npm package itself |
| Sensitive values in `plugin.json` `userConfig` without `sensitive: true` | API keys stored in plaintext `settings.json` (world-readable in project scope) | Mark all credentials with `"sensitive": true` — routes them to system keychain |
| `ANTHROPIC_API_KEY` logged to stdout during debug mode | Key leaks into CI logs | Never log API key value; log only presence/absence (`"API key: [set]"` vs `"API key: [not set]"`) |

---

## UX Pitfalls

| Pitfall | User Impact | Better Approach |
|---------|-------------|-----------------|
| Silent binary missing after `npm install` | User runs `ui-audit`, gets "command not found", no guidance | CLI entry point detects missing binary and prints `ui-audit binary not found. Run: npm install ui-audit` |
| First-run API key prompt with no explanation of where key is stored | Users distrust the tool, skip setup | Print explicit message: "API key will be saved to ~/.ui-audit/config (mode 600). Set ANTHROPIC_API_KEY env var to skip this." |
| CLI exits 0 on partial report (mid-stream error) | User assumes audit succeeded; acts on incomplete findings | Exit non-zero if any required report section is missing; print which sections are absent |
| Rate limit hit mid-audit, CLI crashes without saving partial work | User must restart full audit | Save each phase's report to disk as it completes; partial reports are better than no reports |

---

## "Looks Done But Isn't" Checklist

- [ ] **Plugin distribution:** Run `claude plugin validate .` — warnings about kebab-case and missing descriptions are not surfaced by install, only by validate
- [ ] **Plugin caching:** Verify all hook and MCP scripts use `${CLAUDE_PLUGIN_ROOT}` — absolute paths work in development (plugin used in-place) but break after install (plugin copied to cache)
- [ ] **npm binary:** Test `npm install --ignore-scripts ui-audit` in a fresh environment — if the binary is absent and there is no fallback, the package is non-functional for many corporate users
- [ ] **Go CLI streaming:** Confirm that a mid-stream `overloaded_error` (injected via a test mock) is surfaced as a non-zero exit code, not swallowed
- [ ] **Cross-platform binaries:** Download the release binary on the target platform (not just verify it exists in the release) and run `ui-audit --version` — executable bit and architecture issues only manifest on the actual target
- [ ] **Report parity:** Run `diff <(skill-output headings) <(cli-output headings)` — heading structure must be identical even though content differs
- [ ] **Config file permissions:** Verify `ls -la ~/.ui-audit/config` shows `-rw-------` after first run
- [ ] **Platform rule files:** After any SKILL.md change, verify all four platform files (Cursor, Windsurf, AGENTS.md, Continue.dev) reflect the same phase structure

---

## Recovery Strategies

| Pitfall | Recovery Cost | Recovery Steps |
|---------|---------------|----------------|
| Plugin version not bumped, users on stale cache | LOW | Bump version, push — users receive update on next `/plugin update` |
| Wrong directory structure (components in `.claude-plugin/`) | LOW | Move directories to plugin root, bump version |
| Binary missing executable bit in release | MEDIUM | Re-run release pipeline with explicit `chmod +x`; patch release notes; users re-download |
| Report format divergence discovered post-release | HIGH | Requires coordinated CLI + skill version bump; users with mixed old/new output may have corrupted archives |
| API key stored world-readable, already shipped | MEDIUM | Release CLI patch that detects and fixes permissions on startup: `os.Chmod(configPath, 0600)`; notify users to rotate key |

---

## Pitfall-to-Phase Mapping

| Pitfall | Prevention Phase | Verification |
|---------|------------------|--------------|
| Plugin version not bumped | Plugin Packaging | CI check: fail if plugin files changed but version unchanged |
| Version in both plugin.json and marketplace.json | Plugin Packaging | `claude plugin validate`; grep for version field in both files |
| Name not kebab-case | Plugin Packaging | `claude plugin validate` in CI |
| Components in `.claude-plugin/` | Plugin Packaging | `claude --debug` shows registered commands count > 0 |
| Relative paths in marketplace entry | Plugin Packaging | Test marketplace add via URL, not just git |
| Streaming mid-stream errors invisible | Go CLI — API integration | Unit test: mock SSE with injected `event: error` after partial response |
| Non-streaming timeouts | Go CLI — API integration | Integration test on throttled network connection |
| API key world-readable | Go CLI — First-run setup | Automated: `stat -c %a ~/.ui-audit/config` == 600 after first run |
| npm postinstall disabled | npm distribution | Test matrix: `npm install --ignore-scripts`, `yarn --ignore-optional` |
| Executable bit lost | Go CLI — release pipeline | Post-release smoke test: download artifact, check `test -x ./ui-audit` |
| CGO cross-compilation failure | Go CLI — release pipeline | CI matrix: build for linux/amd64, linux/arm64, windows/amd64, darwin/arm64 with `CGO_ENABLED=0` |
| Cursor `alwaysApply` + `globs` conflict | Platform rule files | Manual test: open a Go file in Cursor, verify rule does not activate |
| Rule files diverge across platforms | Platform rule files | CI: diff structural headings across all platform files against SKILL.md phases |
| Report format divergence | Go CLI + Plugin Packaging | Snapshot test: diff heading structure of CLI vs skill output |

---

## Sources

- [Claude Code Plugins Reference — official docs](https://code.claude.com/docs/en/plugins-reference) — plugin manifest schema, caching behavior, path variables, validation errors (HIGH confidence)
- [Claude Code Plugin Marketplaces — official docs](https://code.claude.com/docs/en/plugin-marketplaces) — marketplace schema, strict mode, version warnings, troubleshooting table (HIGH confidence)
- [Anthropic API Errors — official docs](https://platform.claude.com/docs/en/api/errors) — HTTP error codes, streaming error behavior after 200, TCP keepalive guidance (HIGH confidence)
- [Anthropic API Streaming — official docs](https://platform.claude.com/docs/en/api/messages-streaming) — SSE event types, streaming vs non-streaming tradeoffs (HIGH confidence)
- [anthropic-sdk-python issue #1258](https://github.com/anthropics/anthropic-sdk-python/issues/1258) — confirmed mid-stream SSE errors get `status_code=200` (HIGH confidence, SDK issue tracker)
- [Sentry Engineering — Publishing binaries on npm](https://sentry.engineering/blog/publishing-binaries-on-npm) — executable bit loss, optionalDependencies risks, dual-mechanism pattern (MEDIUM confidence, verified against npm behavior)
- [Claude Code issue #37679 — format incompatibility after upgrade](https://github.com/anthropics/claude-code/issues/37679) — plugin format breaks across Claude Code versions (MEDIUM confidence)
- [Cursor Community Forum — optimal .mdc structure](https://forum.cursor.com/t/optimal-structure-for-mdc-rules-files/52260) — alwaysApply + globs conflict (MEDIUM confidence, community forum)
- [EveryDev.ai — AI rule files fragmentation](https://www.everydev.ai/p/blog-ai-coding-agent-rules-files-fragmentation-formats-and-the-push-to-standardize) — format drift across platforms (MEDIUM confidence)
- [GoReleaser cross-compilation CGO docs](https://goreleaser.com/cookbooks/cgo-and-crosscompiling/) — CGO cross-compilation constraints (HIGH confidence, official GoReleaser docs)
- [GoReleaser notarization docs](https://goreleaser.com/customization/sign/notarize/) — macOS notarization in release pipeline (HIGH confidence, official docs)

---

*Pitfalls research for: multi-platform AI tool distribution (ui-audit)*
*Researched: 2026-03-26*
