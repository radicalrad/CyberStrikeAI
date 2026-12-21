package cvevalidation

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cyberstrike-ai/internal/config"
	"cyberstrike-ai/internal/database"

	"go.uber.org/zap"
)

// newTestService builds a Service backed by an isolated SQLite database using
// the same constructor the application uses (database.NewDB).
func newTestService(t *testing.T) *Service {
	t.Helper()
	db, err := database.NewDB(filepath.Join(t.TempDir(), "cve-validation.db"), zap.NewNop())
	if err != nil {
		t.Fatalf("database.NewDB: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	svc := NewService(db, zap.NewNop())
	svc.SetConfig(config.CVEValidationConfig{Enabled: true, IngestionEnabled: true}.Normalize())
	if err := svc.EnsureSchema(); err != nil {
		t.Fatalf("EnsureSchema: %v", err)
	}
	return svc
}

func fixedClock(svc *Service, at time.Time) {
	svc.Now = func() time.Time { return at }
}

func insertAsset(t *testing.T, svc *Service, asset matchAsset) {
	t.Helper()
	now := time.Now().UTC()
	if asset.ProjectID != "" {
		if _, err := svc.DB.Exec(`INSERT INTO projects (id,name,status,created_at,updated_at) VALUES (?,?,?,?,?)`,
			asset.ProjectID, "Project "+asset.ProjectID, "active", now, now); err != nil {
			t.Fatalf("insert project: %v", err)
		}
	}
	tags, _ := json.Marshal(asset.Tags)
	var projectArg any
	if asset.ProjectID != "" {
		projectArg = asset.ProjectID
	}
	if _, err := svc.DB.Exec(`INSERT INTO assets
		(id,dedup_key,project_id,host,ip,port,domain,protocol,title,server,business_system,department,environment,criticality,source_query,status,tags_json,first_seen_at,last_seen_at,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		asset.ID, "dedup-"+asset.ID, projectArg, asset.Host, asset.IP, asset.Port, asset.Domain, asset.Protocol,
		asset.Title, asset.Server, asset.BusinessSystem, asset.Department, asset.Environment, asset.Criticality,
		asset.SourceQuery, asset.Status, string(tags), now, now, now, now); err != nil {
		t.Fatalf("insert asset: %v", err)
	}
}

func TestParseDBTime(t *testing.T) {
	zone := time.FixedZone("CEST", 2*60*60)
	local := time.Date(2024, 5, 1, 14, 0, 0, 0, zone)
	if got := parseDBTime(local); !got.Equal(local) || got.Location() != time.UTC {
		t.Fatalf("parseDBTime(time.Time) = %v, want %v in UTC", got, local)
	}
	if got := parseDBTime(&local); !got.Equal(local) {
		t.Fatalf("parseDBTime(*time.Time) = %v", got)
	}
	var nilTime *time.Time
	if got := parseDBTime(nilTime); !got.IsZero() {
		t.Fatalf("parseDBTime(nil *time.Time) = %v, want zero", got)
	}
	if got := parseDBTime("2024-05-01T12:00:00Z"); !got.Equal(time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)) {
		t.Fatalf("parseDBTime(string) = %v", got)
	}
	if got := parseDBTime([]byte("2024-05-01T12:00:00Z")); !got.Equal(time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)) {
		t.Fatalf("parseDBTime([]byte) = %v", got)
	}
	if got := parseDBTime(int64(1700000000)); !got.Equal(time.Unix(1700000000, 0).UTC()) {
		t.Fatalf("parseDBTime(int64) = %v", got)
	}
	if got := parseDBTime(int64(0)); !got.IsZero() {
		t.Fatalf("parseDBTime(0) = %v, want zero", got)
	}
	if got := parseDBTime(nil); !got.IsZero() {
		t.Fatalf("parseDBTime(nil) = %v, want zero", got)
	}
}

func TestParseDBTimeString(t *testing.T) {
	cases := []struct {
		input string
		want  time.Time
	}{
		{"2024-05-01T12:00:00Z", time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)},
		{"2024-05-01 12:00:00", time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)},
		{"2024-05-01", time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)},
		{"  2024-05-01T12:00:00.123456789Z  ", time.Date(2024, 5, 1, 12, 0, 0, 123456789, time.UTC)},
	}
	for _, tc := range cases {
		if got := parseDBTimeString(tc.input); !got.Equal(tc.want) {
			t.Errorf("parseDBTimeString(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
	for _, input := range []string{"", "   ", "garbage", "2024-13-40"} {
		if got := parseDBTimeString(input); !got.IsZero() {
			t.Errorf("parseDBTimeString(%q) = %v, want zero", input, got)
		}
	}
}

func TestTimeValueHelpers(t *testing.T) {
	at := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	if ptr := timePtrFromAny(at); ptr == nil || !ptr.Equal(at) {
		t.Fatalf("timePtrFromAny(%v) = %v", at, ptr)
	}
	if ptr := timePtrFromAny(time.Time{}); ptr != nil {
		t.Fatalf("timePtrFromAny(zero) = %v, want nil", ptr)
	}
	if value := dbTimeValue(at); value != at {
		t.Fatalf("dbTimeValue(%v) = %v", at, value)
	}
	if value := dbTimeValue(time.Time{}); value != nil {
		t.Fatalf("dbTimeValue(zero) = %v, want nil", value)
	}
	if value := dbTimeValuePtr(nil); value != nil {
		t.Fatalf("dbTimeValuePtr(nil) = %v, want nil", value)
	}
	if value := dbTimeValuePtr(&at); value != at {
		t.Fatalf("dbTimeValuePtr(%v) = %v", at, value)
	}
}

func TestSanitizeText(t *testing.T) {
	cases := []struct {
		input string
		max   int
		want  string
	}{
		{"  hello  ", 10, "hello"},
		{"a\x00b\x07c", 10, "abc"},
		{"line\nbreak\ttab", 20, "line\nbreak\ttab"},
		{"ééé", 2, "éé"},
		{"abcdefghij", 5, "abcde"},
		{"", 5, ""},
	}
	for _, tc := range cases {
		if got := sanitizeText(tc.input, tc.max); got != tc.want {
			t.Errorf("sanitizeText(%q, %d) = %q, want %q", tc.input, tc.max, got, tc.want)
		}
	}
}

func TestBoolInt(t *testing.T) {
	if boolInt(true) != 1 || boolInt(false) != 0 {
		t.Fatal("boolInt must map true to 1 and false to 0")
	}
}

func TestRandomSecret(t *testing.T) {
	first, err := randomSecret()
	if err != nil {
		t.Fatalf("randomSecret() error: %v", err)
	}
	second, err := randomSecret()
	if err != nil {
		t.Fatalf("randomSecret() error: %v", err)
	}
	raw, err := hex.DecodeString(first)
	if err != nil || len(raw) != 32 {
		t.Fatalf("randomSecret() = %q (decoded %d bytes, err %v), want 32 random bytes", first, len(raw), err)
	}
	if first == second {
		t.Fatal("randomSecret must not repeat")
	}
}

func TestSortIntIDsByRecency(t *testing.T) {
	modified := func(s string) *time.Time {
		at, _ := time.Parse(time.RFC3339, s)
		return &at
	}
	records := map[string]IntelRecord{
		"A": {CVEID: "A", ModifiedAt: modified("2024-01-01T00:00:00Z")},
		"B": {CVEID: "B", ModifiedAt: modified("2024-01-03T00:00:00Z")},
		"C": {CVEID: "C"},
		"D": {CVEID: "D", PublishedAt: modified("2024-01-02T00:00:00Z")},
	}
	ids := []string{"A", "B", "C", "D"}
	sortIntIDsByRecency(ids, records)
	want := "B,D,A,C"
	if strings.Join(ids, ",") != want {
		t.Fatalf("sortIntIDsByRecency() = %v, want %s", ids, want)
	}

	tied := []string{"B", "A"}
	same := modified("2024-01-01T00:00:00Z")
	sortIntIDsByRecency(tied, map[string]IntelRecord{"A": {ModifiedAt: same}, "B": {ModifiedAt: same}})
	if strings.Join(tied, ",") != "A,B" {
		t.Fatalf("equal timestamps must sort by ID, got %v", tied)
	}
}

func TestParseIntHelper(t *testing.T) {
	if got := parseInt(" 42 ", -1); got != 42 {
		t.Fatalf("parseInt(42) = %d", got)
	}
	if got := parseInt("x", -1); got != -1 {
		t.Fatalf("parseInt(x) = %d, want -1", got)
	}
}

func TestServiceConfigDefaults(t *testing.T) {
	var nilService *Service
	cfg := nilService.Config()
	if cfg.MaxActionsPerRun != 4 || cfg.MaxTargetsPerCVE != 10 || cfg.RequestTimeoutSeconds != 15 ||
		cfg.AttributionHeader != "X-CSAI-Validation" || cfg.AttributionPrefix != "CyberStrikeAI-Validation" {
		t.Fatalf("unexpected nil-service defaults: %+v", cfg)
	}
	empty := &Service{}
	if got := empty.Config(); got.MaxActionsPerRun != 4 {
		t.Fatalf("empty service config = %+v", got)
	}
	if got := empty.now(); got.Location() != time.UTC || time.Since(got) > time.Minute {
		t.Fatalf("empty service now() = %v", got)
	}
	empty.SetConfig(config.CVEValidationConfig{MaxActionsPerRun: 2})
	if got := empty.Config(); got.MaxActionsPerRun != 2 {
		t.Fatalf("SetConfig did not apply: %+v", got)
	}
	if svc := NewService(nil, nil); svc.Logger == nil {
		t.Fatal("NewService must default the logger")
	}
	at := time.Date(2024, 5, 1, 12, 0, 0, 0, time.FixedZone("X", 3600))
	fixed := &Service{Now: func() time.Time { return at }}
	if got := fixed.now(); !got.Equal(at) || got.Location() != time.UTC {
		t.Fatalf("now() = %v, want %v in UTC", got, at)
	}
}

func TestUpsertIntelMergesAndLists(t *testing.T) {
	svc := newTestService(t)
	published := time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC)
	modified := time.Date(2024, 2, 3, 0, 0, 0, 0, time.UTC)
	stored, err := svc.upsertIntel(IntelRecord{
		CVEID: "cve-2024-0001", Title: "Apache RCE", Description: "Apache HTTP Server remote code execution",
		CVSSScore: 9.8, CVSSVector: "AV:N", Severity: SeverityCritical, KEV: true, EPSSScore: 0.6,
		CWEIDs: []string{"CWE-79", "CWE-79"}, AffectedProducts: []AffectedProduct{{Vendor: "apache", Product: "http server"}},
		References: []IntelReference{{URL: "https://www.exploit-db.com/exploits/1"}}, Sources: []string{"nvd"},
		PublishedAt: &published, ModifiedAt: &modified,
	})
	if err != nil {
		t.Fatalf("upsertIntel() error: %v", err)
	}
	if stored.CVEID != "CVE-2024-0001" {
		t.Fatalf("CVE ID not normalized: %q", stored.CVEID)
	}
	if stored.ExploitationStatus != ExploitationActive || stored.PriorityTier != TierCritical {
		t.Fatalf("priority not computed: %+v", stored)
	}
	if stored.MatchStatus != MatchStatusUnmatched || stored.LastSyncedAt.IsZero() {
		t.Fatalf("store defaults missing: %+v", stored)
	}
	if len(stored.CWEIDs) != 1 || stored.CWEIDs[0] != "CWE-79" {
		t.Fatalf("CWE IDs not deduplicated: %v", stored.CWEIDs)
	}

	second, err := svc.upsertIntel(IntelRecord{
		CVEID: "CVE-2024-0001", CVSSScore: 5.0, Sources: []string{"cve_org"}, CWEIDs: []string{"CWE-89"},
	})
	if err != nil {
		t.Fatalf("upsertIntel(second) error: %v", err)
	}
	if second.CVSSScore != 9.8 {
		t.Fatalf("lower CVSS must not downgrade stored score: %v", second.CVSSScore)
	}
	if !second.KEV {
		t.Fatal("KEV evidence must be preserved")
	}
	if strings.Join(second.Sources, ",") != "cve_org,nvd" {
		t.Fatalf("sources = %v, want [cve_org nvd]", second.Sources)
	}
	if len(second.CWEIDs) != 2 {
		t.Fatalf("CWE IDs = %v, want two merged entries", second.CWEIDs)
	}

	if _, err := svc.upsertIntel(IntelRecord{CVEID: "not-a-cve"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("upsertIntel(invalid) error = %v, want ErrInvalid", err)
	}
	if _, err := svc.GetIntel("not-a-cve"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("GetIntel(invalid) error = %v, want ErrInvalid", err)
	}
	if _, err := svc.GetIntel("CVE-2024-9999"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetIntel(missing) error = %v, want ErrNotFound", err)
	}

	if _, err := svc.upsertIntel(IntelRecord{CVEID: "CVE-2023-0002", Title: "Low risk", CVSSScore: 2.0, Sources: []string{"nvd"}}); err != nil {
		t.Fatalf("upsertIntel(low) error: %v", err)
	}
	page, err := svc.ListIntel(IntelFilter{Limit: 1})
	if err != nil {
		t.Fatalf("ListIntel() error: %v", err)
	}
	if page.Total != 2 || len(page.Items) != 1 || !page.HasMore || page.Limit != 1 {
		t.Fatalf("unexpected intel page: %+v", page)
	}
	filtered, err := svc.ListIntel(IntelFilter{Query: "apache", MatchStatus: MatchStatusUnmatched, Severity: SeverityCritical, Exploitation: ExploitationActive})
	if err != nil {
		t.Fatalf("ListIntel(filter) error: %v", err)
	}
	if filtered.Total != 1 || filtered.Items[0].CVEID != "CVE-2024-0001" {
		t.Fatalf("unexpected filtered page: %+v", filtered)
	}
}

func TestMatchIntelCreatesValidationForMatchedAssetOnly(t *testing.T) {
	svc := newTestService(t)
	fixedClock(svc, time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC))
	insertAsset(t, svc, matchAsset{
		ID: "asset-1", ProjectID: "project-1", Host: "example.com", Protocol: "https",
		Title: "Apache HTTP Server 2.4.49", Criticality: "high", Status: "active", Tags: []string{"web"},
	})
	insertAsset(t, svc, matchAsset{
		ID: "asset-inactive", Host: "example.com", Protocol: "https",
		Title: "Apache HTTP Server 2.4.49", Status: "inactive",
	})
	record, err := svc.upsertIntel(IntelRecord{
		CVEID: "CVE-2024-0001", Title: "Apache RCE", CVSSScore: 9.8, KEV: true, EPSSScore: 0.7,
		AffectedProducts: []AffectedProduct{{Vendor: "apache", Product: "http server", Versions: []string{"2.4.49"}}},
	})
	if err != nil {
		t.Fatalf("upsertIntel() error: %v", err)
	}

	outcome, err := svc.MatchIntel(context.Background(), record.CVEID)
	if err != nil {
		t.Fatalf("MatchIntel() error: %v", err)
	}
	if outcome.MatchedCount != 1 || outcome.CreatedAwaiting != 1 || outcome.CreatedQueued != 0 {
		t.Fatalf("unexpected match outcome: %+v", outcome)
	}
	intel, err := svc.GetIntel(record.CVEID)
	if err != nil || intel.MatchStatus != MatchStatusMatched || intel.MatchCount != 1 {
		t.Fatalf("intel after match = (%+v, %v)", intel, err)
	}
	matches, err := svc.ListAssetMatches(record.CVEID)
	if err != nil || len(matches) != 1 || matches[0].AssetID != "asset-1" {
		t.Fatalf("asset matches = (%+v, %v)", matches, err)
	}
	if matches[0].Confidence < 0.9 || matches[0].Evidence["reason"] != "vendor_and_product_token_match" {
		t.Fatalf("unexpected asset match evidence: %+v", matches[0])
	}

	page, err := svc.ListValidations(ValidationFilter{CVEID: record.CVEID})
	if err != nil || page.Total != 1 {
		t.Fatalf("validations = (%+v, %v)", page, err)
	}
	request := page.Items[0]
	if request.Status != RequestStatusAwaitingApproval || request.Mode != RequestModeBaseline ||
		request.TargetURL != "https://example.com/" || request.AllowedHost != "example.com" || request.AllowedPort != 443 {
		t.Fatalf("unexpected validation request: %+v", request)
	}
	if !strings.HasPrefix(request.AttributionMarker, "CyberStrikeAI-Validation-") {
		t.Fatalf("attribution marker = %q", request.AttributionMarker)
	}
	if strings.Join(request.AllowedMethods, ",") != "GET" || len(request.Plan) != 1 || request.Plan[0].Method != "GET" {
		t.Fatalf("unexpected plan/methods: %+v %+v", request.AllowedMethods, request.Plan)
	}

	again, err := svc.MatchIntel(context.Background(), record.CVEID)
	if err != nil {
		t.Fatalf("MatchIntel(again) error: %v", err)
	}
	if again.CreatedAwaiting != 0 || again.CreatedQueued != 0 {
		t.Fatalf("duplicate validation created: %+v", again)
	}

	cfg := svc.Config()
	cfg.AutoQueueEnabled = true
	cfg.AutoQueueMaxTier = 4
	svc.SetConfig(cfg)
	if _, err := svc.upsertIntel(IntelRecord{CVEID: "CVE-2024-0002", CVSSScore: 9.9, KEV: true,
		AffectedProducts: []AffectedProduct{{Vendor: "apache", Product: "http server"}}}); err != nil {
		t.Fatalf("upsertIntel(second) error: %v", err)
	}
	queued, err := svc.MatchIntel(context.Background(), "CVE-2024-0002")
	if err != nil || queued.CreatedQueued != 1 || queued.CreatedAwaiting != 0 {
		t.Fatalf("auto queue outcome = (%+v, %v)", queued, err)
	}
	queuedPage, err := svc.ListValidations(ValidationFilter{CVEID: "CVE-2024-0002"})
	if err != nil || len(queuedPage.Items) != 1 || queuedPage.Items[0].Status != RequestStatusQueued ||
		queuedPage.Items[0].ApprovedBy != "system:auto-queue" || queuedPage.Items[0].ApprovedAt == nil {
		t.Fatalf("queued validation = (%+v, %v)", queuedPage, err)
	}
}

func TestCreateValidationRequestLifecycle(t *testing.T) {
	svc := newTestService(t)
	fixedClock(svc, time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC))
	cfg := svc.Config()
	record := IntelRecord{CVEID: "CVE-2024-0001", PriorityTier: TierHigh, PriorityScore: 70}
	asset := matchAsset{ID: "asset-1", ProjectID: "project-1", Host: "example.com", Protocol: "https"}

	invalid := []struct {
		name   string
		input  CreateValidationInput
		status string
		asset  matchAsset
	}{
		{"bad status", CreateValidationInput{}, RequestStatusCompleted, asset},
		{"bad mode", CreateValidationInput{Mode: "aggressive"}, RequestStatusAwaitingApproval, asset},
		{"retest without source", CreateValidationInput{Mode: RequestModeRetest}, RequestStatusAwaitingApproval, asset},
		{"invalid plan", CreateValidationInput{Plan: []ValidationPlanAction{{Method: "POST"}}}, RequestStatusAwaitingApproval, asset},
		{"asset without host", CreateValidationInput{}, RequestStatusAwaitingApproval, matchAsset{ID: "asset-2"}},
	}
	for _, tc := range invalid {
		if _, _, err := svc.createValidationRequest(record, tc.asset, cfg, tc.input, "manual", tc.status, "", ""); err == nil {
			t.Fatalf("%s: createValidationRequest must fail", tc.name)
		}
	}

	created, isNew, err := svc.createValidationRequest(record, asset, cfg, CreateValidationInput{Mode: RequestModeBaseline}, "manual", RequestStatusAwaitingApproval, "", "")
	if err != nil || !isNew {
		t.Fatalf("createValidationRequest() = (%+v, %v, %v)", created, isNew, err)
	}
	if created.Status != RequestStatusAwaitingApproval || created.Verdict != VerdictPending || !created.BaselineIsolated {
		t.Fatalf("unexpected created request: %+v", created)
	}
	if created.Safety["allowed_host"] != "example.com" || intMapValue(created.Safety, "allowed_port", 0) != 443 ||
		created.Safety["allowed_scheme"] != "https" || created.Safety["baseline_isolated"] != true {
		t.Fatalf("unexpected safety map: %+v", created.Safety)
	}
	if created.AttributionHeaders["X-CSAI-Validation"] != created.AttributionMarker {
		t.Fatalf("attribution headers = %+v", created.AttributionHeaders)
	}

	approved, err := svc.ApproveValidation(created.ID, "alice")
	if err != nil {
		t.Fatalf("ApproveValidation() error: %v", err)
	}
	if approved.Status != RequestStatusQueued || approved.ApprovedBy != "alice" || approved.ApprovedAt == nil {
		t.Fatalf("unexpected approved request: %+v", approved)
	}
	if _, err := svc.ApproveValidation(created.ID, "alice"); !errors.Is(err, ErrConflict) {
		t.Fatalf("second approve error = %v, want ErrConflict", err)
	}
	if _, err := svc.RejectValidation(created.ID, "bob", "no"); !errors.Is(err, ErrConflict) {
		t.Fatalf("reject after approve error = %v, want ErrConflict", err)
	}
	cancelled, err := svc.CancelValidation(created.ID, "bob")
	if err != nil {
		t.Fatalf("CancelValidation() error: %v", err)
	}
	if cancelled.Status != RequestStatusCancelled || !strings.Contains(cancelled.LastError, "Cancelled by bob") {
		t.Fatalf("unexpected cancelled request: %+v", cancelled)
	}
	if _, err := svc.CancelValidation(created.ID, "bob"); !errors.Is(err, ErrConflict) {
		t.Fatalf("second cancel error = %v, want ErrConflict", err)
	}
	if _, err := svc.GetValidation("cval:missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetValidation(missing) error = %v, want ErrNotFound", err)
	}

	queued, _, err := svc.createValidationRequest(record, asset, cfg, CreateValidationInput{Mode: RequestModeValidation, Plan: []ValidationPlanAction{{Method: "HEAD", Path: "/health"}}},
		"manual", RequestStatusQueued, "system", "")
	if err != nil {
		t.Fatalf("createValidationRequest(queued) error: %v", err)
	}
	if queued.ApprovedBy != "system" || queued.ApprovedAt == nil || queued.Mode != RequestModeValidation {
		t.Fatalf("unexpected queued request: %+v", queued)
	}
	if strings.Join(queued.AllowedMethods, ",") != "HEAD" || queued.Plan[0].Path != "/health" {
		t.Fatalf("plan not persisted: %+v", queued)
	}
}

func TestCreateManualValidation(t *testing.T) {
	svc := newTestService(t)
	insertAsset(t, svc, matchAsset{ID: "asset-1", Host: "example.com", Protocol: "https", Title: "Apache HTTP Server", Status: "active"})
	if _, err := svc.upsertIntel(IntelRecord{CVEID: "CVE-2024-0001", CVSSScore: 5.0,
		AffectedProducts: []AffectedProduct{{Vendor: "apache", Product: "http server"}}}); err != nil {
		t.Fatalf("upsertIntel: %v", err)
	}
	if _, err := svc.MatchIntel(context.Background(), "CVE-2024-0001"); err != nil {
		t.Fatalf("MatchIntel: %v", err)
	}

	if _, err := svc.CreateManualValidation(CreateValidationInput{CVEID: "bad", AssetID: "asset-1"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid CVE error = %v, want ErrInvalid", err)
	}
	if _, err := svc.CreateManualValidation(CreateValidationInput{CVEID: "CVE-2024-0001"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("missing asset error = %v, want ErrInvalid", err)
	}
	if _, err := svc.CreateManualValidation(CreateValidationInput{CVEID: "CVE-2024-0001", AssetID: "asset-missing"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unmatched asset error = %v, want ErrInvalid", err)
	}
	created, err := svc.CreateManualValidation(CreateValidationInput{
		CVEID: "cve-2024-0001", AssetID: "asset-1", Mode: RequestModeValidation,
		Plan: []ValidationPlanAction{{Method: "GET", Path: "/health"}}, OwnerUserID: "user-1",
	})
	if err != nil {
		t.Fatalf("CreateManualValidation() error: %v", err)
	}
	if created.RequestSource != "manual" || created.OwnerUserID != "user-1" || created.Mode != RequestModeValidation {
		t.Fatalf("unexpected manual validation: %+v", created)
	}
	svc.SetConfig(config.CVEValidationConfig{})
	if _, err := svc.CreateManualValidation(CreateValidationInput{CVEID: "CVE-2024-0001", AssetID: "asset-1"}); !errors.Is(err, ErrDisabled) {
		t.Fatalf("disabled error = %v, want ErrDisabled", err)
	}
}

func TestCorrelateValidationVerdictsAndGaps(t *testing.T) {
	svc := newTestService(t)
	now := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	fixedClock(svc, now)
	cfg := svc.Config()
	source, err := svc.CreateDetectionSource("tester", DetectionSourceInput{
		Name: "SIEM", Kind: "siem", Coverage: &DetectionCoverage{Mode: "all"},
	})
	if err != nil {
		t.Fatalf("CreateDetectionSource() error: %v", err)
	}
	record := IntelRecord{CVEID: "CVE-2024-0001", PriorityTier: TierHigh, PriorityScore: 70}
	asset := matchAsset{ID: "asset-1", Host: "example.com", Protocol: "https"}

	prepare := func() ValidationRequest {
		t.Helper()
		request, _, err := svc.createValidationRequest(record, asset, cfg, CreateValidationInput{}, "auto", RequestStatusAwaitingApproval, "", "")
		if err != nil {
			t.Fatalf("createValidationRequest() error: %v", err)
		}
		started := now.Add(-5 * time.Minute)
		finished := now.Add(-4 * time.Minute)
		due := now.Add(-time.Minute)
		if _, err := svc.DB.Exec(`UPDATE cve_validation_requests SET status=?, started_at=?, finished_at=?, measurement_due_at=? WHERE id=?`,
			RequestStatusAwaitingMeasurement, started, finished, due, request.ID); err != nil {
			t.Fatalf("prepare validation: %v", err)
		}
		loaded, err := svc.GetValidation(request.ID)
		if err != nil {
			t.Fatalf("GetValidation() error: %v", err)
		}
		return loaded
	}

	// Blocked: an event carrying the attribution marker from a covering source.
	blocked := prepare()
	if _, err := svc.IngestDetectionEvent(source.DetectionSource, DetectionEventInput{
		ExternalID: "blocked-1", Status: "fired", Disposition: "blocked",
		Observables: DetectionObservables{Marker: blocked.AttributionMarker},
		FiredAt:     now.Add(-3 * time.Minute),
	}, []byte(`{"event":"blocked"}`)); err != nil {
		t.Fatalf("IngestDetectionEvent() error: %v", err)
	}
	correlated, err := svc.CorrelateDue(t.Context())
	if err != nil || correlated != 1 {
		t.Fatalf("CorrelateDue(blocked) = (%v, %v)", correlated, err)
	}
	measured, err := svc.GetValidation(blocked.ID)
	if err != nil {
		t.Fatalf("GetValidation() error: %v", err)
	}
	if measured.Status != RequestStatusCompleted || measured.Verdict != VerdictBlocked || measured.Disposition != DispositionBlocked {
		t.Fatalf("unexpected blocked verdict: %+v", measured)
	}
	if measured.DetectionLatencyMS == nil || *measured.DetectionLatencyMS != int64((2*time.Minute).Milliseconds()) {
		t.Fatalf("detection latency = %v, want 120000", measured.DetectionLatencyMS)
	}
	if countGaps(t, svc, blocked.ID) != 0 {
		t.Fatal("blocked validation must not create a control gap")
	}
	if done, err := svc.correlateValidation(blocked.ID); err != nil || done {
		t.Fatalf("correlateValidation must be idempotent for completed requests: (%v, %v)", done, err)
	}

	// Missed: covering source but no matching event.
	missed := prepare()
	done, err := svc.correlateValidation(missed.ID)
	if err != nil || !done {
		t.Fatalf("correlateValidation(missed) = (%v, %v)", done, err)
	}
	missedLoaded, _ := svc.GetValidation(missed.ID)
	if missedLoaded.Verdict != VerdictMissed {
		t.Fatalf("verdict = %q, want missed", missedLoaded.Verdict)
	}
	if kind := gapKind(t, svc, missed.ID); kind != GapKindDetection {
		t.Fatalf("gap kind = %q, want %q", kind, GapKindDetection)
	}

	// Not monitored: the only source no longer covers the asset.
	if _, err := svc.UpdateDetectionSource(source.ID, DetectionSourceInput{
		Coverage: &DetectionCoverage{Mode: "assets", AssetIDs: []string{"other-asset"}},
	}); err != nil {
		t.Fatalf("UpdateDetectionSource() error: %v", err)
	}
	unmonitored := prepare()
	if done, err := svc.correlateValidation(unmonitored.ID); err != nil || !done {
		t.Fatalf("correlateValidation(not monitored) = (%v, %v)", done, err)
	}
	unmonitoredLoaded, _ := svc.GetValidation(unmonitored.ID)
	if unmonitoredLoaded.Verdict != VerdictNotMonitored {
		t.Fatalf("verdict = %q, want not_monitored", unmonitoredLoaded.Verdict)
	}
	if kind := gapKind(t, svc, unmonitored.ID); kind != GapKindVisibility {
		t.Fatalf("gap kind = %q, want %q", kind, GapKindVisibility)
	}

	// Retest: a passing retest closes the originating gap.
	if _, err := svc.UpdateDetectionSource(source.ID, DetectionSourceInput{
		Coverage: &DetectionCoverage{Mode: "all"},
	}); err != nil {
		t.Fatalf("UpdateDetectionSource() error: %v", err)
	}
	original, _, err := svc.createValidationRequest(record, asset, cfg, CreateValidationInput{}, "auto", RequestStatusAwaitingApproval, "", "")
	if err != nil {
		t.Fatalf("createValidationRequest(original) error: %v", err)
	}
	retest, _, err := svc.createValidationRequest(record, asset, cfg, CreateValidationInput{Mode: RequestModeRetest}, "auto", RequestStatusQueued, "system", original.ID)
	if err != nil {
		t.Fatalf("createValidationRequest(retest) error: %v", err)
	}
	started := now.Add(-5 * time.Minute)
	finished := now.Add(-4 * time.Minute)
	due := now.Add(-time.Minute)
	if _, err := svc.DB.Exec(`UPDATE cve_validation_requests SET status=?, started_at=?, finished_at=?, measurement_due_at=? WHERE id=?`,
		RequestStatusAwaitingMeasurement, started, finished, due, retest.ID); err != nil {
		t.Fatalf("prepare retest: %v", err)
	}
	retestLoaded, err := svc.GetValidation(retest.ID)
	if err != nil {
		t.Fatalf("GetValidation(retest) error: %v", err)
	}
	if _, err := svc.DB.Exec(`INSERT INTO cve_validation_gaps
		(id,validation_id,cve_id,asset_id,kind,title,detail,recommendation,severity,status,retest_validation_id,created_by,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		"cgap:retest", original.ID, record.CVEID, asset.ID, GapKindDetection, "Detection gap", "", "", SeverityHigh,
		GapStatusRetestRequested, retest.ID, "system", now, now); err != nil {
		t.Fatalf("insert gap: %v", err)
	}
	if _, err := svc.IngestDetectionEvent(source.DetectionSource, DetectionEventInput{
		ExternalID: "retest-1", Status: "fired", Disposition: "detected",
		Observables: DetectionObservables{Marker: retestLoaded.AttributionMarker},
		FiredAt:     now.Add(-3 * time.Minute),
	}, []byte(`{"event":"retest"}`)); err != nil {
		t.Fatalf("IngestDetectionEvent(retest) error: %v", err)
	}
	if done, err := svc.correlateValidation(retest.ID); err != nil || !done {
		t.Fatalf("correlateValidation(retest) = (%v, %v)", done, err)
	}
	var retestStatus string
	if err := svc.DB.QueryRow(`SELECT status FROM cve_validation_gaps WHERE id='cgap:retest'`).Scan(&retestStatus); err != nil {
		t.Fatalf("read retest gap: %v", err)
	}
	if retestStatus != GapStatusRetestPassed {
		t.Fatalf("retest gap status = %q, want %q", retestStatus, GapStatusRetestPassed)
	}
}

func countGaps(t *testing.T, svc *Service, validationID string) int {
	t.Helper()
	var count int
	if err := svc.DB.QueryRow(`SELECT COUNT(*) FROM cve_validation_gaps WHERE validation_id=?`, validationID).Scan(&count); err != nil {
		t.Fatalf("count gaps: %v", err)
	}
	return count
}

func gapKind(t *testing.T, svc *Service, validationID string) string {
	t.Helper()
	var kind string
	if err := svc.DB.QueryRow(`SELECT kind FROM cve_validation_gaps WHERE validation_id=?`, validationID).Scan(&kind); err != nil {
		t.Fatalf("read gap kind: %v", err)
	}
	return kind
}

func TestEnsureSchemaMakesActionsImmutable(t *testing.T) {
	svc := newTestService(t)
	now := time.Now().UTC()
	if _, err := svc.DB.Exec(`INSERT INTO cve_validation_actions (id,validation_id,sequence,target_url,method,started_at)
		VALUES ('cact:1','cval:1',1,'https://example.com/','GET',?)`, now); err != nil {
		t.Fatalf("insert action: %v", err)
	}
	if _, err := svc.DB.Exec(`UPDATE cve_validation_actions SET http_status=500 WHERE id='cact:1'`); err == nil ||
		!strings.Contains(err.Error(), "immutable") {
		t.Fatalf("update error = %v, want immutability violation", err)
	}
	if _, err := svc.DB.Exec(`DELETE FROM cve_validation_actions WHERE id='cact:1'`); err == nil ||
		!strings.Contains(err.Error(), "immutable") {
		t.Fatalf("delete error = %v, want immutability violation", err)
	}
	if _, err := svc.DB.Exec(`INSERT INTO cve_validation_actions (id,validation_id,sequence,target_url,method,started_at)
		VALUES ('cact:2','cval:1',1,'https://example.com/','GET',?)`, now); err == nil {
		t.Fatal("duplicate validation sequence must be rejected")
	}
	if err := svc.EnsureSchema(); err != nil {
		t.Fatalf("EnsureSchema must be idempotent: %v", err)
	}
}

func TestPurgeExpiredKeepsCorrelatedEvents(t *testing.T) {
	svc := newTestService(t)
	now := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	fixedClock(svc, now)
	cfg := svc.Config()
	cfg.RetentionDays = 1
	svc.SetConfig(cfg)

	old := now.Add(-48 * time.Hour)
	recent := now.Add(-time.Hour)
	for _, run := range []struct {
		id        string
		startedAt time.Time
	}{{"csync:old", old}, {"csync:recent", recent}} {
		if _, err := svc.DB.Exec(`INSERT INTO cve_validation_sync_runs (id,started_at,status,source_counts_json,errors_json)
			VALUES (?,?,'completed','{}','[]')`, run.id, run.startedAt); err != nil {
			t.Fatalf("insert sync run: %v", err)
		}
	}
	insertEvent := func(id string, firedAt time.Time) {
		t.Helper()
		if _, err := svc.DB.Exec(`INSERT INTO cve_detection_events (id,source_id,dedupe_key,status,fired_at,received_at)
			VALUES (?,?,?,'fired',?,?)`, id, "dsrc:1", id, firedAt, firedAt); err != nil {
			t.Fatalf("insert event %s: %v", id, err)
		}
	}
	insertEvent("cevt:old", old)
	insertEvent("cevt:correlated", old)
	insertEvent("cevt:recent", recent)
	if _, err := svc.DB.Exec(`INSERT INTO cve_validation_correlations (id,validation_id,event_id,source_id,matched_at)
		VALUES ('ccor:1','cval:1','cevt:correlated','dsrc:1',?)`, old); err != nil {
		t.Fatalf("insert correlation: %v", err)
	}

	purged, err := svc.PurgeExpired()
	if err != nil {
		t.Fatalf("PurgeExpired() error: %v", err)
	}
	if purged != 2 {
		t.Fatalf("PurgeExpired() = %d, want 2 (one old sync run and one uncorrelated event)", purged)
	}
	var runs, events int
	_ = svc.DB.QueryRow(`SELECT COUNT(*) FROM cve_validation_sync_runs`).Scan(&runs)
	_ = svc.DB.QueryRow(`SELECT COUNT(*) FROM cve_detection_events`).Scan(&events)
	if runs != 1 || events != 2 {
		t.Fatalf("after purge: runs=%d events=%d, want 1 and 2", runs, events)
	}
	var exists int
	_ = svc.DB.QueryRow(`SELECT COUNT(*) FROM cve_detection_events WHERE id='cevt:correlated'`).Scan(&exists)
	if exists != 1 {
		t.Fatal("correlated event must be retained")
	}
}

func TestOverviewAndBuildReport(t *testing.T) {
	svc := newTestService(t)
	now := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	fixedClock(svc, now)
	insertAsset(t, svc, matchAsset{ID: "asset-1", Host: "example.com", Protocol: "https", Title: "Apache HTTP Server", Status: "active"})
	if _, err := svc.upsertIntel(IntelRecord{CVEID: "CVE-2024-0001", Title: "Apache RCE", CVSSScore: 9.8, KEV: true,
		AffectedProducts: []AffectedProduct{{Vendor: "apache", Product: "http server"}}}); err != nil {
		t.Fatalf("upsertIntel: %v", err)
	}
	if _, err := svc.MatchIntel(context.Background(), "CVE-2024-0001"); err != nil {
		t.Fatalf("MatchIntel: %v", err)
	}
	source, err := svc.CreateDetectionSource("tester", DetectionSourceInput{Name: "SIEM", Kind: "siem"})
	if err != nil {
		t.Fatalf("CreateDetectionSource: %v", err)
	}
	if _, err := svc.IngestDetectionEvent(source.DetectionSource, DetectionEventInput{
		ExternalID: "e1", Status: "fired", Disposition: "detected", FiredAt: now.Add(-time.Minute),
	}, []byte(`{"e":1}`)); err != nil {
		t.Fatalf("IngestDetectionEvent: %v", err)
	}

	overview, err := svc.Overview()
	if err != nil {
		t.Fatalf("Overview() error: %v", err)
	}
	if !overview.Enabled || overview.Counts["intel_total"] != 1 || overview.Counts["intel_matched"] != 1 ||
		overview.IntelByTier[TierCritical] != 1 || overview.Sources != 1 || overview.EnabledSources != 1 || overview.Events != 1 {
		t.Fatalf("unexpected overview: %+v", overview)
	}
	if overview.ValidationsByStatus[RequestStatusAwaitingApproval] != 1 {
		t.Fatalf("validation counts = %v", overview.ValidationsByStatus)
	}
	if overview.Policy.AttributionHeader != "X-CSAI-Validation" || overview.Policy.CanonicalSources["nvd"] == "" {
		t.Fatalf("unexpected policy view: %+v", overview.Policy)
	}

	report, err := svc.BuildReport()
	if err != nil {
		t.Fatalf("BuildReport() error: %v", err)
	}
	if report.Summary.IntelTotal != 1 || report.Summary.MatchedIntel != 1 || report.Summary.KevExposure != 1 {
		t.Fatalf("unexpected report summary: %+v", report.Summary)
	}
	if len(report.Exposure) != 1 || report.Exposure[0].MatchedAssets != 1 || report.Exposure[0].ValidationCount != 1 {
		t.Fatalf("unexpected exposure rows: %+v", report.Exposure)
	}
	if len(report.Validations) != 1 || report.Validations[0].AssetLabel != "example.com" {
		t.Fatalf("unexpected validation rows: %+v", report.Validations)
	}
	if len(report.Sources) != 1 || report.Sources[0].Events != 1 {
		t.Fatalf("unexpected source rows: %+v", report.Sources)
	}
	markdown := BuildMarkdownReport(report)
	if !strings.Contains(markdown, "CVE-2024-0001") || !strings.Contains(markdown, "example.com") {
		t.Fatalf("markdown report is missing data:\n%s", markdown)
	}
}

func TestUpdateGapLifecycle(t *testing.T) {
	svc := newTestService(t)
	now := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	fixedClock(svc, now)
	if _, err := svc.DB.Exec(`INSERT INTO cve_validation_gaps
		(id,validation_id,cve_id,asset_id,kind,title,severity,status,created_by,created_at,updated_at)
		VALUES ('cgap:1','cval:1','CVE-2024-0001','asset-1','detection_gap','Detection gap','high','open','system',?,?)`, now, now); err != nil {
		t.Fatalf("insert gap: %v", err)
	}
	gap, err := svc.GetGap("cgap:1")
	if err != nil || gap.Status != GapStatusOpen {
		t.Fatalf("GetGap() = (%+v, %v)", gap, err)
	}
	if _, err := svc.GetGap("cgap:missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetGap(missing) error = %v, want ErrNotFound", err)
	}
	updated, err := svc.UpdateGap("cgap:1", GapUpdateInput{Status: " IN_PROGRESS ", ResolutionNote: "working"})
	if err != nil || updated.Status != GapStatusInProgress || updated.ResolutionNote != "working" {
		t.Fatalf("UpdateGap() = (%+v, %v)", updated, err)
	}
	noteOnly, err := svc.UpdateGap("cgap:1", GapUpdateInput{ResolutionNote: "still working"})
	if err != nil || noteOnly.Status != GapStatusInProgress || noteOnly.ResolutionNote != "still working" {
		t.Fatalf("UpdateGap(note only) = (%+v, %v)", noteOnly, err)
	}
	if _, err := svc.UpdateGap("cgap:1", GapUpdateInput{Status: "done"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("UpdateGap(invalid status) error = %v, want ErrInvalid", err)
	}
	if _, err := svc.UpdateGap("cgap:missing", GapUpdateInput{Status: GapStatusTuned}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("UpdateGap(missing) error = %v, want ErrNotFound", err)
	}
	page, err := svc.ListGaps(GapFilter{Status: GapStatusInProgress, CVEID: "cve-2024-0001"})
	if err != nil || page.Total != 1 {
		t.Fatalf("ListGaps() = (%+v, %v)", page, err)
	}
	svc.SetConfig(config.CVEValidationConfig{})
	if _, err := svc.UpdateGap("cgap:1", GapUpdateInput{Status: GapStatusTuned}); !errors.Is(err, ErrDisabled) {
		t.Fatalf("UpdateGap(disabled) error = %v, want ErrDisabled", err)
	}
}

func TestProcessDueSkipsRequestsOutsideWindow(t *testing.T) {
	svc := newTestService(t)
	fixedClock(svc, time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC))
	empty, err := svc.ProcessDue(t.Context())
	if err != nil || empty.Executed != 0 || empty.Failed != 0 || empty.Correlated != 0 {
		t.Fatalf("ProcessDue(empty) = (%+v, %v)", empty, err)
	}
	cfg := svc.Config()
	request, _, err := svc.createValidationRequest(
		IntelRecord{CVEID: "CVE-2024-0001", PriorityTier: TierHigh},
		matchAsset{ID: "asset-1", Host: "example.com", Protocol: "https"},
		cfg, CreateValidationInput{}, "auto", RequestStatusQueued, "system", "",
	)
	if err != nil {
		t.Fatalf("createValidationRequest() error: %v", err)
	}
	if _, err := svc.DB.Exec(`UPDATE cve_validation_requests SET window_start_hour_utc=1, window_end_hour_utc=2 WHERE id=?`, request.ID); err != nil {
		t.Fatalf("narrow window: %v", err)
	}
	result, err := svc.ProcessDue(t.Context())
	if err != nil || result.Executed != 0 || result.Failed != 0 {
		t.Fatalf("ProcessDue(outside window) = (%+v, %v)", result, err)
	}
	reloaded, err := svc.GetValidation(request.ID)
	if err != nil || reloaded.Status != RequestStatusQueued {
		t.Fatalf("request after skipped run = (%+v, %v)", reloaded, err)
	}
}
