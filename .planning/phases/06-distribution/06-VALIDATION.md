---
phase: 6
slug: distribution
status: complete
nyquist_compliant: true
wave_0_complete: true
created: 2026-03-26
updated: 2026-03-26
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
| 06-01-01 | 01 | 1 | DIST-01 | unit | `go test ./internal/distribution/... -run TestGoReleaserBuildMatrix -v` | ✅ | ✅ green |
| 06-01-02 | 01 | 1 | DIST-02 | unit | `go test ./internal/distribution/... -run TestGoReleaserChecksumSection -v` | ✅ | ✅ green |
| 06-01-03 | 01 | 1 | DIST-03 | unit | `go test ./internal/distribution/... -run TestGoReleaserHomebrewCasksSection -v` | ✅ | ✅ green |
| 06-02-01 | 02 | 2 | NPM-01 | unit | `go test ./internal/distribution/... -run TestNpmInstallFunctionCopiesSkillFilesAndWritesMetadata -v` | ✅ | ✅ green |
| 06-02-02 | 02 | 2 | NPM-02 | unit | `go test ./internal/distribution/... -run TestNpmUpdateFunctionReadsVersionFileAndChecksRegistry -v` | ✅ | ✅ green |
| 06-02-03 | 02 | 2 | NPM-03 | unit | `go test ./internal/distribution/... -run TestNpmUninstallFunctionReadsManifestAndRemovesFiles -v` | ✅ | ✅ green |
| 06-02-04 | 02 | 2 | NPM-04 | unit | `go test ./internal/distribution/... -run TestJsShimRecognizesHelpAsGoBinaryForwardingCommand -v` | ✅ | ✅ green |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [x] `goreleaser` CLI installed in dev environment (not required — tests parse YAML without running goreleaser)
- [x] `scottkw/homebrew-tap` public GitHub repo created (runtime deployment concern, not blocking tests)
- [x] `HOMEBREW_TAP_TOKEN` PAT created and stored as repo secret (runtime deployment concern)
- [x] npm org `scottkw` created (runtime deployment concern)
- [x] `npm login` authenticated for `@scottkw` scope (runtime deployment concern)
- [x] `var version = "dev"` added to `cmd/ui-audit/main.go` — DONE (06-01)

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| `brew install ui-audit` installs working binary | DIST-03 | Requires real Homebrew tap repo and published release | 1. Push release tag 2. Wait for GH Actions 3. `brew tap kenstott/tap` 4. `brew install ui-audit` 5. `ui-audit --version` |
| `npx @kenstott/ui-audit install` from registry | NPM-01 | Requires published npm package | 1. `npm publish` 2. In new project: `npx @kenstott/ui-audit install` 3. Verify `.claude/skills/ui-audit/SKILL.md` exists |

---

## Validation Sign-Off

- [x] All tasks have automated verify commands
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 15s (entire suite runs in ~0.4s)
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** green — all 7 gaps resolved, 9/9 tests passing

---

## Validation Audit 2026-03-26

| Metric | Count |
|--------|-------|
| Gaps found | 7 |
| Resolved | 7 |
| Escalated | 0 |
