package deepassessment

import (
	"errors"
	"time"
)

const (
	TelemetryKindSIEM = "siem"
	TelemetryKindEDR  = "edr"
	TelemetryKindWAF  = "waf"

	TelemetryStatusNotMonitored = "not_monitored"
	TelemetryStatusPending      = "pending"
	TelemetryStatusFired        = "fired"
	TelemetryStatusMissed       = "missed"
	TelemetryStatusSuppressed   = "suppressed"
	TelemetryStatusPartial      = "partial"

	TelemetryEventFired      = "fired"
	TelemetryEventResolved   = "resolved"
	TelemetryEventSuppressed = "suppressed"

	TelemetryDispositionBlocked  = "blocked"
	TelemetryDispositionDetected = "detected"
	TelemetryDispositionAllowed  = "allowed"
	TelemetryDispositionUnknown  = "unknown"

	TelemetryLinkAuto   = "auto"
	TelemetryLinkManual = "manual"

	TelemetryProvenanceRule   = "rule"
	TelemetryProvenanceAgent  = "agent"
	TelemetryProvenanceManual = "manual"
	TelemetryProvenanceAlert  = "alert"
)

var (
	ErrTelemetryDisabled = errors.New("purple-team telemetry correlation is disabled")
	ErrTelemetryLimit    = errors.New("assessment telemetry event limit reached")
	ErrTelemetrySource   = errors.New("telemetry source unavailable or credentials invalid")
	ErrTelemetryEvent    = errors.New("telemetry event not found")
	ErrTelemetryInvalid  = errors.New("invalid telemetry input")
)

// TelemetryTechnique is a validated MITRE ATT&CK Enterprise technique entry.
type TelemetryTechnique struct {
	ID      string   `json:"id"`
	Title   string   `json:"title,omitempty"`
	Tactics []string `json:"tactics,omitempty"`
}

// TelemetryCoverage declares which assessment assets a source claims to cover.
// Absence of explicit coverage must never be interpreted as a missed alert.
type TelemetryCoverage struct {
	Mode     string   `json:"mode"` // all | assets
	AssetIDs []string `json:"asset_ids,omitempty"`
}

func (c TelemetryCoverage) Normalized() (TelemetryCoverage, bool) {
	mode := c.Mode
	if mode == "" {
		// Default to no declared coverage instead of silently claiming all assets.
		return TelemetryCoverage{Mode: "assets", AssetIDs: []string{}}, true
	}
	switch mode {
	case "all":
		return TelemetryCoverage{Mode: "all"}, true
	case "assets":
		seen := map[string]bool{}
		ids := make([]string, 0, len(c.AssetIDs))
		for _, id := range c.AssetIDs {
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			ids = append(ids, id)
		}
		if len(ids) > 256 {
			return TelemetryCoverage{}, false
		}
		return TelemetryCoverage{Mode: "assets", AssetIDs: ids}, true
	default:
		return TelemetryCoverage{}, false
	}
}

// TelemetryMapping maps provider rule IDs or names to ATT&CK techniques.
type TelemetryMapping struct {
	RuleTechniques    map[string][]string `json:"rule_techniques,omitempty"`
	DefaultTechniques []string            `json:"default_techniques,omitempty"`
}

func (m TelemetryMapping) Normalized() (TelemetryMapping, error) {
	out := TelemetryMapping{}
	if len(m.RuleTechniques) > 0 {
		if len(m.RuleTechniques) > 500 {
			return out, errors.New("telemetry mapping rule_techniques exceeds 500 entries")
		}
		out.RuleTechniques = map[string][]string{}
		for key, ids := range m.RuleTechniques {
			if key == "" || len(key) > 240 {
				return out, errors.New("telemetry mapping rule key must be 1-240 characters")
			}
			techniques, err := NormalizeTelemetryTechniques(ids)
			if err != nil {
				return out, err
			}
			if len(techniques) > 0 {
				out.RuleTechniques[key] = techniques
			}
		}
	}
	if len(m.DefaultTechniques) > 0 {
		techniques, err := NormalizeTelemetryTechniques(m.DefaultTechniques)
		if err != nil {
			return out, err
		}
		out.DefaultTechniques = techniques
	}
	return out, nil
}

type TelemetrySource struct {
	ID          string            `json:"id"`
	TaskID      string            `json:"task_id,omitempty"`
	Kind        string            `json:"kind"`
	Adapter     string            `json:"adapter"`
	Name        string            `json:"name"`
	Enabled     bool              `json:"enabled"`
	Coverage    TelemetryCoverage `json:"coverage"`
	Mapping     TelemetryMapping  `json:"mapping,omitempty"`
	CreatedBy   string            `json:"created_by,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	LastEventAt *time.Time        `json:"last_event_at,omitempty"`
	LastError   string            `json:"last_error,omitempty"`
}

type TelemetrySourceInput struct {
	Name     string             `json:"name"`
	Kind     string             `json:"kind"`
	Adapter  string             `json:"adapter"`
	Enabled  *bool              `json:"enabled"`
	Coverage *TelemetryCoverage `json:"coverage"`
	Mapping  *TelemetryMapping  `json:"mapping"`
}

// TelemetrySourceCreated includes credentials returned exactly once.
type TelemetrySourceCreated struct {
	TelemetrySource
	Token         string `json:"token"`
	SigningSecret string `json:"signing_secret"`
	WebhookPath   string `json:"webhook_path"`
}

type TelemetryObservables struct {
	AssetID string `json:"asset_id,omitempty"`
	Host    string `json:"host,omitempty"`
	IP      string `json:"ip,omitempty"`
	URL     string `json:"url,omitempty"`
	Path    string `json:"path,omitempty"`
	User    string `json:"user,omitempty"`
	Process string `json:"process,omitempty"`
}

func (o TelemetryObservables) Empty() bool {
	return o.AssetID == "" && o.Host == "" && o.IP == "" && o.URL == "" && o.Path == "" && o.User == "" && o.Process == ""
}

type TelemetryEventInput struct {
	ExternalID  string               `json:"external_id"`
	Status      string               `json:"status"`
	Disposition string               `json:"disposition"`
	Severity    string               `json:"severity"`
	Rule        TelemetryRule        `json:"rule"`
	Techniques  []string             `json:"techniques"`
	Observables TelemetryObservables `json:"observables"`
	Message     string               `json:"message"`
	FiredAt     time.Time            `json:"fired_at"`
}

type TelemetryRule struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TelemetryAlertLink struct {
	ID            string          `json:"id"`
	TaskID        string          `json:"task_id,omitempty"`
	EventID       string          `json:"event_id"`
	ObservationID string          `json:"observation_id"`
	LinkMethod    string          `json:"link_method"`
	Reason        string          `json:"reason,omitempty"`
	CreatedBy     string          `json:"created_by,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	Event         *TelemetryEvent `json:"event,omitempty"`
}

type TelemetryEvent struct {
	ID           string               `json:"id"`
	TaskID       string               `json:"task_id,omitempty"`
	SourceID     string               `json:"source_id"`
	SourceName   string               `json:"source_name,omitempty"`
	SourceKind   string               `json:"source_kind,omitempty"`
	ExternalID   string               `json:"external_id,omitempty"`
	Status       string               `json:"status"`
	Disposition  string               `json:"disposition"`
	Severity     string               `json:"severity,omitempty"`
	RuleID       string               `json:"rule_id,omitempty"`
	RuleName     string               `json:"rule_name,omitempty"`
	TechniqueIDs []string             `json:"techniques,omitempty"`
	Observables  TelemetryObservables `json:"observables,omitempty"`
	Message      string               `json:"message,omitempty"`
	FiredAt      time.Time            `json:"fired_at"`
	ReceivedAt   time.Time            `json:"received_at"`
	RawSHA256    string               `json:"raw_sha256,omitempty"`
	RawBytes     int                  `json:"raw_bytes,omitempty"`
	Links        []TelemetryAlertLink `json:"links,omitempty"`
	LinkCount    int                  `json:"link_count,omitempty"`
}

type TelemetryObservation struct {
	ID          string               `json:"id"`
	TaskID      string               `json:"task_id,omitempty"`
	StepID      string               `json:"step_id"`
	CallID      string               `json:"call_id,omitempty"`
	TechniqueID string               `json:"technique_id"`
	Provenance  string               `json:"provenance"`
	Confidence  float64              `json:"confidence"`
	StartedAt   *time.Time           `json:"started_at,omitempty"`
	FinishedAt  *time.Time           `json:"finished_at,omitempty"`
	Evidence    map[string]any       `json:"evidence,omitempty"`
	CreatedAt   time.Time            `json:"created_at"`
	Technique   TelemetryTechnique   `json:"technique,omitempty"`
	AlertStatus string               `json:"alert_status,omitempty"`
	DwellDelta  *int64               `json:"dwell_delta_ms,omitempty"`
	Disposition string               `json:"disposition,omitempty"`
	Links       []TelemetryAlertLink `json:"links,omitempty"`
	CoveredBy   []string             `json:"covered_by,omitempty"`
}

type EdgeTechnique struct {
	ID          string   `json:"id"`
	Title       string   `json:"title,omitempty"`
	Tactics     []string `json:"tactics,omitempty"`
	AlertStatus string   `json:"alert_status"`
	DwellDelta  *int64   `json:"dwell_delta_ms,omitempty"`
	Disposition string   `json:"disposition,omitempty"`
	Sources     []string `json:"sources,omitempty"`
	Alerts      int      `json:"alerts,omitempty"`
}

type EdgeTelemetry struct {
	Techniques  []EdgeTechnique `json:"techniques"`
	AlertStatus string          `json:"alert_status"`
	DwellDelta  *int64          `json:"dwell_delta_ms,omitempty"`
	Disposition string          `json:"disposition,omitempty"`
	RolledUp    bool            `json:"rolled_up,omitempty"`
	Alerts      int             `json:"alerts,omitempty"`
	Sources     []string        `json:"sources,omitempty"`
}

type TelemetrySummary struct {
	Enabled             bool                   `json:"enabled"`
	Sources             []TelemetrySource      `json:"sources"`
	SourceCount         int                    `json:"source_count"`
	EnabledSourceCount  int                    `json:"enabled_source_count"`
	EventCount          int                    `json:"event_count"`
	UnmatchedEventCount int                    `json:"unmatched_event_count"`
	ObservationCount    int                    `json:"observation_count"`
	LinkCount           int                    `json:"link_count"`
	StatusCounts        map[string]int         `json:"status_counts"`
	Coverage            []TelemetryCoverageRow `json:"coverage"`
}

type TelemetryCoverageRow struct {
	Technique    TelemetryTechnique `json:"technique"`
	AlertStatus  string             `json:"alert_status"`
	Count        int                `json:"count"`
	DwellDelta   *int64             `json:"dwell_delta_ms,omitempty"`
	Disposition  string             `json:"disposition,omitempty"`
	StatusCounts map[string]int     `json:"status_counts,omitempty"`
}

type TelemetryEventFilter struct {
	Unmatched bool
	Status    string
	SourceID  string
	Technique string
	Offset    int
	Limit     int
}

type TelemetryEventPage struct {
	Events     []TelemetryEvent `json:"events"`
	NextOffset int              `json:"next_offset"`
	HasMore    bool             `json:"has_more"`
}

type TelemetryObservationPage struct {
	Observations []TelemetryObservation `json:"observations"`
	NextOffset   int                    `json:"next_offset"`
	HasMore      bool                   `json:"has_more"`
}

type TelemetryCoverageReport struct {
	Enabled        bool                   `json:"enabled"`
	GeneratedAt    time.Time              `json:"generated_at"`
	StatusCounts   map[string]int         `json:"status_counts"`
	Coverage       []TelemetryCoverageRow `json:"coverage"`
	Statuses       map[string]int         `json:"statuses"`
	UnmatchedCount int                    `json:"unmatched_count"`
	SourceCount    int                    `json:"source_count"`
	DwellAverageMS *int64                 `json:"dwell_average_ms,omitempty"`
	DwellSamples   int                    `json:"dwell_samples"`
}

type TelemetryNodeDetail struct {
	Observations []TelemetryObservation `json:"observations,omitempty"`
	Alerts       []TelemetryEvent       `json:"alerts,omitempty"`
	Techniques   []EdgeTechnique        `json:"techniques,omitempty"`
	AlertStatus  string                 `json:"alert_status,omitempty"`
	DwellDelta   *int64                 `json:"dwell_delta_ms,omitempty"`
}
