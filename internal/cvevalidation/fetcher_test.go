package cvevalidation

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestParseIntelTime(t *testing.T) {
	utc := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		input string
		want  time.Time
	}{
		{"2024-05-01T12:00:00Z", utc},
		{" 2024-05-01T12:00:00Z ", utc},
		{"2024-05-01T14:00:00+02:00", utc},
		{"2024-05-01T12:00:00.000", utc},
		{"2024-05-01 12:00:00", utc},
		{"2024-05-01", time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)},
	}
	for _, tc := range cases {
		got := parseIntelTime(tc.input)
		if got == nil || !got.Equal(tc.want) {
			t.Errorf("parseIntelTime(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
	for _, input := range []string{"", "   ", "garbage", "01/02/2024"} {
		if got := parseIntelTime(input); got != nil {
			t.Errorf("parseIntelTime(%q) = %v, want nil", input, got)
		}
	}
}

func TestSummarizeTitle(t *testing.T) {
	if got := summarizeTitle("  "); got != "" {
		t.Fatalf("summarizeTitle(empty) = %q", got)
	}
	if got := summarizeTitle("line1\nline2"); got != "line1 line2" {
		t.Fatalf("summarizeTitle(newlines) = %q", got)
	}
	exact := strings.Repeat("a", 160)
	if got := summarizeTitle(exact); got != exact {
		t.Fatalf("160 rune title must be unchanged")
	}
	long := strings.Repeat("é", 200)
	got := summarizeTitle(long)
	if []rune(got)[len([]rune(got))-1] != '.' || len([]rune(got)) != 160 || !strings.HasPrefix(got, strings.Repeat("é", 157)) {
		t.Fatalf("long title = %q (%d runes)", got, len([]rune(got)))
	}
}

func TestCleanStrings(t *testing.T) {
	got := cleanStrings([]string{" A ", "a", "B", "", "  "})
	if strings.Join(got, ",") != "A,B" {
		t.Fatalf("cleanStrings() = %v, want [A B]", got)
	}
}

func TestMergeStringsAndReferences(t *testing.T) {
	if got := mergeStrings([]string{"b"}, []string{" a ", "b", ""}); strings.Join(got, ",") != "a,b" {
		t.Fatalf("mergeStrings() = %v", got)
	}
	merged := mergeReferences(
		[]IntelReference{{URL: "https://a", Tags: []string{"Patch"}}},
		[]IntelReference{
			{URL: " https://A ", Source: "CVE.org", Tags: []string{"Exploit", "patch"}},
			{URL: ""},
			{URL: "https://b"},
		},
	)
	if len(merged) != 2 {
		t.Fatalf("mergeReferences() = %+v, want 2 entries", merged)
	}
	if merged[0].URL != "https://a" || merged[0].Source != "CVE.org" || strings.Join(merged[0].Tags, ",") != "Exploit,Patch,patch" {
		t.Fatalf("merged reference = %+v", merged[0])
	}
	if merged[1].URL != "https://b" {
		t.Fatalf("second reference = %+v", merged[1])
	}
}

func TestMergeProducts(t *testing.T) {
	merged := mergeProducts(
		[]AffectedProduct{{Vendor: "apache", Product: "http server", Versions: []string{"2.4.48"}}},
		[]AffectedProduct{
			{Vendor: "APACHE", Product: "http server", Versions: []string{"2.4.49", "2.4.48"}},
			{Vendor: "", Product: "", CPE: ""},
			{Vendor: "nginx", Product: "nginx", CPE: "cpe:/a:nginx:nginx:1.18.0"},
		},
	)
	if len(merged) != 2 {
		t.Fatalf("mergeProducts() = %+v, want 2 entries", merged)
	}
	if strings.Join(merged[0].Versions, ",") != "2.4.48,2.4.49" {
		t.Fatalf("merged versions = %v", merged[0].Versions)
	}
	if merged[1].Vendor != "nginx" {
		t.Fatalf("second product = %+v", merged[1])
	}
}

func TestMergeIntelRecords(t *testing.T) {
	publishedEarly := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	publishedLate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	modifiedEarly := time.Date(2023, 6, 1, 0, 0, 0, 0, time.UTC)
	modifiedLate := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)

	merged := mergeIntelRecords([]IntelRecord{
		{
			CVEID: "CVE-2024-0001", Description: "Apache HTTP Server RCE", CVSSScore: 5.0, CVSSVector: "v1",
			Severity: SeverityMedium, CWEIDs: []string{"CWE-79"}, Sources: []string{"nvd"},
			References:       []IntelReference{{URL: "https://a", Tags: []string{"Patch"}}},
			AffectedProducts: []AffectedProduct{{Vendor: "apache", Product: "http server"}},
			PublishedAt:      &publishedEarly, ModifiedAt: &modifiedEarly,
		},
		{
			CVEID: "CVE-2024-0001", Title: "Canonical Apache Title", CVSSScore: 9.8, CVSSVector: "v2", CVSSVersion: "3.1",
			Severity: SeverityCritical, CWEIDs: []string{"CWE-79", "CWE-89"}, Sources: []string{"cve_org"},
			References: []IntelReference{
				{URL: "https://a", Source: "CVE.org", Tags: []string{"Exploit"}},
				{URL: "https://b"},
			},
			AffectedProducts: []AffectedProduct{
				{Vendor: "apache", Product: "http server", Versions: []string{"2.4.49"}},
				{Vendor: "", Product: "", CPE: ""},
			},
			KEV: true, KEVDueDate: "2024-06-01", EPSSScore: 0.5, EPSSPercentile: 0.9,
			PublishedAt: &publishedLate, ModifiedAt: &modifiedLate,
		},
	})
	if merged.CVEID != "CVE-2024-0001" {
		t.Fatalf("CVEID = %q", merged.CVEID)
	}
	if merged.Title != "Canonical Apache Title" {
		t.Fatalf("Title = %q, want canonical title", merged.Title)
	}
	if merged.Description != "Apache HTTP Server RCE" {
		t.Fatalf("Description = %q, first non-empty description must win", merged.Description)
	}
	if merged.CVSSScore != 9.8 || merged.CVSSVector != "v2" || merged.CVSSVersion != "3.1" {
		t.Fatalf("CVSS fields = (%v, %q, %q)", merged.CVSSScore, merged.CVSSVector, merged.CVSSVersion)
	}
	if merged.Severity != SeverityCritical {
		t.Fatalf("Severity = %q", merged.Severity)
	}
	if strings.Join(merged.CWEIDs, ",") != "CWE-79,CWE-89" {
		t.Fatalf("CWEIDs = %v", merged.CWEIDs)
	}
	if strings.Join(merged.Sources, ",") != "cve_org,nvd" {
		t.Fatalf("Sources = %v", merged.Sources)
	}
	if len(merged.References) != 2 || strings.Join(merged.References[0].Tags, ",") != "Exploit,Patch" || merged.References[0].Source != "CVE.org" {
		t.Fatalf("References = %+v", merged.References)
	}
	if len(merged.AffectedProducts) != 1 || strings.Join(merged.AffectedProducts[0].Versions, ",") != "2.4.49" {
		t.Fatalf("AffectedProducts = %+v", merged.AffectedProducts)
	}
	if !merged.KEV || merged.KEVDueDate != "2024-06-01" || merged.EPSSScore != 0.5 || merged.EPSSPercentile != 0.9 {
		t.Fatalf("enrichment fields = %+v", merged)
	}
	if merged.PublishedAt == nil || !merged.PublishedAt.Equal(publishedEarly) {
		t.Fatalf("PublishedAt = %v, want earliest", merged.PublishedAt)
	}
	if merged.ModifiedAt == nil || !merged.ModifiedAt.Equal(modifiedLate) {
		t.Fatalf("ModifiedAt = %v, want latest (first record is later)", merged.ModifiedAt)
	}

	fallback := mergeIntelRecords([]IntelRecord{
		{},
		{CVEID: "CVE-2024-0002", Description: "Only a description is present", CVSSScore: 9.0, Severity: SeverityUnknown},
	})
	if fallback.Title != "Only a description is present" {
		t.Fatalf("fallback title = %q", fallback.Title)
	}
	if fallback.Severity != SeverityCritical {
		t.Fatalf("severity must fall back to CVSS: %q", fallback.Severity)
	}
}

func TestParseNVDMetrics(t *testing.T) {
	metrics := map[string][]nvdMetric{
		"cvssMetricV31": {
			{CVSSData: struct {
				BaseScore    float64 `json:"baseScore"`
				BaseSeverity string  `json:"baseSeverity"`
				VectorString string  `json:"vectorString"`
				Version      string  `json:"version"`
			}{BaseScore: 7.5, BaseSeverity: "HIGH", VectorString: "v31-low", Version: "3.1"}},
			{CVSSData: struct {
				BaseScore    float64 `json:"baseScore"`
				BaseSeverity string  `json:"baseSeverity"`
				VectorString string  `json:"vectorString"`
				Version      string  `json:"version"`
			}{BaseScore: 9.1, BaseSeverity: "CRITICAL", VectorString: "v31-high", Version: "3.1"}},
		},
		"cvssMetricV2": {
			{CVSSData: struct {
				BaseScore    float64 `json:"baseScore"`
				BaseSeverity string  `json:"baseSeverity"`
				VectorString string  `json:"vectorString"`
				Version      string  `json:"version"`
			}{BaseScore: 10, BaseSeverity: "HIGH", VectorString: "v2", Version: "2.0"}},
		},
	}
	score, vector, version, severity := parseNVDMetrics(metrics)
	if score != 9.1 || vector != "v31-high" || version != "3.1" || severity != "CRITICAL" {
		t.Fatalf("parseNVDMetrics() = (%v, %q, %q, %q)", score, vector, version, severity)
	}

	v40 := map[string][]nvdMetric{
		"cvssMetricV40": {{CVSSData: struct {
			BaseScore    float64 `json:"baseScore"`
			BaseSeverity string  `json:"baseSeverity"`
			VectorString string  `json:"vectorString"`
			Version      string  `json:"version"`
		}{BaseScore: 5.0, VectorString: "v40", Version: "4.0"}}},
		"cvssMetricV31": metrics["cvssMetricV31"],
	}
	score, vector, version, _ = parseNVDMetrics(v40)
	if score != 5.0 || vector != "v40" || version != "4.0" {
		t.Fatalf("parseNVDMetrics(v40 priority) = (%v, %q, %q)", score, vector, version)
	}

	if score, vector, version, severity := parseNVDMetrics(nil); score != 0 || vector != "" || version != "" || severity != "" {
		t.Fatalf("parseNVDMetrics(nil) = (%v, %q, %q, %q)", score, vector, version, severity)
	}
}

func TestNVDCVEToRecord(t *testing.T) {
	var cve nvdCVE
	raw := `{
		"id": " cve-2024-0001 ",
		"descriptions": [
			{"lang": "es", "value": "descripcion"},
			{"lang": "en", "value": "English description\nwith newline"}
		],
		"published": "2024-01-02T03:04:05.000",
		"lastModified": "2024-02-03T04:05:06Z",
		"metrics": {
			"cvssMetricV31": [{"cvssData": {"baseScore": 9.8, "baseSeverity": "CRITICAL", "vectorString": "AV:N", "version": "3.1"}}]
		},
		"weaknesses": [{"description": [{"lang": "en", "value": "CWE-89 and CWE-79"}]}],
		"configurations": [{"nodes": [{
			"cpeMatch": [{"criteria": "cpe:2.3:a:apache:http_server:2.4.49:*:*:*:*:*:*:*"}],
			"children": [{"cpeMatch": [{"criteria": "cpe:2.3:a:apache:tomcat:9.0.0:*:*:*:*:*:*:*"}]}]
		}]}],
		"references": [{"url": " https://example.com ", "source": " vendor ", "tags": ["Patch", "patch"]}]
	}`
	if err := json.Unmarshal([]byte(raw), &cve); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}
	record := nvdCVEToRecord(cve)
	if record.CVEID != "CVE-2024-0001" {
		t.Fatalf("CVEID = %q", record.CVEID)
	}
	if record.Description != "English description\nwith newline" {
		t.Fatalf("Description = %q", record.Description)
	}
	if record.Title != "English description with newline" {
		t.Fatalf("Title = %q", record.Title)
	}
	if record.CVSSScore != 9.8 || record.CVSSVector != "AV:N" || record.CVSSVersion != "3.1" || record.Severity != SeverityCritical {
		t.Fatalf("CVSS fields = %+v", record)
	}
	if strings.Join(record.CWEIDs, ",") != "CWE-79,CWE-89" {
		t.Fatalf("CWEIDs = %v", record.CWEIDs)
	}
	if len(record.AffectedProducts) != 2 {
		t.Fatalf("AffectedProducts = %+v", record.AffectedProducts)
	}
	if len(record.References) != 1 || record.References[0].URL != "https://example.com" ||
		record.References[0].Source != "vendor" || strings.Join(record.References[0].Tags, ",") != "Patch" {
		t.Fatalf("References = %+v", record.References)
	}
	if record.PublishedAt == nil || record.ModifiedAt == nil || record.PublishedAt.After(*record.ModifiedAt) {
		t.Fatalf("timestamps = (%v, %v)", record.PublishedAt, record.ModifiedAt)
	}
	if strings.Join(record.Sources, ",") != "nvd" {
		t.Fatalf("Sources = %v", record.Sources)
	}
}

func TestProductsFromCPEs(t *testing.T) {
	products := productsFromCPEs([]string{
		"cpe:2.3:a:apache:http_server:2.4.49:*:*:*:*:*:*:*",
		"cpe:2.3:a:apache:http_server:2.4.49:*:*:*:*:*:*:*",
		"cpe:2.3:a:apache:http_server:*:*:*:*:*:*:*:*",
		"cpe:2.3:a:apache:http_server:-:*:*:*:*:*:*:*",
		"cpe:/a:nginx:nginx:1.18.0",
	})
	if len(products) != 4 {
		t.Fatalf("productsFromCPEs() returned %d entries: %+v", len(products), products)
	}
	if strings.Join(products[0].Versions, ",") != "2.4.49" {
		t.Fatalf("first product versions = %v", products[0].Versions)
	}
	if len(products[1].Versions) != 0 || len(products[2].Versions) != 0 {
		t.Fatalf("wildcard/not-applicable versions must be dropped: %+v", products[1:3])
	}
	if products[3].Vendor != "nginx" || strings.Join(products[3].Versions, ",") != "1.18.0" {
		t.Fatalf("nginx product = %+v", products[3])
	}
}

func TestParseAnyCVSSAndNumberValue(t *testing.T) {
	var best struct {
		score    float64
		vector   string
		version  string
		severity string
	}
	parseAnyCVSS(map[string]any{
		"cvssV3_1": map[string]any{
			"baseScore": 9.8, "vectorString": "AV:N", "baseSeverity": "CRITICAL", "version": "3.1",
		},
		"nested": []any{map[string]any{"baseScore": 4.0, "vectorString": "low"}},
	}, &best)
	if best.score != 9.8 || best.vector != "AV:N" || best.severity != "CRITICAL" || best.version != "3.1" {
		t.Fatalf("parseAnyCVSS() = %+v", best)
	}

	var lower struct {
		score    float64
		vector   string
		version  string
		severity string
	}
	parseAnyCVSS(map[string]any{"cvssV3_1": map[string]any{"baseScore": "7.5", "version": "3.1"}}, &lower)
	if lower.score != 7.5 {
		t.Fatalf("string baseScore = %v, want 7.5", lower.score)
	}

	numberCases := []struct {
		value any
		want  float64
		ok    bool
	}{
		{float64(1.5), 1.5, true},
		{int(2), 2, true},
		{json.Number("3.5"), 3.5, true},
		{" 4.5 ", 4.5, true},
		{true, 0, false},
		{"abc", 0, false},
		{nil, 0, false},
	}
	for _, tc := range numberCases {
		got, ok := numberValue(tc.value)
		if got != tc.want || ok != tc.ok {
			t.Errorf("numberValue(%v) = (%v, %v), want (%v, %v)", tc.value, got, ok, tc.want, tc.ok)
		}
	}
}

func TestMapExtractionHelpers(t *testing.T) {
	data := map[string]any{"a": " first ", "b": "second", "n": 7.5, "empty": ""}
	if got := stringFromMap(data, "missing", "a"); got != "first" {
		t.Fatalf("stringFromMap() = %q", got)
	}
	if got := stringFromMap(data, "empty", "missing"); got != "" {
		t.Fatalf("stringFromMap(empty) = %q", got)
	}
	if got := floatFromMap(data, "missing", "n"); got != 7.5 {
		t.Fatalf("floatFromMap() = %v", got)
	}
	if got := floatFromMap(data, "missing"); got != 0 {
		t.Fatalf("floatFromMap(missing) = %v", got)
	}
	if got := stringsFromAny(" value "); strings.Join(got, ",") != "value" {
		t.Fatalf("stringsFromAny(string) = %v", got)
	}
	if got := stringsFromAny([]any{"a", 1, " b "}); strings.Join(got, ",") != "a,b" {
		t.Fatalf("stringsFromAny([]any) = %v", got)
	}
	if got := stringsFromAny([]string{"x", "y"}); strings.Join(got, ",") != "x,y" {
		t.Fatalf("stringsFromAny([]string) = %v", got)
	}
	if got := stringsFromAny(42); len(got) != 0 {
		t.Fatalf("stringsFromAny(int) = %v", got)
	}
}

func TestCIRCLMapToRecord(t *testing.T) {
	record := circlMapToRecord(map[string]any{
		"id":      "cve-2021-44228",
		"summary": "Log4Shell",
		"cvss3":   9.8, "cvss3-vector": "AV:N", "cvss": 5.0,
		"cwe":                      []any{"CWE-502", "not-a-cwe"},
		"vulnerable_configuration": []any{"cpe:/a:apache:log4j:2.14.1"},
		"references": []any{
			"https://example.com/advisory",
			map[string]any{"url": "https://example.com/exploit", "source": "vendor", "tags": []any{"Exploit"}},
		},
		"Published":     "2021-12-10T10:15:09Z",
		"last-modified": "2021-12-20T10:15:09Z",
	})
	if record.CVEID != "CVE-2021-44228" || record.Title != "Log4Shell" {
		t.Fatalf("unexpected record: %+v", record)
	}
	if record.CVSSScore != 9.8 || record.CVSSVector != "AV:N" || record.CVSSVersion != "3.1" || record.Severity != SeverityCritical {
		t.Fatalf("CVSS fields = %+v", record)
	}
	if strings.Join(record.CWEIDs, ",") != "CWE-502" {
		t.Fatalf("CWEIDs = %v", record.CWEIDs)
	}
	if len(record.AffectedProducts) != 1 || record.AffectedProducts[0].Product != "log4j" {
		t.Fatalf("AffectedProducts = %+v", record.AffectedProducts)
	}
	if len(record.References) != 2 || record.References[1].Tags[0] != "Exploit" {
		t.Fatalf("References = %+v", record.References)
	}
	if record.PublishedAt == nil || record.ModifiedAt == nil {
		t.Fatalf("timestamps = (%v, %v)", record.PublishedAt, record.ModifiedAt)
	}
	if strings.Join(record.Sources, ",") != "cve_circl" {
		t.Fatalf("Sources = %v", record.Sources)
	}

	legacy := circlMapToRecord(map[string]any{"id": "CVE-2020-0001", "cvss": 5.0, "cvss-vector": "AV:L", "severity": "medium"})
	if legacy.CVSSVersion != "2.0" || legacy.Severity != SeverityMedium {
		t.Fatalf("legacy CVSS mapping = %+v", legacy)
	}
	if invalid := circlMapToRecord(map[string]any{"id": "not-a-cve"}); invalid.CVEID != "" {
		t.Fatalf("invalid record = %+v, want zero value", invalid)
	}
}
