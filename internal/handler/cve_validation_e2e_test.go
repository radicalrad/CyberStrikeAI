package handler

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"cyberstrike-ai/internal/config"
	"cyberstrike-ai/internal/cvevalidation"
	"cyberstrike-ai/internal/database"
	"cyberstrike-ai/internal/security"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// cveE2ERouter wires the CVE validation and configuration routes behind the
// real RBAC middleware, mirroring internal/app/app.go.
func cveE2ERouter(t *testing.T, db *database.DB, cfg *config.Config, configPath string) (*gin.Engine, *CVEValidationHandler) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	permissions := map[string]bool{
		"cve:read": true, "cve:write": true, "config:read": true, "config:write": true,
	}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(security.ContextSessionKey, security.Session{
			UserID: "admin", Scope: database.RBACScopeAll, Permissions: permissions,
		})
	})
	api := router.Group("/api")
	protected := api.Group("")
	protected.Use(security.RBACMiddleware(db))

	configHandler := NewConfigHandler(configPath, cfg, nil, nil, nil, nil, nil, zap.NewNop())
	protected.GET("/config/cve-validation", configHandler.GetCVEValidationConfig)
	protected.PUT("/config/cve-validation", configHandler.UpdateCVEValidationConfig)

	cveHandler := NewCVEValidationHandler(db, zap.NewNop())
	if err := cveHandler.InitCVEValidation(func() (*config.Config, error) { return cfg, nil }); err != nil {
		t.Fatalf("InitCVEValidation: %v", err)
	}
	cveHandler.RegisterRoutes(protected, api, cfg.CVEValidation)
	return router, cveHandler
}

func decodeBody(t *testing.T, recorder *httptest.ResponseRecorder, out any) {
	t.Helper()
	if err := json.Unmarshal(recorder.Body.Bytes(), out); err != nil {
		t.Fatalf("decode %q: %v", recorder.Body.String(), err)
	}
}

func TestCVEValidationAPIFullWorkflow(t *testing.T) {
	db, err := database.NewDB(filepath.Join(t.TempDir(), "cve-api.db"), zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err = os.WriteFile(configPath, []byte("cve_validation:\n  enabled: false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.CVEValidation = config.CVEValidationConfig{Enabled: true, ProcessingDelaySeconds: 300}.Normalize()
	router, cveHandler := cveE2ERouter(t, db, cfg, configPath)
	svc := cveHandler.Service()

	// ---- Configuration API: read, validation error, and live update. ----
	w := requestJSON(t, router, http.MethodGet, "/api/config/cve-validation", nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET config: %d %s", w.Code, w.Body.String())
	}
	var configView map[string]any
	decodeBody(t, w, &configView)
	if configView["enabled"] != true || configView["baseline_isolation"] != true {
		t.Fatalf("unexpected config view: %v", configView)
	}
	w = requestJSON(t, router, http.MethodPut, "/api/config/cve-validation", map[string]any{"sync_interval_minutes": 1}, nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid config accepted: %d %s", w.Code, w.Body.String())
	}
	w = requestJSON(t, router, http.MethodPut, "/api/config/cve-validation", map[string]any{
		"enabled": true, "ingestion_enabled": false, "processing_delay_seconds": 300, "max_actions_per_run": 2,
	}, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("PUT config: %d %s", w.Code, w.Body.String())
	}
	if !cfg.CVEValidation.Enabled || cfg.CVEValidation.MaxActionsPerRun != 2 {
		t.Fatalf("live config not updated: %+v", cfg.CVEValidation)
	}
	if saved, readErr := os.ReadFile(configPath); readErr != nil || !strings.Contains(string(saved), "cve_validation") {
		t.Fatalf("config file not persisted: %v %s", readErr, saved)
	}

	// ---- Detection source lifecycle and signed webhook ingestion. ----
	w = requestJSON(t, router, http.MethodPost, "/api/cve-validation/sources", map[string]any{
		"name": "API SIEM", "kind": "siem", "adapter": "generic", "enabled": true,
		"coverage": map[string]any{"mode": "all"},
	}, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("create source: %d %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("credentials must not be cached: %q", got)
	}
	var created struct {
		Source        cvevalidation.DetectionSource `json:"source"`
		Token         string                        `json:"token"`
		SigningSecret string                        `json:"signing_secret"`
		WebhookPath   string                        `json:"webhook_path"`
	}
	decodeBody(t, w, &created)
	if created.Token == "" || created.SigningSecret == "" || created.WebhookPath == "" || created.Source.ID == "" {
		t.Fatalf("incomplete source credentials: %+v", created)
	}

	eventBody, _ := json.Marshal(cvevalidation.DetectionEventInput{
		ExternalID: "api-event-1", Status: "fired", Disposition: "detected", Severity: "high",
		Rule:        cvevalidation.DetectionRule{ID: "rule-1", Name: "Probe detected"},
		Observables: cvevalidation.DetectionObservables{Host: "127.0.0.1"},
		Message:     "Probe detected", FiredAt: time.Now().UTC(),
	})
	signed := func(body []byte, token, secret string) map[string]string {
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(timestamp + "."))
		mac.Write(body)
		return map[string]string{
			"Authorization": "Bearer " + token, "X-CSAI-Timestamp": timestamp,
			"X-CSAI-Signature": "sha256=" + hex.EncodeToString(mac.Sum(nil)),
		}
	}
	w = requestJSON(t, router, http.MethodPost, created.WebhookPath, eventBody, signed(eventBody, created.Token, created.SigningSecret))
	if w.Code != http.StatusOK {
		t.Fatalf("signed webhook: %d %s", w.Code, w.Body.String())
	}
	w = requestJSON(t, router, http.MethodPost, created.WebhookPath, eventBody, map[string]string{"Authorization": "Bearer invalid"})
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("invalid webhook token accepted: %d %s", w.Code, w.Body.String())
	}
	w = requestJSON(t, router, http.MethodGet, "/api/cve-validation/events?source_id="+url.QueryEscape(created.Source.ID), nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("list events: %d %s", w.Code, w.Body.String())
	}
	var events cvevalidation.DetectionEventPage
	decodeBody(t, w, &events)
	if len(events.Events) != 1 || events.Events[0].SourceID != created.Source.ID {
		t.Fatalf("event not stored: %+v", events)
	}

	// ---- Authorized asset, intelligence row, rematch, approval, execution. ----
	target := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		_, _ = rw.Write([]byte("reachable"))
	}))
	t.Cleanup(target.Close)
	parsedTarget, _ := url.Parse(target.URL)
	targetPort, _ := strconv.Atoi(parsedTarget.Port())
	applied, err := db.UpsertAssets([]*database.Asset{{
		Host: parsedTarget.Hostname(), IP: parsedTarget.Hostname(), Port: targetPort, Protocol: "http",
		Server: "Example Server", Title: "Example Server", Status: "active",
	}}, "admin")
	if err != nil || len(applied.AppliedIDs) == 0 {
		t.Fatalf("seed asset: %v %+v", err, applied)
	}
	now := time.Now().UTC()
	if _, err = db.Exec(`INSERT INTO cve_intel
		(cve_id,title,description,severity,cvss_score,affected_products_json,exploitation_status,priority_score,priority_tier,last_synced_at,match_status,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		"CVE-2026-4444", "Example Server issue", "Example Server issue", "high", 8.8,
		`[{"vendor":"Example","product":"Server"}]`, "likely", 90, "high", now, "unmatched", now, now); err != nil {
		t.Fatal(err)
	}
	w = requestJSON(t, router, http.MethodPost, "/api/cve-validation/intel/CVE-2026-4444/rematch", nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("rematch: %d %s", w.Code, w.Body.String())
	}
	var outcome cvevalidation.MatchOutcome
	decodeBody(t, w, &outcome)
	if outcome.MatchedCount != 1 || outcome.CreatedAwaiting != 1 || outcome.CreatedQueued != 0 {
		t.Fatalf("unexpected rematch outcome: %+v", outcome)
	}
	w = requestJSON(t, router, http.MethodGet, "/api/cve-validation/validations?cve_id=CVE-2026-4444", nil, nil)
	var page cvevalidation.ValidationPage
	decodeBody(t, w, &page)
	if len(page.Items) != 1 || page.Items[0].Status != cvevalidation.RequestStatusAwaitingApproval {
		t.Fatalf("expected one awaiting request: %+v", page)
	}
	validationID := page.Items[0].ID
	w = requestJSON(t, router, http.MethodPost, "/api/cve-validation/validations/"+validationID+"/approve", nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("approve: %d %s", w.Code, w.Body.String())
	}
	processed, err := svc.ProcessDue(context.Background())
	if err != nil || processed.Executed != 1 {
		t.Fatalf("execute: %+v %v", processed, err)
	}
	w = requestJSON(t, router, http.MethodGet, "/api/cve-validation/validations/"+validationID, nil, nil)
	var detail cvevalidation.ValidationDetail
	decodeBody(t, w, &detail)
	if detail.Request.Status != cvevalidation.RequestStatusAwaitingMeasurement || detail.Request.LastError != "" {
		t.Fatalf("run did not reach measurement cleanly: %+v", detail.Request)
	}
	if len(detail.Actions) != 1 || detail.Actions[0].RecordHash == "" {
		t.Fatalf("immutable action missing: %+v", detail.Actions)
	}

	// ---- Out-of-band correlation produces a detected verdict with latency. ----
	correlationBody, _ := json.Marshal(cvevalidation.DetectionEventInput{
		ExternalID: "api-event-2", Status: "fired", Disposition: "detected", Severity: "high",
		Rule:        cvevalidation.DetectionRule{ID: "rule-2", Name: "Marker probe"},
		Observables: cvevalidation.DetectionObservables{Marker: detail.Request.AttributionMarker},
		Message:     "Attribution marker observed", FiredAt: *detail.Request.FinishedAt,
	})
	w = requestJSON(t, router, http.MethodPost, created.WebhookPath, correlationBody, signed(correlationBody, created.Token, created.SigningSecret))
	if w.Code != http.StatusOK {
		t.Fatalf("correlation webhook: %d %s", w.Code, w.Body.String())
	}
	if _, err = db.Exec(`UPDATE cve_validation_requests SET measurement_due_at=? WHERE id=?`, time.Now().UTC(), validationID); err != nil {
		t.Fatal(err)
	}
	processed, err = svc.ProcessDue(context.Background())
	if err != nil || processed.Correlated != 1 {
		t.Fatalf("correlate: %+v %v", processed, err)
	}
	w = requestJSON(t, router, http.MethodGet, "/api/cve-validation/validations/"+validationID, nil, nil)
	decodeBody(t, w, &detail)
	if detail.Request.Status != cvevalidation.RequestStatusCompleted || detail.Request.Verdict != cvevalidation.VerdictDetected ||
		detail.Request.DetectionLatencyMS == nil || len(detail.Correlations) < 1 {
		t.Fatalf("unexpected correlated result: status=%s verdict=%s latency=%v correlations=%d",
			detail.Request.Status, detail.Request.Verdict, detail.Request.DetectionLatencyMS, len(detail.Correlations))
	}

	// ---- Report API in JSON and Markdown. ----
	w = requestJSON(t, router, http.MethodGet, "/api/cve-validation/report", nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("report: %d %s", w.Code, w.Body.String())
	}
	var report cvevalidation.Report
	decodeBody(t, w, &report)
	if report.Summary.ValidationsTotal != 1 || len(report.Validations) != 1 {
		t.Fatalf("unexpected report: %+v", report.Summary)
	}
	w = requestJSON(t, router, http.MethodGet, "/api/cve-validation/report.md", nil, nil)
	if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/markdown") || !strings.Contains(w.Body.String(), "CVE") {
		t.Fatalf("markdown report: %d %q %s", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}

	// ---- A missed validation opens a gap; the gap is actioned and retested. ----
	otherTarget := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {}))
	t.Cleanup(otherTarget.Close)
	parsedOther, _ := url.Parse(otherTarget.URL)
	otherPort, _ := strconv.Atoi(parsedOther.Port())
	applied, err = db.UpsertAssets([]*database.Asset{{
		Host: parsedOther.Hostname(), IP: parsedOther.Hostname(), Port: otherPort, Protocol: "http",
		Server: "Example Server", Title: "Example Server", Status: "active",
	}}, "admin")
	if err != nil || len(applied.AppliedIDs) == 0 {
		t.Fatalf("seed second asset: %v %+v", err, applied)
	}
	if _, err = db.Exec(`INSERT INTO cve_intel
		(cve_id,title,description,severity,cvss_score,affected_products_json,exploitation_status,priority_score,priority_tier,last_synced_at,match_status,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		"CVE-2026-5555", "Second Example Server issue", "Second Example Server issue", "medium", 6.5,
		`[{"vendor":"Example","product":"Server"}]`, "unproven", 60, "medium", now, "unmatched", now, now); err != nil {
		t.Fatal(err)
	}
	// Disable the only source so the second correlation reports a visibility gap.
	w = requestJSON(t, router, http.MethodPut, "/api/cve-validation/sources/"+created.Source.ID, map[string]any{"enabled": false}, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("disable source: %d %s", w.Code, w.Body.String())
	}
	w = requestJSON(t, router, http.MethodPost, "/api/cve-validation/intel/CVE-2026-5555/rematch", nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("second rematch: %d %s", w.Code, w.Body.String())
	}
	w = requestJSON(t, router, http.MethodGet, "/api/cve-validation/validations?cve_id=CVE-2026-5555", nil, nil)
	decodeBody(t, w, &page)
	secondID := ""
	for _, item := range page.Items {
		if item.AllowedPort == otherPort {
			secondID = item.ID
		}
	}
	if secondID == "" {
		t.Fatalf("expected a second request for the second asset: %+v", page)
	}
	if w = requestJSON(t, router, http.MethodPost, "/api/cve-validation/validations/"+secondID+"/approve", nil, nil); w.Code != http.StatusOK {
		t.Fatalf("approve second: %d %s", w.Code, w.Body.String())
	}
	if processed, err = svc.ProcessDue(context.Background()); err != nil || processed.Executed != 1 {
		t.Fatalf("execute second: %+v %v", processed, err)
	}
	if _, err = db.Exec(`UPDATE cve_validation_requests SET measurement_due_at=? WHERE id=?`, time.Now().UTC(), secondID); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.ProcessDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	w = requestJSON(t, router, http.MethodGet, "/api/cve-validation/gaps?cve_id=CVE-2026-5555", nil, nil)
	var gaps cvevalidation.GapPage
	decodeBody(t, w, &gaps)
	if len(gaps.Items) != 1 || gaps.Items[0].Kind != cvevalidation.GapKindVisibility {
		t.Fatalf("visibility gap not opened: %+v", gaps)
	}
	gapID := gaps.Items[0].ID
	w = requestJSON(t, router, http.MethodPut, "/api/cve-validation/gaps/"+gapID, map[string]any{"status": "tuned", "resolution_note": "rule tuned"}, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("update gap: %d %s", w.Code, w.Body.String())
	}
	w = requestJSON(t, router, http.MethodPost, "/api/cve-validation/gaps/"+gapID+"/retest", nil, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("gap retest: %d %s", w.Code, w.Body.String())
	}
	decodeBody(t, w, &struct {
		Request cvevalidation.ValidationRequest `json:"request"`
	}{})
	w = requestJSON(t, router, http.MethodGet, "/api/cve-validation/gaps?cve_id=CVE-2026-5555", nil, nil)
	decodeBody(t, w, &gaps)
	if len(gaps.Items) != 1 || gaps.Items[0].Status != cvevalidation.GapStatusRetestRequested || gaps.Items[0].RetestValidationID == "" {
		t.Fatalf("retest not linked to gap: %+v", gaps.Items)
	}

	// ---- Overview reflects the completed work. ----
	w = requestJSON(t, router, http.MethodGet, "/api/cve-validation/overview", nil, nil)
	var overview cvevalidation.Overview
	decodeBody(t, w, &overview)
	if !overview.Enabled || overview.Counts["intel_matched"] != 2 || overview.Verdicts[cvevalidation.VerdictDetected] != 1 {
		t.Fatalf("unexpected overview: %+v", overview)
	}
}
