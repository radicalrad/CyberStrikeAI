package deepassessment

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"cyberstrike-ai/internal/agentruntime"
	"cyberstrike-ai/internal/config"
	"cyberstrike-ai/internal/database"
)

func enablePurpleTeam(s *Store) config.PurpleTeamConfig {
	cfg := config.PurpleTeamConfig{Enabled: true, ClockSkewSeconds: 60, RetentionDays: 30, MaxEventsPerAssessment: 100, WebhookMaxBodyBytes: 65536}.Normalize()
	s.SetPurpleTeamConfig(cfg)
	return cfg
}

func telemetryFixture(t *testing.T) (*Store, *Task, string, string) {
	t.Helper()
	s, task := fixture(t)
	result, err := s.DB.UpsertAssets([]*database.Asset{{Host: "app.example.test", IP: "10.0.0.5"}}, task.OwnerID)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.AppliedIDs) == 0 {
		t.Fatal("asset not created")
	}
	assetID := result.AppliedIDs[0]
	if err = s.BindAssets(task.ID, []string{assetID}); err != nil {
		t.Fatal(err)
	}
	if err = s.Change(task.ID, "", "plan_updated", "fixture plan", func(v *Task) error {
		v.Steps = []Step{{ID: "one", Title: "Scan target", Instruction: "run scan", Status: "completed", AssetIDs: []string{assetID}}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return s, task, "one", assetID
}

func finishFixtureCall(t *testing.T, s *Store, taskID, stepID, callID, tool, args string, at time.Time) {
	t.Helper()
	if err := s.BeginCall(taskID, stepID, agentruntime.ToolCall{ID: callID, Name: tool, Arguments: map[string]any{"args": args}}); err != nil {
		t.Fatal(err)
	}
	if err := s.FinishCall(agentruntime.ToolCall{ID: callID, Name: tool}, agentruntime.ToolResult{Content: "receipt for " + tool, ExecutionID: "exec-" + callID}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(`UPDATE deep_assessment_calls SET started_at=?,finished_at=?,updated_at=? WHERE id=?`, at, at.Add(time.Second), at.Add(time.Second), callID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(`UPDATE deep_assessment_technique_observations SET started_at=?,finished_at=? WHERE task_id=? AND call_id=?`, at, at.Add(time.Second), taskID, callID); err != nil {
		t.Fatal(err)
	}
}

func createFixtureSource(t *testing.T, s *Store, taskID, name, kind string, coverage TelemetryCoverage) TelemetrySourceCreated {
	t.Helper()
	created, err := s.CreateTelemetrySource(taskID, "owner", TelemetrySourceInput{Name: name, Kind: kind, Coverage: &coverage})
	if err != nil {
		t.Fatal(err)
	}
	return created
}

func TestTelemetryTechniqueRulesAndValidation(t *testing.T) {
	if tech, ok := NormalizeTechniqueID(" t1046 "); !ok || tech.ID != "T1046" || tech.Title == "" {
		t.Fatalf("expected T1046 technique, got %+v %v", tech, ok)
	}
	if _, ok := NormalizeTechniqueID("T9999"); ok {
		t.Fatal("unknown ATT&CK ID accepted")
	}
	cases := []struct {
		tool string
		args string
		want string
	}{
		{"mcp__nmap", `{"target":"10.0.0.5"}`, "T1046"},
		{"nuclei", `{"target":"https://app.example.test"}`, "T1595.002"},
		{"sqlmap", `{"url":"https://app.example.test/login"}`, "T1190"},
		{"hydra", `{"target":"ssh://app.example.test"}`, "T1110"},
		{"bash", `{"command":"whoami && uname -a"}`, "T1033"},
		{"bash", `{"command":"cat /etc/passwd"}`, "T1003.008"},
	}
	for _, tc := range cases {
		found := false
		for _, match := range InferTechniques(tc.tool, tc.args) {
			if match.TechniqueID == tc.want {
				found = true
			}
		}
		if !found {
			t.Fatalf("InferTechniques(%q, %q) did not include %s: %+v", tc.tool, tc.args, tc.want, InferTechniques(tc.tool, tc.args))
		}
	}
	if got := InferTechniques("http_request", `{"url":"https://app.example.test"}`); len(got) != 0 {
		t.Fatalf("generic HTTP request should not be guessed: %+v", got)
	}
}

func TestTelemetryEventValidationErrorsAreInvalid(t *testing.T) {
	s, task, _, _ := telemetryFixture(t)
	enablePurpleTeam(s)
	src := createFixtureSource(t, s, task.ID, "SIEM", TelemetryKindSIEM, TelemetryCoverage{Mode: "all"})
	cases := []TelemetryEventInput{
		{Status: "unknown"},
		{Status: TelemetryEventFired, Disposition: "invalid"},
		{Status: TelemetryEventFired, FiredAt: time.Now().UTC().Add(48 * time.Hour)},
	}
	for _, input := range cases {
		if _, err := s.IngestTelemetryEvent(src.TelemetrySource, input, nil); !errors.Is(err, ErrTelemetryInvalid) {
			t.Fatalf("expected ErrTelemetryInvalid for %+v, got %v", input, err)
		}
	}
	// Source validation is scoped to the caller's assessment.
	now := time.Now().UTC()
	otherTask := &Task{ID: "task-two", OwnerID: task.OwnerID, ExecutorID: task.OwnerID, Name: "other", Objective: "Other assessment", Scope: "local", Criteria: "none", Concurrency: 1, Status: "draft", CreatedAt: now, UpdatedAt: now, Steps: []Step{}}
	if err := s.Create(otherTask); err != nil {
		t.Fatal(err)
	}
	otherSrc := createFixtureSource(t, s, otherTask.ID, "EDR", TelemetryKindEDR, TelemetryCoverage{Mode: "all"})
	err := s.ValidateTelemetryEventForSource(task.ID, otherSrc.ID, TelemetryEventInput{Status: TelemetryEventFired}, nil)
	if !errors.Is(err, ErrTelemetrySource) {
		t.Fatalf("cross-assessment source validation should fail, got %v", err)
	}
}

func TestTelemetryManualObservationOnRunningCallUsesCompletedWindow(t *testing.T) {
	s, task, stepID, assetID := telemetryFixture(t)
	enablePurpleTeam(s)
	start := time.Now().UTC().Add(-10 * time.Minute)
	finish := start.Add(180 * time.Second)
	call := agentruntime.ToolCall{ID: "call-running", Name: "custom_probe", Arguments: map[string]any{}}
	if err := s.BeginCall(task.ID, stepID, call); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(`UPDATE deep_assessment_calls SET started_at=?,updated_at=?,finished_at='' WHERE id=?`, start, start, call.ID); err != nil {
		t.Fatal(err)
	}
	obs, err := s.AddManualObservation(task.ID, stepID, call.ID, "T1046", "owner")
	if err != nil {
		t.Fatal(err)
	}
	if obs.FinishedAt != nil {
		t.Fatalf("running call manual observation froze finished_at: %+v", obs.FinishedAt)
	}
	if err := s.FinishCall(call, agentruntime.ToolResult{Content: "done", ExecutionID: "exec-running"}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(`UPDATE deep_assessment_calls SET started_at=?,finished_at=?,updated_at=? WHERE id=?`, start, finish, finish, call.ID); err != nil {
		t.Fatal(err)
	}
	src := createFixtureSource(t, s, task.ID, "EDR", TelemetryKindEDR, TelemetryCoverage{Mode: "assets", AssetIDs: []string{assetID}})
	event, err := s.IngestTelemetryEvent(src.TelemetrySource, TelemetryEventInput{
		ExternalID: "late-running", Status: TelemetryEventFired, Techniques: []string{"T1046"},
		Observables: TelemetryObservables{AssetID: assetID}, FiredAt: finish.Add(10 * time.Second),
	}, nil)
	if err != nil || event.LinkCount != 1 {
		t.Fatalf("late alert for manually observed call was not linked: %+v %v", event, err)
	}
	coverage, err := s.TelemetryCoverage(task.ID)
	if err != nil || coverage.Statuses[TelemetryStatusFired] != 1 || coverage.Coverage[0].DwellDelta == nil || *coverage.Coverage[0].DwellDelta != 190000 {
		t.Fatalf("unexpected coverage for running manual observation: %+v %v", coverage, err)
	}
}

func TestTelemetryClockSkewAllowsAlertAfterGraceWindow(t *testing.T) {
	s, task, stepID, assetID := telemetryFixture(t)
	cfg := enablePurpleTeam(s)
	start := time.Now().UTC().Add(-15 * time.Minute)
	finish := start.Add(10 * time.Second)
	finishFixtureCall(t, s, task.ID, stepID, "call-skew", "nmap", `{"target":"app.example.test"}`, start)
	src := createFixtureSource(t, s, task.ID, "SIEM", TelemetryKindSIEM, TelemetryCoverage{Mode: "assets", AssetIDs: []string{assetID}})
	fired := finish.Add(time.Duration(cfg.CorrelationGraceSeconds+30) * time.Second)
	event, err := s.IngestTelemetryEvent(src.TelemetrySource, TelemetryEventInput{
		ExternalID: "skew-upper", Status: TelemetryEventFired, Techniques: []string{"T1046"},
		Observables: TelemetryObservables{AssetID: assetID},
		FiredAt:     fired,
	}, nil)
	if err != nil || event.LinkCount != 1 {
		t.Fatalf("event within upper clock skew did not link: %+v %v", event, err)
	}
}

func TestTelemetryDirectExecutionEdgeDoesNotBorrowSiblingCallTelemetry(t *testing.T) {
	s, task, stepID, _ := telemetryFixture(t)
	enablePurpleTeam(s)
	at := time.Now().UTC().Add(-5 * time.Minute)
	finishFixtureCall(t, s, task.ID, stepID, "call-observed", "nmap", `{"target":"app.example.test"}`, at)
	// A second call on the same step with no technique observation.
	other := agentruntime.ToolCall{ID: "call-unobserved", Name: "custom_probe", Arguments: map[string]any{}}
	if err := s.BeginCall(task.ID, stepID, other); err != nil {
		t.Fatal(err)
	}
	if err := s.FinishCall(other, agentruntime.ToolResult{Content: "no rule", ExecutionID: "exec-unobserved"}, false); err != nil {
		t.Fatal(err)
	}
	g, err := s.Graph(task.ID, "", 80, 0)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, edge := range g.Edges {
		if edge.Relation == "executes" && edge.Target == "receipt:call-unobserved" {
			seen["unobserved"] = true
			if edge.Telemetry != nil {
				t.Fatalf("unobserved receipt inherited sibling telemetry: %+v", edge.Telemetry)
			}
		}
		if edge.Relation == "executes" && edge.Target == "receipt:call-observed" {
			seen["observed"] = true
			if edge.Telemetry == nil || edge.Telemetry.RolledUp {
				t.Fatalf("observed receipt missing direct telemetry: %+v", edge.Telemetry)
			}
		}
	}
	if !seen["unobserved"] || !seen["observed"] {
		t.Fatalf("execution edges missing: %+v", seen)
	}
}

func TestTelemetryReconciledCallIndexesTechniques(t *testing.T) {
	s, task, stepID, _ := telemetryFixture(t)
	enablePurpleTeam(s)
	call := agentruntime.ToolCall{ID: "call-uncertain", Name: "nmap", Arguments: map[string]any{"target": "app.example.test"}}
	if err := s.BeginCall(task.ID, stepID, call); err != nil {
		t.Fatal(err)
	}
	if err := s.FinishCall(call, agentruntime.ToolResult{Content: "unknown", IsError: true}, true); err != nil {
		t.Fatal(err)
	}
	if err := s.Change(task.ID, "", "step_result", "uncertain", func(t *Task) error {
		t.Steps[0].Status = "uncertain"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	current, err := s.Get(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReconcileStep(task.ID, stepID, current.Revision, true); err != nil {
		t.Fatal(err)
	}
	page, err := s.TelemetryObservations(task.ID, 0, 20)
	if err != nil || len(page.Observations) != 1 || page.Observations[0].TechniqueID != "T1046" {
		t.Fatalf("reconciled call technique observation missing: %+v %v", page, err)
	}
}

func TestTelemetryEdgeSourcesIncludeFiringSourceAndCountPerTechnique(t *testing.T) {
	event := &TelemetryEvent{ID: "evt-1", SourceID: "src-1", SourceName: "Production WAF", Status: TelemetryEventFired}
	link := TelemetryAlertLink{EventID: "evt-1", Event: event, LinkMethod: TelemetryLinkAuto}
	observations := []TelemetryObservation{
		{TechniqueID: "T1046", Technique: TelemetryTechnique{ID: "T1046"}, AlertStatus: TelemetryStatusFired, CoveredBy: []string{"Coverage SIEM"}, Links: []TelemetryAlertLink{link}},
		{TechniqueID: "T1190", Technique: TelemetryTechnique{ID: "T1190"}, AlertStatus: TelemetryStatusFired, CoveredBy: []string{"Coverage SIEM"}, Links: []TelemetryAlertLink{link}},
	}
	edge := buildEdgeTelemetry(observations, false)
	if edge == nil || edge.Alerts != 1 || len(edge.Techniques) != 2 {
		t.Fatalf("unexpected edge telemetry: %+v", edge)
	}
	for _, tech := range edge.Techniques {
		if tech.Alerts != 1 {
			t.Fatalf("shared alert count wrong for %s: %+v", tech.ID, tech)
		}
	}
	joined := strings.Join(edge.Sources, ",")
	if !strings.Contains(joined, "Production WAF") || !strings.Contains(joined, "Coverage SIEM") {
		t.Fatalf("edge sources missing firing or covering source: %v", edge.Sources)
	}
}

func TestTelemetryEventMessageRedactsTaskSecrets(t *testing.T) {
	s, task, _, _ := telemetryFixture(t)
	enablePurpleTeam(s)
	if _, err := s.SaveCredential(task.ID, "", 0, CredentialInput{Label: "fixture password", AuthKind: "password", Secret: "fixture-secret-123"}); err != nil {
		t.Fatal(err)
	}
	created := createFixtureSource(t, s, task.ID, "SIEM", TelemetryKindSIEM, TelemetryCoverage{Mode: "all"})
	ev, err := s.IngestTelemetryEvent(created.TelemetrySource, TelemetryEventInput{
		ExternalID: "secret-1", Status: TelemetryEventFired, Message: "credential fixture-secret-123 blocked",
		Observables: TelemetryObservables{URL: "https://app.example.test/login?token=fixture-secret-123", User: "fixture-secret-123"},
		FiredAt:     time.Now().UTC(),
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	page, err := s.ListTelemetryEvents(task.ID, TelemetryEventFilter{})
	if err != nil || len(page.Events) != 1 || strings.Contains(page.Events[0].Message, "fixture-secret-123") || !strings.Contains(page.Events[0].Message, "[REDACTED:") ||
		strings.Contains(page.Events[0].Observables.URL, "fixture-secret-123") || strings.Contains(page.Events[0].Observables.User, "fixture-secret-123") {
		t.Fatalf("telemetry fields were not redacted: %+v %v", page, err)
	}
	_ = ev
}

func TestTelemetrySourceCredentialsAndWebhookAuthentication(t *testing.T) {
	s, task, _, _ := telemetryFixture(t)
	enablePurpleTeam(s)
	created := createFixtureSource(t, s, task.ID, "WAF", TelemetryKindWAF, TelemetryCoverage{Mode: "all"})
	if created.Token == "" || created.SigningSecret == "" || created.WebhookPath == "" {
		t.Fatal("one-time credentials missing")
	}
	sources, err := s.ListTelemetrySources(task.ID)
	if err != nil || len(sources) != 1 {
		t.Fatal(sources, err)
	}
	if strings.Contains(sources[0].LastError, created.Token) {
		t.Fatal("token leaked into source listing")
	}
	body := []byte(`{"status":"fired"}`)
	if _, err := s.VerifyTelemetryRequest(created.ID, created.Token, "", "", body); err != nil {
		t.Fatalf("valid token rejected: %v", err)
	}
	if _, err := s.VerifyTelemetryRequest(created.ID, "wrong", "", "", body); !errors.Is(err, ErrTelemetrySource) {
		t.Fatalf("wrong token accepted: %v", err)
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	mac := hmac.New(sha256.New, []byte(created.SigningSecret))
	mac.Write([]byte(ts + "."))
	mac.Write(body)
	sig := hex.EncodeToString(mac.Sum(nil))
	if _, err := s.VerifyTelemetryRequest(created.ID, created.Token, "sha256="+sig, ts, body); err != nil {
		t.Fatalf("valid HMAC rejected: %v", err)
	}
	if _, err := s.VerifyTelemetryRequest(created.ID, created.Token, "sha256="+strings.Repeat("0", 64), ts, body); !errors.Is(err, ErrTelemetrySource) {
		t.Fatal("invalid HMAC accepted")
	}
	old := strconv.FormatInt(time.Now().Add(-10*time.Minute).Unix(), 10)
	if _, err := s.VerifyTelemetryRequest(created.ID, created.Token, "sha256="+sig, old, body); !errors.Is(err, ErrTelemetrySource) {
		t.Fatal("replayed timestamp accepted")
	}
	rotated, err := s.RotateTelemetrySource(task.ID, created.ID, "owner")
	if err != nil || rotated.Token == created.Token || rotated.SigningSecret == created.SigningSecret {
		t.Fatalf("rotate did not change credentials: %+v %v", rotated, err)
	}
	if _, err := s.VerifyTelemetryRequest(created.ID, created.Token, "", "", body); err == nil {
		t.Fatal("old token accepted after rotation")
	}
}

func TestTelemetryCorrelationStatusDwellAndGraphOverlay(t *testing.T) {
	s, task, stepID, assetID := telemetryFixture(t)
	enablePurpleTeam(s)
	at := time.Now().UTC().Add(-5 * time.Minute)
	finishFixtureCall(t, s, task.ID, stepID, "call-nmap", "nmap", `{"target":"app.example.test"}`, at)

	obsPage, err := s.TelemetryObservations(task.ID, 0, 50)
	if err != nil || len(obsPage.Observations) != 1 || obsPage.Observations[0].TechniqueID != "T1046" {
		t.Fatalf("rule observation missing: %+v %v", obsPage, err)
	}

	// Without declared coverage, silence is not a missed alert.
	noCoverage, err := s.TelemetryCoverage(task.ID)
	if err != nil || noCoverage.Statuses[TelemetryStatusNotMonitored] != 1 {
		t.Fatalf("expected not_monitored without coverage: %+v %v", noCoverage, err)
	}

	src := createFixtureSource(t, s, task.ID, "EDR", TelemetryKindEDR, TelemetryCoverage{Mode: "assets", AssetIDs: []string{assetID}})
	// Ensure missed before any alert arrives (call finished in the past beyond grace).
	before, err := s.TelemetryCoverage(task.ID)
	if err != nil || before.Statuses[TelemetryStatusMissed] != 1 {
		t.Fatalf("expected missed with declared coverage: %+v %v", before, err)
	}

	eventInput := TelemetryEventInput{
		ExternalID: "alert-1", Status: TelemetryEventFired, Disposition: TelemetryDispositionBlocked,
		Severity: "high", Rule: TelemetryRule{ID: "waf-942100", Name: "SQLi"},
		Techniques: []string{"T1046"}, Observables: TelemetryObservables{AssetID: assetID},
		Message: "blocked scanning", FiredAt: at.Add(30 * time.Second),
	}
	raw, _ := json.Marshal(eventInput)
	ev, err := s.IngestTelemetryEvent(src.TelemetrySource, eventInput, raw)
	if err != nil || ev.LinkCount != 1 {
		t.Fatalf("event not auto-linked: %+v %v", ev, err)
	}
	// Duplicate external id updates the existing event rather than duplicating.
	// A minimal resolution envelope preserves technique, rule, observable,
	// disposition, message, and original fired_at metadata.
	resolvedInput := TelemetryEventInput{ExternalID: "alert-1", Status: TelemetryEventResolved}
	resolvedRaw, _ := json.Marshal(resolvedInput)
	ev2, err := s.IngestTelemetryEvent(src.TelemetrySource, resolvedInput, resolvedRaw)
	if err != nil || ev2.ID != ev.ID {
		t.Fatalf("dedupe failed: %+v %v vs %+v", ev2, err, ev)
	}
	events, err := s.ListTelemetryEvents(task.ID, TelemetryEventFilter{})
	if err != nil || len(events.Events) != 1 || events.Events[0].Status != TelemetryEventResolved || !events.Events[0].FiredAt.Equal(ev.FiredAt) {
		t.Fatalf("unexpected events: %+v %v", events, err)
	}
	updated := events.Events[0]
	if len(updated.TechniqueIDs) != 1 || updated.TechniqueIDs[0] != "T1046" || updated.RuleID != "waf-942100" ||
		updated.Disposition != TelemetryDispositionBlocked || updated.Observables.AssetID != assetID || updated.Message == "" ||
		updated.LinkCount != 1 {
		t.Fatalf("minimal update cleared existing metadata: %+v", updated)
	}

	coverage, err := s.TelemetryCoverage(task.ID)
	if err != nil || coverage.Statuses[TelemetryStatusFired] != 1 {
		t.Fatalf("expected fired after alert: %+v %v", coverage, err)
	}
	if coverage.Coverage[0].DwellDelta == nil || *coverage.Coverage[0].DwellDelta != 30000 {
		t.Fatalf("expected 30000ms dwell delta, got %+v", coverage.Coverage[0])
	}

	g, err := s.Graph(task.ID, "", 80, 0)
	if err != nil {
		t.Fatal(err)
	}
	foundDirect := false
	for _, edge := range g.Edges {
		if edge.Relation == "executes" && edge.Source == "step:one" && edge.Target == "receipt:call-nmap" {
			if edge.Telemetry == nil || edge.Telemetry.AlertStatus != TelemetryStatusFired || len(edge.Telemetry.Techniques) != 1 || edge.Telemetry.RolledUp {
				t.Fatalf("unexpected direct edge telemetry: %+v", edge.Telemetry)
			}
			foundDirect = true
		}
	}
	if !foundDirect {
		t.Fatal("execution edge with telemetry not found", g.Edges)
	}
	lineage, err := s.LineageVisible(task.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range lineage.Edges {
		if edge.Relation == "executes" && edge.Telemetry == nil {
			t.Fatal("lineage lost direct telemetry")
		}
	}
	detail, err := s.TelemetryNodeDetail(task.ID, "receipt:call-nmap")
	if err != nil || detail == nil || detail.AlertStatus != TelemetryStatusFired || len(detail.Alerts) != 1 {
		t.Fatalf("node detail missing telemetry: %+v %v", detail, err)
	}
	// Disabled kill switch hides overlay and reports.
	s.SetPurpleTeamConfig(config.PurpleTeamConfig{Enabled: false})
	g, err = s.Graph(task.ID, "", 80, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range g.Edges {
		if edge.Telemetry != nil {
			t.Fatal("telemetry leaked when feature disabled")
		}
	}
}

func TestTelemetryAmbiguousAlertsStayUnlinkedAndManualLinkWorks(t *testing.T) {
	s, task, stepID, assetID := telemetryFixture(t)
	enablePurpleTeam(s)
	now := time.Now().UTC()
	if err := s.Change(task.ID, "", "plan_updated", "second step", func(v *Task) error {
		v.Steps = append(v.Steps, Step{ID: "two", Title: "Second scan", Instruction: "scan", Status: "completed", AssetIDs: []string{assetID}})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	finishFixtureCall(t, s, task.ID, stepID, "call-a", "nmap", `{"target":"app.example.test"}`, now.Add(-2*time.Minute))
	finishFixtureCall(t, s, task.ID, "two", "call-b", "nmap", `{"target":"app.example.test"}`, now.Add(-2*time.Minute))
	src := createFixtureSource(t, s, task.ID, "SIEM", TelemetryKindSIEM, TelemetryCoverage{Mode: "all"})
	// No observables and identical timing/technique candidates across two edges -> unlinked.
	ev, err := s.IngestTelemetryEvent(src.TelemetrySource, TelemetryEventInput{
		ExternalID: "ambiguous-1", Status: TelemetryEventFired, Techniques: []string{"T1046"},
		Message: "ambiguous alert", FiredAt: now.Add(-2*time.Minute + 20*time.Second),
	}, nil)
	if err != nil || ev.LinkCount != 0 {
		t.Fatalf("ambiguous alert was linked: %+v %v", ev, err)
	}
	unmatched, err := s.ListTelemetryEvents(task.ID, TelemetryEventFilter{Unmatched: true})
	if err != nil || len(unmatched.Events) != 1 {
		t.Fatalf("unmatched inbox wrong: %+v %v", unmatched, err)
	}
	obsPage, err := s.TelemetryObservations(task.ID, 0, 50)
	if err != nil || len(obsPage.Observations) != 2 {
		t.Fatalf("expected two observations: %+v %v", obsPage, err)
	}
	var targetID string
	for _, obs := range obsPage.Observations {
		if obs.CallID == "call-a" {
			targetID = obs.ID
		}
	}
	if targetID == "" {
		t.Fatal("missing observation id")
	}
	link, err := s.LinkTelemetryEvent(task.ID, ev.ID, targetID, "owner")
	if err != nil || link.LinkMethod != TelemetryLinkManual {
		t.Fatalf("manual link failed: %+v %v", link, err)
	}
	unmatched, _ = s.ListTelemetryEvents(task.ID, TelemetryEventFilter{Unmatched: true})
	if len(unmatched.Events) != 0 {
		t.Fatal("event remained unmatched after manual link")
	}
	// Manual observation creation rejects unknown techniques and links to receipts.
	if _, err = s.AddManualObservation(task.ID, stepID, "call-a", "T9999", "owner"); err == nil {
		t.Fatal("invalid manual technique accepted")
	}
	manual, err := s.AddManualObservation(task.ID, stepID, "call-a", "T1190", "owner")
	if err != nil || manual.Provenance != TelemetryProvenanceManual {
		t.Fatalf("manual observation failed: %+v %v", manual, err)
	}
	if err = s.UnlinkTelemetryEvent(task.ID, link.ID); err != nil {
		t.Fatalf("unlink failed: %v", err)
	}
	unmatched, _ = s.ListTelemetryEvents(task.ID, TelemetryEventFilter{Unmatched: true})
	if len(unmatched.Events) != 1 {
		t.Fatal("event not unmatched after unlink")
	}
}

func TestTelemetryMappingSuppressedAndLimit(t *testing.T) {
	s, task, stepID, assetID := telemetryFixture(t)
	cfg := enablePurpleTeam(s)
	cfg.MaxEventsPerAssessment = 1
	s.SetPurpleTeamConfig(cfg)
	now := time.Now().UTC().Add(-3 * time.Minute)
	finishFixtureCall(t, s, task.ID, stepID, "call-x", "sqlmap", `{"url":"https://app.example.test"}`, now)
	mapping := TelemetryMapping{RuleTechniques: map[string][]string{"rule-7": {"T1190"}}}
	created, err := s.CreateTelemetrySource(task.ID, "owner", TelemetrySourceInput{
		Name: "WAF", Kind: TelemetryKindWAF, Coverage: &TelemetryCoverage{Mode: "all"}, Mapping: &mapping,
	})
	if err != nil {
		t.Fatal(err)
	}
	ev, err := s.IngestTelemetryEvent(created.TelemetrySource, TelemetryEventInput{
		ExternalID: "mapped-1", Status: TelemetryEventSuppressed, Rule: TelemetryRule{ID: "rule-7"},
		Observables: TelemetryObservables{AssetID: assetID}, FiredAt: now.Add(10 * time.Second),
	}, nil)
	if err != nil || ev.LinkCount != 1 || len(ev.TechniqueIDs) != 1 || ev.TechniqueIDs[0] != "T1190" {
		t.Fatalf("mapping/auto-link failed: %+v %v", ev, err)
	}
	coverage, err := s.TelemetryCoverage(task.ID)
	if err != nil || coverage.Statuses[TelemetryStatusSuppressed] != 1 {
		t.Fatalf("expected suppressed: %+v %v", coverage, err)
	}
	_, err = s.IngestTelemetryEvent(created.TelemetrySource, TelemetryEventInput{
		ExternalID: "second", Status: TelemetryEventFired, Techniques: []string{"T1190"}, FiredAt: now,
	}, nil)
	if !errors.Is(err, ErrTelemetryLimit) {
		t.Fatalf("expected event limit error, got %v", err)
	}
	if _, err := s.IngestTelemetryEvent(created.TelemetrySource, TelemetryEventInput{ExternalID: "bad", Status: "fired", Techniques: []string{"T9999"}}, nil); !errors.Is(err, ErrTelemetryInvalid) {
		t.Fatalf("expected invalid technique error, got %v", err)
	}
}

func TestTelemetryCoverageMismatchRemainsNotMonitoredAndOpenWindowPending(t *testing.T) {
	s, task, stepID, assetID := telemetryFixture(t)
	enablePurpleTeam(s)
	now := time.Now().UTC()
	finishFixtureCall(t, s, task.ID, stepID, "call-pending", "nmap", `{"target":"app.example.test"}`, now.Add(-10*time.Second))
	// A source that only covers unrelated assets must not turn silence into missed.
	mismatch := createFixtureSource(t, s, task.ID, "Other WAF", TelemetryKindWAF, TelemetryCoverage{Mode: "assets", AssetIDs: []string{"asset-other"}})
	_ = mismatch
	coverage, err := s.TelemetryCoverage(task.ID)
	if err != nil || coverage.Statuses[TelemetryStatusNotMonitored] != 1 {
		t.Fatalf("expected not_monitored for mismatched coverage: %+v %v", coverage, err)
	}
	// Explicit coverage on an open grace window is pending, not missed.
	createFixtureSource(t, s, task.ID, "Covered EDR", TelemetryKindEDR, TelemetryCoverage{Mode: "assets", AssetIDs: []string{assetID}})
	coverage, err = s.TelemetryCoverage(task.ID)
	if err != nil || coverage.Statuses[TelemetryStatusPending] != 1 {
		t.Fatalf("expected pending inside grace window: %+v %v", coverage, err)
	}
}

func TestTelemetryLateAlertLinksOnCallCompletion(t *testing.T) {
	s, task, stepID, assetID := telemetryFixture(t)
	enablePurpleTeam(s)
	src := createFixtureSource(t, s, task.ID, "SIEM", TelemetryKindSIEM, TelemetryCoverage{Mode: "assets", AssetIDs: []string{assetID}})
	now := time.Now().UTC()
	ev, err := s.IngestTelemetryEvent(src.TelemetrySource, TelemetryEventInput{
		ExternalID: "late-1", Status: TelemetryEventFired, Techniques: []string{"T1046"},
		FiredAt: now.Add(time.Second),
	}, nil)
	if err != nil || ev.LinkCount != 0 {
		t.Fatalf("event should be unmatched before receipt exists: %+v %v", ev, err)
	}
	call := agentruntime.ToolCall{ID: "call-late", Name: "nmap", Arguments: map[string]any{"target": "app.example.test"}}
	if err = s.BeginCall(task.ID, stepID, call); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	if err = s.FinishCall(call, agentruntime.ToolResult{Content: "scan", ExecutionID: "exec-late"}, false); err != nil {
		t.Fatal(err)
	}
	coverage, err := s.TelemetryCoverage(task.ID)
	if err != nil || coverage.Statuses[TelemetryStatusFired] != 1 {
		t.Fatalf("late event was not linked after call completion: %+v %v", coverage, err)
	}
	page, err := s.ListTelemetryEvents(task.ID, TelemetryEventFilter{})
	if err != nil || len(page.Events) != 1 || page.Events[0].LinkCount != 1 {
		t.Fatalf("event links missing: %+v %v", page, err)
	}
}

func TestMergeEdgeTelemetryAggregatesProjections(t *testing.T) {
	d1, d2 := int64(500), int64(100)
	a := &EdgeTelemetry{
		Techniques:  []EdgeTechnique{{ID: "T1046", Title: "Network Service Discovery", AlertStatus: TelemetryStatusFired, DwellDelta: &d1, Disposition: TelemetryDispositionDetected, Sources: []string{"EDR"}, Alerts: 1}},
		AlertStatus: TelemetryStatusFired, DwellDelta: &d1, Disposition: TelemetryDispositionDetected,
		Sources: []string{"EDR"}, Alerts: 1,
	}
	b := &EdgeTelemetry{
		Techniques: []EdgeTechnique{{ID: "T1046", Title: "Network Service Discovery", AlertStatus: TelemetryStatusMissed, DwellDelta: &d2, Disposition: TelemetryDispositionBlocked, Sources: []string{"WAF"}, Alerts: 1},
			{ID: "T1190", Title: "Exploit Public-Facing Application", AlertStatus: TelemetryStatusPending}},
		AlertStatus: TelemetryStatusPartial, RolledUp: true, Disposition: TelemetryDispositionBlocked, Sources: []string{"WAF"}, Alerts: 2,
	}
	merged := mergeEdgeTelemetry(a, b)
	if merged == nil || merged.AlertStatus != TelemetryStatusPartial || len(merged.Techniques) != 2 || merged.Alerts != 3 || merged.Disposition != TelemetryDispositionBlocked {
		t.Fatalf("unexpected merged telemetry: %+v", merged)
	}
	if merged.DwellDelta == nil || *merged.DwellDelta != 100 {
		t.Fatalf("expected minimum dwell delta: %+v", merged.DwellDelta)
	}
	if merged.Techniques[0].AlertStatus != TelemetryStatusPartial {
		t.Fatalf("expected mixed technique status: %+v", merged.Techniques[0])
	}
	if len(merged.Sources) != 2 || merged.RolledUp {
		t.Fatalf("unexpected sources/rollup: %+v", merged)
	}
}

func TestTelemetryArchivedTaskRejectsSourceMutations(t *testing.T) {
	s, task, _, _ := telemetryFixture(t)
	enablePurpleTeam(s)
	created := createFixtureSource(t, s, task.ID, "EDR", TelemetryKindEDR, TelemetryCoverage{Mode: "all"})
	if _, err := s.DB.Exec(`UPDATE deep_assessments SET payload=json_set(payload,'$.archived',json('true')) WHERE id=?`, task.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateTelemetrySource(task.ID, created.ID, TelemetrySourceInput{Name: "Changed"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("archived update should conflict: %v", err)
	}
	if _, err := s.RotateTelemetrySource(task.ID, created.ID, "owner"); !errors.Is(err, ErrConflict) {
		t.Fatalf("archived rotate should conflict: %v", err)
	}
	if err := s.DeleteTelemetrySource(task.ID, created.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("archived delete should conflict: %v", err)
	}
}

func TestTelemetryDisabledAndDeleteCascade(t *testing.T) {
	s, task, stepID, _ := telemetryFixture(t)
	s.SetPurpleTeamConfig(config.PurpleTeamConfig{Enabled: true})
	created, err := s.CreateTelemetrySource(task.ID, "owner", TelemetrySourceInput{Name: "EDR", Kind: TelemetryKindEDR})
	if err != nil {
		t.Fatal(err)
	}
	s.SetPurpleTeamConfig(config.PurpleTeamConfig{Enabled: false})
	raw, _ := json.Marshal(TelemetryEventInput{Status: TelemetryEventFired})
	if _, err = s.IngestTelemetryEvent(created.TelemetrySource, TelemetryEventInput{Status: TelemetryEventFired}, raw); !errors.Is(err, ErrTelemetryDisabled) {
		t.Fatalf("disabled ingestion should fail: %v", err)
	}
	finishFixtureCall(t, s, task.ID, stepID, "call-cascade", "nmap", "", time.Now().UTC().Add(-time.Minute))
	s.SetPurpleTeamConfig(config.PurpleTeamConfig{Enabled: true})
	if _, err = s.IngestTelemetryEvent(created.TelemetrySource, TelemetryEventInput{ExternalID: "cascade", Status: TelemetryEventFired, Techniques: []string{"T1046"}, FiredAt: time.Now().UTC()}, raw); err != nil {
		t.Fatal(err)
	}
	if err = s.Delete(task.ID); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"deep_assessment_telemetry_sources", "deep_assessment_telemetry_events", "deep_assessment_technique_observations", "deep_assessment_alert_links"} {
		var count int
		if err = s.DB.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil || count != 0 {
			t.Fatalf("%s not cascaded: %d %v", table, count, err)
		}
	}
}
