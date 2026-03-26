# Phase 2: Report Schema — Research

**Researched:** 2026-03-26
**Domain:** Go constants pattern, markdown report fixtures, schema parity between skill template and CLI
**Confidence:** HIGH

---

## Summary

Phase 2 creates the canonical contract that all delivery mechanisms (SKILL.md, Go CLI, future platforms) must conform to. The work has two distinct parts: (1) a Go package at `internal/report/schema.go` that declares all heading strings, table column names, and section ordering as typed constants, and (2) golden fixture files in `testdata/` that capture the expected output shape for each of the four report types. No Go module exists yet — this phase also bootstraps the Go project.

The report schema is not invented here; it already exists in SKILL.md as embedded markdown templates. The work is extraction and formalization: pull the templates out of SKILL.md, define them as Go constants, and write fixture files that match those templates exactly. The Go module itself will be minimal — no API calls, no Cobra, no config — just the schema package and fixture files.

The key risk is schema drift: if the constants in `schema.go` don't exactly match what SKILL.md produces, Phase 4's integration tests will catch it, but Phase 3 (CLI report writing) will have baked in the wrong structure. Locking the fixtures first and referencing them in Phase 3 prevents this drift.

**Primary recommendation:** Extract the four report templates from SKILL.md verbatim into `testdata/` fixtures first. Then derive the Go constants from the fixtures (not from memory), so there is a single source of truth on disk before any code is written.

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| RPT-01 | Report format spec defines exact headings, table columns, field names, and section order for all four report files | Fully addressable: templates already exist in SKILL.md; need extraction to Go constants + fixture files. Section order, column names, and heading strings are all present in the embedded markdown. |
</phase_requirements>

---

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Go stdlib | 1.26.1 (installed) | Go constants package, file I/O, string comparison | No external deps needed for a constants package and test fixtures |
| `testing` (stdlib) | — | Table-driven tests for schema parity | Built in to Go, no import required |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `strings` (stdlib) | — | Heading/column string comparison in tests | String equality assertions |
| `os` (stdlib) | — | Read fixture files from testdata/ in tests | Load golden files for comparison |

### No External Dependencies

This phase requires zero external Go packages. The schema package is pure constants — no I/O, no network, no external libs. The `go.mod` initializes the module but the only imports will be stdlib.

**Installation:**

```bash
# Initialize Go module (run once, from project root)
go mod init github.com/kenstott/ui-audit

# Verify go version
go version
# go version go1.26.1 darwin/arm64 (confirmed installed)
```

**Version verification:** Go 1.26.1 is installed and available. No npm packages required for this phase.

---

## Architecture Patterns

### Recommended Project Structure

```
ui-audit-skill/              # existing repo root
├── go.mod                   # NEW — Go module declaration
├── go.sum                   # NEW — dependency checksums (empty for now)
├── internal/
│   └── report/
│       └── schema.go        # NEW — all heading/column constants + section order
├── testdata/
│   ├── diagnosis.md         # NEW — golden fixture for ui-audit-diagnosis.md
│   ├── redesign.md          # NEW — golden fixture for ui-audit-redesign.md
│   ├── verification.md      # NEW — golden fixture for ui-audit-verification.md
│   └── summary.md           # NEW — golden fixture for ui-audit-summary.md
└── skills/
    └── ui-audit/
        └── SKILL.md         # existing — source of truth for template extraction
```

### Pattern 1: Go Constants for Schema Definition

**What:** Define all heading strings, table column sequences, and section names as typed string constants (or a `const` block). Group by report type using a struct or named constant block.

**When to use:** Any time a string appears as a section heading or table column header in a report output. No magic strings scattered through the codebase.

**Example:**

```go
// Source: internal/report/schema.go
package report

// Heading constants for ui-audit-diagnosis.md
const (
    DiagnosisTitle        = "# UI Audit — Diagnosis Report"
    DiagnosisSectionSummary       = "## Summary"
    DiagnosisSectionDesignSystem  = "## Design System Recommendation"
    DiagnosisSectionFindings      = "## Findings by Priority"
    DiagnosisSectionFilesScanned  = "## Files Scanned"
)

// Column names for the findings table (in order)
var DiagnosisFindingColumns = []string{"#", "Rule", "File", "Line", "Current", "Required", "Severity"}

// Priority subsection prefixes (P1 through P10)
const (
    DiagnosisP1 = "### P1: Accessibility"
    DiagnosisP2 = "### P2: Touch & Interaction"
    DiagnosisP3 = "### P3: Performance"
    DiagnosisP4 = "### P4: Style Selection"
    DiagnosisP5 = "### P5: Layout & Responsive"
    DiagnosisP6 = "### P6: Typography & Color"
    DiagnosisP7 = "### P7: Animation"
    DiagnosisP8 = "### P8: Forms & Feedback"
    DiagnosisP9 = "### P9: Navigation"
    DiagnosisP10 = "### P10: Charts & Data"
)

// SectionOrder defines the required sequence of top-level sections in diagnosis.md
var DiagnosisSectionOrder = []string{
    DiagnosisTitle,
    DiagnosisSectionSummary,
    DiagnosisSectionDesignSystem,
    DiagnosisSectionFindings,
    DiagnosisSectionFilesScanned,
}
```

### Pattern 2: Golden Fixture Files (testdata/)

**What:** Static markdown files that capture the expected structure of each report. They use placeholder values (e.g., `<timestamp>`, `<project-name>`) for fields that vary at runtime.

**When to use:** Integration tests read these files and compare headings/column names against actual CLI output or against the constants in schema.go.

**Example fixture** (`testdata/diagnosis.md`):

```markdown
# UI Audit — Diagnosis Report
Generated: <timestamp>
Project: <project-name>
Stack: <detected framework(s)>

## Summary
- **Total issues found:** <count>
- **Critical:** <count> | **High:** <count> | **Medium:** <count> | **Low:** <count>

## Design System Recommendation
<output from --design-system search, if run>

## Findings by Priority

### P1: Accessibility (CRITICAL)
| # | Rule | File | Line | Current | Required | Severity |
|---|------|------|------|---------|----------|----------|

## Files Scanned
```

### Pattern 3: Schema Parity Verification (Phase 4 prep)

**What:** A test in `internal/report/schema_test.go` that reads each fixture file and verifies that every `const` string in `schema.go` appears in the fixture. This is the guard against drift.

**When to use:** Runs in Phase 2 to validate the constants match the fixtures. Reused in Phase 4 to validate CLI output against fixtures.

**Example:**

```go
// Source: internal/report/schema_test.go
package report_test

import (
    "os"
    "strings"
    "testing"

    "github.com/kenstott/ui-audit/internal/report"
)

func TestDiagnosisFixtureContainsAllHeadings(t *testing.T) {
    fixture, err := os.ReadFile("../../testdata/diagnosis.md")
    if err != nil {
        t.Fatalf("could not read fixture: %v", err)
    }
    content := string(fixture)
    headings := []string{
        report.DiagnosisTitle,
        report.DiagnosisSectionSummary,
        report.DiagnosisSectionDesignSystem,
        report.DiagnosisSectionFindings,
        report.DiagnosisSectionFilesScanned,
    }
    for _, h := range headings {
        if !strings.Contains(content, h) {
            t.Errorf("fixture missing heading: %q", h)
        }
    }
}
```

### Anti-Patterns to Avoid

- **Magic strings in CLI code:** Never write `"## Summary"` directly in Phase 3/4 report-writing code. Always import from `internal/report` and use the constant.
- **Deriving constants from memory:** Do not write schema.go from memory of what SKILL.md says. Read SKILL.md, extract verbatim, then write constants. One character off breaks parity.
- **Overwriting fixtures with generated output:** Fixtures are golden files — they define the contract. Never run a script that regenerates them from CLI output; that inverts the dependency. The fixture is the source of truth, the CLI must match it.
- **Struct tags for schema fields:** For this phase, plain string constants are sufficient. No need for JSON/YAML struct tags or code generation.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Schema parity testing | Custom diff engine | stdlib `strings.Contains` + table-driven tests | Heading presence checks are sufficient; no need for structural markdown diffing |
| Fixture file management | Test helper that regenerates fixtures | Static golden files committed to git | Regenerating fixtures defeats their purpose as a contract anchor |
| Markdown parsing | A markdown AST parser | String prefix matching on heading lines | The schema is defined by exact strings, not by markdown semantics |

**Key insight:** This is a naming/constants problem, not a parsing problem. The test is "does this string appear in that file," not "parse the markdown and compare the AST."

---

## Common Pitfalls

### Pitfall 1: SKILL.md Template vs. Runtime Output Mismatch

**What goes wrong:** The templates in SKILL.md use natural language placeholders like `<timestamp>` and example data rows. Fixtures copied verbatim will include these placeholders, but the test must know to skip them (or use partial matching).

**Why it happens:** Fixtures capture structure (headings, column names, section order), not runtime values. Tests that do exact string equality on the full file will always fail.

**How to avoid:** Test only heading lines and column header rows. Use `strings.Contains` per heading, not `bytes.Equal` on the whole file.

**Warning signs:** Tests pass with fixture content but fail with CLI output due to timestamp differences.

### Pitfall 2: Module Path Mismatch

**What goes wrong:** `go mod init` uses a module path like `github.com/kenstott/ui-audit` but the actual GitHub repo name is `ui-audit-skill`. If the module path doesn't match the repo, `go get` from external packages (Phase 3+) will fail.

**Why it happens:** The module path in `go.mod` must match the repo URL for external resolution. The working directory name is `ui-audit-skill` but the tool is called `ui-audit`.

**How to avoid:** Determine the canonical module path before running `go mod init`. Check the GitHub remote URL. Options: `github.com/kenstott/ui-audit-skill` (matches repo name) or `github.com/kenstott/ui-audit` (matches tool name, requires a matching repo rename or redirect). The safer choice is to match the actual repo name.

**Warning signs:** `go get github.com/kenstott/ui-audit` returns 404 in Phase 3.

### Pitfall 3: testdata/ Path Relativity in Tests

**What goes wrong:** Test files in `internal/report/` use a relative path like `../../testdata/diagnosis.md`. This works when `go test ./internal/report/...` is run from the repo root, but fails if run from inside the package directory.

**Why it happens:** Go test working directory is the package directory, not the module root. Relative paths must account for the nesting depth.

**How to avoid:** Use `../../testdata/` from `internal/report/` (two levels up). Alternatively, use `os.Getwd()` + path manipulation, or use `//go:embed` to embed fixtures into the test binary (cleaner, but adds a build directive).

**Warning signs:** `could not read fixture: open ../../testdata/diagnosis.md: no such file or directory` when running tests from a non-root directory.

### Pitfall 4: Four Reports — Don't Miss the Summary

**What goes wrong:** Development focus on the three phase reports (diagnosis, redesign, verification) and forgetting the fourth report (summary) that is generated only after Phase 3 passes.

**Why it happens:** The summary has a different trigger (written after PASS verdict in Phase 3) and slightly different structure from the three phase reports.

**How to avoid:** RPT-01 explicitly covers "all four report files." Fixture count check: `testdata/` must have four `.md` files before this phase is complete.

**Warning signs:** Phase 4 integration test coverage misses the summary report.

---

## Schema Extraction Source (from SKILL.md)

These are the four report templates as they exist in SKILL.md today. This is the authoritative source for fixtures and constants.

### Report 1: ui-audit-diagnosis.md

Top-level metadata fields (not sections — appear immediately after the title):
- `Generated: <timestamp>`
- `Project: <project-name>`
- `Stack: <detected framework(s)>`

Sections (in order):
1. `## Summary` — bullet list with `Total issues found`, `Critical`, `High`, `Medium`, `Low` counts
2. `## Design System Recommendation` — free text from search tool output
3. `## Findings by Priority` — contains P1–P10 subsections (only those with findings)
   - Subsection format: `### P<N>: <Category Name> (<severity label>)`
   - Table columns: `#`, `Rule`, `File`, `Line`, `Current`, `Required`, `Severity`
4. `## Files Scanned` — bulleted list of file paths

### Report 2: ui-audit-redesign.md

Top-level metadata fields:
- `Generated: <timestamp>`

Sections (in order):
1. `## Aesthetic Direction` — bullet list with `Tone` and `Rationale`
2. `## Issues Addressed` — table with columns: `Diagnosis #`, `Rule`, `Action Taken`
3. `## Files Changed` — table with columns: `File`, `Change Summary`
4. `## Design Decisions` — free text prose

### Report 3: ui-audit-verification.md

Top-level metadata fields:
- `Generated: <timestamp>`

Sections (in order):
1. `## Before / After Comparison` — table with columns: `Diagnosis #`, `Rule`, `Severity`, `Status`, `Notes`
2. `## Score` — bullet list with `Issues in scope`, `Fixed`, `Improved`, `Unchanged`, `Regressed` counts
3. `## Regressions (if any)` — free text detail per regression
4. `## New Issues Introduced` — free text
5. `## Verdict` — one of `**PASS**` or `**FAIL**` with explanation
6. `## Re-verification <N>` — appended (not overwritten) per loop iteration if FAIL

### Report 4: ui-audit-summary.md

Top-level metadata fields:
- `Generated: <timestamp>`
- `Project: <project-name>`

Sections (in order):
1. `## Overview` — bullet list with `Issues diagnosed`, `Issues fixed`, `Issues improved`, `Remaining for future work`, `Regressions introduced and resolved`, `Verification loops` counts
2. `## Aesthetic Direction` — brief prose
3. `## Key Changes` — bulleted list
4. `## Files Changed` — full list
5. `## Remaining Work` — issues marked UNCHANGED
6. `## Reports` — markdown links to the three phase reports

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Inline string literals in CLI code | Centralized constants package | This phase establishes the pattern | CLI code in Phase 3 imports constants instead of duplicating strings |
| Schema defined only in prose (SKILL.md) | Schema defined as Go constants + golden fixtures | This phase | Machine-verifiable parity between skill and CLI output |

**No deprecated patterns apply to this phase** — it is greenfield Go code with no legacy to migrate.

---

## Open Questions

1. **Go module path: `github.com/kenstott/ui-audit` or `github.com/kenstott/ui-audit-skill`?**
   - What we know: Repo is named `ui-audit-skill` on GitHub. Tool is invoked as `ui-audit`.
   - What's unclear: Whether the repo will be renamed to `ui-audit` or kept as `ui-audit-skill`. Module path must match repo URL for external Go import resolution in Phase 3+.
   - Recommendation: Use `github.com/kenstott/ui-audit-skill` to match current repo name. If repo is renamed before Phase 3, update `go.mod` at that point. A `go.mod` edit is a 1-line change.

2. **Should `//go:embed` be used for fixture files in tests?**
   - What we know: `//go:embed testdata/*.md` would embed fixtures into the test binary, eliminating relative path fragility.
   - What's unclear: Whether the added build directive complexity is worth it for a simple constants test.
   - Recommendation: Use relative path `../../testdata/` for simplicity in Phase 2. Switch to `//go:embed` in Phase 4 when integration tests have more complex fixture needs.

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain | `go mod init`, `go test` | Yes | 1.26.1 (darwin/arm64) | — |

No external dependencies beyond the Go toolchain are required for this phase.

---

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go stdlib `testing` package |
| Config file | none — standard `go test` invocation |
| Quick run command | `go test ./internal/report/...` |
| Full suite command | `go test ./...` |

### Phase Requirements to Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|--------------|
| RPT-01 | All four report headings present as Go constants | unit | `go test ./internal/report/... -run TestDiagnosisFixture` | No — Wave 0 |
| RPT-01 | All four report table columns present as Go constants | unit | `go test ./internal/report/... -run TestColumnConstants` | No — Wave 0 |
| RPT-01 | Section order constants match fixture file order | unit | `go test ./internal/report/... -run TestSectionOrder` | No — Wave 0 |
| RPT-01 | testdata/ contains exactly four fixture files | unit | `go test ./internal/report/... -run TestFixtureCount` | No — Wave 0 |

### Sampling Rate

- **Per task commit:** `go test ./internal/report/...`
- **Per wave merge:** `go test ./...`
- **Phase gate:** Full suite green before `/gsd:verify-work`

### Wave 0 Gaps

- [ ] `go.mod` — module declaration (`go mod init`)
- [ ] `internal/report/schema.go` — all constants; covers RPT-01
- [ ] `internal/report/schema_test.go` — heading presence, column presence, section order, fixture count tests
- [ ] `testdata/diagnosis.md` — golden fixture
- [ ] `testdata/redesign.md` — golden fixture
- [ ] `testdata/verification.md` — golden fixture
- [ ] `testdata/summary.md` — golden fixture

---

## Sources

### Primary (HIGH confidence)

- `skills/ui-audit/SKILL.md` (this repo) — authoritative source for all four report templates; all headings, column names, section order, and metadata fields extracted from embedded markdown blocks
- Go 1.26.1 stdlib docs — `testing`, `strings`, `os` packages; no external verification needed
- `.planning/research/STACK.md` (this repo) — module path conventions, Go version requirements verified 2026-03-26

### Secondary (MEDIUM confidence)

- `.planning/ROADMAP.md` — Phase 2 success criteria confirming `internal/report/schema.go` location and `testdata/` fixture requirement
- `.planning/REQUIREMENTS.md` — RPT-01 requirement text verbatim

---

## Metadata

**Confidence breakdown:**

- Standard stack: HIGH — Go stdlib only, toolchain confirmed installed
- Architecture: HIGH — constants pattern is well-established Go; schema source is in-repo SKILL.md
- Pitfalls: HIGH — derived from direct inspection of SKILL.md template structure and Go module conventions

**Research date:** 2026-03-26
**Valid until:** 2026-05-26 (stable domain — Go stdlib, in-repo SKILL.md templates)
