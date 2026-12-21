package cvevalidation

import (
	"strings"
	"testing"
	"time"
	"unicode"
)

func TestBuildMarkdownReportEmpty(t *testing.T) {
	generated := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	markdown := BuildMarkdownReport(Report{GeneratedAt: generated})
	if !strings.Contains(markdown, "# CVE-Driven Validation Report") {
		t.Fatalf("missing title:\n%s", markdown)
	}
	if !strings.Contains(markdown, "Generated at: 2024-05-01T12:00:00Z") {
		t.Fatalf("missing generation timestamp:\n%s", markdown)
	}
	for _, want := range []string{
		"No vulnerability intelligence has been ingested yet.",
		"No validation runs recorded.",
		"No control gaps recorded.",
		"No SIEM/EDR/WAF detection sources are connected.",
		"## Methodology and safety boundaries",
		"non-destructive GET/HEAD probes",
		"immutable chained action records",
		"Baseline runs are isolated",
	} {
		if !strings.Contains(markdown, want) {
			t.Fatalf("empty report is missing %q:\n%s", want, markdown)
		}
	}
	if strings.Contains(markdown, "Detection coverage rate") || strings.Contains(markdown, "Average detection latency") {
		t.Fatalf("optional metrics must be omitted when nil:\n%s", markdown)
	}
	assertEnglishText(t, markdown)
}

func TestBuildMarkdownReportWithData(t *testing.T) {
	latency := int64(1500)
	coverage := 0.5
	finished := time.Date(2024, 5, 1, 11, 0, 0, 0, time.UTC)
	report := Report{
		GeneratedAt: time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC),
		Summary: ReportSummary{
			IntelTotal: 2, MatchedIntel: 1, UnmatchedIntel: 1, KevExposure: 1,
			ValidationsTotal: 1, Verdicts: map[string]int{VerdictBlocked: 1},
			CoverageRate: &coverage, AvgDetectionLatencyMS: &latency, DetectionSamples: 3, OpenGaps: 1,
		},
		Exposure: []ReportCVERow{{
			CVEID: "CVE-2024-0001", Title: "Apache RCE", Severity: SeverityHigh, PriorityTier: TierCritical,
			PriorityScore: 90, ExploitationStatus: ExploitationActive, CVSSScore: 9.8, EPSSScore: 0.12,
			KEV: true, MatchedAssets: 2, ValidationCount: 1,
		}},
		Validations: []ReportValidationRow{
			{ID: "cval:1", CVEID: "CVE-2024-0001", AssetLabel: "example.com", Mode: RequestModeBaseline,
				Status: RequestStatusCompleted, Verdict: VerdictBlocked, DetectionLatencyMS: &latency,
				BaselineIsolated: true, FinishedAt: &finished},
			{ID: "cval:2", CVEID: "CVE-2024-0002", AssetLabel: "10.0.0.5", Mode: RequestModeRetest,
				Status: RequestStatusFailed, Verdict: VerdictInconclusive},
		},
		Gaps: []ControlGap{
			{ID: "cgap:1", CVEID: "CVE-2024-0001", AssetHost: "example.com", Kind: GapKindDetection, Status: GapStatusOpen, Severity: SeverityHigh},
			{ID: "cgap:2", CVEID: "CVE-2024-0002", AssetIP: "10.0.0.5", Kind: GapKindVisibility, Status: GapStatusInProgress, Severity: SeverityMedium},
			{ID: "cgap:3", CVEID: "CVE-2024-0003", AssetID: "asset-3", Kind: GapKindPartial, Status: GapStatusTuned, Severity: SeverityLow},
		},
		Sources: []ReportSourceRow{
			{ID: "dsrc:1", Name: "SIEM", Kind: DetectionKindSIEM, Enabled: true, Events: 4, Correlations: 1, LastError: "timeout"},
			{ID: "dsrc:2", Name: "EDR", Kind: DetectionKindEDR, Enabled: false},
		},
	}
	markdown := BuildMarkdownReport(report)
	for _, want := range []string{
		"- Vulnerability intelligence records: 2 (matched: 1, awareness-only unmatched: 1)",
		"- Matched KEV exposure: 1",
		"- Validation runs: 1",
		"- Verdicts: blocked=1, detected=0, partial=0, missed=0, not_monitored=0, inconclusive=0",
		"- Detection coverage rate: 50.0%",
		"- Average detection latency: 1500 ms across 3 samples",
		"- Open control gaps: 1",
		"| CVE-2024-0001 | critical (90) | high | 9.8 | 0.120 | true | active | 2 | 1 |",
		"| cval:1 | CVE-2024-0001 | example.com | baseline | completed | blocked | 1500 | true |",
		"| cval:2 | CVE-2024-0002 | 10.0.0.5 | retest | failed | inconclusive | - | false |",
		"| cgap:1 | CVE-2024-0001 | example.com | detection_gap | open | high |",
		"| cgap:2 | CVE-2024-0002 | 10.0.0.5 | visibility_gap | in_progress | medium |",
		"| cgap:3 | CVE-2024-0003 | asset-3 | partial_coverage | tuned | low |",
		"| SIEM | siem | true | 4 | 1 | timeout |",
		"| EDR | edr | false | 0 | 0 |  |",
	} {
		if !strings.Contains(markdown, want) {
			t.Fatalf("report is missing %q:\n%s", want, markdown)
		}
	}
	assertEnglishText(t, markdown)
}

func TestOverviewCountTotalValidations(t *testing.T) {
	overview := Overview{ValidationsByStatus: map[string]int{RequestStatusQueued: 2, RequestStatusCompleted: 3}}
	if got := overview.countTotalValidations(overview.ValidationsByStatus); got != 5 {
		t.Fatalf("countTotalValidations() = %d, want 5", got)
	}
	if got := (Overview{}).countTotalValidations(nil); got != 0 {
		t.Fatalf("countTotalValidations(nil) = %d, want 0", got)
	}
}

func TestSortStrings(t *testing.T) {
	values := []string{"c", "a", "b"}
	got := sortStrings(values)
	if strings.Join(got, ",") != "a,b,c" {
		t.Fatalf("sortStrings() = %v", got)
	}
}

// assertEnglishText guards the English-first requirement for generated output.
func assertEnglishText(t *testing.T, text string) {
	t.Helper()
	for _, r := range text {
		if unicode.Is(unicode.Han, r) {
			t.Fatalf("generated text contains a Han character %q: %s", r, text)
		}
	}
}
