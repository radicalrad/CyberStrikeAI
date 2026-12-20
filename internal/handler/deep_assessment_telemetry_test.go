package handler

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"cyberstrike-ai/internal/agentruntime"
	"cyberstrike-ai/internal/config"
	"cyberstrike-ai/internal/database"
	"cyberstrike-ai/internal/deepassessment"
	"cyberstrike-ai/internal/security"
	"github.com/gin-gonic/gin"
)

func telemetryHandlerFixture(t *testing.T) (*AgentHandler, *deepassessment.Task, string, string) {
	t.Helper()
	h, task := deepAssessmentFixture(t)
	h.config.PurpleTeam = config.PurpleTeamConfig{
		Enabled: true, RetentionDays: 30, CorrelationGraceSeconds: 120, ClockSkewSeconds: 60,
		MaxEventsPerAssessment: 100, WebhookMaxBodyBytes: 65536, WebhookRateLimitPerMinute: 120,
	}
	h.deepAssessments.Store.SetPurpleTeamConfig(h.config.PurpleTeam)
	result, err := h.db.UpsertAssets([]*database.Asset{{Host: "app.example.test", IP: "10.0.0.5"}}, task.OwnerID)
	if err != nil || len(result.AppliedIDs) == 0 {
		t.Fatal(result, err)
	}
	assetID := result.AppliedIDs[0]
	if err = h.deepAssessments.Store.BindAssets(task.ID, []string{assetID}); err != nil {
		t.Fatal(err)
	}
	if err = h.deepAssessments.Store.Change(task.ID, "", "plan_updated", "fixture plan", func(v *deepassessment.Task) error {
		v.Steps = []deepassessment.Step{{ID: "one", Title: "Scan target", Instruction: "nmap", Status: "completed", AssetIDs: []string{assetID}}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	call := agentruntime.ToolCall{ID: "call-one", Name: "nmap", Arguments: map[string]any{"target": "app.example.test"}}
	if err = h.deepAssessments.Store.BeginCall(task.ID, "one", call); err != nil {
		t.Fatal(err)
	}
	if err = h.deepAssessments.Store.FinishCall(call, agentruntime.ToolResult{Content: "scan output", ExecutionID: "exec-one"}, false); err != nil {
		t.Fatal(err)
	}
	return h, task, "one", assetID
}

func telemetryManagementRouter(h *AgentHandler, user string, permissions map[string]bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(security.ContextSessionKey, security.Session{UserID: user, Scope: database.RBACScopeOwn, Permissions: permissions})
	})
	r.Use(security.RBACMiddleware(h.db))
	r.GET("/api/deep-assessments/:id/telemetry", h.DeepAssessmentTelemetry)
	r.GET("/api/deep-assessments/:id/telemetry/sources", h.DeepAssessmentTelemetrySources)
	r.POST("/api/deep-assessments/:id/telemetry/sources", h.DeepAssessmentTelemetrySources)
	r.PUT("/api/deep-assessments/:id/telemetry/sources/:sourceId", h.DeepAssessmentTelemetrySource)
	r.DELETE("/api/deep-assessments/:id/telemetry/sources/:sourceId", h.DeepAssessmentTelemetrySource)
	r.POST("/api/deep-assessments/:id/telemetry/sources/:sourceId/rotate", h.RotateDeepAssessmentTelemetrySource)
	r.POST("/api/deep-assessments/:id/telemetry/sources/:sourceId/test", h.TestDeepAssessmentTelemetrySource)
	r.GET("/api/deep-assessments/:id/telemetry/events", h.DeepAssessmentTelemetryEvents)
	r.GET("/api/deep-assessments/:id/telemetry/observations", h.DeepAssessmentTelemetryObservations)
	r.POST("/api/deep-assessments/:id/telemetry/observations", h.DeepAssessmentTelemetryObservations)
	r.GET("/api/deep-assessments/:id/telemetry/coverage", h.DeepAssessmentTelemetryCoverage)
	r.POST("/api/deep-assessments/:id/telemetry/events/:eventId/link", h.LinkDeepAssessmentTelemetryEvent)
	r.DELETE("/api/deep-assessments/:id/telemetry/links/:linkId", h.UnlinkDeepAssessmentTelemetryEvent)
	r.GET("/api/deep-assessments/:id/graph", h.DeepAssessmentGraph)
	r.GET("/api/deep-assessments/:id/graph/node", h.DeepAssessmentNode)
	r.GET("/api/deep-assessments/:id/report", h.DeepAssessmentReport)
	return r
}

func telemetryWebhookRouter(h *AgentHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/webhooks/deep-assessments/:sourceId", h.DeepAssessmentTelemetryWebhook)
	return r
}

func requestJSON(t *testing.T, r http.Handler, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var payload []byte
	switch value := body.(type) {
	case nil:
	case []byte:
		payload = value
	case string:
		payload = []byte(value)
	default:
		var err error
		payload, err = json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestDeepAssessmentTelemetrySourceLifecycleAndRBAC(t *testing.T) {
	h, task, _, assetID := telemetryHandlerFixture(t)
	admin := telemetryManagementRouter(h, task.OwnerID, map[string]bool{"assessments:read": true, "assessments:write": true})
	body := map[string]any{
		"name": "WAF", "kind": "waf", "adapter": "generic", "enabled": true,
		"coverage": map[string]any{"mode": "assets", "asset_ids": []string{assetID}},
	}
	w := requestJSON(t, admin, http.MethodPost, "/api/deep-assessments/"+task.ID+"/telemetry/sources", body, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("create source: %d %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("credential response missing Cache-Control no-store: %q", got)
	}
	var created struct {
		Source        deepassessment.TelemetrySource `json:"source"`
		Token         string                         `json:"token"`
		SigningSecret string                         `json:"signing_secret"`
		WebhookPath   string                         `json:"webhook_path"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Token == "" || created.SigningSecret == "" || !strings.HasPrefix(created.WebhookPath, "/api/webhooks/deep-assessments/") || created.Source.Coverage.Mode != "assets" {
		t.Fatalf("unexpected create response: %s", w.Body.String())
	}
	// Listing and summary never return the one-time credentials.
	for _, path := range []string{"/api/deep-assessments/" + task.ID + "/telemetry", "/api/deep-assessments/" + task.ID + "/telemetry/sources"} {
		w = requestJSON(t, admin, http.MethodGet, path, nil, nil)
		if w.Code != http.StatusOK || strings.Contains(w.Body.String(), created.Token) || strings.Contains(w.Body.String(), created.SigningSecret) {
			t.Fatalf("GET %s leaked credentials or failed: %d %s", path, w.Code, w.Body.String())
		}
	}
	w = requestJSON(t, admin, http.MethodPost, "/api/deep-assessments/"+task.ID+"/telemetry/sources/"+created.Source.ID+"/test", nil, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"valid":true`) {
		t.Fatalf("test endpoint: %d %s", w.Code, w.Body.String())
	}
	w = requestJSON(t, admin, http.MethodPost, "/api/deep-assessments/"+task.ID+"/telemetry/sources/"+created.Source.ID+"/rotate", nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("rotate: %d %s", w.Code, w.Body.String())
	}
	var rotated struct {
		Token         string `json:"token"`
		SigningSecret string `json:"signing_secret"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &rotated)
	if rotated.Token == "" || rotated.Token == created.Token || rotated.SigningSecret == created.SigningSecret {
		t.Fatalf("rotation did not replace credentials: %s", w.Body.String())
	}
	w = requestJSON(t, admin, http.MethodPut, "/api/deep-assessments/"+task.ID+"/telemetry/sources/"+created.Source.ID, map[string]any{"enabled": false}, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"enabled":false`) {
		t.Fatalf("update source: %d %s", w.Code, w.Body.String())
	}

	// Read-only users can read telemetry but cannot mutate sources.
	reader := telemetryManagementRouter(h, task.OwnerID, map[string]bool{"assessments:read": true})
	if w = requestJSON(t, reader, http.MethodGet, "/api/deep-assessments/"+task.ID+"/telemetry", nil, nil); w.Code != http.StatusOK {
		t.Fatalf("read-only summary failed: %d %s", w.Code, w.Body.String())
	}
	if w = requestJSON(t, reader, http.MethodPost, "/api/deep-assessments/"+task.ID+"/telemetry/sources", body, nil); w.Code != http.StatusForbidden {
		t.Fatalf("read-only create not forbidden: %d %s", w.Code, w.Body.String())
	}
	other, err := h.db.CreateRBACUser("telemetry-other", "Other", "hash", true, nil)
	if err != nil {
		t.Fatal(err)
	}
	foreign := telemetryManagementRouter(h, other.ID, map[string]bool{"assessments:read": true, "assessments:write": true})
	if w = requestJSON(t, foreign, http.MethodGet, "/api/deep-assessments/"+task.ID+"/telemetry", nil, nil); w.Code != http.StatusForbidden {
		t.Fatalf("foreign resource access not denied: %d %s", w.Code, w.Body.String())
	}

	// Disabled kill switch blocks mutations and reflects disabled summary.
	h.config.PurpleTeam.Enabled = false
	h.deepAssessments.Store.SetPurpleTeamConfig(h.config.PurpleTeam)
	if w = requestJSON(t, admin, http.MethodGet, "/api/deep-assessments/"+task.ID+"/telemetry", nil, nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"enabled":false`) {
		t.Fatalf("disabled summary wrong: %d %s", w.Code, w.Body.String())
	}
	if w = requestJSON(t, admin, http.MethodPost, "/api/deep-assessments/"+task.ID+"/telemetry/sources", body, nil); w.Code != http.StatusForbidden {
		t.Fatalf("disabled create not forbidden: %d %s", w.Code, w.Body.String())
	}
	if w = requestJSON(t, telemetryWebhookRouter(h), http.MethodPost, "/api/webhooks/deep-assessments/"+created.Source.ID, map[string]any{}, nil); w.Code != http.StatusNotFound {
		t.Fatalf("disabled webhook not hidden: %d %s", w.Code, w.Body.String())
	}
	if w = requestJSON(t, admin, http.MethodDelete, "/api/deep-assessments/"+task.ID+"/telemetry/sources/"+created.Source.ID, nil, nil); w.Code != http.StatusForbidden {
		t.Fatalf("disabled delete not forbidden: %d %s", w.Code, w.Body.String())
	}
}

func TestDeepAssessmentTelemetryWebhookCorrelationAndGraphAPI(t *testing.T) {
	h, task, _, assetID := telemetryHandlerFixture(t)
	admin := telemetryManagementRouter(h, task.OwnerID, map[string]bool{"assessments:read": true, "assessments:write": true})
	w := requestJSON(t, admin, http.MethodPost, "/api/deep-assessments/"+task.ID+"/telemetry/sources", map[string]any{
		"name": "EDR", "kind": "edr", "coverage": map[string]any{"mode": "assets", "asset_ids": []string{assetID}},
	}, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	var created struct {
		Source        deepassessment.TelemetrySource `json:"source"`
		Token         string                         `json:"token"`
		SigningSecret string                         `json:"signing_secret"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &created)
	webhook := telemetryWebhookRouter(h)
	body := map[string]any{
		"external_id": "alert-api-1", "status": "fired", "disposition": "blocked", "severity": "high",
		"rule":        map[string]any{"id": "edr-1", "name": "Port scan detected"},
		"techniques":  []string{"T1046"},
		"observables": map[string]any{"asset_id": assetID, "host": "app.example.test"},
		"message":     "blocked scanner", "fired_at": time.Now().UTC().Format(time.RFC3339Nano),
	}
	raw, _ := json.Marshal(body)
	path := "/api/webhooks/deep-assessments/" + created.Source.ID
	if w = requestJSON(t, webhook, http.MethodPost, path, raw, nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("missing token not rejected: %d", w.Code)
	}
	if w = requestJSON(t, webhook, http.MethodPost, path, raw, map[string]string{"Authorization": "Bearer wrong"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("wrong token not rejected: %d", w.Code)
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	mac := hmac.New(sha256.New, []byte(created.SigningSecret))
	mac.Write([]byte(ts + "."))
	mac.Write(raw)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	headers := map[string]string{"Authorization": "Bearer " + created.Token, "X-CSAI-Timestamp": ts, "X-CSAI-Signature": sig}
	w = requestJSON(t, webhook, http.MethodPost, path, raw, headers)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"accepted":true`) {
		t.Fatalf("webhook ingest failed: %d %s", w.Code, w.Body.String())
	}
	var accepted struct {
		EventID string `json:"event_id"`
		Linked  int    `json:"linked"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &accepted)
	if accepted.EventID == "" || accepted.Linked != 1 {
		t.Fatalf("webhook not correlated: %s", w.Body.String())
	}
	// Invalid signature is rejected even with a valid token.
	badHeaders := map[string]string{"Authorization": "Bearer " + created.Token, "X-CSAI-Timestamp": ts, "X-CSAI-Signature": "sha256=" + strings.Repeat("0", 64)}
	if w = requestJSON(t, webhook, http.MethodPost, path, raw, badHeaders); w.Code != http.StatusUnauthorized {
		t.Fatalf("bad signature not rejected: %d", w.Code)
	}
	// Unknown JSON fields and invalid techniques are rejected.
	badField := []byte(`{"status":"fired","unexpected":true}`)
	if w = requestJSON(t, webhook, http.MethodPost, path, badField, map[string]string{"Authorization": "Bearer " + created.Token}); w.Code != http.StatusBadRequest {
		t.Fatalf("unknown field not rejected: %d %s", w.Code, w.Body.String())
	}
	badTech := []byte(`{"status":"fired","techniques":["T9999"]}`)
	if w = requestJSON(t, webhook, http.MethodPost, path, badTech, map[string]string{"Authorization": "Bearer " + created.Token}); w.Code != http.StatusBadRequest {
		t.Fatalf("invalid technique not rejected: %d %s", w.Code, w.Body.String())
	}
	badStatus := []byte(`{"status":"unknown"}`)
	if w = requestJSON(t, webhook, http.MethodPost, path, badStatus, map[string]string{"Authorization": "Bearer " + created.Token}); w.Code != http.StatusBadRequest {
		t.Fatalf("invalid status not rejected: %d %s", w.Code, w.Body.String())
	}
	// Authentication happens before body allocation: an unauthenticated huge body is still 401.
	if w = requestJSON(t, webhook, http.MethodPost, path, bytes.Repeat([]byte("x"), 2048), map[string]string{"Authorization": "Bearer wrong"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated body processed before auth: %d %s", w.Code, w.Body.String())
	}
	// Oversized body is rejected.
	h.config.PurpleTeam.WebhookMaxBodyBytes = 1024
	h.deepAssessments.Store.SetPurpleTeamConfig(h.config.PurpleTeam)
	large := []byte(`{"status":"fired","message":"` + strings.Repeat("a", 2000) + `"}`)
	if w = requestJSON(t, webhook, http.MethodPost, path, large, map[string]string{"Authorization": "Bearer " + created.Token}); w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized body not rejected: %d %s", w.Code, w.Body.String())
	}
	h.config.PurpleTeam.WebhookMaxBodyBytes = 65536
	h.deepAssessments.Store.SetPurpleTeamConfig(h.config.PurpleTeam)

	// Authenticated graph API exposes telemetry edges and node detail.
	w = requestJSON(t, admin, http.MethodGet, "/api/deep-assessments/"+task.ID+"/graph", nil, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"alert_status":"fired"`) || !strings.Contains(w.Body.String(), `"technique_id":"T1046"`) && !strings.Contains(w.Body.String(), `"id":"T1046"`) {
		t.Fatalf("graph telemetry missing: %d %s", w.Code, w.Body.String())
	}
	w = requestJSON(t, admin, http.MethodGet, "/api/deep-assessments/"+task.ID+"/graph/node?node_id=receipt:call-one", nil, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"telemetry"`) || !strings.Contains(w.Body.String(), `"T1046"`) {
		t.Fatalf("node telemetry missing: %d %s", w.Code, w.Body.String())
	}
	// Events and coverage endpoints.
	w = requestJSON(t, admin, http.MethodGet, "/api/deep-assessments/"+task.ID+"/telemetry/events", nil, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"alert-api-1"`) {
		t.Fatalf("events list failed: %d %s", w.Code, w.Body.String())
	}
	w = requestJSON(t, admin, http.MethodGet, "/api/deep-assessments/"+task.ID+"/telemetry/coverage", nil, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"T1046"`) {
		t.Fatalf("coverage failed: %d %s", w.Code, w.Body.String())
	}
	// Manual observation and link/unlink endpoints.
	w = requestJSON(t, admin, http.MethodPost, "/api/deep-assessments/"+task.ID+"/telemetry/observations", map[string]any{"step_id": "one", "call_id": "call-one", "technique_id": "T1190"}, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("manual observation failed: %d %s", w.Code, w.Body.String())
	}
	var obsResp struct {
		Observation deepassessment.TelemetryObservation `json:"observation"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &obsResp)
	w = requestJSON(t, admin, http.MethodPost, "/api/deep-assessments/"+task.ID+"/telemetry/events/"+accepted.EventID+"/link", map[string]any{"observation_id": obsResp.Observation.ID}, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("link failed: %d %s", w.Code, w.Body.String())
	}
	var linkResp struct {
		Link deepassessment.TelemetryAlertLink `json:"link"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &linkResp)
	w = requestJSON(t, admin, http.MethodDelete, "/api/deep-assessments/"+task.ID+"/telemetry/links/"+linkResp.Link.ID, nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("unlink failed: %d %s", w.Code, w.Body.String())
	}
}

func TestDeepAssessmentTelemetrySourceTestScopeAndOriginGuard(t *testing.T) {
	h, task, _, _ := telemetryHandlerFixture(t)
	admin := telemetryManagementRouter(h, task.OwnerID, map[string]bool{"assessments:read": true, "assessments:write": true})
	// Create a second assessment and source owned by the same user.
	now := time.Now().UTC()
	other := &deepassessment.Task{ID: "other-task", OwnerID: task.OwnerID, ExecutorID: task.OwnerID, Name: "other", Objective: "Other", Scope: "local", Criteria: "none", Concurrency: 1, Status: "draft", CreatedAt: now, UpdatedAt: now, Steps: []deepassessment.Step{}}
	if err := h.deepAssessments.Store.Create(other); err != nil {
		t.Fatal(err)
	}
	otherSource, err := h.deepAssessments.Store.CreateTelemetrySource(other.ID, task.OwnerID, deepassessment.TelemetrySourceInput{Name: "Other source", Kind: deepassessment.TelemetryKindEDR})
	if err != nil {
		t.Fatal(err)
	}
	w := requestJSON(t, admin, http.MethodPost, "/api/deep-assessments/"+task.ID+"/telemetry/sources/"+otherSource.ID+"/test", nil, nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("cross-assessment test endpoint must fail closed: %d %s", w.Code, w.Body.String())
	}
	// Cookie-authenticated mutations from a foreign origin are rejected by CSRF guard.
	created, err := h.deepAssessments.Store.CreateTelemetrySource(task.ID, task.OwnerID, deepassessment.TelemetrySourceInput{Name: "Rotate me", Kind: deepassessment.TelemetryKindSIEM})
	if err != nil {
		t.Fatal(err)
	}
	cookieHeaders := map[string]string{"Cookie": "auth_token=fixture", "Origin": "https://evil.example"}
	w = requestJSON(t, admin, http.MethodPost, "/api/deep-assessments/"+task.ID+"/telemetry/sources/"+created.ID+"/rotate", nil, cookieHeaders)
	if w.Code != http.StatusForbidden {
		t.Fatalf("foreign origin rotate not rejected: %d %s", w.Code, w.Body.String())
	}
	if _, err = h.deepAssessments.Store.VerifyTelemetryRequest(created.ID, created.Token, "", "", nil); err != nil {
		t.Fatalf("rejected rotate changed credentials: %v", err)
	}
}

func TestDeepAssessmentTelemetryReportSection(t *testing.T) {
	h, task, _, assetID := telemetryHandlerFixture(t)
	admin := telemetryManagementRouter(h, task.OwnerID, map[string]bool{"assessments:read": true, "assessments:write": true})
	w := requestJSON(t, admin, http.MethodPost, "/api/deep-assessments/"+task.ID+"/telemetry/sources", map[string]any{
		"name": "EDR", "kind": "edr", "coverage": map[string]any{"mode": "assets", "asset_ids": []string{assetID}},
	}, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("create source: %d %s", w.Code, w.Body.String())
	}
	var created struct {
		Source deepassessment.TelemetrySource `json:"source"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &created)
	if _, err := h.deepAssessments.Store.IngestTelemetryEvent(created.Source, deepassessment.TelemetryEventInput{
		ExternalID: "report-alert", Status: deepassessment.TelemetryEventFired, Disposition: deepassessment.TelemetryDispositionBlocked,
		Techniques: []string{"T1046"}, Observables: deepassessment.TelemetryObservables{AssetID: assetID},
		Message: "scanner blocked", FiredAt: time.Now().UTC(),
	}, nil); err != nil {
		t.Fatal(err)
	}
	w = requestJSON(t, admin, http.MethodGet, "/api/deep-assessments/"+task.ID+"/report?lang=en-US", nil, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Control efficacy and ATT&CK telemetry") || !strings.Contains(w.Body.String(), "T1046") || !strings.Contains(w.Body.String(), "blocked") {
		t.Fatalf("report telemetry section missing: %d %s", w.Code, w.Body.String())
	}
	h.config.PurpleTeam.Enabled = false
	w = requestJSON(t, admin, http.MethodGet, "/api/deep-assessments/"+task.ID+"/report?lang=en-US", nil, nil)
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "Control efficacy and ATT&CK telemetry") {
		t.Fatalf("disabled report leaked telemetry section: %d %s", w.Code, w.Body.String())
	}
}

func TestDeepAssessmentTelemetryWebhookEventLimit(t *testing.T) {
	h, task, _, assetID := telemetryHandlerFixture(t)
	h.config.PurpleTeam.MaxEventsPerAssessment = 1
	h.deepAssessments.Store.SetPurpleTeamConfig(h.config.PurpleTeam)
	admin := telemetryManagementRouter(h, task.OwnerID, map[string]bool{"assessments:read": true, "assessments:write": true})
	w := requestJSON(t, admin, http.MethodPost, "/api/deep-assessments/"+task.ID+"/telemetry/sources", map[string]any{
		"name": "SIEM", "kind": "siem", "coverage": map[string]any{"mode": "assets", "asset_ids": []string{assetID}},
	}, nil)
	var created struct {
		Source deepassessment.TelemetrySource `json:"source"`
		Token  string                         `json:"token"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &created)
	webhook := telemetryWebhookRouter(h)
	headers := map[string]string{"Authorization": "Bearer " + created.Token}
	for i, want := range []int{http.StatusOK, http.StatusTooManyRequests} {
		payload := map[string]any{"external_id": "limit-" + strconv.Itoa(i), "status": "fired", "techniques": []string{"T1046"}, "fired_at": time.Now().UTC().Format(time.RFC3339)}
		w = requestJSON(t, webhook, http.MethodPost, "/api/webhooks/deep-assessments/"+created.Source.ID, payload, headers)
		if w.Code != want {
			t.Fatalf("request %d: got %d want %d: %s", i, w.Code, want, w.Body.String())
		}
	}
}
