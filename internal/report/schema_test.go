package report_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kenstott/ui-audit-skill/internal/report"
)

// fixtureContent reads a fixture file from testdata/ relative to the package directory.
func fixtureContent(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join("..", "..", "testdata", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("could not read fixture %s: %v", name, err)
	}
	return string(data)
}

// assertContains fails the test if s does not contain substr.
func assertContains(t *testing.T, s, substr, context string) {
	t.Helper()
	if !strings.Contains(s, substr) {
		t.Errorf("%s: fixture missing %q", context, substr)
	}
}

func TestDiagnosisFixtureContainsAllHeadings(t *testing.T) {
	content := fixtureContent(t, "diagnosis.md")
	headings := []struct {
		name  string
		value string
	}{
		{"DiagnosisTitle", report.DiagnosisTitle},
		{"DiagnosisSectionSummary", report.DiagnosisSectionSummary},
		{"DiagnosisSectionDesignSystem", report.DiagnosisSectionDesignSystem},
		{"DiagnosisSectionFindings", report.DiagnosisSectionFindings},
		{"DiagnosisSectionFilesScanned", report.DiagnosisSectionFilesScanned},
	}
	for _, h := range headings {
		assertContains(t, content, h.value, "diagnosis.md/"+h.name)
	}
}

func TestDiagnosisFixtureContainsAllPriorities(t *testing.T) {
	content := fixtureContent(t, "diagnosis.md")
	priorities := []struct {
		name  string
		value string
	}{
		{"DiagnosisP1", report.DiagnosisP1},
		{"DiagnosisP2", report.DiagnosisP2},
		{"DiagnosisP3", report.DiagnosisP3},
		{"DiagnosisP4", report.DiagnosisP4},
		{"DiagnosisP5", report.DiagnosisP5},
		{"DiagnosisP6", report.DiagnosisP6},
		{"DiagnosisP7", report.DiagnosisP7},
		{"DiagnosisP8", report.DiagnosisP8},
		{"DiagnosisP9", report.DiagnosisP9},
		{"DiagnosisP10", report.DiagnosisP10},
	}
	for _, p := range priorities {
		assertContains(t, content, p.value, "diagnosis.md/"+p.name)
	}
}

func TestDiagnosisColumnHeaders(t *testing.T) {
	content := fixtureContent(t, "diagnosis.md")
	// Build expected table header from columns
	cols := report.DiagnosisFindingColumns
	header := "| " + strings.Join(cols, " | ") + " |"
	assertContains(t, content, header, "diagnosis.md/DiagnosisFindingColumns")
}

func TestRedesignFixtureContainsAllHeadings(t *testing.T) {
	content := fixtureContent(t, "redesign.md")
	headings := []struct {
		name  string
		value string
	}{
		{"RedesignTitle", report.RedesignTitle},
		{"RedesignSectionAesthetic", report.RedesignSectionAesthetic},
		{"RedesignSectionIssues", report.RedesignSectionIssues},
		{"RedesignSectionFiles", report.RedesignSectionFiles},
		{"RedesignSectionDecisions", report.RedesignSectionDecisions},
	}
	for _, h := range headings {
		assertContains(t, content, h.value, "redesign.md/"+h.name)
	}
}

func TestRedesignColumnHeaders(t *testing.T) {
	content := fixtureContent(t, "redesign.md")

	issueHeader := "| " + strings.Join(report.RedesignIssueColumns, " | ") + " |"
	assertContains(t, content, issueHeader, "redesign.md/RedesignIssueColumns")

	filesHeader := "| " + strings.Join(report.RedesignFilesColumns, " | ") + " |"
	assertContains(t, content, filesHeader, "redesign.md/RedesignFilesColumns")
}

func TestVerificationFixtureContainsAllHeadings(t *testing.T) {
	content := fixtureContent(t, "verification.md")
	headings := []struct {
		name  string
		value string
	}{
		{"VerificationTitle", report.VerificationTitle},
		{"VerificationSectionComparison", report.VerificationSectionComparison},
		{"VerificationSectionScore", report.VerificationSectionScore},
		{"VerificationSectionRegressions", report.VerificationSectionRegressions},
		{"VerificationSectionNewIssues", report.VerificationSectionNewIssues},
		{"VerificationSectionVerdict", report.VerificationSectionVerdict},
	}
	for _, h := range headings {
		assertContains(t, content, h.value, "verification.md/"+h.name)
	}
}

func TestVerificationColumnHeaders(t *testing.T) {
	content := fixtureContent(t, "verification.md")
	header := "| " + strings.Join(report.VerificationComparisonColumns, " | ") + " |"
	assertContains(t, content, header, "verification.md/VerificationComparisonColumns")
}

func TestSummaryFixtureContainsAllHeadings(t *testing.T) {
	content := fixtureContent(t, "summary.md")
	headings := []struct {
		name  string
		value string
	}{
		{"SummaryTitle", report.SummaryTitle},
		{"SummarySectionOverview", report.SummarySectionOverview},
		{"SummarySectionAesthetic", report.SummarySectionAesthetic},
		{"SummarySectionKeyChanges", report.SummarySectionKeyChanges},
		{"SummarySectionFiles", report.SummarySectionFiles},
		{"SummarySectionRemaining", report.SummarySectionRemaining},
		{"SummarySectionReports", report.SummarySectionReports},
	}
	for _, h := range headings {
		assertContains(t, content, h.value, "summary.md/"+h.name)
	}
}

func TestSectionOrder(t *testing.T) {
	tests := []struct {
		fixture string
		order   []string
		name    string
	}{
		{
			fixture: "diagnosis.md",
			order:   report.DiagnosisSectionOrder,
			name:    "DiagnosisSectionOrder",
		},
		{
			fixture: "redesign.md",
			order:   report.RedesignSectionOrder,
			name:    "RedesignSectionOrder",
		},
		{
			fixture: "verification.md",
			order:   report.VerificationSectionOrder,
			name:    "VerificationSectionOrder",
		},
		{
			fixture: "summary.md",
			order:   report.SummarySectionOrder,
			name:    "SummarySectionOrder",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := fixtureContent(t, tt.fixture)
			lastIdx := -1
			for _, section := range tt.order {
				idx := strings.Index(content, section)
				if idx == -1 {
					t.Errorf("%s: section %q not found in fixture", tt.name, section)
					continue
				}
				if idx <= lastIdx {
					t.Errorf("%s: section %q appears before previous section (idx=%d, lastIdx=%d)", tt.name, section, idx, lastIdx)
				}
				lastIdx = idx
			}
		})
	}
}

func TestFixtureCount(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("..", "..", "testdata"))
	if err != nil {
		t.Fatalf("could not read testdata directory: %v", err)
	}
	count := 0
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			count++
		}
	}
	if count != 4 {
		t.Errorf("expected 4 .md files in testdata/, got %d", count)
	}
}
