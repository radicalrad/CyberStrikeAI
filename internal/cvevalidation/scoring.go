package cvevalidation

import (
	"fmt"
	"math"
	"net"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"cyberstrike-ai/internal/config"
)

var (
	cveIDPattern     = regexp.MustCompile(`^CVE-\d{4}-\d{4,7}$`)
	techniquePattern = regexp.MustCompile(`^T\d{4}(?:\.\d{3})?$`)
	versionPattern   = regexp.MustCompile(`\d+(?:\.\d+){1,3}`)
)

func NormalizeCVEID(value string) (string, bool) {
	value = strings.ToUpper(strings.TrimSpace(value))
	if !cveIDPattern.MatchString(value) {
		return "", false
	}
	return value, true
}

func normalizeSeverity(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case SeverityCritical:
		return SeverityCritical
	case SeverityHigh:
		return SeverityHigh
	case SeverityMedium:
		return SeverityMedium
	case SeverityLow:
		return SeverityLow
	case SeverityInfo, "none":
		return SeverityInfo
	default:
		return SeverityUnknown
	}
}

func severityFromCVSS(score float64) string {
	switch {
	case score >= 9.0:
		return SeverityCritical
	case score >= 7.0:
		return SeverityHigh
	case score >= 4.0:
		return SeverityMedium
	case score > 0:
		return SeverityLow
	default:
		return SeverityUnknown
	}
}

func severityWeight(severity string, cvss float64) int {
	if cvss >= 9 {
		return 35
	}
	if cvss >= 7 {
		return 25
	}
	if cvss >= 4 {
		return 12
	}
	if cvss > 0 {
		return 5
	}
	switch normalizeSeverity(severity) {
	case SeverityCritical:
		return 35
	case SeverityHigh:
		return 25
	case SeverityMedium:
		return 12
	case SeverityLow:
		return 5
	default:
		return 0
	}
}

func hasExploitReference(record IntelRecord) bool {
	for _, ref := range record.References {
		urlText := strings.ToLower(ref.URL)
		if strings.Contains(urlText, "exploit-db.com") || strings.Contains(urlText, "metasploit") || strings.Contains(urlText, "packetstormsecurity") {
			return true
		}
		for _, tag := range ref.Tags {
			tag = strings.ToLower(strings.TrimSpace(tag))
			if tag == "exploit" || strings.Contains(tag, "exploit") || strings.Contains(tag, "known exploited") {
				return true
			}
		}
		source := strings.ToLower(ref.Source)
		if strings.Contains(source, "exploit") || strings.Contains(source, "metasploit") || strings.Contains(source, "exploit-db") {
			return true
		}
	}
	return false
}

// ComputeExploitationStatus derives exploitation evidence from upstream
// enrichment. Active exploitation requires an authoritative KEV/exploitation
// record; near-term probability captures EPSS or exploit references.
func ComputeExploitationStatus(record IntelRecord) string {
	if record.KEV {
		return ExploitationActive
	}
	if record.EPSSScore >= 0.1 || hasExploitReference(record) {
		return ExploitationLikely
	}
	return ExploitationUnproven
}

// ComputePriorityScore produces a transparent 0-100 score and tier. Active
// exploitation and near-term likelihood carry more weight than static CVSS.
func ComputePriorityScore(record IntelRecord) (int, string) {
	score := severityWeight(record.Severity, record.CVSSScore)
	switch record.ExploitationStatus {
	case ExploitationActive:
		score += 40
	case ExploitationLikely:
		score += 25
	default:
		score += 5
	}
	if record.EPSSScore >= 0.5 {
		score += 15
	} else if record.EPSSScore >= 0.1 {
		score += 10
	} else if record.EPSSScore >= 0.01 {
		score += 4
	}
	if hasExploitReference(record) {
		score += 10
	}
	if score > 100 {
		score = 100
	}
	if score < 0 {
		score = 0
	}
	tier := TierLow
	switch {
	case score >= 75:
		tier = TierCritical
	case score >= 55:
		tier = TierHigh
	case score >= 35:
		tier = TierMedium
	}
	return score, tier
}

func tierRank(tier string) int {
	switch tier {
	case TierCritical:
		return 1
	case TierHigh:
		return 2
	case TierMedium:
		return 3
	default:
		return 4
	}
}

func shouldAutoQueue(autoQueue bool, maxTier int, tier string) bool {
	if !autoQueue {
		return false
	}
	return tierRank(tier) <= maxTier
}

func formatFloat(value float64) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return "0"
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func severityRank(severity string) int {
	switch normalizeSeverity(severity) {
	case SeverityCritical:
		return 5
	case SeverityHigh:
		return 4
	case SeverityMedium:
		return 3
	case SeverityLow:
		return 2
	case SeverityInfo:
		return 1
	default:
		return 0
	}
}

type matchAsset struct {
	ID             string
	ProjectID      string
	ProjectName    string
	Host           string
	IP             string
	Port           int
	Domain         string
	Protocol       string
	Title          string
	Server         string
	BusinessSystem string
	Department     string
	Environment    string
	Criticality    string
	SourceQuery    string
	Tags           []string
	Status         string
}

type assetMatchResult struct {
	AssetID    string
	Confidence float64
	Evidence   map[string]any
}

var assetMatchStopWords = map[string]bool{
	"the": true, "and": true, "for": true, "with": true, "from": true, "this": true, "that": true,
	"server": true, "software": true, "system": true, "systems": true, "linux": true, "windows": true,
	"http": false, "https": false, "applications": true, "network": true,
	"device": true, "devices": true, "firmware": true, "before": true, "through": true, "versions": true,
	"version": true, "vulnerability": true, "vulnerabilities": true, "remote": true, "code": true,
	"execution": true, "allows": true, "attackers": true, "authenticated": true, "unauthenticated": true,
	"via": true, "all": true, "multiple": true, "some": true, "user": true, "users": true,
	"could": true, "may": true, "using": true, "used": true, "component": true, "components": true,
	"product": true, "products": true, "vendor": true, "edition": true, "community": true, "enterprise": true,
	"platform": true, "module": true, "modules": true, "plugin": true, "plugins": true, "tool": true,
	"management": true, "service": true, "services": true, "web": true, "app": true, "application": true,
	"internet": true, "cloud": true, "proxy": true, "gateway": true, "router": true, "switch": true,
	"mobile": true, "client": true, "desktop": true, "driver": true, "drivers": true, "library": true,
	"framework": true, "package": true, "packages": true, "project": true, "release": true, "releases": true,
	"after": true, "earlier": true, "later": true, "prior": true, "contain": true,
}

func tokenize(value string) []string {
	value = strings.ToLower(value)
	fields := strings.FieldsFunc(value, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if len(field) < 2 {
			continue
		}
		out = append(out, field)
	}
	return out
}

func meaningfulTokens(value string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, token := range tokenize(value) {
		if len(token) < 3 || assetMatchStopWords[token] || seen[token] {
			continue
		}
		seen[token] = true
		out = append(out, token)
	}
	return out
}

func parseCPE(cpe string) (vendor, product, version string) {
	parts := strings.Split(strings.TrimSpace(cpe), ":")
	if len(parts) < 4 {
		return "", "", ""
	}
	if parts[0] == "cpe" && len(parts) >= 6 && parts[1] == "2.3" {
		// cpe:2.3:part:vendor:product:version:...
		return strings.ReplaceAll(parts[3], "_", " "), strings.ReplaceAll(parts[4], "_", " "), parts[5]
	}
	if strings.HasPrefix(cpe, "cpe:/") && len(parts) >= 4 {
		// cpe:/part:vendor:product:version
		return strings.ReplaceAll(parts[2], "_", " "), strings.ReplaceAll(parts[3], "_", " "), safeIndex(parts, 4)
	}
	return "", "", ""
}

func safeIndex(values []string, index int) string {
	if index < 0 || index >= len(values) {
		return ""
	}
	return values[index]
}

func productTerms(product AffectedProduct) (vendorTokens, productTokens []string) {
	vendor, prod, _ := parseCPE(product.CPE)
	if strings.TrimSpace(product.Vendor) == "" {
		product.Vendor = vendor
	}
	if strings.TrimSpace(product.Product) == "" {
		product.Product = prod
	}
	vendorTokens = meaningfulTokens(product.Vendor)
	productTokens = meaningfulTokens(product.Product)
	return vendorTokens, productTokens
}

func matchProductAgainstAsset(product AffectedProduct, asset matchAsset) (float64, map[string]any, bool) {
	vendorTokens, productTokens := productTerms(product)
	if len(productTokens) == 0 && len(vendorTokens) == 0 {
		return 0, nil, false
	}
	fieldValues := map[string]string{
		"host": asset.Host, "ip": asset.IP, "domain": asset.Domain, "title": asset.Title,
		"server": asset.Server, "business_system": asset.BusinessSystem, "department": asset.Department,
		"environment": asset.Environment, "project": asset.ProjectName, "tags": strings.Join(asset.Tags, " "),
		"source_query": asset.SourceQuery,
	}
	tokenFields := map[string]map[string]bool{}
	for field, value := range fieldValues {
		set := map[string]bool{}
		for _, token := range tokenize(value) {
			set[token] = true
		}
		tokenFields[field] = set
	}
	matchingProduct := []string{}
	matchedFields := map[string]bool{}
	for _, token := range productTokens {
		for field, set := range tokenFields {
			if set[token] {
				matchingProduct = append(matchingProduct, token)
				matchedFields[field] = true
				break
			}
		}
	}
	if len(matchingProduct) == 0 {
		// If no product name was provided (for example CPE-only or vendor-only
		// records), fall back to vendor matching. Otherwise a vendor-only match
		// is too weak to queue active validation.
		if len(productTokens) > 0 {
			return 0, nil, false
		}
		matchingVendor := []string{}
		for _, token := range vendorTokens {
			for field, set := range tokenFields {
				if set[token] {
					matchingVendor = append(matchingVendor, token)
					matchedFields[field] = true
					break
				}
			}
		}
		if len(matchingVendor) == 0 {
			return 0, nil, false
		}
		confidence := 0.66
		if len(matchingVendor) > 1 {
			confidence = 0.76
		}
		if asset.Criticality == "critical" || asset.Criticality == "high" {
			confidence += 0.02
		}
		if confidence > 0.98 {
			confidence = 0.98
		}
		evidence := map[string]any{
			"reason": "vendor_token_match", "product": product.Product, "vendor": product.Vendor,
			"matched_tokens": uniqueSorted(matchingVendor), "matched_fields": keysSorted(matchedFields),
			"cpe": product.CPE,
		}
		if asset.Criticality != "" {
			evidence["asset_criticality"] = asset.Criticality
		}
		return confidence, evidence, true
	}
	matchingVendor := []string{}
	for _, token := range vendorTokens {
		for field, set := range tokenFields {
			if set[token] {
				matchingVendor = append(matchingVendor, token)
				matchedFields[field] = true
				break
			}
		}
	}
	confidence := 0.72
	reason := "product_token_match"
	if len(matchingProduct) > 1 {
		confidence += 0.08
	}
	if len(matchingVendor) > 0 {
		confidence += 0.12
		reason = "vendor_and_product_token_match"
	}
	// If asset text contains a version listed in the affected product, add
	// evidence and confidence; absence of structured versions never blocks a
	// product-name match.
	haystack := strings.ToLower(strings.Join([]string{asset.Title, asset.Server, asset.TagsString(), asset.SourceQuery}, " "))
	versionEvidence := []string{}
	for _, version := range product.Versions {
		version = strings.TrimSpace(version)
		if version == "" || version == "*" || strings.ContainsAny(version, "<>=,") {
			continue
		}
		if strings.Contains(haystack, strings.ToLower(version)) {
			versionEvidence = append(versionEvidence, version)
		}
	}
	if len(versionEvidence) > 0 {
		confidence += 0.04
	}
	if asset.Criticality == "critical" || asset.Criticality == "high" {
		confidence += 0.02
	}
	if confidence > 0.98 {
		confidence = 0.98
	}
	if confidence < 0.5 {
		confidence = 0.5
	}
	evidence := map[string]any{
		"reason": reason, "product": product.Product, "vendor": product.Vendor,
		"matched_tokens": uniqueSorted(append(append([]string{}, matchingProduct...), matchingVendor...)),
		"matched_fields": keysSorted(matchedFields), "cpe": product.CPE,
	}
	if len(versionEvidence) > 0 {
		evidence["matched_versions"] = uniqueSorted(versionEvidence)
	}
	if asset.Criticality != "" {
		evidence["asset_criticality"] = asset.Criticality
	}
	return confidence, evidence, true
}

func (a matchAsset) TagsString() string { return strings.Join(a.Tags, " ") }

func uniqueSorted(values []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func keysSorted(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for key, present := range set {
		if present {
			out = append(out, key)
		}
	}
	sort.Strings(out)
	return out
}

func matchAssetsForRecord(record IntelRecord, assets []matchAsset) []assetMatchResult {
	best := map[string]assetMatchResult{}
	for _, product := range record.AffectedProducts {
		for _, asset := range assets {
			if strings.EqualFold(asset.Status, "inactive") {
				continue
			}
			confidence, evidence, ok := matchProductAgainstAsset(product, asset)
			if !ok {
				continue
			}
			existing, found := best[asset.ID]
			if !found || confidence > existing.Confidence {
				best[asset.ID] = assetMatchResult{AssetID: asset.ID, Confidence: confidence, Evidence: evidence}
			}
		}
	}
	out := make([]assetMatchResult, 0, len(best))
	for _, result := range best {
		out = append(out, result)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Confidence == out[j].Confidence {
			return out[i].AssetID < out[j].AssetID
		}
		return out[i].Confidence > out[j].Confidence
	})
	return out
}

func buildTarget(asset matchAsset) (targetURL, scheme, host string, port int, err error) {
	rawHost := strings.TrimSpace(asset.Host)
	if rawHost == "" {
		rawHost = strings.TrimSpace(asset.Domain)
	}
	if rawHost == "" {
		rawHost = strings.TrimSpace(asset.IP)
	}
	if rawHost == "" {
		return "", "", "", 0, fmt.Errorf("asset has no target host")
	}
	protocol := strings.ToLower(strings.TrimSpace(asset.Protocol))
	if strings.Contains(rawHost, "://") {
		parsed, parseErr := url.Parse(rawHost)
		if parseErr != nil || parsed.Hostname() == "" || parsed.User != nil {
			return "", "", "", 0, fmt.Errorf("asset host URL is invalid")
		}
		rawHost = parsed.Hostname()
		if protocol == "" {
			protocol = strings.ToLower(parsed.Scheme)
		}
		if asset.Port == 0 && parsed.Port() != "" {
			asset.Port, _ = strconv.Atoi(parsed.Port())
		}
		if parsed.Path != "" && parsed.Path != "/" {
			return "", "", "", 0, fmt.Errorf("asset URL must not include a path")
		}
	}
	host = strings.Trim(rawHost, "[]")
	// A host value may still be host:port.
	if h, p, splitErr := net.SplitHostPort(rawHost); splitErr == nil {
		host = strings.Trim(h, "[]")
		if asset.Port == 0 {
			asset.Port, _ = strconv.Atoi(p)
		}
	}
	if host == "" || strings.ContainsAny(host, "/\\ \t\r\n") {
		return "", "", "", 0, fmt.Errorf("asset host is invalid")
	}
	if protocol == "" {
		if asset.Port == 443 {
			protocol = "https"
		} else {
			protocol = "http"
		}
	}
	if protocol != "http" && protocol != "https" {
		return "", "", "", 0, fmt.Errorf("asset protocol must be http or https")
	}
	if asset.Port <= 0 || asset.Port > 65535 {
		if protocol == "https" {
			asset.Port = 443
		} else {
			asset.Port = 80
		}
	}
	hostPort := host
	defaultPort := (protocol == "http" && asset.Port == 80) || (protocol == "https" && asset.Port == 443)
	if !defaultPort {
		hostPort = net.JoinHostPort(host, strconv.Itoa(asset.Port))
	} else if strings.Contains(host, ":") {
		hostPort = "[" + host + "]"
	}
	base := url.URL{Scheme: protocol, Host: hostPort, Path: "/"}
	return base.String(), protocol, strings.ToLower(host), asset.Port, nil
}

func normalizePlan(plan []ValidationPlanAction, cfg config.CVEValidationConfig) ([]ValidationPlanAction, error) {
	if len(plan) == 0 {
		timeout := 10
		if cfg.RequestTimeoutSeconds > 0 && cfg.RequestTimeoutSeconds < timeout {
			timeout = cfg.RequestTimeoutSeconds
		}
		return []ValidationPlanAction{{Name: "safe-reachability-probe", Method: "GET", Path: "/", TimeoutSeconds: timeout, TechniqueIDs: []string{"T1595"}}}, nil
	}
	if len(plan) > cfg.MaxActionsPerRun {
		return nil, fmt.Errorf("%w: validation plan exceeds max_actions_per_run (%d)", ErrInvalid, cfg.MaxActionsPerRun)
	}
	out := make([]ValidationPlanAction, 0, len(plan))
	blockedHeaders := map[string]bool{
		"host": true, "connection": true, "content-length": true, "transfer-encoding": true,
		"upgrade": true, "expect": true, "proxy-authorization": true, "proxy-connection": true,
	}
	for index, action := range plan {
		method := strings.ToUpper(strings.TrimSpace(action.Method))
		if method == "" {
			method = "GET"
		}
		if method != "GET" && method != "HEAD" {
			return nil, fmt.Errorf("%w: action %d method must be GET or HEAD", ErrInvalid, index+1)
		}
		path := strings.TrimSpace(action.Path)
		if path == "" {
			path = "/"
		}
		if !strings.HasPrefix(path, "/") || len(path) > 512 || strings.ContainsAny(path, "\r\n\t ") || strings.Contains(path, "..") || strings.HasPrefix(path, "//") {
			return nil, fmt.Errorf("%w: action %d path must be a single relative path without traversal", ErrInvalid, index+1)
		}
		if parsed, err := url.Parse(path); err != nil || parsed.Host != "" || parsed.Scheme != "" {
			return nil, fmt.Errorf("%w: action %d path is invalid", ErrInvalid, index+1)
		}
		timeout := action.TimeoutSeconds
		if timeout == 0 {
			timeout = 10
			if cfg.RequestTimeoutSeconds > 0 && cfg.RequestTimeoutSeconds < timeout {
				timeout = cfg.RequestTimeoutSeconds
			}
		}
		if timeout < 1 || timeout > 30 {
			return nil, fmt.Errorf("%w: action %d timeout must be between 1 and 30 seconds", ErrInvalid, index+1)
		}
		headers := map[string]string{}
		if len(action.Headers) > 10 {
			return nil, fmt.Errorf("%w: action %d has too many custom headers", ErrInvalid, index+1)
		}
		for key, value := range action.Headers {
			key = strings.TrimSpace(key)
			value = strings.TrimSpace(value)
			if key == "" || len(key) > 80 || len(value) > 512 || strings.ContainsAny(key+value, "\r\n") {
				return nil, fmt.Errorf("%w: action %d contains an invalid header", ErrInvalid, index+1)
			}
			lower := strings.ToLower(key)
			if blockedHeaders[lower] || strings.HasPrefix(lower, "proxy-") || lower == "cookie" || lower == "authorization" {
				return nil, fmt.Errorf("%w: action %d header %s is not allowed", ErrInvalid, index+1, key)
			}
			for _, r := range key {
				if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-_.", r)) {
					return nil, fmt.Errorf("%w: action %d header name is invalid", ErrInvalid, index+1)
				}
			}
			headers[key] = value
		}
		techniques := []string{}
		for _, id := range action.TechniqueIDs {
			id = strings.ToUpper(strings.TrimSpace(id))
			if id == "" {
				continue
			}
			if !techniquePattern.MatchString(id) {
				return nil, fmt.Errorf("%w: action %d technique ID %q is invalid", ErrInvalid, index+1, id)
			}
			techniques = append(techniques, id)
		}
		name := strings.TrimSpace(action.Name)
		if name == "" {
			name = fmt.Sprintf("probe-%d", index+1)
		}
		if len([]rune(name)) > 80 {
			name = string([]rune(name)[:80])
		}
		out = append(out, ValidationPlanAction{Name: name, Method: method, Path: path, Headers: headers, TimeoutSeconds: timeout, TechniqueIDs: uniqueSorted(techniques)})
	}
	return out, nil
}

func versionMatches(a, b string) bool {
	av := versionPattern.FindString(a)
	bv := versionPattern.FindString(b)
	return av != "" && bv != "" && av == bv
}
