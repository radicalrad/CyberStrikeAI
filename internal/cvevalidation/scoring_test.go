package cvevalidation

import (
	"math"
	"strings"
	"testing"

	"cyberstrike-ai/internal/config"
)

func TestNormalizeCVEID(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		ok    bool
	}{
		{"canonical", "CVE-2024-1234", "CVE-2024-1234", true},
		{"lowercase and spaces", "  cve-2024-12345 ", "CVE-2024-12345", true},
		{"seven digit suffix", "CVE-2024-1234567", "CVE-2024-1234567", true},
		{"too few digits", "CVE-2024-123", "", false},
		{"too many digits", "CVE-2024-12345678", "", false},
		{"missing year", "CVE-24-1234", "", false},
		{"not a cve", "GHSA-xxxx-yyyy-zzzz", "", false},
		{"empty", "", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := NormalizeCVEID(tc.input)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("NormalizeCVEID(%q) = (%q, %v), want (%q, %v)", tc.input, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestSeverityMapping(t *testing.T) {
	normalizeCases := map[string]string{
		" CRITICAL ":    SeverityCritical,
		"High":          SeverityHigh,
		"medium":        SeverityMedium,
		"low":           SeverityLow,
		"info":          SeverityInfo,
		"none":          SeverityInfo,
		"informational": SeverityUnknown,
		"":              SeverityUnknown,
	}
	for input, want := range normalizeCases {
		if got := normalizeSeverity(input); got != want {
			t.Errorf("normalizeSeverity(%q) = %q, want %q", input, got, want)
		}
	}

	cvssCases := []struct {
		score float64
		want  string
	}{
		{10, SeverityCritical},
		{9.0, SeverityCritical},
		{8.9, SeverityHigh},
		{7.0, SeverityHigh},
		{6.9, SeverityMedium},
		{4.0, SeverityMedium},
		{3.9, SeverityLow},
		{0.1, SeverityLow},
		{0, SeverityUnknown},
	}
	for _, tc := range cvssCases {
		if got := severityFromCVSS(tc.score); got != tc.want {
			t.Errorf("severityFromCVSS(%v) = %q, want %q", tc.score, got, tc.want)
		}
	}

	weightCases := []struct {
		severity string
		cvss     float64
		want     int
	}{
		{SeverityCritical, 0, 35},
		{SeverityLow, 9.5, 35},
		{SeverityHigh, 7, 25},
		{SeverityMedium, 4, 12},
		{SeverityLow, 0.1, 5},
		{SeverityUnknown, 0, 0},
		{"", 0, 0},
	}
	for _, tc := range weightCases {
		if got := severityWeight(tc.severity, tc.cvss); got != tc.want {
			t.Errorf("severityWeight(%q, %v) = %d, want %d", tc.severity, tc.cvss, got, tc.want)
		}
	}

	rankCases := map[string]int{
		SeverityCritical: 5, "HIGH": 4, SeverityMedium: 3, SeverityLow: 2, "none": 1, SeverityUnknown: 0, "": 0,
	}
	for input, want := range rankCases {
		if got := severityRank(input); got != want {
			t.Errorf("severityRank(%q) = %d, want %d", input, got, want)
		}
	}
}

func TestFormatFloat(t *testing.T) {
	cases := []struct {
		value float64
		want  string
	}{
		{math.NaN(), "0"},
		{math.Inf(1), "0"},
		{math.Inf(-1), "0"},
		{1.25, "1.25"},
		{3, "3"},
		{0, "0"},
	}
	for _, tc := range cases {
		if got := formatFloat(tc.value); got != tc.want {
			t.Errorf("formatFloat(%v) = %q, want %q", tc.value, got, tc.want)
		}
	}
}

func TestTierRankAndAutoQueue(t *testing.T) {
	ranks := map[string]int{TierCritical: 1, TierHigh: 2, TierMedium: 3, TierLow: 4, "unknown": 4}
	for tier, want := range ranks {
		if got := tierRank(tier); got != want {
			t.Errorf("tierRank(%q) = %d, want %d", tier, got, want)
		}
	}
	if shouldAutoQueue(false, 4, TierCritical) {
		t.Fatal("auto queue must stay disabled when policy is disabled")
	}
	if !shouldAutoQueue(true, 1, TierCritical) {
		t.Fatal("critical tier must auto queue when max tier is 1")
	}
	if shouldAutoQueue(true, 1, TierHigh) {
		t.Fatal("high tier must not auto queue when max tier is 1")
	}
	if !shouldAutoQueue(true, 3, TierMedium) {
		t.Fatal("medium tier must auto queue when max tier is 3")
	}
	if shouldAutoQueue(true, 0, TierLow) {
		t.Fatal("low tier must not auto queue when max tier is 0")
	}
}

func TestHasExploitReference(t *testing.T) {
	cases := []struct {
		name   string
		record IntelRecord
		want   bool
	}{
		{"no references", IntelRecord{}, false},
		{"exploit-db url", IntelRecord{References: []IntelReference{{URL: "https://www.exploit-db.com/exploits/1"}}}, true},
		{"metasploit url", IntelRecord{References: []IntelReference{{URL: "https://github.com/rapid7/metasploit-framework"}}}, true},
		{"packetstorm url", IntelRecord{References: []IntelReference{{URL: "https://packetstormsecurity.com/files/1"}}}, true},
		{"exploit tag", IntelRecord{References: []IntelReference{{URL: "https://example.com", Tags: []string{"Exploit"}}}}, true},
		{"known exploited tag", IntelRecord{References: []IntelReference{{URL: "https://example.com", Tags: []string{"known exploited"}}}}, true},
		{"source exploit", IntelRecord{References: []IntelReference{{URL: "https://example.com", Source: "Exploit-DB"}}}, true},
		{"benign reference", IntelRecord{References: []IntelReference{{URL: "https://example.com/advisory", Tags: []string{"patch"}}}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := hasExploitReference(tc.record); got != tc.want {
				t.Fatalf("hasExploitReference() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestComputeExploitationStatus(t *testing.T) {
	cases := []struct {
		name   string
		record IntelRecord
		want   string
	}{
		{"kev wins", IntelRecord{KEV: true}, ExploitationActive},
		{"epss threshold", IntelRecord{EPSSScore: 0.1}, ExploitationLikely},
		{"below epss threshold", IntelRecord{EPSSScore: 0.09}, ExploitationUnproven},
		{"exploit reference", IntelRecord{EPSSScore: 0.01, References: []IntelReference{{Tags: []string{"exploit"}}}}, ExploitationLikely},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ComputeExploitationStatus(tc.record); got != tc.want {
				t.Fatalf("ComputeExploitationStatus() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestComputePriorityScore(t *testing.T) {
	cases := []struct {
		name     string
		record   IntelRecord
		want     int
		wantTier string
	}{
		{
			"maximum clamps to 100",
			IntelRecord{KEV: true, ExploitationStatus: ExploitationActive, CVSSScore: 9.8, EPSSScore: 0.9,
				References: []IntelReference{{URL: "https://www.exploit-db.com/exploits/1"}}},
			100, TierCritical,
		},
		{
			"active without cvss",
			IntelRecord{ExploitationStatus: ExploitationActive},
			40, TierMedium,
		},
		{
			"likely with cvss and epss",
			IntelRecord{ExploitationStatus: ExploitationLikely, CVSSScore: 7.5, EPSSScore: 0.12},
			60, TierHigh,
		},
		{
			"unproven low risk",
			IntelRecord{ExploitationStatus: ExploitationUnproven, CVSSScore: 5.0, EPSSScore: 0.02},
			21, TierLow,
		},
		{
			"critical boundary",
			IntelRecord{ExploitationStatus: ExploitationActive, CVSSScore: 9.0},
			75, TierCritical,
		},
		{
			"high boundary",
			IntelRecord{ExploitationStatus: ExploitationUnproven, Severity: SeverityCritical, EPSSScore: 0.5},
			55, TierHigh,
		},
		{
			"medium boundary",
			IntelRecord{ExploitationStatus: ExploitationUnproven, CVSSScore: 7.0, EPSSScore: 0.1},
			40, TierMedium,
		},
		{
			"just below medium",
			IntelRecord{ExploitationStatus: ExploitationUnproven, CVSSScore: 7.0, EPSSScore: 0.01},
			34, TierLow,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			score, tier := ComputePriorityScore(tc.record)
			if score != tc.want || tier != tc.wantTier {
				t.Fatalf("ComputePriorityScore() = (%d, %q), want (%d, %q)", score, tier, tc.want, tc.wantTier)
			}
			againScore, againTier := ComputePriorityScore(tc.record)
			if againScore != score || againTier != tier {
				t.Fatalf("ComputePriorityScore is not deterministic: (%d, %q) then (%d, %q)", score, tier, againScore, againTier)
			}
		})
	}
}

func TestTokenization(t *testing.T) {
	got := tokenize("Apache HTTP/2 Server 2.4.49")
	want := []string{"apache", "http", "server", "49"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("tokenize() = %v, want %v", got, want)
	}
	meaningful := meaningfulTokens("Apache apache Server http the")
	if strings.Join(meaningful, ",") != "apache,http" {
		t.Fatalf("meaningfulTokens() = %v, want [apache http]", meaningful)
	}
}

func TestParseCPE(t *testing.T) {
	cases := []struct {
		input           string
		vendor, product string
		version         string
	}{
		{"cpe:2.3:a:apache:http_server:2.4.49:*:*:*:*:*:*:*", "apache", "http server", "2.4.49"},
		{"cpe:/a:apache:http_server:2.4.49", "apache", "http server", "2.4.49"},
		{"cpe:/a:vendor:product", "vendor", "product", ""},
		{"cpe:2.2:a:apache:http_server:2.4.49", "", "", ""},
		{"garbage", "", "", ""},
		{"", "", "", ""},
	}
	for _, tc := range cases {
		vendor, product, version := parseCPE(tc.input)
		if vendor != tc.vendor || product != tc.product || version != tc.version {
			t.Errorf("parseCPE(%q) = (%q, %q, %q), want (%q, %q, %q)", tc.input, vendor, product, version, tc.vendor, tc.product, tc.version)
		}
	}
}

func TestSafeIndex(t *testing.T) {
	values := []string{"a", "b"}
	if got := safeIndex(values, 1); got != "b" {
		t.Fatalf("safeIndex(1) = %q, want b", got)
	}
	if got := safeIndex(values, -1); got != "" {
		t.Fatalf("safeIndex(-1) = %q, want empty", got)
	}
	if got := safeIndex(values, 2); got != "" {
		t.Fatalf("safeIndex(2) = %q, want empty", got)
	}
}

func TestProductTermsUsesCPEWhenFieldsEmpty(t *testing.T) {
	vendorTokens, productTokens := productTerms(AffectedProduct{CPE: "cpe:2.3:a:acme:widget:1.0:*:*:*:*:*:*:*"})
	if strings.Join(vendorTokens, ",") != "acme" {
		t.Fatalf("vendor tokens = %v, want [acme]", vendorTokens)
	}
	if strings.Join(productTokens, ",") != "widget" {
		t.Fatalf("product tokens = %v, want [widget]", productTokens)
	}
	vendorTokens, productTokens = productTerms(AffectedProduct{Vendor: "Explicit", Product: "Named", CPE: "cpe:2.3:a:acme:widget:1.0:*:*:*:*:*:*:*"})
	if strings.Join(vendorTokens, ",") != "explicit" || strings.Join(productTokens, ",") != "named" {
		t.Fatalf("explicit fields must win over CPE: vendor=%v product=%v", vendorTokens, productTokens)
	}
}

func TestMatchProductAgainstAsset(t *testing.T) {
	cases := []struct {
		name       string
		product    AffectedProduct
		asset      matchAsset
		wantOK     bool
		wantMin    float64
		wantMax    float64
		wantReason string
	}{
		{
			name:    "vendor product and version",
			product: AffectedProduct{Vendor: "apache", Product: "http server", Versions: []string{"2.4.49"}},
			asset:   matchAsset{ID: "a1", Title: "Apache HTTP Server 2.4.49", Criticality: "critical"},
			wantOK:  true, wantMin: 0.90, wantMax: 0.90, wantReason: "vendor_and_product_token_match",
		},
		{
			name:    "product only",
			product: AffectedProduct{Product: "nginx"},
			asset:   matchAsset{ID: "a1", Title: "nginx"},
			wantOK:  true, wantMin: 0.72, wantMax: 0.72, wantReason: "product_token_match",
		},
		{
			name:    "product mismatch blocks vendor match",
			product: AffectedProduct{Vendor: "apache", Product: "http server"},
			asset:   matchAsset{ID: "a1", Title: "Apache Tomcat"},
			wantOK:  false,
		},
		{
			name:    "vendor fallback",
			product: AffectedProduct{Vendor: "acme"},
			asset:   matchAsset{ID: "a1", Title: "Acme Widget", Criticality: "high"},
			wantOK:  true, wantMin: 0.68, wantMax: 0.68, wantReason: "vendor_token_match",
		},
		{
			name:    "vendor fallback with two tokens",
			product: AffectedProduct{Vendor: "acme corp"},
			asset:   matchAsset{ID: "a1", Title: "Acme Corp Portal"},
			wantOK:  true, wantMin: 0.76, wantMax: 0.76, wantReason: "vendor_token_match",
		},
		{
			name:    "vendor no match",
			product: AffectedProduct{Vendor: "acme"},
			asset:   matchAsset{ID: "a1", Title: "nginx"},
			wantOK:  false,
		},
		{
			name:    "empty product",
			product: AffectedProduct{},
			asset:   matchAsset{ID: "a1", Title: "anything"},
			wantOK:  false,
		},
		{
			name:    "version wildcard and ranges ignored",
			product: AffectedProduct{Product: "widget", Versions: []string{"*", "<2.0", "1.5"}},
			asset:   matchAsset{ID: "a1", Title: "widget 1.5"},
			wantOK:  true, wantMin: 0.76, wantMax: 0.76, wantReason: "product_token_match",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			confidence, evidence, ok := matchProductAgainstAsset(tc.product, tc.asset)
			if ok != tc.wantOK {
				t.Fatalf("matchProductAgainstAsset() ok = %v, want %v (evidence %v)", ok, tc.wantOK, evidence)
			}
			if !ok {
				if confidence != 0 || evidence != nil {
					t.Fatalf("failed match must return zero values, got (%v, %v)", confidence, evidence)
				}
				return
			}
			if confidence < tc.wantMin || confidence > tc.wantMax {
				t.Fatalf("confidence = %v, want between %v and %v", confidence, tc.wantMin, tc.wantMax)
			}
			if tc.wantReason != "" && evidence["reason"] != tc.wantReason {
				t.Fatalf("evidence reason = %v, want %q", evidence["reason"], tc.wantReason)
			}
			if _, ok := evidence["matched_tokens"].([]string); !ok {
				t.Fatalf("evidence matched_tokens missing or wrong type: %v", evidence["matched_tokens"])
			}
		})
	}
}

func TestMatchAssetsForRecord(t *testing.T) {
	record := IntelRecord{AffectedProducts: []AffectedProduct{
		{Product: "nginx"},
		{Vendor: "acme", Product: "widget gadget"},
	}}
	assets := []matchAsset{
		{ID: "a1", Title: "nginx", Status: "active"},
		{ID: "a4", Title: "Acme Widget Gadget", Status: "active"},
		{ID: "a2", Title: "nginx", Status: "inactive"},
		{ID: "a3", Title: "unrelated", Status: "active"},
	}
	results := matchAssetsForRecord(record, assets)
	if len(results) != 2 {
		t.Fatalf("matchAssetsForRecord() returned %d matches, want 2: %+v", len(results), results)
	}
	if results[0].AssetID != "a4" || results[1].AssetID != "a1" {
		t.Fatalf("matches must be sorted by confidence then asset ID, got %+v", results)
	}
	if results[0].Confidence <= results[1].Confidence {
		t.Fatalf("expected descending confidence, got %v then %v", results[0].Confidence, results[1].Confidence)
	}

	tieRecord := IntelRecord{AffectedProducts: []AffectedProduct{{Product: "nginx"}}}
	tieAssets := []matchAsset{
		{ID: "z", Title: "nginx"},
		{ID: "a", Title: "nginx"},
	}
	tied := matchAssetsForRecord(tieRecord, tieAssets)
	if len(tied) != 2 || tied[0].AssetID != "a" || tied[1].AssetID != "z" {
		t.Fatalf("equal confidence must sort by asset ID, got %+v", tied)
	}
}

func TestBuildTarget(t *testing.T) {
	tests := []struct {
		name       string
		asset      matchAsset
		wantURL    string
		wantScheme string
		wantHost   string
		wantPort   int
		wantErr    bool
	}{
		{name: "https default port", asset: matchAsset{Host: "example.com", Protocol: "https"}, wantURL: "https://example.com/", wantScheme: "https", wantHost: "example.com", wantPort: 443},
		{name: "http default port", asset: matchAsset{Host: "example.com"}, wantURL: "http://example.com/", wantScheme: "http", wantHost: "example.com", wantPort: 80},
		{name: "port 443 implies https", asset: matchAsset{Host: "example.com", Port: 443}, wantURL: "https://example.com/", wantScheme: "https", wantHost: "example.com", wantPort: 443},
		{name: "domain fallback", asset: matchAsset{Domain: "app.example.com", Protocol: "http", Port: 8080}, wantURL: "http://app.example.com:8080/", wantScheme: "http", wantHost: "app.example.com", wantPort: 8080},
		{name: "ip fallback", asset: matchAsset{IP: "10.0.0.5", Protocol: "https", Port: 8443}, wantURL: "https://10.0.0.5:8443/", wantScheme: "https", wantHost: "10.0.0.5", wantPort: 8443},
		{name: "host with port", asset: matchAsset{Host: "example.com:9090"}, wantURL: "http://example.com:9090/", wantScheme: "http", wantHost: "example.com", wantPort: 9090},
		{name: "ipv6 default port", asset: matchAsset{Host: "[2001:db8::1]", Protocol: "https", Port: 443}, wantURL: "https://[2001:db8::1]/", wantScheme: "https", wantHost: "2001:db8::1", wantPort: 443},
		{name: "ipv6 custom port", asset: matchAsset{Host: "[2001:db8::1]", Protocol: "https", Port: 8443}, wantURL: "https://[2001:db8::1]:8443/", wantScheme: "https", wantHost: "2001:db8::1", wantPort: 8443},
		{name: "http on 443 is explicit", asset: matchAsset{Host: "example.com", Protocol: "http", Port: 443}, wantURL: "http://example.com:443/", wantScheme: "http", wantHost: "example.com", wantPort: 443},
		{name: "out of range port falls back", asset: matchAsset{Host: "example.com", Port: 70000}, wantURL: "http://example.com/", wantScheme: "http", wantHost: "example.com", wantPort: 80},
		{name: "missing host", asset: matchAsset{}, wantErr: true},
		{name: "url with path", asset: matchAsset{Host: "https://example.com/app"}, wantErr: true},
		{name: "unsupported protocol", asset: matchAsset{Host: "example.com", Protocol: "ftp"}, wantErr: true},
		{name: "host with space", asset: matchAsset{Host: "exa mple.com"}, wantErr: true},
		{name: "url with credentials", asset: matchAsset{Host: "http://user:pass@example.com"}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			targetURL, scheme, host, port, err := buildTarget(tc.asset)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("buildTarget() = (%q, %q, %q, %d), want error", targetURL, scheme, host, port)
				}
				return
			}
			if err != nil {
				t.Fatalf("buildTarget() error: %v", err)
			}
			if targetURL != tc.wantURL || scheme != tc.wantScheme || host != tc.wantHost || port != tc.wantPort {
				t.Fatalf("buildTarget() = (%q, %q, %q, %d), want (%q, %q, %q, %d)",
					targetURL, scheme, host, port, tc.wantURL, tc.wantScheme, tc.wantHost, tc.wantPort)
			}
		})
	}
}

func TestBuildTargetParsesURLHost(t *testing.T) {
	targetURL, scheme, host, port, err := buildTarget(matchAsset{Host: "https://Example.com:8443"})
	if err != nil {
		t.Fatalf("buildTarget() error: %v", err)
	}
	if scheme != "https" || host != "example.com" || port != 8443 {
		t.Fatalf("buildTarget() = (%q, %q, %q, %d), want https/example.com/8443", targetURL, scheme, host, port)
	}
}

func TestNormalizePlan(t *testing.T) {
	cfg := config.CVEValidationConfig{}.Normalize()

	defaultPlan, err := normalizePlan(nil, cfg)
	if err != nil {
		t.Fatalf("normalizePlan(nil) error: %v", err)
	}
	if len(defaultPlan) != 1 {
		t.Fatalf("default plan length = %d, want 1", len(defaultPlan))
	}
	def := defaultPlan[0]
	if def.Name != "safe-reachability-probe" || def.Method != "GET" || def.Path != "/" || def.TimeoutSeconds != 10 ||
		len(def.TechniqueIDs) != 1 || def.TechniqueIDs[0] != "T1595" {
		t.Fatalf("unexpected default plan action: %+v", def)
	}

	shortTimeout := cfg
	shortTimeout.RequestTimeoutSeconds = 5
	fastPlan, err := normalizePlan(nil, shortTimeout)
	if err != nil {
		t.Fatalf("normalizePlan(nil) error: %v", err)
	}
	if fastPlan[0].TimeoutSeconds != 5 {
		t.Fatalf("default plan timeout = %d, want 5", fastPlan[0].TimeoutSeconds)
	}

	validPlan, err := normalizePlan([]ValidationPlanAction{
		{Method: " get ", Path: " /health ", Headers: map[string]string{"X-Test": " v "}, TimeoutSeconds: 5,
			TechniqueIDs: []string{"t1595.001", "T1595.001", ""}},
		{Method: "HEAD"},
	}, cfg)
	if err != nil {
		t.Fatalf("normalizePlan(valid) error: %v", err)
	}
	if len(validPlan) != 2 {
		t.Fatalf("valid plan length = %d, want 2", len(validPlan))
	}
	first := validPlan[0]
	if first.Method != "GET" || first.Path != "/health" || first.Headers["X-Test"] != "v" || first.TimeoutSeconds != 5 ||
		len(first.TechniqueIDs) != 1 || first.TechniqueIDs[0] != "T1595.001" {
		t.Fatalf("unexpected normalized action: %+v", first)
	}
	if validPlan[1].Method != "HEAD" || validPlan[1].Path != "/" || validPlan[1].TimeoutSeconds != 10 {
		t.Fatalf("unexpected second normalized action: %+v", validPlan[1])
	}

	limited := cfg
	limited.MaxActionsPerRun = 1
	if _, err := normalizePlan([]ValidationPlanAction{{}, {}}, limited); err == nil {
		t.Fatal("normalizePlan must reject plans above max_actions_per_run")
	}

	invalid := []struct {
		name   string
		action ValidationPlanAction
	}{
		{"post method", ValidationPlanAction{Method: "POST"}},
		{"relative path", ValidationPlanAction{Path: "relative"}},
		{"path with space", ValidationPlanAction{Path: "/a b"}},
		{"path traversal", ValidationPlanAction{Path: "/a/../b"}},
		{"double slash", ValidationPlanAction{Path: "//evil.example.com/x"}},
		{"path too long", ValidationPlanAction{Path: "/" + strings.Repeat("a", 512)}},
		{"absolute url path", ValidationPlanAction{Path: "http://evil.example.com"}},
		{"timeout too high", ValidationPlanAction{TimeoutSeconds: 31}},
		{"invalid technique", ValidationPlanAction{TechniqueIDs: []string{"T123"}}},
		{"blocked host header", ValidationPlanAction{Headers: map[string]string{"Host": "evil.example.com"}}},
		{"blocked cookie header", ValidationPlanAction{Headers: map[string]string{"Cookie": "a=b"}}},
		{"blocked authorization header", ValidationPlanAction{Headers: map[string]string{"Authorization": "Bearer x"}}},
		{"blocked proxy header", ValidationPlanAction{Headers: map[string]string{"Proxy-Foo": "x"}}},
		{"header with newline", ValidationPlanAction{Headers: map[string]string{"X-Test": "a\nb"}}},
		{"header with space in name", ValidationPlanAction{Headers: map[string]string{"Bad Header": "x"}}},
		{"empty header name", ValidationPlanAction{Headers: map[string]string{" ": "x"}}},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := normalizePlan([]ValidationPlanAction{tc.action}, cfg); err == nil {
				t.Fatalf("normalizePlan(%+v) must fail", tc.action)
			}
		})
	}

	tooManyHeaders := map[string]string{}
	for i := 0; i < 11; i++ {
		tooManyHeaders["X-Header-"+strings.Repeat("a", i+1)] = "v"
	}
	if _, err := normalizePlan([]ValidationPlanAction{{Headers: tooManyHeaders}}, cfg); err == nil {
		t.Fatal("normalizePlan must reject more than 10 custom headers")
	}

	longName := normalizePlanName(t, cfg, strings.Repeat("n", 100))
	if len([]rune(longName)) != 80 {
		t.Fatalf("long action name length = %d, want 80", len([]rune(longName)))
	}
	unnamed := normalizePlanName(t, cfg, "")
	if unnamed != "probe-1" {
		t.Fatalf("unnamed action = %q, want probe-1", unnamed)
	}
}

func normalizePlanName(t *testing.T, cfg config.CVEValidationConfig, name string) string {
	t.Helper()
	plan, err := normalizePlan([]ValidationPlanAction{{Name: name}}, cfg)
	if err != nil {
		t.Fatalf("normalizePlan(name=%q) error: %v", name, err)
	}
	return plan[0].Name
}

func TestVersionMatches(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"nginx 1.18.0", "1.18.0", true},
		{"1.2.3.4", "release 1.2.3.4", true},
		{"nginx", "1.18.0", false},
		{"1.18.0", "1.18.1", false},
	}
	for _, tc := range cases {
		if got := versionMatches(tc.a, tc.b); got != tc.want {
			t.Errorf("versionMatches(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}
