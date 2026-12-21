package cvevalidation

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestAttributionHeaders(t *testing.T) {
	request := ValidationRequest{ID: "cval:1", CVEID: "CVE-2024-0001", AttributionMarker: "MARK"}
	headers := attributionHeaders(request)
	if headers["X-CSAI-Validation"] != "MARK" {
		t.Fatalf("default attribution header = %q, want MARK", headers["X-CSAI-Validation"])
	}
	if headers["X-CSAI-Validation-ID"] != "cval:1" || headers["X-CSAI-Validation-CVE"] != "CVE-2024-0001" {
		t.Fatalf("unexpected attribution headers: %v", headers)
	}
	if headers["User-Agent"] != "CyberStrikeAI-CVEValidation/MARK" {
		t.Fatalf("user agent = %q", headers["User-Agent"])
	}

	custom := attributionHeaders(ValidationRequest{AttributionMarker: "M", Safety: map[string]any{"attribution_header": " X-Custom "}})
	if custom["X-Custom"] != "M" {
		t.Fatalf("custom attribution header missing: %v", custom)
	}
	if _, ok := custom["X-CSAI-Validation"]; ok {
		t.Fatalf("default header must not be set when a custom header is configured: %v", custom)
	}

	nonString := attributionHeaders(ValidationRequest{AttributionMarker: "M", Safety: map[string]any{"attribution_header": 42}})
	if nonString["X-CSAI-Validation"] != "M" {
		t.Fatalf("non-string header config must fall back to the default: %v", nonString)
	}
}

func TestMapValueHelpers(t *testing.T) {
	if got := stringMapValue(nil, "key"); got != "" {
		t.Fatalf("stringMapValue(nil) = %q, want empty", got)
	}
	if got := stringMapValue(map[string]any{"key": " value "}, "key"); got != "value" {
		t.Fatalf("stringMapValue() = %q, want value", got)
	}
	if got := stringMapValue(map[string]any{"key": 3}, "key"); got != "" {
		t.Fatalf("stringMapValue(int) = %q, want empty", got)
	}

	if got := intMapValue(nil, "key", 7); got != 7 {
		t.Fatalf("intMapValue(nil) = %d, want 7", got)
	}
	if got := intMapValue(map[string]any{"key": float64(3.9)}, "key", 0); got != 3 {
		t.Fatalf("intMapValue(float64) = %d, want 3", got)
	}
	if got := intMapValue(map[string]any{"key": 4}, "key", 0); got != 4 {
		t.Fatalf("intMapValue(int) = %d, want 4", got)
	}
	if got := intMapValue(map[string]any{"key": json.Number("5")}, "key", 0); got != 5 {
		t.Fatalf("intMapValue(json.Number) = %d, want 5", got)
	}
	if got := intMapValue(map[string]any{"key": "6"}, "key", 9); got != 9 {
		t.Fatalf("intMapValue(string) = %d, want fallback 9", got)
	}
}

func TestCopyMapIsIndependent(t *testing.T) {
	original := map[string]any{"a": 1}
	copied := copyMap(original)
	copied["b"] = 2
	if _, ok := original["b"]; ok {
		t.Fatal("copyMap must not share the underlying map")
	}
	if copied["a"] != 1 {
		t.Fatalf("copyMap lost values: %v", copied)
	}
}

func TestValidWindowHour(t *testing.T) {
	noon := time.Date(2024, 5, 1, 12, 30, 0, 0, time.UTC)
	cases := []struct {
		name       string
		start, end int
		now        time.Time
		want       bool
	}{
		{"full day", 0, 24, noon, true},
		{"inside window", 12, 13, noon, true},
		{"start boundary", 12, 24, noon, true},
		{"end is exclusive", 11, 12, noon, false},
		{"before window", 13, 24, noon, false},
		{"empty window", 12, 12, noon, false},
		{"inverted window", 13, 12, noon, false},
		{"negative start", -1, 24, noon, false},
		{"end above 24", 0, 25, noon, false},
		{"now converted to UTC", 12, 13, time.Date(2024, 5, 1, 14, 0, 0, 0, time.FixedZone("CEST", 2*60*60)), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := validWindowHour(tc.start, tc.end, tc.now); got != tc.want {
				t.Fatalf("validWindowHour(%d, %d, %v) = %v, want %v", tc.start, tc.end, tc.now, got, tc.want)
			}
		})
	}
}

func TestValidateActionURL(t *testing.T) {
	base := ValidationRequest{
		TargetURL:      "https://example.com:8443",
		AllowedScheme:  "https",
		AllowedHost:    "example.com",
		AllowedPort:    8443,
		AllowedMethods: []string{"GET", "HEAD"},
	}
	action := ValidationPlanAction{Method: "GET", Path: "/probe"}
	rawURL, parsed, err := validateActionURL(base, action)
	if err != nil {
		t.Fatalf("validateActionURL() error: %v", err)
	}
	if rawURL != "https://example.com:8443/probe" || parsed.Hostname() != "example.com" {
		t.Fatalf("validateActionURL() = (%q, %v)", rawURL, parsed)
	}

	defaultPort := base
	defaultPort.TargetURL = "https://example.com"
	defaultPort.AllowedPort = 443
	if _, _, err := validateActionURL(defaultPort, action); err != nil {
		t.Fatalf("default https port must be accepted: %v", err)
	}

	caseInsensitiveHost := base
	caseInsensitiveHost.AllowedHost = "EXAMPLE.com"
	if _, _, err := validateActionURL(caseInsensitiveHost, action); err != nil {
		t.Fatalf("host comparison must be case-insensitive: %v", err)
	}

	headAction := ValidationPlanAction{Method: "HEAD", Path: "/"}
	if _, _, err := validateActionURL(base, headAction); err != nil {
		t.Fatalf("HEAD must be accepted when allowed: %v", err)
	}

	cases := []struct {
		name    string
		request ValidationRequest
		action  ValidationPlanAction
	}{
		{"host boundary", ValidationRequest{TargetURL: "https://other.com:8443", AllowedScheme: "https", AllowedHost: "example.com", AllowedPort: 8443, AllowedMethods: []string{"GET"}}, action},
		{"port boundary", ValidationRequest{TargetURL: "https://example.com:9443", AllowedScheme: "https", AllowedHost: "example.com", AllowedPort: 8443, AllowedMethods: []string{"GET"}}, action},
		{"scheme boundary", ValidationRequest{TargetURL: "http://example.com:8443", AllowedScheme: "https", AllowedHost: "example.com", AllowedPort: 8443, AllowedMethods: []string{"GET"}}, action},
		{"credentials", ValidationRequest{TargetURL: "https://user:pass@example.com:8443", AllowedScheme: "https", AllowedHost: "example.com", AllowedPort: 8443, AllowedMethods: []string{"GET"}}, action},
		{"fragment", base, ValidationPlanAction{Method: "GET", Path: "/probe#fragment"}},
		{"post method", base, ValidationPlanAction{Method: "POST", Path: "/probe"}},
		{"lowercase method", base, ValidationPlanAction{Method: "get", Path: "/probe"}},
		{"method outside allowlist", ValidationRequest{TargetURL: "https://example.com:8443", AllowedScheme: "https", AllowedHost: "example.com", AllowedPort: 8443, AllowedMethods: []string{"HEAD"}}, action},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := validateActionURL(tc.request, tc.action); err == nil {
				t.Fatal("validateActionURL() must reject the action")
			}
		})
	}
}

func TestActionRecordHash(t *testing.T) {
	finished := time.Date(2024, 5, 1, 12, 0, 1, 0, time.UTC)
	action := ValidationAction{
		ID: "cact:1", ValidationID: "cval:1", Sequence: 1, ActionType: "http_probe", Name: "probe",
		TargetURL: "https://example.com/", Method: "GET", RequestHeaders: map[string]string{"X-Test": "1"},
		AttributionMarker: "MARK", StartedAt: time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC), FinishedAt: &finished,
		ResultStatus: ActionStatusCompleted, HTTPStatus: 200, ResponseExcerpt: "ok", ResponseSHA256: "abc",
		ResponseBytes: 2, Evidence: map[string]any{"host": "example.com"}, PreviousHash: "",
	}
	first := actionRecordHash(action)
	second := actionRecordHash(action)
	if first != second {
		t.Fatalf("actionRecordHash must be deterministic: %q != %q", first, second)
	}
	if len(first) != 64 {
		t.Fatalf("actionRecordHash length = %d, want 64", len(first))
	}
	changed := action
	changed.HTTPStatus = 500
	if actionRecordHash(changed) == first {
		t.Fatal("actionRecordHash must change when the record changes")
	}
	noFinished := action
	noFinished.FinishedAt = nil
	if actionRecordHash(noFinished) == first {
		t.Fatal("actionRecordHash must include finished_at")
	}
}

func TestCloneStringMapRedactsSensitiveHeaders(t *testing.T) {
	header := http.Header{
		"Authorization": {"secret"},
		"Cookie":        {"session=1"},
		"Set-Cookie":    {"a=b"},
		"X-Multi":       {"one", "two"},
		"X-Empty":       {},
	}
	cloned := cloneStringMap(header)
	if cloned["Authorization"] != "[redacted]" || cloned["Cookie"] != "[redacted]" || cloned["Set-Cookie"] != "[redacted]" {
		t.Fatalf("sensitive headers must be redacted: %v", cloned)
	}
	if cloned["X-Multi"] != "one, two" {
		t.Fatalf("multi-value header = %q, want %q", cloned["X-Multi"], "one, two")
	}
	if _, ok := cloned["X-Empty"]; ok {
		t.Fatalf("empty header must be skipped: %v", cloned)
	}
}

func TestSourceCoversAsset(t *testing.T) {
	asset := matchAsset{ID: "a1", ProjectID: "p1"}
	cases := []struct {
		name   string
		source DetectionSource
		want   bool
	}{
		{"disabled", DetectionSource{Enabled: false, Coverage: DetectionCoverage{Mode: "all"}}, false},
		{"all", DetectionSource{Enabled: true, Coverage: DetectionCoverage{Mode: "all"}}, true},
		{"asset match", DetectionSource{Enabled: true, Coverage: DetectionCoverage{Mode: "assets", AssetIDs: []string{"a1"}}}, true},
		{"asset mismatch", DetectionSource{Enabled: true, Coverage: DetectionCoverage{Mode: "assets", AssetIDs: []string{"a2"}}}, false},
		{"project match", DetectionSource{Enabled: true, Coverage: DetectionCoverage{Mode: "projects", ProjectIDs: []string{"p1"}}}, true},
		{"project mismatch", DetectionSource{Enabled: true, Coverage: DetectionCoverage{Mode: "projects", ProjectIDs: []string{"p2"}}}, false},
		{"empty project never matches", DetectionSource{Enabled: true, Coverage: DetectionCoverage{Mode: "projects", ProjectIDs: []string{""}}}, false},
		{"unknown mode", DetectionSource{Enabled: true, Coverage: DetectionCoverage{Mode: "bogus"}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := sourceCoversAsset(tc.source, asset); got != tc.want {
				t.Fatalf("sourceCoversAsset() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEventMatchesValidation(t *testing.T) {
	request := ValidationRequest{ID: "cval:1", AttributionMarker: "MARK-ABC", AllowedHost: "example.com"}
	asset := matchAsset{ID: "a1", Host: "Example.com", Domain: "www.example.com", IP: "10.0.0.5"}
	cases := []struct {
		name       string
		event      DetectionEvent
		wantMatch  bool
		wantReason string
	}{
		{"validation id observable", DetectionEvent{Observables: DetectionObservables{ValidationID: "cval:1"}}, true, "attribution_marker"},
		{"marker observable", DetectionEvent{Observables: DetectionObservables{Marker: "MARK-ABC"}}, true, "attribution_marker"},
		{"foreign marker blocks other evidence", DetectionEvent{Observables: DetectionObservables{Marker: "OTHER", Host: "example.com"}}, false, ""},
		{"marker in message", DetectionEvent{Message: "blocked mark-abc request"}, true, "marker_text"},
		{"validation id in rule name", DetectionEvent{RuleName: "rule for CVAL:1"}, true, "marker_text"},
		{"asset id observable", DetectionEvent{Observables: DetectionObservables{AssetID: "a1"}}, true, "asset_observable"},
		{"host observable", DetectionEvent{Observables: DetectionObservables{Host: "example.COM"}}, true, "asset_observable"},
		{"ip observable", DetectionEvent{Observables: DetectionObservables{IP: "10.0.0.5"}}, true, "asset_observable"},
		{"url observable", DetectionEvent{Observables: DetectionObservables{URL: "https://example.com/a/b"}}, true, "asset_observable"},
		{"allowed host observable", DetectionEvent{Observables: DetectionObservables{Host: "example.com"}}, true, "asset_observable"},
		{"no evidence", DetectionEvent{Observables: DetectionObservables{Host: "other.com"}, Message: "unrelated"}, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			matched, reason := eventMatchesValidation(tc.event, request, asset)
			if matched != tc.wantMatch || reason != tc.wantReason {
				t.Fatalf("eventMatchesValidation() = (%v, %q), want (%v, %q)", matched, reason, tc.wantMatch, tc.wantReason)
			}
		})
	}
}

func TestAggregateDisposition(t *testing.T) {
	cases := []struct {
		values []string
		want   string
	}{
		{nil, DispositionUnknown},
		{[]string{DispositionAllowed}, DispositionAllowed},
		{[]string{DispositionAllowed, DispositionDetected}, DispositionDetected},
		{[]string{DispositionDetected, DispositionBlocked}, DispositionBlocked},
		{[]string{DispositionUnknown, DispositionBlocked, DispositionAllowed}, DispositionBlocked},
		{[]string{"unrecognized"}, DispositionUnknown},
	}
	for _, tc := range cases {
		if got := aggregateDisposition(tc.values); got != tc.want {
			t.Errorf("aggregateDisposition(%v) = %q, want %q", tc.values, got, tc.want)
		}
	}
}

func TestFirstNonEmpty(t *testing.T) {
	if got := firstNonEmpty("", "  ", " second ", "third"); got != "second" {
		t.Fatalf("firstNonEmpty() = %q, want second", got)
	}
	if got := firstNonEmpty("", " "); got != "unknown asset" {
		t.Fatalf("firstNonEmpty(all empty) = %q, want unknown asset", got)
	}
}

func TestContainsString(t *testing.T) {
	values := []string{"GET", "HEAD"}
	if !containsString(values, "GET") || containsString(values, "POST") || containsString(nil, "GET") {
		t.Fatal("containsString returned an unexpected result")
	}
}
