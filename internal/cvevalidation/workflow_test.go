package cvevalidation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"cyberstrike-ai/internal/config"
)

// syncFixtureServer serves the canonical intelligence endpoints used by Sync
// so the full intake, enrichment, likely-exploitation, and matching path runs
// without external network access.
func syncFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(r.URL.Path, "/api/last/"):
			_ = json.NewEncoder(w).Encode([]any{
				map[string]any{
					"id":                       "CVE-2026-1111",
					"summary":                  "Example Server request handling vulnerability",
					"cvss3":                    9.8,
					"vulnerable_configuration": []string{"cpe:2.3:a:example:server:1.2.3:*:*:*:*:*:*:*:*"},
				},
				map[string]any{
					"id":                       "CVE-2026-1112",
					"summary":                  "Unrelated product issue",
					"cvss3":                    5.0,
					"vulnerable_configuration": []string{"cpe:2.3:a:other:widget:4.0:*:*:*:*:*:*:*:*"},
				},
			})
		case r.URL.Path == "/nvd":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"totalResults": 1,
				"vulnerabilities": []any{
					map[string]any{"cve": map[string]any{
						"id":           "CVE-2026-1111",
						"published":    "2026-01-02T03:04:05.000",
						"lastModified": "2026-01-03T03:04:05.000",
						"descriptions": []any{map[string]any{"lang": "en", "value": "Example Server request handling vulnerability"}},
						"metrics": map[string]any{
							"cvssMetricV31": []any{map[string]any{
								"cvssData": map[string]any{"baseScore": 9.8, "baseSeverity": "CRITICAL", "vectorString": "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H", "version": "3.1"},
							}},
						},
					}},
				},
			})
		case strings.HasPrefix(r.URL.Path, "/cveorg/"):
			id := strings.TrimPrefix(r.URL.Path, "/cveorg/")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cveMetadata": map[string]any{"cveId": id, "datePublished": "2026-01-02T03:04:05Z", "dateUpdated": "2026-01-03T03:04:05Z"},
				"containers": map[string]any{"cna": map[string]any{
					"title":        "Example Server request handling vulnerability",
					"descriptions": []any{map[string]any{"lang": "en", "value": "Example Server request handling vulnerability"}},
				}},
			})
		case r.URL.Path == "/kev":
			_ = json.NewEncoder(w).Encode(map[string]any{"vulnerabilities": []any{
				map[string]any{"cveID": "CVE-2026-1111", "vendorProject": "Example", "product": "Server", "dueDate": "2026-02-01", "shortDescription": "Example Server exploited in the wild"},
			}})
		case r.URL.Path == "/epss":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{
				map[string]any{"cve": "CVE-2026-1111", "epss": "0.91", "percentile": "0.99"},
			}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func TestSyncCompletesRunAndQueuesOnlyMatchedAssets(t *testing.T) {
	svc := newTestService(t)
	insertAsset(t, svc, matchAsset{
		ID: "asset-example", Host: "server.example.com", IP: "10.0.0.5", Port: 8080, Protocol: "http",
		Environment: "production", Criticality: "high", Status: "active",
	})
	server := syncFixtureServer(t)
	svc.SetConfig(config.CVEValidationConfig{
		Enabled: true, IngestionEnabled: true, MaxItemsPerSync: 5,
		NVDBaseURL: server.URL + "/nvd", CVEOrgBaseURL: server.URL + "/cveorg", CIRCLBaseURL: server.URL,
		KEVFeedURL: server.URL + "/kev", EPSSBaseURL: server.URL + "/epss",
	}.Normalize())

	result, err := svc.Sync(context.Background(), SyncRequest{TriggeredBy: "workflow-test"})
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if result.Status != "completed" || result.FinishedAt.IsZero() {
		t.Fatalf("sync did not complete: %+v", result)
	}
	if result.Upserted != 2 {
		t.Fatalf("Upserted = %d, want 2", result.Upserted)
	}
	if result.Matched != 1 || result.AwaitingApproval != 1 || result.Queued != 0 {
		t.Fatalf("unexpected queue outcome: %+v", result)
	}
	runs, err := svc.listSyncRuns(5)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].ID != result.RunID || runs[0].Status != "completed" || runs[0].FinishedAt == nil {
		t.Fatalf("sync run was not finished in place: %+v", runs)
	}
	matched, err := svc.GetIntel("CVE-2026-1111")
	if err != nil {
		t.Fatal(err)
	}
	if matched.MatchStatus != MatchStatusMatched || matched.MatchCount != 1 || !matched.KEV || matched.EPSSScore == 0 {
		t.Fatalf("matched intel not enriched: %+v", matched)
	}
	unmatched, err := svc.GetIntel("CVE-2026-1112")
	if err != nil {
		t.Fatal(err)
	}
	if unmatched.MatchStatus != MatchStatusUnmatched {
		t.Fatalf("unmatched awareness record changed: %+v", unmatched)
	}
	requests, err := svc.ListValidations(ValidationFilter{CVEID: "CVE-2026-1111"})
	if err != nil {
		t.Fatal(err)
	}
	if len(requests.Items) != 1 || requests.Items[0].Status != RequestStatusAwaitingApproval {
		t.Fatalf("expected one awaiting-approval request, got %+v", requests.Items)
	}
	awareness, err := svc.ListValidations(ValidationFilter{CVEID: "CVE-2026-1112"})
	if err != nil {
		t.Fatal(err)
	}
	if len(awareness.Items) != 0 {
		t.Fatalf("unmatched CVE must never be queued: %+v", awareness.Items)
	}
}

func TestValidationExecutionCorrelationAndVerdict(t *testing.T) {
	svc := newTestService(t)
	svc.SetConfig(config.CVEValidationConfig{Enabled: true, IngestionEnabled: true, ProcessingDelaySeconds: 300}.Normalize())
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("validation target reachable"))
	}))
	t.Cleanup(target.Close)
	parsedTarget, err := url.Parse(target.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, _ := strconv.Atoi(parsedTarget.Port())
	insertAsset(t, svc, matchAsset{
		ID: "asset-e2e", Host: parsedTarget.Hostname(), Port: port, Protocol: "http", Status: "active",
		Server: "Example Server", Title: "Example Server",
	})
	record := IntelRecord{
		CVEID: "CVE-2026-3333", Title: "Executable example", Description: "Executable example",
		Severity: SeverityHigh, CVSSScore: 8.8, PriorityScore: 80, PriorityTier: TierHigh,
		ExploitationStatus: ExploitationLikely, Sources: []string{"nvd"}, LastSyncedAt: time.Now().UTC(),
		AffectedProducts: []AffectedProduct{{Vendor: "Example", Product: "Server"}},
	}
	if _, err = svc.upsertIntel(record); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.MatchIntel(context.Background(), record.CVEID); err != nil {
		t.Fatal(err)
	}
	page, err := svc.ListValidations(ValidationFilter{CVEID: record.CVEID})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("expected one request, got %+v (%v)", page, err)
	}
	request := page.Items[0]
	if request.Status != RequestStatusAwaitingApproval {
		t.Fatalf("auto queue must be off by default: %s", request.Status)
	}
	if _, err = svc.ApproveValidation(request.ID, "operator"); err != nil {
		t.Fatal(err)
	}

	processed, err := svc.ProcessDue(context.Background())
	if err != nil {
		t.Fatalf("ProcessDue: %v", err)
	}
	if processed.Executed != 1 {
		t.Fatalf("Executed = %d, want 1", processed.Executed)
	}
	request, err = svc.GetValidation(request.ID)
	if err != nil {
		t.Fatalf("GetValidation after execution: %v", err)
	}
	if request.Status != RequestStatusAwaitingMeasurement || request.MeasurementDueAt == nil {
		t.Fatalf("run did not reach measurement: %+v", request)
	}
	if request.LastError != "" {
		t.Fatalf("successful run kept an error: %q", request.LastError)
	}
	detail, err := svc.GetValidationDetail(request.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Actions) != 1 || detail.Actions[0].RecordHash == "" || detail.Actions[0].ResultStatus != ActionStatusCompleted {
		t.Fatalf("immutable action evidence missing: %+v", detail.Actions)
	}

	created, err := svc.CreateDetectionSource("operator", DetectionSourceInput{
		Name: "Workflow SIEM", Kind: DetectionKindSIEM, Adapter: SourceAdapterGeneric,
		Coverage: &DetectionCoverage{Mode: "all"},
	})
	if err != nil {
		t.Fatal(err)
	}
	event, err := svc.IngestDetectionEvent(created.DetectionSource, DetectionEventInput{
		ExternalID: "workflow-event-1", Status: DetectionEventFired, Disposition: DispositionDetected,
		Severity: SeverityHigh, Rule: DetectionRule{ID: "rule-1", Name: "Suspicious probe"},
		Observables: DetectionObservables{Marker: request.AttributionMarker, Host: request.AllowedHost},
		Message:     "Suspicious probe detected", FiredAt: *request.FinishedAt,
	}, []byte(`{"fixture":true}`))
	if err != nil {
		t.Fatal(err)
	}

	if _, err = svc.DB.Exec(`UPDATE cve_validation_requests SET measurement_due_at=? WHERE id=?`, time.Now().UTC(), request.ID); err != nil {
		t.Fatal(err)
	}
	correlated, err := svc.CorrelateDue(context.Background())
	if err != nil {
		t.Fatalf("CorrelateDue: %v", err)
	}
	if correlated != 1 {
		t.Fatalf("Correlated = %d, want 1", correlated)
	}
	request, err = svc.GetValidation(request.ID)
	if err != nil {
		t.Fatal(err)
	}
	if request.Status != RequestStatusCompleted || request.Verdict != VerdictDetected {
		t.Fatalf("unexpected verdict: status=%s verdict=%s (%s)", request.Status, request.Verdict, request.DecisionSummary)
	}
	if request.DetectionLatencyMS == nil {
		t.Fatalf("detection latency not measured: %+v", request.DetectionLatencyMS)
	}
	if request.Disposition != DispositionDetected {
		t.Fatalf("Disposition = %q, want detected", request.Disposition)
	}
	detail, err = svc.GetValidationDetail(request.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Correlations) != 1 || detail.Correlations[0].EventID != event.ID {
		t.Fatalf("correlation not persisted: %+v", detail.Correlations)
	}
	linked, err := svc.getDetectionEvent(event.ID)
	if err != nil || !linked.Linked {
		t.Fatalf("event should be marked linked: %+v (%v)", linked, err)
	}
}
