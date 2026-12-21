package cvevalidation

import (
	"errors"
	"time"
)

const (
	SeverityCritical = "critical"
	SeverityHigh     = "high"
	SeverityMedium   = "medium"
	SeverityLow      = "low"
	SeverityInfo     = "info"
	SeverityUnknown  = "unknown"

	TierCritical = "critical"
	TierHigh     = "high"
	TierMedium   = "medium"
	TierLow      = "low"

	ExploitationActive   = "active"
	ExploitationLikely   = "likely"
	ExploitationUnproven = "unproven"

	MatchStatusUnmatched = "unmatched"
	MatchStatusMatched   = "matched"

	RequestStatusAwaitingApproval    = "awaiting_approval"
	RequestStatusQueued              = "queued"
	RequestStatusRunning             = "running"
	RequestStatusAwaitingMeasurement = "awaiting_measurement"
	RequestStatusCompleted           = "completed"
	RequestStatusRejected            = "rejected"
	RequestStatusCancelled           = "cancelled"
	RequestStatusFailed              = "failed"

	RequestModeBaseline   = "baseline"
	RequestModeValidation = "validation"
	RequestModeRetest     = "retest"

	VerdictPending      = "pending"
	VerdictBlocked      = "blocked"
	VerdictDetected     = "detected"
	VerdictMissed       = "missed"
	VerdictPartial      = "partial"
	VerdictNotMonitored = "not_monitored"
	VerdictInconclusive = "inconclusive"

	DispositionBlocked  = "blocked"
	DispositionDetected = "detected"
	DispositionAllowed  = "allowed"
	DispositionUnknown  = "unknown"

	DetectionKindSIEM = "siem"
	DetectionKindEDR  = "edr"
	DetectionKindWAF  = "waf"

	DetectionEventFired      = "fired"
	DetectionEventResolved   = "resolved"
	DetectionEventSuppressed = "suppressed"

	GapKindVisibility        = "visibility_gap"
	GapKindDetection         = "detection_gap"
	GapKindPartial           = "partial_coverage"
	GapStatusOpen            = "open"
	GapStatusInProgress      = "in_progress"
	GapStatusTuned           = "tuned"
	GapStatusRetestRequested = "retest_requested"
	GapStatusRetestPassed    = "retest_passed"
	GapStatusRetestFailed    = "retest_failed"
	GapStatusAcceptedRisk    = "accepted_risk"

	ActionStatusCompleted = "completed"
	ActionStatusError     = "error"
	ActionStatusBlocked   = "blocked"

	SourceAdapterGeneric = "generic"
)

var (
	ErrDisabled   = errors.New("CVE-driven validation is disabled")
	ErrNotFound   = errors.New("record not found")
	ErrInvalid    = errors.New("invalid input")
	ErrConflict   = errors.New("record state changed")
	ErrSourceAuth = errors.New("invalid detection source credentials")
	ErrLimit      = errors.New("limit reached")
)

type AffectedProduct struct {
	Vendor   string   `json:"vendor,omitempty"`
	Product  string   `json:"product,omitempty"`
	Versions []string `json:"versions,omitempty"`
	CPE      string   `json:"cpe,omitempty"`
}

type IntelReference struct {
	URL    string   `json:"url"`
	Source string   `json:"source,omitempty"`
	Tags   []string `json:"tags,omitempty"`
}

type IntelRecord struct {
	CVEID              string            `json:"cve_id"`
	Title              string            `json:"title"`
	Description        string            `json:"description"`
	Severity           string            `json:"severity"`
	CVSSScore          float64           `json:"cvss_score"`
	CVSSVector         string            `json:"cvss_vector"`
	CVSSVersion        string            `json:"cvss_version"`
	ExploitationStatus string            `json:"exploitation_status"`
	KEV                bool              `json:"kev"`
	KEVDueDate         string            `json:"kev_due_date,omitempty"`
	EPSSScore          float64           `json:"epss_score"`
	EPSSPercentile     float64           `json:"epss_percentile"`
	CWEIDs             []string          `json:"cwe_ids"`
	AffectedProducts   []AffectedProduct `json:"affected_products"`
	References         []IntelReference  `json:"references"`
	Sources            []string          `json:"sources"`
	PublishedAt        *time.Time        `json:"published_at,omitempty"`
	ModifiedAt         *time.Time        `json:"modified_at,omitempty"`
	LastSyncedAt       time.Time         `json:"last_synced_at"`
	MatchStatus        string            `json:"match_status"`
	MatchCount         int               `json:"match_count"`
	PriorityScore      int               `json:"priority_score"`
	PriorityTier       string            `json:"priority_tier"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
}

type AssetMatch struct {
	CVEID         string         `json:"cve_id"`
	AssetID       string         `json:"asset_id"`
	ProjectID     string         `json:"project_id,omitempty"`
	ProjectName   string         `json:"project_name,omitempty"`
	AssetHost     string         `json:"asset_host,omitempty"`
	AssetIP       string         `json:"asset_ip,omitempty"`
	AssetPort     int            `json:"asset_port,omitempty"`
	AssetProtocol string         `json:"asset_protocol,omitempty"`
	AssetTitle    string         `json:"asset_title,omitempty"`
	AssetServer   string         `json:"asset_server,omitempty"`
	Criticality   string         `json:"criticality,omitempty"`
	Environment   string         `json:"environment,omitempty"`
	Confidence    float64        `json:"confidence"`
	Evidence      map[string]any `json:"evidence"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

type IntelDetail struct {
	Intel  IntelRecord  `json:"intel"`
	Assets []AssetMatch `json:"assets"`
}

type IntelFilter struct {
	Query        string
	PriorityTier string
	Severity     string
	Exploitation string
	MatchStatus  string
	Offset       int
	Limit        int
}

type IntelPage struct {
	Items   []IntelRecord `json:"items"`
	Total   int           `json:"total"`
	Offset  int           `json:"offset"`
	Limit   int           `json:"limit"`
	HasMore bool          `json:"has_more"`
}

type ValidationPlanAction struct {
	Name           string            `json:"name"`
	Method         string            `json:"method"`
	Path           string            `json:"path"`
	Headers        map[string]string `json:"headers,omitempty"`
	TimeoutSeconds int               `json:"timeout_seconds,omitempty"`
	TechniqueIDs   []string          `json:"technique_ids,omitempty"`
}

type ValidationRequest struct {
	ID                 string                 `json:"id"`
	CVEID              string                 `json:"cve_id"`
	AssetID            string                 `json:"asset_id"`
	ProjectID          string                 `json:"project_id,omitempty"`
	OwnerUserID        string                 `json:"owner_user_id,omitempty"`
	Mode               string                 `json:"mode"`
	Status             string                 `json:"status"`
	RequestSource      string                 `json:"request_source"`
	RiskTier           string                 `json:"risk_tier"`
	PriorityScore      int                    `json:"priority_score"`
	AttributionMarker  string                 `json:"attribution_marker"`
	TargetURL          string                 `json:"target_url"`
	AllowedHost        string                 `json:"allowed_host"`
	AllowedPort        int                    `json:"allowed_port"`
	AllowedScheme      string                 `json:"allowed_scheme"`
	AllowedMethods     []string               `json:"allowed_methods"`
	Plan               []ValidationPlanAction `json:"plan"`
	Safety             map[string]any         `json:"safety"`
	WindowStartHourUTC int                    `json:"window_start_hour_utc"`
	WindowEndHourUTC   int                    `json:"window_end_hour_utc"`
	BaselineIsolated   bool                   `json:"baseline_isolated"`
	ApprovedBy         string                 `json:"approved_by,omitempty"`
	ApprovedAt         *time.Time             `json:"approved_at,omitempty"`
	RejectedBy         string                 `json:"rejected_by,omitempty"`
	RejectedAt         *time.Time             `json:"rejected_at,omitempty"`
	RejectionReason    string                 `json:"rejection_reason,omitempty"`
	StartedAt          *time.Time             `json:"started_at,omitempty"`
	FinishedAt         *time.Time             `json:"finished_at,omitempty"`
	MeasurementDueAt   *time.Time             `json:"measurement_due_at,omitempty"`
	MeasuredAt         *time.Time             `json:"measured_at,omitempty"`
	Verdict            string                 `json:"verdict"`
	Disposition        string                 `json:"disposition"`
	DetectionLatencyMS *int64                 `json:"detection_latency_ms,omitempty"`
	DecisionSummary    string                 `json:"decision_summary,omitempty"`
	RetestOf           string                 `json:"retest_of,omitempty"`
	LastError          string                 `json:"last_error,omitempty"`
	AttributionHeaders map[string]string      `json:"attribution_headers,omitempty"`
	CVETitle           string                 `json:"cve_title,omitempty"`
	CVESeverity        string                 `json:"cve_severity,omitempty"`
	AssetHost          string                 `json:"asset_host,omitempty"`
	AssetIP            string                 `json:"asset_ip,omitempty"`
	AssetPort          int                    `json:"asset_port,omitempty"`
	ProjectName        string                 `json:"project_name,omitempty"`
	ActionCount        int                    `json:"action_count,omitempty"`
	GapCount           int                    `json:"gap_count,omitempty"`
	CreatedAt          time.Time              `json:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at"`
}

type ValidationFilter struct {
	Status        string
	CVEID         string
	AssetID       string
	Mode          string
	Verdict       string
	RequestSource string
	Offset        int
	Limit         int
}

type ValidationPage struct {
	Items   []ValidationRequest `json:"items"`
	Total   int                 `json:"total"`
	Offset  int                 `json:"offset"`
	Limit   int                 `json:"limit"`
	HasMore bool                `json:"has_more"`
}

type ValidationAction struct {
	ID                string            `json:"id"`
	ValidationID      string            `json:"validation_id"`
	Sequence          int               `json:"sequence"`
	ActionType        string            `json:"action_type"`
	Name              string            `json:"name"`
	TargetURL         string            `json:"target_url"`
	Method            string            `json:"method"`
	RequestHeaders    map[string]string `json:"request_headers"`
	AttributionMarker string            `json:"attribution_marker"`
	StartedAt         time.Time         `json:"started_at"`
	FinishedAt        *time.Time        `json:"finished_at,omitempty"`
	ResultStatus      string            `json:"result_status"`
	HTTPStatus        int               `json:"http_status,omitempty"`
	ResponseExcerpt   string            `json:"response_excerpt,omitempty"`
	ResponseSHA256    string            `json:"response_sha256,omitempty"`
	ResponseBytes     int               `json:"response_bytes"`
	Evidence          map[string]any    `json:"evidence,omitempty"`
	PreviousHash      string            `json:"previous_hash"`
	RecordHash        string            `json:"record_hash"`
}

type DetectionCoverage struct {
	Mode       string   `json:"mode"`
	AssetIDs   []string `json:"asset_ids,omitempty"`
	ProjectIDs []string `json:"project_ids,omitempty"`
}

func (c DetectionCoverage) Normalized() (DetectionCoverage, bool) {
	mode := c.Mode
	if mode == "" {
		return DetectionCoverage{Mode: "assets", AssetIDs: []string{}, ProjectIDs: []string{}}, true
	}
	clean := func(ids []string) ([]string, bool) {
		seen := map[string]bool{}
		out := make([]string, 0, len(ids))
		for _, id := range ids {
			id = stringsTrimSpace(id)
			if id == "" || seen[id] {
				continue
			}
			if len(id) > 160 {
				return nil, false
			}
			seen[id] = true
			out = append(out, id)
		}
		if len(out) > 256 {
			return nil, false
		}
		return out, true
	}
	switch mode {
	case "all":
		return DetectionCoverage{Mode: "all"}, true
	case "assets":
		ids, ok := clean(c.AssetIDs)
		if !ok {
			return DetectionCoverage{}, false
		}
		return DetectionCoverage{Mode: "assets", AssetIDs: ids, ProjectIDs: []string{}}, true
	case "projects":
		ids, ok := clean(c.ProjectIDs)
		if !ok {
			return DetectionCoverage{}, false
		}
		return DetectionCoverage{Mode: "projects", AssetIDs: []string{}, ProjectIDs: ids}, true
	default:
		return DetectionCoverage{}, false
	}
}

type DetectionSource struct {
	ID          string            `json:"id"`
	Kind        string            `json:"kind"`
	Adapter     string            `json:"adapter"`
	Name        string            `json:"name"`
	Enabled     bool              `json:"enabled"`
	Coverage    DetectionCoverage `json:"coverage"`
	Mapping     map[string]any    `json:"mapping,omitempty"`
	CreatedBy   string            `json:"created_by,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	LastEventAt *time.Time        `json:"last_event_at,omitempty"`
	LastError   string            `json:"last_error,omitempty"`
}

type DetectionSourceInput struct {
	Name     string             `json:"name"`
	Kind     string             `json:"kind"`
	Adapter  string             `json:"adapter"`
	Enabled  *bool              `json:"enabled"`
	Coverage *DetectionCoverage `json:"coverage"`
	Mapping  *map[string]any    `json:"mapping"`
}

type DetectionSourceCreated struct {
	DetectionSource
	Token         string `json:"token"`
	SigningSecret string `json:"signing_secret"`
	WebhookPath   string `json:"webhook_path"`
}

type DetectionObservables struct {
	AssetID      string `json:"asset_id,omitempty"`
	ValidationID string `json:"validation_id,omitempty"`
	Marker       string `json:"marker,omitempty"`
	Host         string `json:"host,omitempty"`
	IP           string `json:"ip,omitempty"`
	URL          string `json:"url,omitempty"`
	Path         string `json:"path,omitempty"`
	User         string `json:"user,omitempty"`
	Process      string `json:"process,omitempty"`
}

type DetectionRule struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type DetectionEventInput struct {
	ExternalID  string               `json:"external_id"`
	Status      string               `json:"status"`
	Disposition string               `json:"disposition"`
	Severity    string               `json:"severity"`
	Rule        DetectionRule        `json:"rule"`
	Observables DetectionObservables `json:"observables"`
	Message     string               `json:"message"`
	FiredAt     time.Time            `json:"fired_at"`
}

type DetectionEvent struct {
	ID          string               `json:"id"`
	SourceID    string               `json:"source_id"`
	SourceName  string               `json:"source_name,omitempty"`
	SourceKind  string               `json:"source_kind,omitempty"`
	ExternalID  string               `json:"external_id,omitempty"`
	Status      string               `json:"status"`
	Disposition string               `json:"disposition"`
	Severity    string               `json:"severity,omitempty"`
	RuleID      string               `json:"rule_id,omitempty"`
	RuleName    string               `json:"rule_name,omitempty"`
	Observables DetectionObservables `json:"observables"`
	Message     string               `json:"message,omitempty"`
	FiredAt     time.Time            `json:"fired_at"`
	ReceivedAt  time.Time            `json:"received_at"`
	RawSHA256   string               `json:"raw_sha256,omitempty"`
	RawBytes    int                  `json:"raw_bytes,omitempty"`
	Linked      bool                 `json:"linked,omitempty"`
}

type DetectionEventFilter struct {
	SourceID string
	Status   string
	Offset   int
	Limit    int
}

type DetectionEventPage struct {
	Events     []DetectionEvent `json:"events"`
	NextOffset int              `json:"next_offset"`
	HasMore    bool             `json:"has_more"`
}

type ValidationCorrelation struct {
	ID           string          `json:"id"`
	ValidationID string          `json:"validation_id"`
	EventID      string          `json:"event_id"`
	SourceID     string          `json:"source_id"`
	LinkMethod   string          `json:"link_method"`
	Reason       string          `json:"reason"`
	MatchedAt    time.Time       `json:"matched_at"`
	Event        *DetectionEvent `json:"event,omitempty"`
}

type ValidationDetail struct {
	Request      ValidationRequest       `json:"request"`
	Actions      []ValidationAction      `json:"actions"`
	Correlations []ValidationCorrelation `json:"correlations"`
	Gaps         []ControlGap            `json:"gaps"`
}

type ControlGap struct {
	ID                 string    `json:"id"`
	ValidationID       string    `json:"validation_id"`
	CVEID              string    `json:"cve_id"`
	AssetID            string    `json:"asset_id"`
	ProjectID          string    `json:"project_id,omitempty"`
	Kind               string    `json:"kind"`
	Title              string    `json:"title"`
	Detail             string    `json:"detail"`
	Recommendation     string    `json:"recommendation"`
	Severity           string    `json:"severity"`
	Status             string    `json:"status"`
	RetestValidationID string    `json:"retest_validation_id,omitempty"`
	ResolutionNote     string    `json:"resolution_note,omitempty"`
	CreatedBy          string    `json:"created_by"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	CVETitle           string    `json:"cve_title,omitempty"`
	AssetHost          string    `json:"asset_host,omitempty"`
	AssetIP            string    `json:"asset_ip,omitempty"`
	ProjectName        string    `json:"project_name,omitempty"`
}

type GapFilter struct {
	Status       string
	CVEID        string
	ProjectID    string
	ValidationID string
	Offset       int
	Limit        int
}

type GapPage struct {
	Items   []ControlGap `json:"items"`
	Total   int          `json:"total"`
	Offset  int          `json:"offset"`
	Limit   int          `json:"limit"`
	HasMore bool         `json:"has_more"`
}

type GapUpdateInput struct {
	Status         string `json:"status"`
	ResolutionNote string `json:"resolution_note"`
}

type SyncRequest struct {
	CVEIDs      []string `json:"cve_ids"`
	Limit       int      `json:"limit"`
	TriggeredBy string   `json:"triggered_by"`
}

type SyncResult struct {
	RunID            string         `json:"run_id"`
	Status           string         `json:"status"`
	StartedAt        time.Time      `json:"started_at"`
	FinishedAt       time.Time      `json:"finished_at,omitempty"`
	Fetched          int            `json:"fetched"`
	Upserted         int            `json:"upserted"`
	Matched          int            `json:"matched"`
	Queued           int            `json:"queued"`
	AwaitingApproval int            `json:"awaiting_approval"`
	SourceCounts     map[string]int `json:"source_counts"`
	Errors           []string       `json:"errors,omitempty"`
}

type SyncRun struct {
	ID               string         `json:"id"`
	StartedAt        time.Time      `json:"started_at"`
	FinishedAt       *time.Time     `json:"finished_at,omitempty"`
	Status           string         `json:"status"`
	TriggeredBy      string         `json:"triggered_by"`
	Fetched          int            `json:"fetched"`
	Upserted         int            `json:"upserted"`
	Matched          int            `json:"matched"`
	Queued           int            `json:"queued"`
	AwaitingApproval int            `json:"awaiting_approval"`
	SourceCounts     map[string]int `json:"source_counts"`
	Errors           []string       `json:"errors"`
}

type Overview struct {
	Enabled               bool              `json:"enabled"`
	Policy                PolicyView        `json:"policy"`
	LastSync              *SyncRun          `json:"last_sync,omitempty"`
	Counts                map[string]int    `json:"counts"`
	IntelByTier           map[string]int    `json:"intel_by_tier"`
	IntelUnmatched        int               `json:"intel_unmatched"`
	ValidationsByStatus   map[string]int    `json:"validations_by_status"`
	Verdicts              map[string]int    `json:"verdicts"`
	AvgDetectionLatencyMS *int64            `json:"avg_detection_latency_ms,omitempty"`
	DetectionSamples      int               `json:"detection_samples"`
	GapsByStatus          map[string]int    `json:"gaps_by_status"`
	Sources               int               `json:"sources"`
	EnabledSources        int               `json:"enabled_sources"`
	Events                int               `json:"events"`
	CoverageRate          *float64          `json:"coverage_rate,omitempty"`
	BaselineIsolation     bool              `json:"baseline_isolation"`
	SourcesList           []DetectionSource `json:"sources_list,omitempty"`
}

type PolicyView struct {
	Enabled                   bool              `json:"enabled"`
	IngestionEnabled          bool              `json:"ingestion_enabled"`
	SyncIntervalMinutes       int               `json:"sync_interval_minutes"`
	MaxItemsPerSync           int               `json:"max_items_per_sync"`
	AutoQueueEnabled          bool              `json:"auto_queue_enabled"`
	AutoQueueMaxTier          int               `json:"auto_queue_max_tier"`
	ProcessingDelaySeconds    int               `json:"processing_delay_seconds"`
	AllowedWindowStartHourUTC int               `json:"allowed_window_start_hour_utc"`
	AllowedWindowEndHourUTC   int               `json:"allowed_window_end_hour_utc"`
	AttributionHeader         string            `json:"attribution_header"`
	AttributionPrefix         string            `json:"attribution_prefix"`
	MaxActionsPerRun          int               `json:"max_actions_per_run"`
	MaxTargetsPerCVE          int               `json:"max_targets_per_cve"`
	RetentionDays             int               `json:"retention_days"`
	BaselineIsolation         bool              `json:"baseline_isolation"`
	CanonicalSources          map[string]string `json:"canonical_sources"`
}

type Report struct {
	GeneratedAt time.Time             `json:"generated_at"`
	Summary     ReportSummary         `json:"summary"`
	Exposure    []ReportCVERow        `json:"exposure"`
	Validations []ReportValidationRow `json:"validations"`
	Gaps        []ControlGap          `json:"gaps"`
	Sources     []ReportSourceRow     `json:"sources"`
}

type ReportSummary struct {
	IntelTotal            int            `json:"intel_total"`
	MatchedIntel          int            `json:"matched_intel"`
	UnmatchedIntel        int            `json:"unmatched_intel"`
	ExposureByTier        map[string]int `json:"exposure_by_tier"`
	ValidationsTotal      int            `json:"validations_total"`
	Verdicts              map[string]int `json:"verdicts"`
	AvgDetectionLatencyMS *int64         `json:"avg_detection_latency_ms,omitempty"`
	DetectionSamples      int            `json:"detection_samples"`
	OpenGaps              int            `json:"open_gaps"`
	CoverageRate          *float64       `json:"coverage_rate,omitempty"`
	KevExposure           int            `json:"kev_exposure"`
}

type ReportCVERow struct {
	CVEID              string  `json:"cve_id"`
	Title              string  `json:"title"`
	Severity           string  `json:"severity"`
	PriorityTier       string  `json:"priority_tier"`
	PriorityScore      int     `json:"priority_score"`
	ExploitationStatus string  `json:"exploitation_status"`
	CVSSScore          float64 `json:"cvss_score"`
	EPSSScore          float64 `json:"epss_score"`
	KEV                bool    `json:"kev"`
	MatchedAssets      int     `json:"matched_assets"`
	ValidationCount    int     `json:"validation_count"`
}

type ReportValidationRow struct {
	ID                 string     `json:"id"`
	CVEID              string     `json:"cve_id"`
	AssetLabel         string     `json:"asset_label"`
	Mode               string     `json:"mode"`
	Status             string     `json:"status"`
	Verdict            string     `json:"verdict"`
	DetectionLatencyMS *int64     `json:"detection_latency_ms,omitempty"`
	BaselineIsolated   bool       `json:"baseline_isolated"`
	FinishedAt         *time.Time `json:"finished_at,omitempty"`
}

type ReportSourceRow struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Kind         string     `json:"kind"`
	Enabled      bool       `json:"enabled"`
	Events       int        `json:"events"`
	Correlations int        `json:"correlations"`
	LastEventAt  *time.Time `json:"last_event_at,omitempty"`
	LastError    string     `json:"last_error,omitempty"`
}

func stringsTrimSpace(value string) string {
	start, end := 0, len(value)
	for start < end && (value[start] == ' ' || value[start] == '\t' || value[start] == '\n' || value[start] == '\r') {
		start++
	}
	for end > start && (value[end-1] == ' ' || value[end-1] == '\t' || value[end-1] == '\n' || value[end-1] == '\r') {
		end--
	}
	return value[start:end]
}
