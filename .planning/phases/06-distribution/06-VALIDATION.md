---
phase: 6
slug: distribution
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-03-26
---

# Phase 6 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go `testing` package (existing from Phases 3-4) |
| **Config file** | None (standard `go test ./...`) |
| **Quick run command** | `go test ./... -run TestVersion -v` |
| **Full suite command** | `go test ./...` |
| **Estimated runtime** | ~10 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./...`
- **After every plan wave:** Run `go test ./...` + `goreleaser build --snapshot --clean`
- **Before `/gsd:verify-work`:** Full suite must be green
- **Max feedback latency:** 15 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|-----------|-------------------|-------------|--------|
| 06-01-01 | 01 | 1 | DIST-01 | smoke | `goreleaser build --snapshot --clean` | ❌ W0 | ⬜ pending |
| 06-01-02 | 01 | 1 | DIST-02 | smoke | `goreleaser release --snapshot --clean` | ❌ W0 | ⬜ pending |
| 06-01-03 | 01 | 1 | DIST-03 | smoke | `goreleaser release --snapshot --skip=publish` | ❌ W0 | ⬜ pending |
| 06-02-01 | 02 | 2 | NPM-01 | integration | `node npm/bin/ui-audit install` in temp dir | ❌ W0 | ⬜ pending |
| 06-02-02 | 02 | 2 | NPM-02 | integration | `node npm/bin/ui-audit update` with mocked registry | ❌ W0 | ⬜ pending |
| 06-02-03 | 02 | 2 | NPM-03 | integration | `node npm/bin/ui-audit uninstall` in temp dir | ❌ W0 | ⬜ pending |
| 06-02-04 | 02 | 2 | NPM-04 | smoke | `node npm/bin/ui-audit --help` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `goreleaser` CLI installed in dev environment
- [ ] `kenstott/homebrew-tap` public GitHub repo created
- [ ] `HOMEBREW_TAP_TOKEN` PAT created and stored as repo secret
- [ ] npm org `kenstott` created (or confirm existing)
- [ ] `npm login` authenticated for `@kenstott` scope
- [ ] `var Version = "dev"` added to `cmd/ui-audit/main.go`

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| `brew install ui-audit` installs working binary | DIST-03 | Requires real Homebrew tap repo and published release | 1. Push release tag 2. Wait for GH Actions 3. `brew tap kenstott/tap` 4. `brew install ui-audit` 5. `ui-audit --version` |
| `npx @kenstott/ui-audit install` from registry | NPM-01 | Requires published npm package | 1. `npm publish` 2. In new project: `npx @kenstott/ui-audit install` 3. Verify `.claude/skills/ui-audit/SKILL.md` exists |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 15s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
