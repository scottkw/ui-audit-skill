# Roadmap: ui-audit

## Overview

Six phases build from the inside out: wrap the existing skill as a marketplace plugin, lock the report schema as a shared contract, build the Go CLI foundation and then wire it to the Anthropic API, translate the stable workflow into four platform rule file formats, and finally package cross-platform binaries with an npm distribution layer. Each phase delivers a coherent, independently verifiable capability before the next one depends on it.

## Phases

**Phase Numbering:**
- Integer phases (1, 2, 3): Planned milestone work
- Decimal phases (2.1, 2.2): Urgent insertions (marked with INSERTED)

Decimal phases appear between their surrounding integers in numeric order.

- [x] **Phase 1: Plugin Packaging** - Wrap existing SKILL.md as a valid Claude Code marketplace plugin (completed 2026-03-26)
- [x] **Phase 2: Report Schema** - Define and lock the canonical report structure as a shared contract (completed 2026-03-26)
- [x] **Phase 3: Go CLI Foundation** - Build config, framework detection, and report writing without API calls (completed 2026-03-26)
- [x] **Phase 4: Go CLI API Integration** - Wire streaming Anthropic API calls and three-phase audit orchestration (completed 2026-03-26)
- [x] **Phase 5: Platform Rule Files** - Translate stable workflow into Cursor, Windsurf, Codex, and Continue.dev formats (completed 2026-03-26)
- [x] **Phase 6: Distribution** - Cross-platform binary builds, GitHub Releases, Homebrew tap, and npm wrapper (completed 2026-03-26)
- [x] **Phase 7: Identity Consolidation** - Unify GitHub owner references across plugin manifests, go.mod, npm packages, and GoReleaser config (gap closure) (completed 2026-03-27)
- [x] **Phase 8: npm Platform Binary Publishing** - Wire GoReleaser binaries into npm platform sub-packages and publish via CI (gap closure) (completed 2026-03-27)
- [ ] **Phase 9: Fix GoReleaser Archive Naming** - Add project_name to .goreleaser.yaml so archive filenames match release.yml download patterns (gap closure)

## Phase Details

### Phase 1: Plugin Packaging
**Goal**: Users can install ui-audit via the Claude Code plugin marketplace
**Depends on**: Nothing (first phase)
**Requirements**: PLUG-01, PLUG-02, PLUG-03, PLUG-04
**Success Criteria** (what must be TRUE):
  1. `claude plugin validate` passes without errors or warnings
  2. `/plugin marketplace add` installs the skill and it appears in the plugin list
  3. Plugin version bump in `plugin.json` causes installed users to receive an update prompt
  4. Marketplace entry source-pins the plugin with ref and sha for reproducible team installs
**Plans:** 1/1 plans complete
Plans:
- [x] 01-01-PLAN.md — Create plugin.json manifest and marketplace.json catalog, validate with Claude Code CLI

### Phase 2: Report Schema
**Goal**: A single canonical report structure exists on disk that all delivery mechanisms must conform to
**Depends on**: Phase 1
**Requirements**: RPT-01
**Success Criteria** (what must be TRUE):
  1. `internal/report/schema.go` exists with all heading constants, table column names, and section order as Go constants
  2. Fixture report files exist in `testdata/` capturing the expected output shape for all four report types
  3. Running the skill manually produces a `.ui-audit/` directory whose headings match the fixture files
**Plans:** 1/1 plans complete
Plans:
- [x] 02-01-PLAN.md — Extract report schema as Go constants + golden fixtures with parity tests

### Phase 3: Go CLI Foundation
**Goal**: Users can run `ui-audit config` and have framework detection and report file writing work without network calls
**Depends on**: Phase 2
**Requirements**: CLI-01, CLI-02, CLI-03, CLI-04
**Success Criteria** (what must be TRUE):
  1. `ui-audit --help` shows the full command tree (run, diagnose, redesign, verify, config subcommands)
  2. First run of any audit command prompts for API key and saves it to `~/.ui-audit/config` with 0600 permissions
  3. Setting `ANTHROPIC_API_KEY` env var bypasses the config file prompt entirely
  4. `ui-audit config get` shows the stored key (masked) and framework detection output for the current directory
  5. Framework detection correctly identifies React, Vue, Electron, Tauri, Flutter, SwiftUI, and plain HTML projects
**Plans:** 2/2 plans complete
Plans:
- [x] 03-01-PLAN.md — Config package (ResolveAPIKey, Save, MaskKey) and detect package (framework detection)
- [x] 03-02-PLAN.md — Cobra command tree, PersistentPreRunE gate, config get/set wiring

### Phase 4: Go CLI API Integration
**Goal**: Users can run a full three-phase audit from the CLI and get correctly structured `.ui-audit/` reports
**Depends on**: Phase 3
**Requirements**: CLI-05, RPT-02, RPT-03
**Success Criteria** (what must be TRUE):
  1. `ui-audit run` streams output to the terminal and writes all four report files to `.ui-audit/`
  2. The CLI exits non-zero when a mid-stream SSE error produces an incomplete report
  3. Generated report files match the schema fixture structure from Phase 2 (integration test passes)
  4. Running `ui-audit diagnose`, `ui-audit redesign`, and `ui-audit verify` separately each produce their respective report file
**Plans:** 2/2 plans complete
Plans:
- [x] 04-01-PLAN.md — Claude API client, streaming loop, and prompt builders (internal/claude package)
- [x] 04-02-PLAN.md — Wire commands to claude package, report writing, integration tests

### Phase 5: Platform Rule Files
**Goal**: Developers using Cursor, Windsurf, Codex, or Continue.dev can invoke the ui-audit workflow through their native AI assistant
**Depends on**: Phase 4
**Requirements**: PLAT-01, PLAT-02, PLAT-03, PLAT-04
**Success Criteria** (what must be TRUE):
  1. Cursor auto-attaches `.cursor/rules/ui-audit.mdc` when editing frontend files matching configured globs
  2. Windsurf picks up `.windsurf/rules/ui-audit.md` and presents the three-phase workflow to Cascade
  3. `AGENTS.md` at project root is under 32 KiB and triggers the audit workflow in Codex
  4. Continue.dev loads `.continue/rules/ui-audit.md` and activates for frontend file globs
**Plans:** 2/2 plans complete
Plans:
- [x] 05-01-PLAN.md — Cursor MDC rule file and Continue.dev rule file (PLAT-01, PLAT-04)
- [x] 05-02-PLAN.md — Windsurf rule file (size-constrained) and Codex AGENTS.md (PLAT-02, PLAT-03)

### Phase 6: Distribution
**Goal**: Users can install the Go CLI via Homebrew or npx and receive cross-platform binaries
**Depends on**: Phase 5
**Requirements**: DIST-01, DIST-02, DIST-03, NPM-01, NPM-02, NPM-03, NPM-04
**Success Criteria** (what must be TRUE):
  1. `brew install ui-audit` installs a working binary on macOS (arm64 and amd64)
  2. `npx ui-audit install` copies the skill and rule files into the target project
  3. `npx ui-audit update` detects and applies a newer version
  4. `npx ui-audit uninstall` cleanly removes all installed skill and rule files
  5. GitHub Release contains signed checksums and binaries for macOS arm64/amd64, Linux amd64, and Windows amd64
**Plans:** 1/3 plans executed
Plans:
- [x] 06-01-PLAN.md — GoReleaser config, GitHub Actions release workflow, and version variable wiring (DIST-01, DIST-02, DIST-03)
- [x] 06-02-PLAN.md — npm package structure with JS shim, install/update/uninstall logic, platform sub-packages (NPM-01, NPM-02, NPM-03, NPM-04)
- [x] 06-03-PLAN.md — Smoke test GoReleaser snapshot build, verify npm install/uninstall flow, human sign-off

### Phase 7: Identity Consolidation
**Goal**: All files in the repository reference a single canonical GitHub owner, so plugin marketplace installs, Go imports, npm packages, and GoReleaser releases all resolve to the same source
**Depends on**: Phase 1, Phase 6
**Requirements**: PLUG-02, PLUG-04
**Gap Closure**: Closes identity mismatch gaps from v1.0 milestone audit
**Success Criteria** (what must be TRUE):
  1. A single GitHub owner appears in plugin.json, marketplace.json, go.mod, .goreleaser.yaml, npm package.json files, and release.yml
  2. marketplace.json SHA pin resolves to a real commit in the canonical repo
  3. `claude plugin validate .` still passes after changes
**Plans:** 1/1 plans complete
Plans:
- [x] 07-01-PLAN.md — Replace kencrema with scottkw in plugin.json and marketplace.json, update SHA pin, add identity regression test (PLUG-02, PLUG-04)

### Phase 8: npm Platform Binary Publishing
**Goal**: `npx @{owner}/ui-audit run` successfully forwards to the Go CLI binary on all supported platforms
**Depends on**: Phase 6, Phase 7
**Requirements**: NPM-04
**Gap Closure**: Closes npm binary forwarding gap from v1.0 milestone audit
**Success Criteria** (what must be TRUE):
  1. `release.yml` npm-publish job copies GoReleaser-built binaries into each `npm/platforms/*/bin/` directory
  2. `release.yml` publishes all 4 platform sub-packages to npm before the main package
  3. `npx @{owner}/ui-audit run --help` resolves the platform binary and prints help output
**Plans:** 1/1 plans complete
Plans:
- [x] 08-01-PLAN.md — Wire release.yml to download GoReleaser binaries, sync versions, publish platform sub-packages before main (NPM-04)

### Phase 9: Fix GoReleaser Archive Naming
**Goal**: GoReleaser archive filenames match the patterns used by release.yml's npm-publish job, so the release pipeline produces working npm packages
**Depends on**: Phase 6, Phase 8
**Requirements**: NPM-04
**Gap Closure**: Closes GoReleaser archive naming mismatch from v1.0 milestone audit
**Success Criteria** (what must be TRUE):
  1. `.goreleaser.yaml` contains `project_name: ui-audit` so archives are named `ui-audit_*.tar.gz`
  2. `release.yml` download patterns match GoReleaser output filenames
  3. `goreleaser build --snapshot --clean` produces archives with `ui-audit_` prefix (not `ui-audit-skill_`)
**Plans:** 1 plan
Plans:
- [x] 09-01-PLAN.md — Add project_name to .goreleaser.yaml and verify release.yml pattern alignment (NPM-04)

## Progress

**Execution Order:**
Phases execute in numeric order: 1 -> 2 -> 3 -> 4 -> 5 -> 6 -> 7 -> 8 -> 9

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Plugin Packaging | 1/1 | Complete   | 2026-03-26 |
| 2. Report Schema | 1/1 | Complete   | 2026-03-26 |
| 3. Go CLI Foundation | 2/2 | Complete   | 2026-03-26 |
| 4. Go CLI API Integration | 2/2 | Complete   | 2026-03-26 |
| 5. Platform Rule Files | 2/2 | Complete   | 2026-03-26 |
| 6. Distribution | 3/3 | Complete   | 2026-03-26 |
| 7. Identity Consolidation | 1/1 | Complete   | 2026-03-27 |
| 8. npm Platform Binary Publishing | 1/1 | Complete   | 2026-03-27 |
| 9. Fix GoReleaser Archive Naming | 0/1 | Pending    | — |
