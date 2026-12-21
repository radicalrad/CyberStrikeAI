package cvevalidation

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"
)

func signDetectionPayload(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestHashDetectionToken(t *testing.T) {
	first := hashDetectionToken("token-a")
	second := hashDetectionToken("token-a")
	if first != second {
		t.Fatal("hashDetectionToken must be deterministic")
	}
	if len(first) != 64 {
		t.Fatalf("hash length = %d, want 64", len(first))
	}
	if hashDetectionToken("token-b") == first {
		t.Fatal("different tokens must hash differently")
	}
}

func TestEncryptDecryptDetectionSecret(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	encoded, err := encryptDetectionSecret(key, "dsrc:1", "super-secret")
	if err != nil {
		t.Fatalf("encryptDetectionSecret() error: %v", err)
	}
	if encoded == "" || strings.Contains(encoded, "super-secret") {
		t.Fatalf("ciphertext must be non-empty and must not contain the plaintext: %q", encoded)
	}
	plain, err := decryptDetectionSecret(key, "dsrc:1", encoded)
	if err != nil || plain != "super-secret" {
		t.Fatalf("decryptDetectionSecret() = (%q, %v), want super-secret", plain, err)
	}
	if _, err := decryptDetectionSecret(key, "dsrc:2", encoded); err == nil {
		t.Fatal("decryption must fail for a different source ID (AAD mismatch)")
	}
	wrongKey := []byte("fedcba9876543210fedcba9876543210")
	if _, err := decryptDetectionSecret(wrongKey, "dsrc:1", encoded); err == nil {
		t.Fatal("decryption must fail with the wrong key")
	}
	if _, err := decryptDetectionSecret(key, "dsrc:1", "not-base64!"); err == nil {
		t.Fatal("decryption must fail for invalid base64")
	}
	short := base64.StdEncoding.EncodeToString([]byte("short"))
	if _, err := decryptDetectionSecret(key, "dsrc:1", short); err == nil {
		t.Fatal("decryption must fail for a short ciphertext")
	}
	if _, err := encryptDetectionSecret([]byte("bad-key"), "dsrc:1", "x"); err == nil {
		t.Fatal("encryption must fail for an invalid AES key size")
	}
}

func TestNormalizeDetectionSourceInput(t *testing.T) {
	created, err := normalizeDetectionSourceInput(DetectionSourceInput{Name: "  My SIEM  ", Kind: " SIEM "}, nil)
	if err != nil {
		t.Fatalf("normalizeDetectionSourceInput() error: %v", err)
	}
	if created.Name != "My SIEM" || created.Kind != DetectionKindSIEM || created.Adapter != SourceAdapterGeneric {
		t.Fatalf("unexpected normalized source: %+v", created)
	}
	if created.Coverage == nil || created.Coverage.Mode != "assets" || created.Mapping == nil {
		t.Fatalf("defaults missing: %+v", created)
	}

	invalid := []DetectionSourceInput{
		{Name: "x", Kind: "firewall"},
		{Name: "", Kind: DetectionKindSIEM},
		{Name: "x", Kind: DetectionKindSIEM, Adapter: "splunk"},
		{Name: "x", Kind: DetectionKindSIEM, Coverage: &DetectionCoverage{Mode: "bogus"}},
	}
	for _, input := range invalid {
		if _, err := normalizeDetectionSourceInput(input, nil); !errors.Is(err, ErrInvalid) {
			t.Errorf("normalizeDetectionSourceInput(%+v) error = %v, want ErrInvalid", input, err)
		}
	}

	truncated, err := normalizeDetectionSourceInput(DetectionSourceInput{Name: strings.Repeat("n", 130), Kind: DetectionKindSIEM}, nil)
	if err != nil {
		t.Fatalf("normalizeDetectionSourceInput(long name) error: %v", err)
	}
	if len([]rune(truncated.Name)) != 120 {
		t.Fatalf("long source name length = %d, want 120", len([]rune(truncated.Name)))
	}

	existing := DetectionSource{
		Name: "Existing", Kind: DetectionKindEDR, Adapter: SourceAdapterGeneric,
		Coverage: DetectionCoverage{Mode: "all"}, Mapping: map[string]any{"field": "value"},
	}
	patched, err := normalizeDetectionSourceInput(DetectionSourceInput{Name: "Renamed"}, &existing)
	if err != nil {
		t.Fatalf("normalizeDetectionSourceInput(patch) error: %v", err)
	}
	if patched.Name != "Renamed" || patched.Kind != DetectionKindEDR || patched.Coverage.Mode != "all" ||
		(*patched.Mapping)["field"] != "value" {
		t.Fatalf("patch must preserve unspecified fields: %+v", patched)
	}
	replaced, err := normalizeDetectionSourceInput(DetectionSourceInput{
		Kind: "waf", Coverage: &DetectionCoverage{Mode: "assets", AssetIDs: []string{" a ", "a"}},
	}, &existing)
	if err != nil {
		t.Fatalf("normalizeDetectionSourceInput(replace) error: %v", err)
	}
	if replaced.Kind != DetectionKindWAF || strings.Join(replaced.Coverage.AssetIDs, ",") != "a" {
		t.Fatalf("unexpected replaced source: %+v", replaced)
	}
}

func TestNormalizeDetectionEventInput(t *testing.T) {
	source := DetectionSource{ID: "dsrc:1", Kind: DetectionKindSIEM}

	valid, err := normalizeDetectionEventInput(source, DetectionEventInput{
		Status: " FIRED ", Disposition: " BLOCKED ",
		Rule:        DetectionRule{ID: strings.Repeat("r", 170), Name: strings.Repeat("n", 250)},
		Message:     strings.Repeat("m", 2100),
		Observables: DetectionObservables{Host: "ho\x00st", URL: " https://example.com "},
		FiredAt:     time.Now().UTC().Add(-time.Minute),
		ExternalID:  " ext-1 ",
	}, []byte("raw"))
	if err != nil {
		t.Fatalf("normalizeDetectionEventInput() error: %v", err)
	}
	if valid.Status != DetectionEventFired || valid.Disposition != DispositionBlocked || valid.ExternalID != "ext-1" {
		t.Fatalf("unexpected normalized event: %+v", valid)
	}
	if len([]rune(valid.Rule.ID)) != 160 || len([]rune(valid.Rule.Name)) != 240 || len([]rune(valid.Message)) != 2000 {
		t.Fatalf("field truncation failed: rule=%d name=%d message=%d",
			len([]rune(valid.Rule.ID)), len([]rune(valid.Rule.Name)), len([]rune(valid.Message)))
	}
	if valid.Observables.Host != "host" || valid.Observables.URL != "https://example.com" {
		t.Fatalf("observables not sanitized: %+v", valid.Observables)
	}

	defaults, err := normalizeDetectionEventInput(source, DetectionEventInput{Status: "fired"}, nil)
	if err != nil {
		t.Fatalf("normalizeDetectionEventInput(defaults) error: %v", err)
	}
	if defaults.Disposition != DispositionUnknown {
		t.Fatalf("default disposition = %q, want unknown", defaults.Disposition)
	}
	if defaults.FiredAt.IsZero() || time.Since(defaults.FiredAt) > time.Minute {
		t.Fatalf("zero fired_at must default to now, got %v", defaults.FiredAt)
	}

	invalid := []DetectionEventInput{
		{Status: ""},
		{Status: "opened"},
		{Status: "fired", Disposition: "dropped"},
		{Status: "fired", FiredAt: time.Now().UTC().Add(25 * time.Hour)},
		{Status: "fired", FiredAt: time.Date(1999, 12, 31, 23, 59, 0, 0, time.UTC)},
	}
	for _, input := range invalid {
		if _, err := normalizeDetectionEventInput(source, input, nil); !errors.Is(err, ErrInvalid) {
			t.Errorf("normalizeDetectionEventInput(%+v) error = %v, want ErrInvalid", input, err)
		}
	}

	resolved, err := normalizeDetectionEventInput(source, DetectionEventInput{
		Status: "resolved", FiredAt: time.Now().UTC().Add(time.Hour),
	}, nil)
	if err != nil || resolved.Status != DetectionEventResolved {
		t.Fatalf("resolved event = (%+v, %v)", resolved, err)
	}
}

func TestValidateDetectionEventSample(t *testing.T) {
	if err := ValidateDetectionEventSample(DetectionEventInput{Status: "fired", Disposition: "detected"}); err != nil {
		t.Fatalf("ValidateDetectionEventSample(valid) error: %v", err)
	}
	if err := ValidateDetectionEventSample(DetectionEventInput{Status: "bogus"}); err == nil {
		t.Fatal("ValidateDetectionEventSample must reject an invalid status")
	}
}

func TestDetectionSourcePersistenceAndSignature(t *testing.T) {
	svc := newTestService(t)

	if _, err := svc.CreateDetectionSource("tester", DetectionSourceInput{Name: "x", Kind: "firewall"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("CreateDetectionSource(invalid kind) error = %v, want ErrInvalid", err)
	}
	created, err := svc.CreateDetectionSource("tester", DetectionSourceInput{Name: "My SIEM", Kind: "siem"})
	if err != nil {
		t.Fatalf("CreateDetectionSource() error: %v", err)
	}
	if created.ID == "" || created.Token == "" || created.SigningSecret == "" {
		t.Fatalf("created source is missing credentials: %+v", created)
	}
	if created.WebhookPath != "/api/webhooks/cve-validation/"+created.ID {
		t.Fatalf("webhook path = %q", created.WebhookPath)
	}

	authenticated, err := svc.AuthenticateDetectionSourceToken(created.ID, created.Token)
	if err != nil || authenticated.ID != created.ID {
		t.Fatalf("AuthenticateDetectionSourceToken() = (%+v, %v)", authenticated, err)
	}
	if _, err := svc.AuthenticateDetectionSourceToken(created.ID, "wrong"); !errors.Is(err, ErrSourceAuth) {
		t.Fatalf("wrong token error = %v, want ErrSourceAuth", err)
	}
	if _, err := svc.AuthenticateDetectionSourceToken(created.ID, ""); !errors.Is(err, ErrSourceAuth) {
		t.Fatalf("empty token error = %v, want ErrSourceAuth", err)
	}
	if _, err := svc.AuthenticateDetectionSourceToken("dsrc:missing", created.Token); !errors.Is(err, ErrSourceAuth) {
		t.Fatalf("unknown source error = %v, want ErrSourceAuth", err)
	}

	body := []byte(`{"status":"fired","external_id":"ext-1"}`)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := signDetectionPayload(created.SigningSecret, timestamp, body)
	if err := svc.VerifyDetectionSignature(created.DetectionSource, signature, timestamp, body); err != nil {
		t.Fatalf("VerifyDetectionSignature() error: %v", err)
	}
	if err := svc.VerifyDetectionSignature(created.DetectionSource, "sha256="+signature, timestamp, body); err != nil {
		t.Fatalf("VerifyDetectionSignature(sha256= prefix) error: %v", err)
	}
	if err := svc.VerifyDetectionSignature(created.DetectionSource, signature, timestamp, []byte("tampered")); !errors.Is(err, ErrSourceAuth) {
		t.Fatalf("tampered body error = %v, want ErrSourceAuth", err)
	}
	if err := svc.VerifyDetectionSignature(created.DetectionSource, "", "", body); err != nil {
		t.Fatalf("unsigned payload must be accepted only when both fields are empty: %v", err)
	}
	if err := svc.VerifyDetectionSignature(created.DetectionSource, signature, "", body); !errors.Is(err, ErrSourceAuth) {
		t.Fatalf("missing timestamp error = %v, want ErrSourceAuth", err)
	}
	if err := svc.VerifyDetectionSignature(created.DetectionSource, "", timestamp, body); !errors.Is(err, ErrSourceAuth) {
		t.Fatalf("missing signature error = %v, want ErrSourceAuth", err)
	}
	if err := svc.VerifyDetectionSignature(created.DetectionSource, signature, "not-a-number", body); !errors.Is(err, ErrSourceAuth) {
		t.Fatalf("invalid timestamp error = %v, want ErrSourceAuth", err)
	}

	staleTimestamp := strconv.FormatInt(time.Now().Add(-10*time.Minute).Unix(), 10)
	staleSignature := signDetectionPayload(created.SigningSecret, staleTimestamp, body)
	if err := svc.VerifyDetectionSignature(created.DetectionSource, staleSignature, staleTimestamp, body); !errors.Is(err, ErrSourceAuth) {
		t.Fatalf("stale timestamp error = %v, want ErrSourceAuth", err)
	}
	futureTimestamp := strconv.FormatInt(time.Now().Add(10*time.Minute).Unix(), 10)
	futureSignature := signDetectionPayload(created.SigningSecret, futureTimestamp, body)
	if err := svc.VerifyDetectionSignature(created.DetectionSource, futureSignature, futureTimestamp, body); !errors.Is(err, ErrSourceAuth) {
		t.Fatalf("future timestamp error = %v, want ErrSourceAuth", err)
	}

	rotated, err := svc.RotateDetectionSource(created.ID)
	if err != nil {
		t.Fatalf("RotateDetectionSource() error: %v", err)
	}
	if rotated.Token == created.Token || rotated.SigningSecret == created.SigningSecret {
		t.Fatal("rotation must issue new credentials")
	}
	if _, err := svc.AuthenticateDetectionSourceToken(created.ID, created.Token); !errors.Is(err, ErrSourceAuth) {
		t.Fatalf("old token after rotation error = %v, want ErrSourceAuth", err)
	}
	if _, err := svc.AuthenticateDetectionSourceToken(created.ID, rotated.Token); err != nil {
		t.Fatalf("new token after rotation error = %v", err)
	}
	if err := svc.VerifyDetectionSignature(rotated.DetectionSource, signature, timestamp, body); !errors.Is(err, ErrSourceAuth) {
		t.Fatalf("old signature after rotation error = %v, want ErrSourceAuth", err)
	}
	newSignature := signDetectionPayload(rotated.SigningSecret, timestamp, body)
	if err := svc.VerifyDetectionSignature(rotated.DetectionSource, newSignature, timestamp, body); err != nil {
		t.Fatalf("new signature after rotation error = %v", err)
	}
}

func TestUpdateAndDeleteDetectionSource(t *testing.T) {
	svc := newTestService(t)
	created, err := svc.CreateDetectionSource("tester", DetectionSourceInput{Name: "Original", Kind: "siem"})
	if err != nil {
		t.Fatalf("CreateDetectionSource() error: %v", err)
	}
	updated, err := svc.UpdateDetectionSource(created.ID, DetectionSourceInput{Name: "Renamed"})
	if err != nil {
		t.Fatalf("UpdateDetectionSource() error: %v", err)
	}
	if updated.Name != "Renamed" || updated.Kind != DetectionKindSIEM || !updated.Enabled {
		t.Fatalf("unexpected updated source: %+v", updated)
	}
	disabled := false
	updated, err = svc.UpdateDetectionSource(created.ID, DetectionSourceInput{Enabled: &disabled})
	if err != nil || updated.Enabled {
		t.Fatalf("disabling source = (%+v, %v)", updated, err)
	}
	if _, err := svc.UpdateDetectionSource(created.ID, DetectionSourceInput{Coverage: &DetectionCoverage{Mode: "bogus"}}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid coverage error = %v, want ErrInvalid", err)
	}
	if _, err := svc.UpdateDetectionSource("dsrc:missing", DetectionSourceInput{Name: "x"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing source error = %v, want ErrNotFound", err)
	}

	event, err := svc.IngestDetectionEvent(updated, DetectionEventInput{
		ExternalID: "ext-1", Status: "fired", Disposition: "detected", FiredAt: time.Now().UTC(),
	}, []byte(`{"raw":true}`))
	if err != nil {
		t.Fatalf("IngestDetectionEvent() error: %v", err)
	}
	if _, err := svc.DB.Exec(`INSERT INTO cve_validation_correlations (id,validation_id,event_id,source_id,matched_at) VALUES (?,?,?,?,?)`,
		"ccor:1", "cval:1", event.ID, created.ID, time.Now().UTC()); err != nil {
		t.Fatalf("insert correlation: %v", err)
	}
	if err := svc.DeleteDetectionSource(created.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("DeleteDetectionSource(with correlation) error = %v, want ErrConflict", err)
	}
	if _, err := svc.DB.Exec(`DELETE FROM cve_validation_correlations WHERE id='ccor:1'`); err != nil {
		t.Fatalf("delete correlation: %v", err)
	}
	if err := svc.DeleteDetectionSource(created.ID); err != nil {
		t.Fatalf("DeleteDetectionSource() error: %v", err)
	}
	if _, err := svc.getDetectionSource(created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("source after delete error = %v, want ErrNotFound", err)
	}
	var events int
	if err := svc.DB.QueryRow(`SELECT COUNT(*) FROM cve_detection_events WHERE source_id=?`, created.ID).Scan(&events); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if events != 0 {
		t.Fatalf("events after source delete = %d, want 0", events)
	}
}

func TestAllowWebhookRateLimit(t *testing.T) {
	now := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	svc := &Service{Now: func() time.Time { return now }}
	if !svc.AllowWebhook("s1", 0) {
		t.Fatal("limit <= 0 must always allow")
	}
	if !svc.AllowWebhook("s1", 2) || !svc.AllowWebhook("s1", 2) {
		t.Fatal("first two webhooks must be allowed")
	}
	if svc.AllowWebhook("s1", 2) {
		t.Fatal("third webhook in the same minute must be limited")
	}
	if !svc.AllowWebhook("s2", 2) {
		t.Fatal("rate limits must be per source")
	}
	now = now.Add(time.Minute)
	if svc.AllowWebhook("s1", 2) {
		t.Fatal("exactly one minute has not elapsed, the window must not reset")
	}
	now = now.Add(time.Second)
	if !svc.AllowWebhook("s1", 2) {
		t.Fatal("the window must reset after one minute")
	}
}

func TestIngestDetectionEventDedupe(t *testing.T) {
	svc := newTestService(t)
	source, err := svc.CreateDetectionSource("tester", DetectionSourceInput{Name: "SIEM", Kind: "siem"})
	if err != nil {
		t.Fatalf("CreateDetectionSource() error: %v", err)
	}
	base := DetectionEventInput{
		ExternalID: "ext-1", Status: "fired", Disposition: "allowed", FiredAt: time.Now().UTC().Add(-time.Minute),
		Observables: DetectionObservables{Host: "example.com"},
	}
	first, err := svc.IngestDetectionEvent(source.DetectionSource, base, []byte(`{"v":1}`))
	if err != nil {
		t.Fatalf("IngestDetectionEvent() error: %v", err)
	}
	if first.RawBytes == 0 || first.RawSHA256 == "" || first.SourceName != "SIEM" {
		t.Fatalf("unexpected ingested event: %+v", first)
	}
	updated := base
	updated.Disposition = "blocked"
	second, err := svc.IngestDetectionEvent(source.DetectionSource, updated, []byte(`{"v":2}`))
	if err != nil {
		t.Fatalf("IngestDetectionEvent(update) error: %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("external ID dedupe failed: %q != %q", second.ID, first.ID)
	}
	if second.Disposition != DispositionBlocked {
		t.Fatalf("deduped event disposition = %q, want blocked", second.Disposition)
	}

	noExternal := base
	noExternal.ExternalID = ""
	raw := []byte(`{"v":3}`)
	third, err := svc.IngestDetectionEvent(source.DetectionSource, noExternal, raw)
	if err != nil {
		t.Fatalf("IngestDetectionEvent(raw dedupe) error: %v", err)
	}
	fourth, err := svc.IngestDetectionEvent(source.DetectionSource, noExternal, raw)
	if err != nil {
		t.Fatalf("IngestDetectionEvent(raw dedupe repeat) error: %v", err)
	}
	fifth, err := svc.IngestDetectionEvent(source.DetectionSource, noExternal, []byte(`{"v":4}`))
	if err != nil {
		t.Fatalf("IngestDetectionEvent(new raw) error: %v", err)
	}
	if third.ID != fourth.ID || fifth.ID == third.ID {
		t.Fatalf("raw hash dedupe failed: third=%q fourth=%q fifth=%q", third.ID, fourth.ID, fifth.ID)
	}
}
