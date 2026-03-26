package cmd

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kenstott/ui-audit-skill/internal/report"
	"github.com/spf13/cobra"
)

// startFakeAnthropicServer creates a fake Anthropic SSE server that returns the
// given response text wrapped in a single content_block_delta event followed by
// a message_stop event.
func startFakeAnthropicServer(responseText string) *httptest.Server {
	body := fmt.Sprintf(
		"event: content_block_delta\n"+
			`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":%q}}`+"\n\n"+
			"event: message_stop\n"+
			`data: {"type":"message_stop"}`+"\n\n",
		responseText,
	)
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
}

// startFakeAnthropicServerError creates a fake Anthropic SSE server that returns
// a partial delta followed by a mid-stream SSE error event.
func startFakeAnthropicServerError() *httptest.Server {
	body := "event: content_block_delta\n" +
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"partial"}}` + "\n\n" +
		"event: error\n" +
		`data: {"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}` + "\n\n"
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
}

// diagnoseCannedResponse builds a canned response that contains all DiagnosisSectionOrder headings.
func diagnoseCannedResponse() string {
	return strings.Join(report.DiagnosisSectionOrder, "\n\n") + "\n"
}

// redesignCannedResponse builds a canned response that contains all RedesignSectionOrder headings.
func redesignCannedResponse() string {
	return strings.Join(report.RedesignSectionOrder, "\n\n") + "\n"
}

// verifyCannedResponse builds a canned response that contains all VerificationSectionOrder headings.
func verifyCannedResponse() string {
	return strings.Join(report.VerificationSectionOrder, "\n\n") + "\n"
}

// summaryCannedResponse builds a canned response that contains all SummarySectionOrder headings.
func summaryCannedResponse() string {
	return strings.Join(report.SummarySectionOrder, "\n\n") + "\n"
}

// fakeCmd returns a minimal *cobra.Command with a background context for use in tests.
func fakeCmd() *cobra.Command {
	cmd := &cobra.Command{}
	cmd.SetContext(context.Background())
	return cmd
}

// TestDiagnoseWritesReport verifies that runDiagnose creates .ui-audit/ui-audit-diagnosis.md
// containing all DiagnosisSectionOrder headings.
func TestDiagnoseWritesReport(t *testing.T) {
	server := startFakeAnthropicServer(diagnoseCannedResponse())
	defer server.Close()

	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	t.Setenv("ANTHROPIC_BASE_URL", server.URL)

	cmd := fakeCmd()
	if err := runDiagnose(cmd, nil); err != nil {
		t.Fatalf("runDiagnose returned error: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(tmpDir, ".ui-audit", "ui-audit-diagnosis.md"))
	if err != nil {
		t.Fatalf("report file not written: %v", err)
	}
	for _, heading := range report.DiagnosisSectionOrder {
		if !strings.Contains(string(content), heading) {
			t.Errorf("report missing heading: %q", heading)
		}
	}
}

// TestRedesignWritesReport verifies that runRedesign reads the diagnosis report and writes
// .ui-audit/ui-audit-redesign.md containing all RedesignSectionOrder headings.
func TestRedesignWritesReport(t *testing.T) {
	server := startFakeAnthropicServer(redesignCannedResponse())
	defer server.Close()

	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	t.Setenv("ANTHROPIC_BASE_URL", server.URL)

	// Pre-create the diagnosis report that redesign depends on.
	auditDir := filepath.Join(tmpDir, ".ui-audit")
	if err := os.MkdirAll(auditDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(auditDir, "ui-audit-diagnosis.md"), []byte(diagnoseCannedResponse()), 0644); err != nil {
		t.Fatal(err)
	}

	cmd := fakeCmd()
	if err := runRedesign(cmd, nil); err != nil {
		t.Fatalf("runRedesign returned error: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(auditDir, "ui-audit-redesign.md"))
	if err != nil {
		t.Fatalf("report file not written: %v", err)
	}
	for _, heading := range report.RedesignSectionOrder {
		if !strings.Contains(string(content), heading) {
			t.Errorf("report missing heading: %q", heading)
		}
	}
}

// TestVerifyWritesReport verifies that runVerify reads both prior reports and writes
// .ui-audit/ui-audit-verification.md containing all VerificationSectionOrder headings.
func TestVerifyWritesReport(t *testing.T) {
	server := startFakeAnthropicServer(verifyCannedResponse())
	defer server.Close()

	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	t.Setenv("ANTHROPIC_BASE_URL", server.URL)

	// Pre-create both prior reports.
	auditDir := filepath.Join(tmpDir, ".ui-audit")
	if err := os.MkdirAll(auditDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(auditDir, "ui-audit-diagnosis.md"), []byte(diagnoseCannedResponse()), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(auditDir, "ui-audit-redesign.md"), []byte(redesignCannedResponse()), 0644); err != nil {
		t.Fatal(err)
	}

	cmd := fakeCmd()
	if err := runVerify(cmd, nil); err != nil {
		t.Fatalf("runVerify returned error: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(auditDir, "ui-audit-verification.md"))
	if err != nil {
		t.Fatalf("report file not written: %v", err)
	}
	for _, heading := range report.VerificationSectionOrder {
		if !strings.Contains(string(content), heading) {
			t.Errorf("report missing heading: %q", heading)
		}
	}
}

// TestReportSchemaParity is a table-driven test that validates every heading in
// each SectionOrder constant appears in the corresponding output file (RPT-03).
func TestReportSchemaParity(t *testing.T) {
	cases := []struct {
		name     string
		order    []string
		filename string
		content  string
	}{
		{
			name:     "diagnosis",
			order:    report.DiagnosisSectionOrder,
			filename: "ui-audit-diagnosis.md",
			content:  diagnoseCannedResponse(),
		},
		{
			name:     "redesign",
			order:    report.RedesignSectionOrder,
			filename: "ui-audit-redesign.md",
			content:  redesignCannedResponse(),
		},
		{
			name:     "verification",
			order:    report.VerificationSectionOrder,
			filename: "ui-audit-verification.md",
			content:  verifyCannedResponse(),
		},
		{
			name:     "summary",
			order:    report.SummarySectionOrder,
			filename: "ui-audit-summary.md",
			content:  summaryCannedResponse(),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := startFakeAnthropicServer(tc.content)
			defer server.Close()

			tmpDir := t.TempDir()
			t.Chdir(tmpDir)
			t.Setenv("ANTHROPIC_API_KEY", "test-key")
			t.Setenv("ANTHROPIC_BASE_URL", server.URL)

			auditDir := filepath.Join(tmpDir, ".ui-audit")
			if err := os.MkdirAll(auditDir, 0755); err != nil {
				t.Fatal(err)
			}

			// Pre-seed prior reports for phases that need them.
			diagContent := diagnoseCannedResponse()
			redesignContent := redesignCannedResponse()
			verifyContent := verifyCannedResponse()

			_ = os.WriteFile(filepath.Join(auditDir, "ui-audit-diagnosis.md"), []byte(diagContent), 0644)
			_ = os.WriteFile(filepath.Join(auditDir, "ui-audit-redesign.md"), []byte(redesignContent), 0644)
			_ = os.WriteFile(filepath.Join(auditDir, "ui-audit-verification.md"), []byte(verifyContent), 0644)

			cmd := fakeCmd()
			var runErr error
			switch tc.name {
			case "diagnosis":
				runErr = runDiagnose(cmd, nil)
			case "redesign":
				runErr = runRedesign(cmd, nil)
			case "verification":
				runErr = runVerify(cmd, nil)
			case "summary":
				runErr = writeSummary(cmd)
			}
			if runErr != nil {
				t.Fatalf("command returned error: %v", runErr)
			}

			content, err := os.ReadFile(filepath.Join(auditDir, tc.filename))
			if err != nil {
				t.Fatalf("report file not written: %v", err)
			}
			for _, heading := range tc.order {
				if !strings.Contains(string(content), heading) {
					t.Errorf("report missing heading %q", heading)
				}
			}
		})
	}
}

// TestRunChaining verifies that runFull produces all four report files in .ui-audit/.
func TestRunChaining(t *testing.T) {
	// The server needs to handle multiple requests (one per phase).
	// Use a simple counter to rotate through canned responses.
	responses := []string{
		diagnoseCannedResponse(),
		redesignCannedResponse(),
		verifyCannedResponse(),
		summaryCannedResponse(),
	}
	callIdx := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idx := callIdx
		if idx >= len(responses) {
			idx = len(responses) - 1
		}
		callIdx++
		text := responses[idx]
		body := fmt.Sprintf(
			"event: content_block_delta\n"+
				`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":%q}}`+"\n\n"+
				"event: message_stop\n"+
				`data: {"type":"message_stop"}`+"\n\n",
			text,
		)
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	t.Setenv("ANTHROPIC_BASE_URL", server.URL)

	cmd := fakeCmd()
	if err := runFull(cmd, nil); err != nil {
		t.Fatalf("runFull returned error: %v", err)
	}

	auditDir := filepath.Join(tmpDir, ".ui-audit")
	expected := []string{
		"ui-audit-diagnosis.md",
		"ui-audit-redesign.md",
		"ui-audit-verification.md",
		"ui-audit-summary.md",
	}
	for _, name := range expected {
		if _, err := os.Stat(filepath.Join(auditDir, name)); err != nil {
			t.Errorf("expected report file missing: %s", name)
		}
	}
}

// TestDiagnoseStreamError verifies that a mid-stream SSE error causes runDiagnose to
// return a non-nil error and NOT write a report file.
func TestDiagnoseStreamError(t *testing.T) {
	server := startFakeAnthropicServerError()
	defer server.Close()

	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	t.Setenv("ANTHROPIC_BASE_URL", server.URL)

	cmd := fakeCmd()
	err := runDiagnose(cmd, nil)
	if err == nil {
		t.Fatal("runDiagnose returned nil error; want non-nil on stream error")
	}

	reportPath := filepath.Join(tmpDir, ".ui-audit", "ui-audit-diagnosis.md")
	if _, statErr := os.Stat(reportPath); statErr == nil {
		t.Error("report file was written on stream error; want no file written")
	}
}
