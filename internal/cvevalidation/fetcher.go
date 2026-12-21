package cvevalidation

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"cyberstrike-ai/internal/config"
)

const maxIntelResponseBytes = 16 << 20

var cwePattern = regexp.MustCompile(`(?i)CWE-\d+`)

type Fetcher struct {
	client *http.Client
	cfg    config.CVEValidationConfig
}

func NewFetcher(cfg config.CVEValidationConfig, client *http.Client) *Fetcher {
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	return &Fetcher{client: client, cfg: cfg.Normalize()}
}

func (f *Fetcher) timeoutContext(ctx context.Context) (context.Context, context.CancelFunc) {
	seconds := f.cfg.RequestTimeoutSeconds
	if seconds <= 0 {
		seconds = 15
	}
	return context.WithTimeout(ctx, time.Duration(seconds)*time.Second)
}

func (f *Fetcher) getJSON(ctx context.Context, rawURL string, headers map[string]string, out any) ([]byte, error) {
	reqCtx, cancel := f.timeoutContext(ctx)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "CyberStrikeAI-CVEValidation/1.0")
	for key, value := range headers {
		if value != "" {
			req.Header.Set(key, value)
		}
	}
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxIntelResponseBytes))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return body, fmt.Errorf("upstream %s returned HTTP %d", req.URL.Host, resp.StatusCode)
	}
	if err = json.Unmarshal(body, out); err != nil {
		return body, fmt.Errorf("invalid JSON from %s: %w", req.URL.Host, err)
	}
	return body, nil
}

func parseIntelTime(value string) *time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	for _, layout := range []string{
		time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05.000", "2006-01-02T15:04:05",
		"2006-01-02 15:04:05.999999999-07:00", "2006-01-02 15:04:05", "2006-01-02",
	} {
		if parsed, err := time.Parse(layout, value); err == nil {
			t := parsed.UTC()
			return &t
		}
	}
	return nil
}

type nvdResponse struct {
	Vulnerabilities []struct {
		CVE nvdCVE `json:"cve"`
	} `json:"vulnerabilities"`
	TotalResults int `json:"totalResults"`
}

type nvdCVE struct {
	ID           string                 `json:"id"`
	Descriptions []nvdDescription       `json:"descriptions"`
	Published    string                 `json:"published"`
	LastModified string                 `json:"lastModified"`
	Metrics      map[string][]nvdMetric `json:"metrics"`
	Weaknesses   []struct {
		Description []struct {
			Lang  string `json:"lang"`
			Value string `json:"value"`
		} `json:"description"`
	} `json:"weaknesses"`
	Configurations []nvdConfiguration `json:"configurations"`
	References     []struct {
		URL    string   `json:"url"`
		Source string   `json:"source"`
		Tags   []string `json:"tags"`
	} `json:"references"`
}

type nvdDescription struct {
	Lang  string `json:"lang"`
	Value string `json:"value"`
}

type nvdMetric struct {
	CVSSData struct {
		BaseScore    float64 `json:"baseScore"`
		BaseSeverity string  `json:"baseSeverity"`
		VectorString string  `json:"vectorString"`
		Version      string  `json:"version"`
	} `json:"cvssData"`
	BaseSeverity string `json:"baseSeverity"`
}

type nvdConfiguration struct {
	Nodes []nvdNode `json:"nodes"`
}

type nvdNode struct {
	CPEMatch []struct {
		Criteria string `json:"criteria"`
	} `json:"cpeMatch"`
	Children []nvdNode `json:"children"`
}

func collectNVDCPEs(nodes []nvdNode, out *[]string) {
	for _, node := range nodes {
		for _, item := range node.CPEMatch {
			if item.Criteria != "" {
				*out = append(*out, item.Criteria)
			}
		}
		collectNVDCPEs(node.Children, out)
	}
}

func parseNVDMetrics(metrics map[string][]nvdMetric) (score float64, vector, version, severity string) {
	order := []string{"cvssMetricV40", "cvssMetricV31", "cvssMetricV30", "cvssMetricV2"}
	for _, key := range order {
		entries := metrics[key]
		if len(entries) == 0 {
			continue
		}
		for _, entry := range entries {
			cvss := entry.CVSSData
			if cvss.BaseScore <= 0 {
				continue
			}
			if score == 0 || cvss.BaseScore > score {
				score = cvss.BaseScore
				vector = cvss.VectorString
				version = cvss.Version
				severity = cvss.BaseSeverity
				if severity == "" {
					severity = entry.BaseSeverity
				}
			}
		}
		if score > 0 {
			return score, vector, version, severity
		}
	}
	return score, vector, version, severity
}

func nvdCVEToRecord(cve nvdCVE) IntelRecord {
	record := IntelRecord{CVEID: strings.ToUpper(strings.TrimSpace(cve.ID)), Sources: []string{"nvd"}}
	for _, desc := range cve.Descriptions {
		if desc.Lang == "en" || record.Description == "" {
			record.Description = strings.TrimSpace(desc.Value)
			if desc.Lang == "en" {
				break
			}
		}
	}
	record.Title = summarizeTitle(record.Description)
	score, vector, version, severity := parseNVDMetrics(cve.Metrics)
	record.CVSSScore = score
	record.CVSSVector = vector
	record.CVSSVersion = version
	record.Severity = normalizeSeverity(severity)
	if record.Severity == SeverityUnknown {
		record.Severity = severityFromCVSS(score)
	}
	cwes := map[string]bool{}
	for _, weakness := range cve.Weaknesses {
		for _, desc := range weakness.Description {
			for _, match := range cwePattern.FindAllString(desc.Value, -1) {
				cwes[strings.ToUpper(match)] = true
			}
		}
	}
	record.CWEIDs = keysSorted(cwes)
	cpes := []string{}
	for _, configuration := range cve.Configurations {
		collectNVDCPEs(configuration.Nodes, &cpes)
	}
	record.AffectedProducts = productsFromCPEs(cpes)
	for _, ref := range cve.References {
		record.References = append(record.References, IntelReference{URL: strings.TrimSpace(ref.URL), Source: strings.TrimSpace(ref.Source), Tags: cleanStrings(ref.Tags)})
	}
	record.PublishedAt = parseIntelTime(cve.Published)
	record.ModifiedAt = parseIntelTime(cve.LastModified)
	return record
}

func productsFromCPEs(cpes []string) []AffectedProduct {
	seen := map[string]bool{}
	out := []AffectedProduct{}
	for _, cpe := range cpes {
		vendor, product, version := parseCPE(cpe)
		key := strings.ToLower(vendor + "|" + product + "|" + version)
		if seen[key] {
			continue
		}
		seen[key] = true
		entry := AffectedProduct{Vendor: vendor, Product: product, CPE: cpe}
		if version != "" && version != "*" && version != "-" {
			entry.Versions = []string{version}
		}
		out = append(out, entry)
	}
	return out
}

func (f *Fetcher) FetchNVDRecent(ctx context.Context, since, until time.Time, limit int) ([]IntelRecord, error) {
	if limit <= 0 {
		limit = f.cfg.MaxItemsPerSync
	}
	if limit > 100 {
		limit = 100
	}
	params := url.Values{}
	params.Set("lastModStartDate", since.UTC().Format("2006-01-02T15:04:05.000Z"))
	params.Set("lastModEndDate", until.UTC().Format("2006-01-02T15:04:05.000Z"))
	params.Set("resultsPerPage", strconv.Itoa(limit))
	params.Set("startIndex", "0")
	endpoint := strings.TrimRight(f.cfg.NVDBaseURL, "/") + "?" + params.Encode()
	var response nvdResponse
	headers := map[string]string{}
	if key := strings.TrimSpace(f.cfg.NVDAPIKey); key != "" {
		headers["apiKey"] = key
	}
	if _, err := f.getJSON(ctx, endpoint, headers, &response); err != nil {
		return nil, err
	}
	out := []IntelRecord{}
	for _, item := range response.Vulnerabilities {
		record := nvdCVEToRecord(item.CVE)
		if _, ok := NormalizeCVEID(record.CVEID); !ok {
			continue
		}
		out = append(out, record)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (f *Fetcher) FetchNVDByID(ctx context.Context, cveID string) (IntelRecord, error) {
	params := url.Values{}
	params.Set("cveId", cveID)
	endpoint := strings.TrimRight(f.cfg.NVDBaseURL, "/") + "?" + params.Encode()
	var response nvdResponse
	headers := map[string]string{}
	if key := strings.TrimSpace(f.cfg.NVDAPIKey); key != "" {
		headers["apiKey"] = key
	}
	if _, err := f.getJSON(ctx, endpoint, headers, &response); err != nil {
		return IntelRecord{}, err
	}
	if len(response.Vulnerabilities) == 0 {
		return IntelRecord{}, fmt.Errorf("NVD returned no record for %s", cveID)
	}
	return nvdCVEToRecord(response.Vulnerabilities[0].CVE), nil
}

type cveOrgEnvelope struct {
	CVEMetadata struct {
		CVEID         string `json:"cveId"`
		DatePublished string `json:"datePublished"`
		DateUpdated   string `json:"dateUpdated"`
	} `json:"cveMetadata"`
	Containers struct {
		CNA struct {
			Title        string `json:"title"`
			Descriptions []struct {
				Lang  string `json:"lang"`
				Value string `json:"value"`
			} `json:"descriptions"`
			Affected []struct {
				Vendor   string          `json:"vendor"`
				Product  string          `json:"product"`
				Versions json.RawMessage `json:"versions"`
			} `json:"affected"`
			ProblemTypes []struct {
				Descriptions []struct {
					Lang        string `json:"lang"`
					Description string `json:"description"`
					CWEID       string `json:"cweId"`
				} `json:"descriptions"`
			} `json:"problemTypes"`
			Metrics    json.RawMessage `json:"metrics"`
			References []struct {
				URL  string   `json:"url"`
				Name string   `json:"name"`
				Tags []string `json:"tags"`
			} `json:"references"`
		} `json:"cna"`
	} `json:"containers"`
}

func parseAnyCVSS(value any, best *struct {
	score    float64
	vector   string
	version  string
	severity string
}) {
	switch typed := value.(type) {
	case map[string]any:
		versionHint := ""
		for key := range typed {
			lower := strings.ToLower(key)
			if strings.HasPrefix(lower, "cvss") {
				versionHint = key
			}
		}
		if score, ok := numberValue(typed["baseScore"]); ok && score > 0 {
			vector, _ := typed["vectorString"].(string)
			severity, _ := typed["baseSeverity"].(string)
			version := strings.TrimPrefix(strings.TrimPrefix(versionHint, "cvss"), "_")
			version = strings.TrimPrefix(version, "V")
			if version == "" {
				version = fmt.Sprintf("%v", typed["version"])
			}
			if best.score == 0 || score > best.score {
				best.score = score
				best.vector = vector
				best.severity = severity
				best.version = version
			}
		}
		for _, child := range typed {
			parseAnyCVSS(child, best)
		}
	case []any:
		for _, child := range typed {
			parseAnyCVSS(child, best)
		}
	}
}

func numberValue(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case int:
		return float64(typed), true
	case json.Number:
		v, err := typed.Float64()
		return v, err == nil
	case string:
		v, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		return v, err == nil
	default:
		return 0, false
	}
}

func (f *Fetcher) FetchCVEOrg(ctx context.Context, cveID string) (IntelRecord, error) {
	endpoint := strings.TrimRight(f.cfg.CVEOrgBaseURL, "/") + "/" + url.PathEscape(cveID)
	var envelope cveOrgEnvelope
	if _, err := f.getJSON(ctx, endpoint, nil, &envelope); err != nil {
		return IntelRecord{}, err
	}
	record := IntelRecord{
		CVEID:   strings.ToUpper(strings.TrimSpace(envelope.CVEMetadata.CVEID)),
		Title:   strings.TrimSpace(envelope.Containers.CNA.Title),
		Sources: []string{"cve_org"},
	}
	if record.CVEID == "" {
		record.CVEID = strings.ToUpper(cveID)
	}
	for _, desc := range envelope.Containers.CNA.Descriptions {
		if desc.Lang == "en" || record.Description == "" {
			record.Description = strings.TrimSpace(desc.Value)
			if desc.Lang == "en" {
				break
			}
		}
	}
	if record.Title == "" {
		record.Title = summarizeTitle(record.Description)
	}
	if len(envelope.Containers.CNA.Metrics) > 0 && string(envelope.Containers.CNA.Metrics) != "null" {
		var parsed any
		if err := json.Unmarshal(envelope.Containers.CNA.Metrics, &parsed); err == nil {
			best := struct {
				score    float64
				vector   string
				version  string
				severity string
			}{}
			parseAnyCVSS(parsed, &best)
			record.CVSSScore = best.score
			record.CVSSVector = best.vector
			record.CVSSVersion = best.version
			record.Severity = normalizeSeverity(best.severity)
			if record.Severity == SeverityUnknown {
				record.Severity = severityFromCVSS(best.score)
			}
		}
	}
	cwes := map[string]bool{}
	for _, problem := range envelope.Containers.CNA.ProblemTypes {
		for _, desc := range problem.Descriptions {
			for _, match := range cwePattern.FindAllString(desc.Description+" "+desc.CWEID, -1) {
				cwes[strings.ToUpper(match)] = true
			}
		}
	}
	record.CWEIDs = keysSorted(cwes)
	for _, affected := range envelope.Containers.CNA.Affected {
		product := AffectedProduct{Vendor: strings.TrimSpace(affected.Vendor), Product: strings.TrimSpace(affected.Product)}
		var rawVersions []any
		if len(affected.Versions) > 0 {
			_ = json.Unmarshal(affected.Versions, &rawVersions)
		}
		for _, raw := range rawVersions {
			switch v := raw.(type) {
			case string:
				if v != "" {
					product.Versions = append(product.Versions, v)
				}
			case map[string]any:
				if version, ok := v["version"].(string); ok && version != "" {
					product.Versions = append(product.Versions, version)
				}
			}
		}
		product.Versions = uniqueSorted(product.Versions)
		if product.Vendor != "" || product.Product != "" {
			record.AffectedProducts = append(record.AffectedProducts, product)
		}
	}
	for _, ref := range envelope.Containers.CNA.References {
		record.References = append(record.References, IntelReference{URL: strings.TrimSpace(ref.URL), Source: strings.TrimSpace(ref.Name), Tags: cleanStrings(ref.Tags)})
	}
	record.PublishedAt = parseIntelTime(envelope.CVEMetadata.DatePublished)
	record.ModifiedAt = parseIntelTime(envelope.CVEMetadata.DateUpdated)
	if _, ok := NormalizeCVEID(record.CVEID); !ok {
		return IntelRecord{}, fmt.Errorf("CVE.org returned an invalid CVE record")
	}
	return record, nil
}

func stringFromMap(data map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := data[key].(string); ok && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func floatFromMap(data map[string]any, keys ...string) float64 {
	for _, key := range keys {
		if value, ok := numberValue(data[key]); ok {
			return value
		}
	}
	return 0
}

func stringsFromAny(value any) []string {
	out := []string{}
	switch typed := value.(type) {
	case string:
		if strings.TrimSpace(typed) != "" {
			out = append(out, strings.TrimSpace(typed))
		}
	case []any:
		for _, item := range typed {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
	case []string:
		out = append(out, typed...)
	}
	return out
}

func circlMapToRecord(data map[string]any) IntelRecord {
	record := IntelRecord{
		CVEID:       strings.ToUpper(stringFromMap(data, "id", "cve", "CVE")),
		Description: stringFromMap(data, "summary", "description"),
		Sources:     []string{"cve_circl"},
	}
	record.Title = summarizeTitle(record.Description)
	cvss3 := floatFromMap(data, "cvss3", "cvss3_score")
	cvss := floatFromMap(data, "cvss")
	if cvss3 > 0 {
		record.CVSSScore = cvss3
		record.CVSSVector = stringFromMap(data, "cvss3-vector", "cvss3_vector")
		record.CVSSVersion = "3.1"
	} else if cvss > 0 {
		record.CVSSScore = cvss
		record.CVSSVector = stringFromMap(data, "cvss-vector", "cvss_vector")
		record.CVSSVersion = "2.0"
	}
	record.Severity = severityFromCVSS(record.CVSSScore)
	if sev := normalizeSeverity(stringFromMap(data, "severity")); sev != SeverityUnknown {
		record.Severity = sev
	}
	cwes := map[string]bool{}
	for _, raw := range append(stringsFromAny(data["cwe"]), stringsFromAny(data["cwe_ids"])...) {
		for _, match := range cwePattern.FindAllString(raw, -1) {
			cwes[strings.ToUpper(match)] = true
		}
	}
	record.CWEIDs = keysSorted(cwes)
	cpes := append(stringsFromAny(data["vulnerable_configuration"]), stringsFromAny(data["cpes"])...)
	record.AffectedProducts = productsFromCPEs(cpes)
	if productsRaw, ok := data["affected_products"]; ok {
		if bytes, err := json.Marshal(productsRaw); err == nil {
			_ = json.Unmarshal(bytes, &record.AffectedProducts)
		}
	}
	for _, raw := range stringsFromAny(data["references"]) {
		record.References = append(record.References, IntelReference{URL: raw, Source: "cve.circl.lu"})
	}
	if refs, ok := data["references"].([]any); ok {
		for _, item := range refs {
			if mapped, ok := item.(map[string]any); ok {
				refURL := stringFromMap(mapped, "url", "href")
				if refURL != "" {
					record.References = append(record.References, IntelReference{URL: refURL, Source: stringFromMap(mapped, "source", "name"), Tags: stringsFromAny(mapped["tags"])})
				}
			}
		}
	}
	record.PublishedAt = parseIntelTime(stringFromMap(data, "Published", "published", "published_at"))
	record.ModifiedAt = parseIntelTime(stringFromMap(data, "Modified", "last-modified", "modified", "modified_at"))
	if _, ok := NormalizeCVEID(record.CVEID); !ok {
		return IntelRecord{}
	}
	return record
}

func (f *Fetcher) FetchCIRCLLatest(ctx context.Context, limit int) ([]IntelRecord, error) {
	if limit <= 0 {
		limit = f.cfg.MaxItemsPerSync
	}
	if limit > 100 {
		limit = 100
	}
	endpoint := strings.TrimRight(f.cfg.CIRCLBaseURL, "/") + "/api/last/" + strconv.Itoa(limit)
	var raw any
	if _, err := f.getJSON(ctx, endpoint, nil, &raw); err != nil {
		return nil, err
	}
	items := []any{}
	switch typed := raw.(type) {
	case []any:
		items = typed
	case map[string]any:
		if data, ok := typed["data"].([]any); ok {
			items = data
		} else if data, ok := typed["vulnerabilities"].([]any); ok {
			items = data
		}
	}
	out := []IntelRecord{}
	for _, item := range items {
		mapped, ok := item.(map[string]any)
		if !ok {
			continue
		}
		record := circlMapToRecord(mapped)
		if record.CVEID != "" {
			out = append(out, record)
		}
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (f *Fetcher) FetchCIRCLByID(ctx context.Context, cveID string) (IntelRecord, error) {
	endpoint := strings.TrimRight(f.cfg.CIRCLBaseURL, "/") + "/api/cve/" + url.PathEscape(cveID)
	var raw map[string]any
	if _, err := f.getJSON(ctx, endpoint, nil, &raw); err != nil {
		return IntelRecord{}, err
	}
	record := circlMapToRecord(raw)
	if record.CVEID == "" {
		return IntelRecord{}, fmt.Errorf("cve.circl.lu returned an invalid CVE record")
	}
	return record, nil
}

type KEVRecord struct {
	CVEID       string `json:"cveID"`
	Vendor      string `json:"vendorProject"`
	Product     string `json:"product"`
	DateAdded   string `json:"dateAdded"`
	DueDate     string `json:"dueDate"`
	Description string `json:"shortDescription"`
}

type kevFeed struct {
	Vulnerabilities []KEVRecord `json:"vulnerabilities"`
}

func (f *Fetcher) FetchKEV(ctx context.Context) (map[string]KEVRecord, error) {
	var feed kevFeed
	if _, err := f.getJSON(ctx, f.cfg.KEVFeedURL, nil, &feed); err != nil {
		return nil, err
	}
	out := map[string]KEVRecord{}
	for _, item := range feed.Vulnerabilities {
		id, ok := NormalizeCVEID(item.CVEID)
		if !ok {
			continue
		}
		item.CVEID = id
		out[id] = item
	}
	return out, nil
}

type EPSSRecord struct {
	CVEID      string
	Score      float64
	Percentile float64
}

func (f *Fetcher) FetchEPSS(ctx context.Context, cveIDs []string) (map[string]EPSSRecord, error) {
	out := map[string]EPSSRecord{}
	if len(cveIDs) == 0 {
		return out, nil
	}
	// FIRST EPSS supports comma-separated CVE queries; keep batches bounded.
	for start := 0; start < len(cveIDs); start += 100 {
		end := start + 100
		if end > len(cveIDs) {
			end = len(cveIDs)
		}
		batch := cveIDs[start:end]
		params := url.Values{}
		params.Set("cve", strings.Join(batch, ","))
		endpoint := strings.TrimRight(f.cfg.EPSSBaseURL, "/") + "?" + params.Encode()
		var response struct {
			Data []struct {
				CVE        string `json:"cve"`
				EPSS       string `json:"epss"`
				Percentile string `json:"percentile"`
			} `json:"data"`
		}
		if _, err := f.getJSON(ctx, endpoint, nil, &response); err != nil {
			return out, err
		}
		for _, item := range response.Data {
			id, ok := NormalizeCVEID(item.CVE)
			if !ok {
				continue
			}
			score, _ := strconv.ParseFloat(strings.TrimSpace(item.EPSS), 64)
			percentile, _ := strconv.ParseFloat(strings.TrimSpace(item.Percentile), 64)
			out[id] = EPSSRecord{CVEID: id, Score: score, Percentile: percentile}
		}
	}
	return out, nil
}

func summarizeTitle(description string) string {
	description = strings.TrimSpace(strings.ReplaceAll(description, "\n", " "))
	if description == "" {
		return ""
	}
	runes := []rune(description)
	if len(runes) > 160 {
		return string(runes[:157]) + "..."
	}
	return description
}

func cleanStrings(values []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[strings.ToLower(value)] {
			continue
		}
		seen[strings.ToLower(value)] = true
		out = append(out, value)
	}
	return out
}

// mergeIntelRecords merges multiple authoritative records for one CVE. Later
// records fill missing fields; canonical CVE.org data is preferred when
// present, while NVD metrics and reference tags complement it.
func mergeIntelRecords(records []IntelRecord) IntelRecord {
	var out IntelRecord
	for _, record := range records {
		if record.CVEID == "" {
			continue
		}
		out.CVEID = record.CVEID
		if out.Title == "" {
			out.Title = record.Title
		}
		if out.Description == "" || len(record.Description) > len(out.Description) {
			if out.Description == "" {
				out.Description = record.Description
			}
		}
		if record.Title != "" && (out.Title == "" || strings.EqualFold(out.Title, summarizeTitle(out.Description))) && !strings.EqualFold(record.Title, summarizeTitle(record.Description)) {
			out.Title = record.Title
		}
		if out.Description == "" {
			out.Description = record.Description
		}
		if record.CVSSScore > out.CVSSScore || (out.CVSSScore == 0 && record.CVSSScore > 0) {
			out.CVSSScore = record.CVSSScore
			out.CVSSVector = record.CVSSVector
			out.CVSSVersion = record.CVSSVersion
		}
		if severityRank(record.Severity) > severityRank(out.Severity) {
			out.Severity = record.Severity
		}
		out.CWEIDs = mergeStrings(out.CWEIDs, record.CWEIDs)
		out.References = mergeReferences(out.References, record.References)
		out.Sources = mergeStrings(out.Sources, record.Sources)
		if record.PublishedAt != nil && (out.PublishedAt == nil || record.PublishedAt.Before(*out.PublishedAt)) {
			t := *record.PublishedAt
			out.PublishedAt = &t
		}
		if record.ModifiedAt != nil && (out.ModifiedAt == nil || record.ModifiedAt.After(*out.ModifiedAt)) {
			t := *record.ModifiedAt
			out.ModifiedAt = &t
		}
		out.AffectedProducts = mergeProducts(out.AffectedProducts, record.AffectedProducts)
		if record.KEV {
			out.KEV = true
			if out.KEVDueDate == "" {
				out.KEVDueDate = record.KEVDueDate
			}
		}
		if record.EPSSScore > 0 {
			out.EPSSScore = record.EPSSScore
		}
		if record.EPSSPercentile > 0 {
			out.EPSSPercentile = record.EPSSPercentile
		}
	}
	if out.Title == "" {
		out.Title = summarizeTitle(out.Description)
	}
	if out.Severity == "" || out.Severity == SeverityUnknown {
		out.Severity = severityFromCVSS(out.CVSSScore)
	}
	out.Severity = normalizeSeverity(out.Severity)
	out.CWEIDs = uniqueSorted(out.CWEIDs)
	out.Sources = uniqueSorted(out.Sources)
	return out
}

func mergeStrings(existing, incoming []string) []string {
	for _, value := range incoming {
		value = strings.TrimSpace(value)
		if value != "" {
			existing = append(existing, value)
		}
	}
	return uniqueSorted(existing)
}

func mergeReferences(existing, incoming []IntelReference) []IntelReference {
	seen := map[string]int{}
	out := []IntelReference{}
	for _, ref := range append(existing, incoming...) {
		ref.URL = strings.TrimSpace(ref.URL)
		if ref.URL == "" {
			continue
		}
		if index, ok := seen[strings.ToLower(ref.URL)]; ok {
			out[index].Tags = mergeStrings(out[index].Tags, ref.Tags)
			if out[index].Source == "" {
				out[index].Source = ref.Source
			}
			continue
		}
		ref.Tags = uniqueSorted(cleanStrings(ref.Tags))
		seen[strings.ToLower(ref.URL)] = len(out)
		out = append(out, ref)
	}
	return out
}

func mergeProducts(existing, incoming []AffectedProduct) []AffectedProduct {
	keyOf := func(p AffectedProduct) string {
		return strings.ToLower(strings.TrimSpace(p.Vendor) + "|" + strings.TrimSpace(p.Product) + "|" + strings.TrimSpace(p.CPE))
	}
	index := map[string]int{}
	out := []AffectedProduct{}
	for _, product := range append(existing, incoming...) {
		if strings.TrimSpace(product.Vendor) == "" && strings.TrimSpace(product.Product) == "" && strings.TrimSpace(product.CPE) == "" {
			continue
		}
		key := keyOf(product)
		if existingIndex, ok := index[key]; ok {
			out[existingIndex].Versions = mergeStrings(out[existingIndex].Versions, product.Versions)
			continue
		}
		index[key] = len(out)
		product.Versions = mergeStrings(product.Versions, nil)
		out = append(out, product)
	}
	return out
}
