// Package report defines the canonical schema for all four ui-audit report types.
// All heading strings, table column names, and section ordering are declared as
// constants here. CLI and skill output must use these constants — no magic strings.
package report

// Diagnosis report heading constants.
const (
	DiagnosisTitle               = "# UI Audit — Diagnosis Report"
	DiagnosisSectionSummary      = "## Summary"
	DiagnosisSectionDesignSystem = "## Design System Recommendation"
	DiagnosisSectionFindings     = "## Findings by Priority"
	DiagnosisSectionFilesScanned = "## Files Scanned"
)

// Diagnosis priority subsection headings (P1 through P10).
const (
	DiagnosisP1  = "### P1: Accessibility (CRITICAL)"
	DiagnosisP2  = "### P2: Touch & Interaction (CRITICAL)"
	DiagnosisP3  = "### P3: Performance (HIGH)"
	DiagnosisP4  = "### P4: Style Selection (HIGH)"
	DiagnosisP5  = "### P5: Layout & Responsive (HIGH)"
	DiagnosisP6  = "### P6: Typography & Color (MEDIUM)"
	DiagnosisP7  = "### P7: Animation (MEDIUM)"
	DiagnosisP8  = "### P8: Forms & Feedback (MEDIUM)"
	DiagnosisP9  = "### P9: Navigation (LOW)"
	DiagnosisP10 = "### P10: Charts & Data (LOW)"
)

// DiagnosisFindingColumns defines the ordered column names for the findings table.
var DiagnosisFindingColumns = []string{"#", "Rule", "File", "Line", "Current", "Required", "Severity"}

// DiagnosisSectionOrder defines the required sequence of top-level sections in diagnosis.md.
var DiagnosisSectionOrder = []string{
	DiagnosisTitle,
	DiagnosisSectionSummary,
	DiagnosisSectionDesignSystem,
	DiagnosisSectionFindings,
	DiagnosisSectionFilesScanned,
}

// Redesign report heading constants.
const (
	RedesignTitle            = "# UI Audit — Redesign Report"
	RedesignSectionAesthetic = "## Aesthetic Direction"
	RedesignSectionIssues    = "## Issues Addressed"
	RedesignSectionFiles     = "## Files Changed"
	RedesignSectionDecisions = "## Design Decisions"
)

// RedesignIssueColumns defines the ordered column names for the issues addressed table.
var RedesignIssueColumns = []string{"Diagnosis #", "Rule", "Action Taken"}

// RedesignFilesColumns defines the ordered column names for the files changed table.
var RedesignFilesColumns = []string{"File", "Change Summary"}

// RedesignSectionOrder defines the required sequence of top-level sections in redesign.md.
var RedesignSectionOrder = []string{
	RedesignTitle,
	RedesignSectionAesthetic,
	RedesignSectionIssues,
	RedesignSectionFiles,
	RedesignSectionDecisions,
}

// Verification report heading constants.
const (
	VerificationTitle              = "# UI Audit — Verification Report"
	VerificationSectionComparison  = "## Before / After Comparison"
	VerificationSectionScore       = "## Score"
	VerificationSectionRegressions = "## Regressions (if any)"
	VerificationSectionNewIssues   = "## New Issues Introduced"
	VerificationSectionVerdict     = "## Verdict"
)

// VerificationComparisonColumns defines the ordered column names for the before/after comparison table.
var VerificationComparisonColumns = []string{"Diagnosis #", "Rule", "Severity", "Status", "Notes"}

// VerificationSectionOrder defines the required sequence of top-level sections in verification.md.
var VerificationSectionOrder = []string{
	VerificationTitle,
	VerificationSectionComparison,
	VerificationSectionScore,
	VerificationSectionRegressions,
	VerificationSectionNewIssues,
	VerificationSectionVerdict,
}

// Summary report heading constants.
const (
	SummaryTitle             = "# UI Audit — Summary"
	SummarySectionOverview   = "## Overview"
	SummarySectionAesthetic  = "## Aesthetic Direction"
	SummarySectionKeyChanges = "## Key Changes"
	SummarySectionFiles      = "## Files Changed"
	SummarySectionRemaining  = "## Remaining Work"
	SummarySectionReports    = "## Reports"
)

// SummarySectionOrder defines the required sequence of top-level sections in summary.md.
var SummarySectionOrder = []string{
	SummaryTitle,
	SummarySectionOverview,
	SummarySectionAesthetic,
	SummarySectionKeyChanges,
	SummarySectionFiles,
	SummarySectionRemaining,
	SummarySectionReports,
}
