package claude

import (
	"fmt"
	"strings"

	"github.com/kenstott/ui-audit-skill/internal/report"
)

// SystemPrompt is the system-level persona instruction sent with every API call.
const SystemPrompt = "You are a senior UI/UX auditor. You produce structured markdown reports with exact section headings as specified. Never skip or rename sections. Every section must appear even if empty."

// DiagnosePrompt builds the user prompt for Phase 1 (Diagnose).
// It instructs Claude to scan the frontend project and produce a diagnosis
// report with exactly the headings defined in report.DiagnosisSectionOrder,
// the priority subsections, and the findings table columns.
func DiagnosePrompt(framework, projectDir string) string {
	headings := strings.Join(report.DiagnosisSectionOrder, "\n")
	columns := strings.Join(report.DiagnosisFindingColumns, " | ")
	return fmt.Sprintf(`You are auditing a %s frontend project located at: %s

Produce a UI/UX diagnosis report with EXACTLY these top-level sections in this order:

%s

Under "%s", include these ten priority subsections:
%s
%s
%s
%s
%s
%s
%s
%s
%s
%s

Each finding must include a table with these columns: %s
For each finding cite the specific file, line number, current value, and required value per UX rule.

Scan all frontend source files. Do not skip sections — every section must appear even if empty.`,
		framework, projectDir,
		headings,
		report.DiagnosisSectionFindings,
		report.DiagnosisP1,
		report.DiagnosisP2,
		report.DiagnosisP3,
		report.DiagnosisP4,
		report.DiagnosisP5,
		report.DiagnosisP6,
		report.DiagnosisP7,
		report.DiagnosisP8,
		report.DiagnosisP9,
		report.DiagnosisP10,
		columns,
	)
}

// RedesignPrompt builds the user prompt for Phase 2 (Redesign).
// It embeds the full diagnosis content and instructs Claude to produce a
// redesign report using the headings from report.RedesignSectionOrder.
func RedesignPrompt(framework, projectDir, diagnosisContent string) string {
	headings := strings.Join(report.RedesignSectionOrder, "\n")
	issueColumns := strings.Join(report.RedesignIssueColumns, " | ")
	fileColumns := strings.Join(report.RedesignFilesColumns, " | ")
	return fmt.Sprintf(`You are redesigning a %s frontend project located at: %s

Prior diagnosis report:
=====
%s
=====

Based on the diagnosis above, produce a redesign report with EXACTLY these sections in this order:

%s

The "%s" table must use these columns: %s
The "%s" table must use these columns: %s

Implement intentional, production-grade UI improvements. Do not skip sections — every section must appear even if empty.`,
		framework, projectDir,
		diagnosisContent,
		headings,
		report.RedesignSectionIssues, issueColumns,
		report.RedesignSectionFiles, fileColumns,
	)
}

// VerifyPrompt builds the user prompt for Phase 3 (Verify).
// It embeds both prior reports and instructs Claude to produce a verification
// report using the headings from report.VerificationSectionOrder.
func VerifyPrompt(framework, projectDir, diagnosisContent, redesignContent string) string {
	headings := strings.Join(report.VerificationSectionOrder, "\n")
	compColumns := strings.Join(report.VerificationComparisonColumns, " | ")
	return fmt.Sprintf(`You are verifying UI/UX changes for a %s frontend project located at: %s

Prior diagnosis report:
=====
%s
=====

Prior redesign report:
=====
%s
=====

Produce a verification report with EXACTLY these sections in this order:

%s

The "%s" table must use these columns: %s

The "%s" section must contain exactly one of: PASS, FAIL, or PARTIAL.

Do not skip sections — every section must appear even if empty.`,
		framework, projectDir,
		diagnosisContent,
		redesignContent,
		headings,
		report.VerificationSectionComparison, compColumns,
		report.VerificationSectionVerdict,
	)
}

// SummaryPrompt builds the user prompt for the final Summary phase.
// It embeds all three prior reports and instructs Claude to produce a summary
// using the headings from report.SummarySectionOrder.
func SummaryPrompt(framework, projectDir, diagnosisContent, redesignContent, verificationContent string) string {
	headings := strings.Join(report.SummarySectionOrder, "\n")
	return fmt.Sprintf(`You are writing a final summary for a %s frontend UI audit of the project at: %s

Prior diagnosis report:
=====
%s
=====

Prior redesign report:
=====
%s
=====

Prior verification report:
=====
%s
=====

Produce a summary report with EXACTLY these sections in this order:

%s

The "%s" section must list links or references to: ui-audit-diagnosis.md, ui-audit-redesign.md, ui-audit-verification.md.

Do not skip sections — every section must appear even if empty.`,
		framework, projectDir,
		diagnosisContent,
		redesignContent,
		verificationContent,
		headings,
		report.SummarySectionReports,
	)
}
