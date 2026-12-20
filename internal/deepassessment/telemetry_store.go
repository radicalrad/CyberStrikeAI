package deepassessment

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"cyberstrike-ai/internal/config"
	"github.com/google/uuid"
)

type telemetryConfig struct {
	mu          sync.RWMutex
	cfg         config.PurpleTeamConfig
	rateMu      sync.Mutex
	rateEntries map[string]telemetryRateEntry
}

type telemetryRateEntry struct {
	count    int
	windowAt time.Time
}

// AllowTelemetryWebhook applies a per-source minute window so unauthenticated
// X-Forwarded-For headers cannot bypass the authenticated source limit.
func (s *Store) AllowTelemetryWebhook(sourceID string, limit int) bool {
	if limit <= 0 {
		return true
	}
	now := time.Now()
	s.telemetry.rateMu.Lock()
	defer s.telemetry.rateMu.Unlock()
	if s.telemetry.rateEntries == nil {
		s.telemetry.rateEntries = map[string]telemetryRateEntry{}
	}
	entry, ok := s.telemetry.rateEntries[sourceID]
	if !ok || now.Sub(entry.windowAt) > time.Minute {
		s.telemetry.rateEntries[sourceID] = telemetryRateEntry{count: 1, windowAt: now}
		return true
	}
	if entry.count >= limit {
		return false
	}
	entry.count++
	s.telemetry.rateEntries[sourceID] = entry
	return true
}

// SetPurpleTeamConfig updates the in-memory purple-team correlation settings.
func (s *Store) SetPurpleTeamConfig(cfg config.PurpleTeamConfig) {
	cfg = cfg.Normalize()
	s.telemetry.mu.Lock()
	s.telemetry.cfg = cfg
	s.telemetry.mu.Unlock()
}

// PurpleTeamConfig returns the effective purple-team configuration.
func (s *Store) PurpleTeamConfig() config.PurpleTeamConfig {
	s.telemetry.mu.RLock()
	cfg := s.telemetry.cfg
	s.telemetry.mu.RUnlock()
	return cfg.Normalize()
}

func telemetrySourceColumns() string {
	return `id,task_id,kind,adapter,name,enabled,coverage_json,mapping_json,created_by,created_at,updated_at,last_event_at,last_error`
}

type telemetryScanner interface {
	Scan(...any) error
}

func scanTelemetrySource(row telemetryScanner) (TelemetrySource, error) {
	var src TelemetrySource
	var enabled int
	var coverageJSON, mappingJSON string
	var createdAny, updatedAny, lastAny any
	if err := row.Scan(&src.ID, &src.TaskID, &src.Kind, &src.Adapter, &src.Name, &enabled, &coverageJSON, &mappingJSON, &src.CreatedBy, &createdAny, &updatedAny, &lastAny, &src.LastError); err != nil {
		return src, err
	}
	src.Enabled = enabled != 0
	src.CreatedAt = telemetryTime(createdAny)
	src.UpdatedAt = telemetryTime(updatedAny)
	if t := telemetryTime(lastAny); !t.IsZero() {
		src.LastEventAt = &t
	}
	if coverageJSON != "" {
		_ = json.Unmarshal([]byte(coverageJSON), &src.Coverage)
	}
	if normalized, ok := src.Coverage.Normalized(); ok {
		src.Coverage = normalized
	}
	if mappingJSON != "" {
		_ = json.Unmarshal([]byte(mappingJSON), &src.Mapping)
	}
	return src, nil
}

func scanTelemetryEvent(row telemetryScanner, withSource bool) (TelemetryEvent, error) {
	var ev TelemetryEvent
	var techniqueJSON, observableJSON string
	var firedAny, receivedAny any
	var err error
	if withSource {
		err = row.Scan(&ev.ID, &ev.TaskID, &ev.SourceID, &ev.SourceName, &ev.SourceKind, &ev.ExternalID, &ev.Status, &ev.Disposition,
			&ev.Severity, &ev.RuleID, &ev.RuleName, &techniqueJSON, &observableJSON, &ev.Message, &firedAny, &receivedAny, &ev.RawSHA256, &ev.RawBytes)
	} else {
		err = row.Scan(&ev.ID, &ev.TaskID, &ev.SourceID, &ev.ExternalID, &ev.Status, &ev.Disposition,
			&ev.Severity, &ev.RuleID, &ev.RuleName, &techniqueJSON, &observableJSON, &ev.Message, &firedAny, &receivedAny, &ev.RawSHA256, &ev.RawBytes)
	}
	if err != nil {
		return ev, err
	}
	ev.FiredAt = telemetryTime(firedAny)
	ev.ReceivedAt = telemetryTime(receivedAny)
	if techniqueJSON != "" {
		_ = json.Unmarshal([]byte(techniqueJSON), &ev.TechniqueIDs)
	}
	if observableJSON != "" {
		_ = json.Unmarshal([]byte(observableJSON), &ev.Observables)
	}
	return ev, nil
}

func telemetryTimeParam(t time.Time) any {
	if t.IsZero() {
		return ""
	}
	return t
}

func ensureTelemetryTaskWritable(q interface {
	QueryRow(string, ...any) *sql.Row
}, taskID string) error {
	var archived int
	if err := q.QueryRow(`SELECT COALESCE(json_extract(payload,'$.archived'),0) FROM deep_assessments WHERE id=?`, taskID).Scan(&archived); err != nil {
		return err
	}
	if archived != 0 {
		return ErrConflict
	}
	return nil
}

func telemetryTime(v any) time.Time {
	switch t := v.(type) {
	case time.Time:
		return t.UTC()
	case *time.Time:
		if t != nil {
			return t.UTC()
		}
	case string:
		return parseTelemetryTimeString(t)
	case []byte:
		return parseTelemetryTimeString(string(t))
	}
	return time.Time{}
}

func parseTelemetryTimeString(raw string) time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05.999999999-07:00", "2006-01-02 15:04:05-07:00", "2006-01-02 15:04:05.999999999", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

func sanitizeTelemetryText(value string, maxRunes int) string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, strings.TrimSpace(value))
	runes := []rune(value)
	if len(runes) > maxRunes {
		value = string(runes[:maxRunes])
	}
	return value
}

func normalizeTelemetryObservedAt(value time.Time) (time.Time, error) {
	now := time.Now().UTC()
	if value.IsZero() {
		return now, nil
	}
	value = value.UTC()
	if value.After(now.Add(24*time.Hour)) || value.Before(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) {
		return time.Time{}, fmt.Errorf("fired_at is outside the accepted time range")
	}
	return value, nil
}

func randomTelemetrySecret() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func hashTelemetryToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func normalizeTelemetrySourceInput(in TelemetrySourceInput, existing *TelemetrySource) (TelemetrySourceInput, error) {
	if existing == nil {
		in.Name = sanitizeTelemetryText(in.Name, 120)
		in.Kind = strings.ToLower(strings.TrimSpace(in.Kind))
		in.Adapter = strings.ToLower(strings.TrimSpace(in.Adapter))
		if in.Adapter == "" {
			in.Adapter = "generic"
		}
		if in.Name == "" {
			return in, fmt.Errorf("source name is required")
		}
		if in.Coverage == nil {
			coverage := TelemetryCoverage{Mode: "assets", AssetIDs: []string{}}
			in.Coverage = &coverage
		}
		if in.Mapping == nil {
			in.Mapping = &TelemetryMapping{}
		}
	} else {
		if in.Name == "" {
			in.Name = existing.Name
		} else {
			in.Name = sanitizeTelemetryText(in.Name, 120)
		}
		if in.Kind == "" {
			in.Kind = existing.Kind
		} else {
			in.Kind = strings.ToLower(strings.TrimSpace(in.Kind))
		}
		if in.Adapter == "" {
			in.Adapter = existing.Adapter
		} else {
			in.Adapter = strings.ToLower(strings.TrimSpace(in.Adapter))
		}
		if in.Coverage == nil {
			coverage := existing.Coverage
			in.Coverage = &coverage
		}
		if in.Mapping == nil {
			mapping := existing.Mapping
			in.Mapping = &mapping
		}
	}
	switch in.Kind {
	case TelemetryKindSIEM, TelemetryKindEDR, TelemetryKindWAF:
	default:
		return in, fmt.Errorf("kind must be siem, edr, or waf")
	}
	if in.Adapter != "generic" {
		return in, fmt.Errorf("adapter must be generic")
	}
	if strings.TrimSpace(in.Name) == "" || len([]rune(in.Name)) > 120 {
		return in, fmt.Errorf("source name is required and must be at most 120 characters")
	}
	coverage, ok := in.Coverage.Normalized()
	if !ok {
		return in, fmt.Errorf("coverage mode must be all or assets with at most 256 asset IDs")
	}
	in.Coverage = &coverage
	if len(coverage.AssetIDs) > 0 {
		for _, id := range coverage.AssetIDs {
			if len(id) > 128 {
				return in, fmt.Errorf("coverage asset ID is too long")
			}
		}
	}
	if _, err := in.Mapping.Normalized(); err != nil {
		return in, err
	}
	return in, nil
}

func (s *Store) CreateTelemetrySource(taskID, actor string, in TelemetrySourceInput) (TelemetrySourceCreated, error) {
	in, err := normalizeTelemetrySourceInput(in, nil)
	if err != nil {
		return TelemetrySourceCreated{}, err
	}
	key, err := s.DB.SecretKey()
	if err != nil {
		return TelemetrySourceCreated{}, err
	}
	sourceID := "tsrc:" + uuid.NewString()
	token, err := randomTelemetrySecret()
	if err != nil {
		return TelemetrySourceCreated{}, err
	}
	signingSecret, err := randomTelemetrySecret()
	if err != nil {
		return TelemetrySourceCreated{}, err
	}
	secretCiphertext, err := encryptCredentialSecret(key, taskID, sourceID, signingSecret)
	if err != nil {
		return TelemetrySourceCreated{}, err
	}
	coverageJSON, _ := json.Marshal(in.Coverage)
	mapping, _ := in.Mapping.Normalized()
	mappingJSON, _ := json.Marshal(mapping)
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	now := time.Now().UTC()
	source := TelemetrySource{
		ID: sourceID, TaskID: taskID, Kind: in.Kind, Adapter: in.Adapter, Name: in.Name,
		Enabled: enabled, Coverage: *in.Coverage, Mapping: mapping, CreatedBy: actor,
		CreatedAt: now, UpdatedAt: now,
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.DB.Begin()
	if err != nil {
		return TelemetrySourceCreated{}, err
	}
	defer tx.Rollback()
	var archived bool
	if err = tx.QueryRow(`SELECT COALESCE(json_extract(payload,'$.archived'),0) FROM deep_assessments WHERE id=?`, taskID).Scan(&archived); err != nil {
		return TelemetrySourceCreated{}, err
	}
	if archived {
		return TelemetrySourceCreated{}, ErrConflict
	}
	if _, err = tx.Exec(`INSERT INTO deep_assessment_telemetry_sources(id,task_id,kind,adapter,name,token_hash,secret_ciphertext,enabled,coverage_json,mapping_json,created_by,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, sourceID, taskID, source.Kind, source.Adapter, source.Name, hashTelemetryToken(token), secretCiphertext, boolInt(enabled), string(coverageJSON), string(mappingJSON), actor, now, now); err != nil {
		return TelemetrySourceCreated{}, err
	}
	if err = tx.Commit(); err != nil {
		return TelemetrySourceCreated{}, err
	}
	return TelemetrySourceCreated{TelemetrySource: source, Token: token, SigningSecret: signingSecret, WebhookPath: "/api/webhooks/deep-assessments/" + sourceID}, nil
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func (s *Store) UpdateTelemetrySource(taskID, sourceID string, in TelemetrySourceInput) (TelemetrySource, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.DB.Begin()
	if err != nil {
		return TelemetrySource{}, err
	}
	defer tx.Rollback()
	if err = ensureTelemetryTaskWritable(tx, taskID); err != nil {
		return TelemetrySource{}, err
	}
	existing, err := scanTelemetrySource(tx.QueryRow(`SELECT `+telemetrySourceColumns()+` FROM deep_assessment_telemetry_sources WHERE id=? AND task_id=?`, sourceID, taskID))
	if err != nil {
		return TelemetrySource{}, err
	}
	normalized, err := normalizeTelemetrySourceInput(in, &existing)
	if err != nil {
		return TelemetrySource{}, err
	}
	enabled := existing.Enabled
	if normalized.Enabled != nil {
		enabled = *normalized.Enabled
	}
	mapping, _ := normalized.Mapping.Normalized()
	coverageJSON, _ := json.Marshal(normalized.Coverage)
	mappingJSON, _ := json.Marshal(mapping)
	now := time.Now().UTC()
	if _, err = tx.Exec(`UPDATE deep_assessment_telemetry_sources SET kind=?,adapter=?,name=?,enabled=?,coverage_json=?,mapping_json=?,updated_at=? WHERE id=? AND task_id=?`,
		normalized.Kind, normalized.Adapter, normalized.Name, boolInt(enabled), string(coverageJSON), string(mappingJSON), now, sourceID, taskID); err != nil {
		return TelemetrySource{}, err
	}
	if err = tx.Commit(); err != nil {
		return TelemetrySource{}, err
	}
	existing.Kind = normalized.Kind
	existing.Adapter = normalized.Adapter
	existing.Name = normalized.Name
	existing.Enabled = enabled
	existing.Coverage = *normalized.Coverage
	existing.Mapping = mapping
	existing.UpdatedAt = now
	return existing, nil
}

func (s *Store) RotateTelemetrySource(taskID, sourceID, actor string) (TelemetrySourceCreated, error) {
	key, err := s.DB.SecretKey()
	if err != nil {
		return TelemetrySourceCreated{}, err
	}
	token, err := randomTelemetrySecret()
	if err != nil {
		return TelemetrySourceCreated{}, err
	}
	signingSecret, err := randomTelemetrySecret()
	if err != nil {
		return TelemetrySourceCreated{}, err
	}
	secretCiphertext, err := encryptCredentialSecret(key, taskID, sourceID, signingSecret)
	if err != nil {
		return TelemetrySourceCreated{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.DB.Begin()
	if err != nil {
		return TelemetrySourceCreated{}, err
	}
	defer tx.Rollback()
	if err = ensureTelemetryTaskWritable(tx, taskID); err != nil {
		return TelemetrySourceCreated{}, err
	}
	source, err := scanTelemetrySource(tx.QueryRow(`SELECT `+telemetrySourceColumns()+` FROM deep_assessment_telemetry_sources WHERE id=? AND task_id=?`, sourceID, taskID))
	if err != nil {
		return TelemetrySourceCreated{}, err
	}
	now := time.Now().UTC()
	if _, err = tx.Exec(`UPDATE deep_assessment_telemetry_sources SET token_hash=?,secret_ciphertext=?,updated_at=? WHERE id=? AND task_id=?`,
		hashTelemetryToken(token), secretCiphertext, now, sourceID, taskID); err != nil {
		return TelemetrySourceCreated{}, err
	}
	if err = tx.Commit(); err != nil {
		return TelemetrySourceCreated{}, err
	}
	_ = actor
	source.UpdatedAt = now
	return TelemetrySourceCreated{TelemetrySource: source, Token: token, SigningSecret: signingSecret, WebhookPath: "/api/webhooks/deep-assessments/" + sourceID}, nil
}

func (s *Store) DeleteTelemetrySource(taskID, sourceID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = ensureTelemetryTaskWritable(tx, taskID); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM deep_assessment_telemetry_sources WHERE id=? AND task_id=?`, sourceID, taskID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return tx.Commit()
}

func (s *Store) ListTelemetrySources(taskID string) ([]TelemetrySource, error) {
	rows, err := s.DB.Query(`SELECT `+telemetrySourceColumns()+` FROM deep_assessment_telemetry_sources WHERE task_id=? ORDER BY created_at,id`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TelemetrySource{}
	for rows.Next() {
		source, err := scanTelemetrySource(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, source)
	}
	return out, rows.Err()
}

func (s *Store) telemetrySourceAuth(sourceID, taskID string) (TelemetrySource, string, string, error) {
	var src TelemetrySource
	var tokenHash, secretCiphertext string
	var enabled int
	var coverageJSON, mappingJSON string
	var createdAny, updatedAny, lastAny any
	err := s.DB.QueryRow(`SELECT `+telemetrySourceColumns()+`,token_hash,secret_ciphertext FROM deep_assessment_telemetry_sources WHERE id=? AND (?='' OR task_id=?)`, sourceID, taskID, taskID).
		Scan(&src.ID, &src.TaskID, &src.Kind, &src.Adapter, &src.Name, &enabled, &coverageJSON, &mappingJSON, &src.CreatedBy, &createdAny, &updatedAny, &lastAny, &src.LastError, &tokenHash, &secretCiphertext)
	if err != nil {
		return src, "", "", err
	}
	src.Enabled = enabled != 0
	src.CreatedAt = telemetryTime(createdAny)
	src.UpdatedAt = telemetryTime(updatedAny)
	if t := telemetryTime(lastAny); !t.IsZero() {
		src.LastEventAt = &t
	}
	if coverageJSON != "" {
		_ = json.Unmarshal([]byte(coverageJSON), &src.Coverage)
	}
	if mappingJSON != "" {
		_ = json.Unmarshal([]byte(mappingJSON), &src.Mapping)
	}
	return src, tokenHash, secretCiphertext, nil
}

// AuthenticateTelemetrySourceToken verifies only the bearer token so the
// handler can reject unauthenticated requests before reading the body.
func (s *Store) AuthenticateTelemetrySourceToken(sourceID, token string) (TelemetrySource, error) {
	source, tokenHash, _, err := s.telemetrySourceAuth(sourceID, "")
	if err != nil || !source.Enabled || token == "" {
		return TelemetrySource{}, ErrTelemetrySource
	}
	actualHash := hashTelemetryToken(token)
	if subtle.ConstantTimeCompare([]byte(actualHash), []byte(tokenHash)) != 1 {
		return TelemetrySource{}, ErrTelemetrySource
	}
	return source, nil
}

// VerifyTelemetrySignature validates optional HMAC headers over timestamp.body.
func (s *Store) VerifyTelemetrySignature(source TelemetrySource, signature, timestamp string, body []byte) error {
	signature = strings.TrimSpace(signature)
	timestamp = strings.TrimSpace(timestamp)
	if signature == "" && timestamp == "" {
		return nil
	}
	if signature == "" || timestamp == "" {
		return ErrTelemetrySource
	}
	unix, parseErr := strconv.ParseInt(timestamp, 10, 64)
	if parseErr != nil {
		return ErrTelemetrySource
	}
	if delta := time.Since(time.Unix(unix, 0)); delta > 5*time.Minute || delta < -5*time.Minute {
		return ErrTelemetrySource
	}
	_, _, secretCiphertext, err := s.telemetrySourceAuth(source.ID, source.TaskID)
	if err != nil {
		return ErrTelemetrySource
	}
	key, keyErr := s.DB.SecretKey()
	if keyErr != nil {
		return ErrTelemetrySource
	}
	secret, decryptErr := decryptCredentialSecret(key, source.TaskID, source.ID, secretCiphertext)
	if decryptErr != nil {
		return ErrTelemetrySource
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	provided := strings.ToLower(strings.TrimPrefix(strings.ToLower(signature), "sha256="))
	if subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) != 1 {
		return ErrTelemetrySource
	}
	return nil
}

// VerifyTelemetryRequest authenticates an inbound webhook. A valid bearer token
// is always required. When signature headers are present, HMAC-SHA256 and a
// timestamp replay window are additionally verified.
func (s *Store) VerifyTelemetryRequest(sourceID, token, signature, timestamp string, body []byte) (TelemetrySource, error) {
	source, err := s.AuthenticateTelemetrySourceToken(sourceID, token)
	if err != nil {
		return TelemetrySource{}, err
	}
	if err = s.VerifyTelemetrySignature(source, signature, timestamp, body); err != nil {
		return TelemetrySource{}, err
	}
	return source, nil
}

// ValidateTelemetryEventForSource validates a sample envelope locally without
// ingesting it or performing any outbound network request.
func (s *Store) ValidateTelemetryEventForSource(taskID, sourceID string, in TelemetryEventInput, raw []byte) error {
	source, _, _, err := s.telemetrySourceAuth(sourceID, taskID)
	if err != nil {
		return ErrTelemetrySource
	}
	_, err = normalizeTelemetryEventInput(source, in, raw)
	return err
}

func (s *Store) RecordTelemetrySourceError(sourceID, message string) {
	if s == nil || s.DB == nil || sourceID == "" {
		return
	}
	_, _ = s.DB.Exec(`UPDATE deep_assessment_telemetry_sources SET last_error=? WHERE id=?`, Clip(sanitizeTelemetryText(message, 500), 500), sourceID)
}

func normalizeTelemetryEventInput(source TelemetrySource, in TelemetryEventInput, raw []byte) (TelemetryEventInput, error) {
	in.ExternalID = sanitizeTelemetryText(in.ExternalID, 200)
	in.Status = strings.ToLower(strings.TrimSpace(in.Status))
	switch in.Status {
	case TelemetryEventFired, TelemetryEventResolved, TelemetryEventSuppressed:
	default:
		return in, fmt.Errorf("%w: status must be fired, resolved, or suppressed", ErrTelemetryInvalid)
	}
	in.Disposition = strings.ToLower(strings.TrimSpace(in.Disposition))
	if in.Disposition == "" {
		in.Disposition = TelemetryDispositionUnknown
	}
	switch in.Disposition {
	case TelemetryDispositionBlocked, TelemetryDispositionDetected, TelemetryDispositionAllowed, TelemetryDispositionUnknown:
	default:
		return in, fmt.Errorf("%w: disposition must be blocked, detected, allowed, or unknown", ErrTelemetryInvalid)
	}
	in.Severity = sanitizeTelemetryText(in.Severity, 32)
	in.Rule.ID = sanitizeTelemetryText(in.Rule.ID, 240)
	in.Rule.Name = sanitizeTelemetryText(in.Rule.Name, 240)
	in.Message = sanitizeTelemetryText(in.Message, 4000)
	in.Observables.AssetID = sanitizeTelemetryText(in.Observables.AssetID, 128)
	in.Observables.Host = sanitizeTelemetryText(in.Observables.Host, 255)
	in.Observables.IP = sanitizeTelemetryText(in.Observables.IP, 64)
	in.Observables.URL = sanitizeTelemetryText(in.Observables.URL, 2048)
	in.Observables.Path = sanitizeTelemetryText(in.Observables.Path, 1024)
	in.Observables.User = sanitizeTelemetryText(in.Observables.User, 256)
	in.Observables.Process = sanitizeTelemetryText(in.Observables.Process, 512)
	if len(in.Techniques) > 0 {
		techniques, err := NormalizeTelemetryTechniques(in.Techniques)
		if err != nil {
			return in, err
		}
		in.Techniques = techniques
	} else if len(source.Mapping.RuleTechniques) > 0 || len(source.Mapping.DefaultTechniques) > 0 {
		techniques := []string{}
		if ids, ok := source.Mapping.RuleTechniques[in.Rule.ID]; ok {
			techniques = append(techniques, ids...)
		}
		if len(techniques) == 0 {
			if ids, ok := source.Mapping.RuleTechniques[in.Rule.Name]; ok {
				techniques = append(techniques, ids...)
			}
		}
		if len(techniques) == 0 {
			techniques = append(techniques, source.Mapping.DefaultTechniques...)
		}
		if len(techniques) > 0 {
			normalized, err := NormalizeTelemetryTechniques(techniques)
			if err != nil {
				return in, err
			}
			in.Techniques = normalized
		}
	}
	firedAt, err := normalizeTelemetryObservedAt(in.FiredAt)
	if err != nil {
		return in, fmt.Errorf("%w: %v", ErrTelemetryInvalid, err)
	}
	in.FiredAt = firedAt
	if len(raw) > 2<<20 {
		return in, fmt.Errorf("%w: webhook payload is too large", ErrTelemetryInvalid)
	}
	return in, nil
}

func telemetryEventDedupeKey(externalID string, rawHash string) string {
	if strings.TrimSpace(externalID) != "" {
		return "ext:" + externalID
	}
	if rawHash != "" {
		return "raw:" + rawHash
	}
	return "raw:" + uuid.NewString()
}

// IngestTelemetryEvent stores a normalized alert, enforces idempotency and
// limits, and attempts deterministic correlation to a unique execution edge.
func (s *Store) IngestTelemetryEvent(source TelemetrySource, in TelemetryEventInput, raw []byte) (TelemetryEvent, error) {
	cfg := s.PurpleTeamConfig()
	if !cfg.Enabled {
		return TelemetryEvent{}, ErrTelemetryDisabled
	}
	firedAtProvided := !in.FiredAt.IsZero()
	dispositionProvided := strings.TrimSpace(in.Disposition) != ""
	messageProvided := strings.TrimSpace(in.Message) != ""
	severityProvided := strings.TrimSpace(in.Severity) != ""
	ruleProvided := strings.TrimSpace(in.Rule.ID) != "" || strings.TrimSpace(in.Rule.Name) != ""
	externalProvided := strings.TrimSpace(in.ExternalID) != ""
	in, err := normalizeTelemetryEventInput(source, in, raw)
	if err != nil {
		return TelemetryEvent{}, err
	}
	// Scrub known assessment credentials from all normalized free-text fields
	// before persistence, not only the human-readable message.
	redact := func(value string) string { return s.RedactTaskSecrets(source.TaskID, value) }
	in.ExternalID = redact(in.ExternalID)
	in.Severity = redact(in.Severity)
	in.Rule.ID = redact(in.Rule.ID)
	in.Rule.Name = redact(in.Rule.Name)
	in.Message = redact(in.Message)
	in.Observables.AssetID = redact(in.Observables.AssetID)
	in.Observables.Host = redact(in.Observables.Host)
	in.Observables.IP = redact(in.Observables.IP)
	in.Observables.URL = redact(in.Observables.URL)
	in.Observables.Path = redact(in.Observables.Path)
	in.Observables.User = redact(in.Observables.User)
	in.Observables.Process = redact(in.Observables.Process)
	now := time.Now().UTC()
	rawSum := sha256.Sum256(raw)
	rawHash := hex.EncodeToString(rawSum[:])
	dedupeKey := telemetryEventDedupeKey(in.ExternalID, rawHash)
	event := TelemetryEvent{
		TaskID: source.TaskID, SourceID: source.ID, SourceName: source.Name, SourceKind: source.Kind,
		ExternalID: in.ExternalID, Status: in.Status, Disposition: in.Disposition, Severity: in.Severity,
		RuleID: in.Rule.ID, RuleName: in.Rule.Name, TechniqueIDs: in.Techniques, Observables: in.Observables,
		Message: in.Message, FiredAt: in.FiredAt.UTC(), ReceivedAt: now, RawSHA256: rawHash, RawBytes: len(raw),
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.DB.Begin()
	if err != nil {
		return TelemetryEvent{}, err
	}
	defer tx.Rollback()
	var archived int
	if err = tx.QueryRow(`SELECT COALESCE(json_extract(payload,'$.archived'),0) FROM deep_assessments WHERE id=?`, source.TaskID).Scan(&archived); err != nil {
		return TelemetryEvent{}, err
	}
	if archived != 0 {
		return TelemetryEvent{}, ErrConflict
	}
	var sourceEnabled int
	if err = tx.QueryRow(`SELECT enabled FROM deep_assessment_telemetry_sources WHERE id=? AND task_id=?`, source.ID, source.TaskID).Scan(&sourceEnabled); err != nil {
		return TelemetryEvent{}, ErrTelemetrySource
	}
	if sourceEnabled == 0 {
		return TelemetryEvent{}, ErrTelemetrySource
	}
	if _, err = tx.Exec(`DELETE FROM deep_assessment_telemetry_events WHERE task_id=? AND fired_at < ?`, source.TaskID, now.AddDate(0, 0, -cfg.RetentionDays)); err != nil {
		return TelemetryEvent{}, err
	}
	var existingID string
	err = tx.QueryRow(`SELECT id FROM deep_assessment_telemetry_events WHERE source_id=? AND dedupe_key=?`, source.ID, dedupeKey).Scan(&existingID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return TelemetryEvent{}, err
	}
	if errors.Is(err, sql.ErrNoRows) {
		var count int
		if err = tx.QueryRow(`SELECT COUNT(*) FROM deep_assessment_telemetry_events WHERE task_id=?`, source.TaskID).Scan(&count); err != nil {
			return TelemetryEvent{}, err
		}
		if count >= cfg.MaxEventsPerAssessment {
			return TelemetryEvent{}, ErrTelemetryLimit
		}
		event.ID = "tevt:" + uuid.NewString()
		techniqueJSON, _ := json.Marshal(event.TechniqueIDs)
		observableJSON, _ := json.Marshal(event.Observables)
		if _, err = tx.Exec(`INSERT INTO deep_assessment_telemetry_events(id,task_id,source_id,external_id,dedupe_key,status,disposition,severity,rule_id,rule_name,technique_ids_json,observables_json,message,fired_at,received_at,raw_sha256,raw_bytes)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, event.ID, source.TaskID, source.ID, event.ExternalID, dedupeKey, event.Status, event.Disposition, event.Severity,
			event.RuleID, event.RuleName, string(techniqueJSON), string(observableJSON), event.Message, event.FiredAt, event.ReceivedAt, event.RawSHA256, event.RawBytes); err != nil {
			return TelemetryEvent{}, err
		}
	} else {
		event.ID = existingID
		existing, readErr := s.eventByID(tx, source.TaskID, existingID)
		if readErr != nil {
			return TelemetryEvent{}, readErr
		}
		// Partial status updates (for example a minimal resolved envelope) keep
		// previously stored correlation metadata instead of clearing it.
		existing.Status = event.Status
		existing.ReceivedAt = event.ReceivedAt
		existing.RawSHA256 = event.RawSHA256
		existing.RawBytes = event.RawBytes
		if externalProvided && event.ExternalID != "" {
			existing.ExternalID = event.ExternalID
		}
		if dispositionProvided {
			existing.Disposition = event.Disposition
		}
		if severityProvided {
			existing.Severity = event.Severity
		}
		if ruleProvided {
			existing.RuleID = event.RuleID
			existing.RuleName = event.RuleName
		}
		if len(event.TechniqueIDs) > 0 {
			existing.TechniqueIDs = event.TechniqueIDs
		}
		if !event.Observables.Empty() {
			existing.Observables = event.Observables
		}
		if messageProvided {
			existing.Message = event.Message
		}
		if firedAtProvided {
			existing.FiredAt = event.FiredAt
		}
		existing.SourceName = source.Name
		existing.SourceKind = source.Kind
		event = existing
		techniqueJSON, _ := json.Marshal(event.TechniqueIDs)
		observableJSON, _ := json.Marshal(event.Observables)
		if _, err = tx.Exec(`UPDATE deep_assessment_telemetry_events SET external_id=?,status=?,disposition=?,severity=?,rule_id=?,rule_name=?,technique_ids_json=?,observables_json=?,message=?,fired_at=?,received_at=?,raw_sha256=?,raw_bytes=? WHERE id=? AND task_id=?`,
			event.ExternalID, event.Status, event.Disposition, event.Severity, event.RuleID, event.RuleName, string(techniqueJSON), string(observableJSON), event.Message, event.FiredAt, event.ReceivedAt, event.RawSHA256, event.RawBytes, event.ID, source.TaskID); err != nil {
			return TelemetryEvent{}, err
		}
	}
	if _, err = tx.Exec(`UPDATE deep_assessment_telemetry_sources SET last_event_at=?,last_error='' WHERE id=? AND task_id=?`, now, source.ID, source.TaskID); err != nil {
		return TelemetryEvent{}, err
	}
	linked, linkErr := autoLinkTelemetryEventTx(tx, source.TaskID, &event, cfg)
	if linkErr != nil {
		return TelemetryEvent{}, linkErr
	}
	if err = tx.Commit(); err != nil {
		return TelemetryEvent{}, err
	}
	if linked > 0 {
		event.LinkCount = linked
	}
	return event, nil
}

func (s *Store) eventByID(q interface {
	QueryRow(string, ...any) *sql.Row
}, taskID, eventID string) (TelemetryEvent, error) {
	query := `SELECT e.id,e.task_id,e.source_id,s.name,s.kind,e.external_id,e.status,e.disposition,e.severity,e.rule_id,e.rule_name,e.technique_ids_json,e.observables_json,e.message,e.fired_at,e.received_at,e.raw_sha256,e.raw_bytes
		FROM deep_assessment_telemetry_events e JOIN deep_assessment_telemetry_sources s ON s.id=e.source_id WHERE e.id=? AND e.task_id=?`
	return scanTelemetryEvent(q.QueryRow(query, eventID, taskID), true)
}

func insertAutoAlertLinkTx(tx *sql.Tx, taskID, eventID, observationID, reason string, now time.Time) (bool, error) {
	res, err := tx.Exec(`INSERT OR IGNORE INTO deep_assessment_alert_links(id,task_id,event_id,observation_id,link_method,reason,created_by,created_at) VALUES(?,?,?,?,?,?,?,?)`,
		"tlink:"+uuid.NewString(), taskID, eventID, observationID, TelemetryLinkAuto, Clip(reason, 500), "", now)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// AddManualObservation creates a validated manual ATT&CK observation linked to
// an existing receipt and attempts to correlate currently unmatched alerts.
func (s *Store) AddManualObservation(taskID, stepID, callID, techniqueID, actor string) (TelemetryObservation, error) {
	tech, ok := NormalizeTechniqueID(techniqueID)
	if !ok {
		return TelemetryObservation{}, fmt.Errorf("unknown MITRE ATT&CK technique")
	}
	stepID = strings.TrimSpace(stepID)
	callID = strings.TrimSpace(callID)
	if stepID == "" || callID == "" {
		return TelemetryObservation{}, fmt.Errorf("step_id and call_id are required")
	}
	cfg := s.PurpleTeamConfig()
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.DB.Begin()
	if err != nil {
		return TelemetryObservation{}, err
	}
	defer tx.Rollback()
	task, err := loadTelemetryTask(tx, taskID)
	if err != nil {
		return TelemetryObservation{}, err
	}
	if task.Archived {
		return TelemetryObservation{}, ErrConflict
	}
	if task.Step(stepID) == nil {
		return TelemetryObservation{}, fmt.Errorf("unknown intent step")
	}
	call, err := loadTelemetryCall(tx, taskID, callID)
	if err != nil || call.StepID != stepID {
		return TelemetryObservation{}, fmt.Errorf("receipt does not belong to this intent")
	}
	started, finished := call.effectiveWindow()
	if call.Status == "running" || call.Status == "uncertain" {
		finished = time.Time{}
	}
	now := time.Now().UTC()
	evidence, _ := json.Marshal(map[string]any{"source": "manual", "actor": actor})
	res, err := tx.Exec(`INSERT OR IGNORE INTO deep_assessment_technique_observations(id,task_id,step_id,call_id,technique_id,provenance,confidence,started_at,finished_at,evidence_json,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`, "tobs:"+uuid.NewString(), taskID, stepID, callID, tech.ID, TelemetryProvenanceManual, 1.0, telemetryTimeParam(started), telemetryTimeParam(finished), string(evidence), now)
	if err != nil {
		return TelemetryObservation{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// Already observed; return the existing manual observation.
	} else if _, err = autoLinkUnlinkedEventsTx(tx, taskID, cfg); err != nil {
		return TelemetryObservation{}, err
	}
	if err = tx.Commit(); err != nil {
		return TelemetryObservation{}, err
	}
	obsList, err := loadTelemetryObservations(s.DB, taskID)
	if err != nil {
		return TelemetryObservation{}, err
	}
	for _, obs := range obsList {
		if obs.StepID == stepID && obs.CallID == callID && obs.TechniqueID == tech.ID && obs.Provenance == TelemetryProvenanceManual {
			obs.Technique = tech
			return obs, nil
		}
	}
	return TelemetryObservation{}, sql.ErrNoRows
}

func (s *Store) LinkTelemetryEvent(taskID, eventID, observationID, actor string) (TelemetryAlertLink, error) {
	eventID, observationID = strings.TrimSpace(eventID), strings.TrimSpace(observationID)
	if eventID == "" || observationID == "" {
		return TelemetryAlertLink{}, fmt.Errorf("event_id and observation_id are required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.DB.Begin()
	if err != nil {
		return TelemetryAlertLink{}, err
	}
	defer tx.Rollback()
	if err = ensureTelemetryTaskWritable(tx, taskID); err != nil {
		return TelemetryAlertLink{}, err
	}
	if _, err = s.eventByID(tx, taskID, eventID); err != nil {
		return TelemetryAlertLink{}, ErrTelemetryEvent
	}
	var obsExists int
	if err = tx.QueryRow(`SELECT COUNT(*) FROM deep_assessment_technique_observations WHERE id=? AND task_id=?`, observationID, taskID).Scan(&obsExists); err != nil {
		return TelemetryAlertLink{}, err
	}
	if obsExists == 0 {
		return TelemetryAlertLink{}, sql.ErrNoRows
	}
	now := time.Now().UTC()
	linkID := "tlink:" + uuid.NewString()
	if _, err = tx.Exec(`INSERT INTO deep_assessment_alert_links(id,task_id,event_id,observation_id,link_method,reason,created_by,created_at)
		VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(event_id,observation_id) DO UPDATE SET link_method='manual',reason=excluded.reason,created_by=excluded.created_by,created_at=excluded.created_at`,
		linkID, taskID, eventID, observationID, TelemetryLinkManual, "manual review correlation", actor, now); err != nil {
		return TelemetryAlertLink{}, err
	}
	var link TelemetryAlertLink
	var createdAny any
	if err = tx.QueryRow(`SELECT id,event_id,observation_id,link_method,reason,created_by,created_at FROM deep_assessment_alert_links WHERE task_id=? AND event_id=? AND observation_id=?`, taskID, eventID, observationID).
		Scan(&link.ID, &link.EventID, &link.ObservationID, &link.LinkMethod, &link.Reason, &link.CreatedBy, &createdAny); err != nil {
		return TelemetryAlertLink{}, err
	}
	link.TaskID = taskID
	link.CreatedAt = telemetryTime(createdAny)
	if err = tx.Commit(); err != nil {
		return TelemetryAlertLink{}, err
	}
	return link, nil
}

func (s *Store) UnlinkTelemetryEvent(taskID, linkID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = ensureTelemetryTaskWritable(tx, taskID); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM deep_assessment_alert_links WHERE id=? AND task_id=?`, strings.TrimSpace(linkID), taskID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return tx.Commit()
}

func (s *Store) ListTelemetryEvents(taskID string, filter TelemetryEventFilter) (TelemetryEventPage, error) {
	if filter.Limit <= 0 {
		filter.Limit = 30
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	query := `SELECT e.id,e.task_id,e.source_id,s.name,s.kind,e.external_id,e.status,e.disposition,e.severity,e.rule_id,e.rule_name,e.technique_ids_json,e.observables_json,e.message,e.fired_at,e.received_at,e.raw_sha256,e.raw_bytes
		FROM deep_assessment_telemetry_events e JOIN deep_assessment_telemetry_sources s ON s.id=e.source_id WHERE e.task_id=?`
	args := []any{taskID}
	if filter.Unmatched {
		query += ` AND NOT EXISTS(SELECT 1 FROM deep_assessment_alert_links l WHERE l.event_id=e.id)`
	}
	if filter.Status != "" {
		query += ` AND e.status=?`
		args = append(args, filter.Status)
	}
	if filter.SourceID != "" {
		query += ` AND e.source_id=?`
		args = append(args, filter.SourceID)
	}
	if filter.Technique != "" {
		query += ` AND EXISTS(SELECT 1 FROM json_each(e.technique_ids_json) j WHERE j.value=?)`
		args = append(args, filter.Technique)
	}
	query += ` ORDER BY e.fired_at DESC,e.id DESC LIMIT ? OFFSET ?`
	args = append(args, filter.Limit+1, filter.Offset)
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return TelemetryEventPage{}, err
	}
	defer rows.Close()
	page := TelemetryEventPage{Events: []TelemetryEvent{}}
	for rows.Next() {
		ev, err := scanTelemetryEvent(rows, true)
		if err != nil {
			return TelemetryEventPage{}, err
		}
		page.Events = append(page.Events, ev)
	}
	if err = rows.Err(); err != nil {
		return TelemetryEventPage{}, err
	}
	hasMore := len(page.Events) > filter.Limit
	if hasMore {
		page.Events = page.Events[:filter.Limit]
	}
	page.HasMore = hasMore
	page.NextOffset = filter.Offset + len(page.Events)
	if err = s.attachEventLinks(page.Events); err != nil {
		return TelemetryEventPage{}, err
	}
	return page, nil
}

func (s *Store) attachEventLinks(events []TelemetryEvent) error {
	if len(events) == 0 {
		return nil
	}
	byID := map[string]*TelemetryEvent{}
	for i := range events {
		byID[events[i].ID] = &events[i]
	}
	rows, err := s.DB.Query(`SELECT l.id,l.task_id,l.event_id,l.observation_id,l.link_method,l.reason,l.created_by,l.created_at
		FROM deep_assessment_alert_links l WHERE l.event_id IN (SELECT value FROM json_each(?)) ORDER BY l.created_at,l.id`, jsonStringArray(events))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var link TelemetryAlertLink
		var createdAny any
		if err = rows.Scan(&link.ID, &link.TaskID, &link.EventID, &link.ObservationID, &link.LinkMethod, &link.Reason, &link.CreatedBy, &createdAny); err != nil {
			return err
		}
		link.CreatedAt = telemetryTime(createdAny)
		if ev := byID[link.EventID]; ev != nil {
			ev.Links = append(ev.Links, link)
			ev.LinkCount = len(ev.Links)
		}
	}
	return rows.Err()
}

func jsonStringArray(values []TelemetryEvent) string {
	ids := make([]string, 0, len(values))
	for _, ev := range values {
		ids = append(ids, ev.ID)
	}
	b, _ := json.Marshal(ids)
	return string(b)
}

func loadTelemetryTask(q telemetryQueryer, taskID string) (*Task, error) {
	var payload string
	if err := q.QueryRow(`SELECT payload FROM deep_assessments WHERE id=?`, taskID).Scan(&payload); err != nil {
		return nil, err
	}
	var task Task
	if err := json.Unmarshal([]byte(payload), &task); err != nil {
		return nil, err
	}
	task.Continuous()
	return &task, nil
}

type telemetryQueryer interface {
	Query(string, ...any) (*sql.Rows, error)
	QueryRow(string, ...any) *sql.Row
}

type telemetryCall struct {
	ID         string
	StepID     string
	Tool       string
	Arguments  string
	Status     string
	StartedAt  time.Time
	FinishedAt time.Time
	UpdatedAt  time.Time
}

func (c telemetryCall) effectiveWindow() (time.Time, time.Time) {
	start := c.StartedAt
	if start.IsZero() {
		start = c.UpdatedAt
	}
	finish := c.FinishedAt
	if finish.IsZero() {
		switch c.Status {
		case "completed", "failed", "cancelled", "reconciled":
			finish = c.UpdatedAt
		}
	}
	if finish.IsZero() {
		finish = start
	}
	return start, finish
}

func scanTelemetryCall(row telemetryScanner) (telemetryCall, error) {
	var c telemetryCall
	var startedAny, finishedAny, updatedAny any
	err := row.Scan(&c.ID, &c.StepID, &c.Tool, &c.Arguments, &c.Status, &startedAny, &finishedAny, &updatedAny)
	if err != nil {
		return c, err
	}
	c.StartedAt = telemetryTime(startedAny)
	c.FinishedAt = telemetryTime(finishedAny)
	c.UpdatedAt = telemetryTime(updatedAny)
	return c, nil
}

func loadTelemetryCall(q telemetryQueryer, taskID, callID string) (telemetryCall, error) {
	return scanTelemetryCall(q.QueryRow(`SELECT id,step_id,tool,arguments,status,started_at,finished_at,updated_at FROM deep_assessment_calls WHERE id=? AND task_id=?`, callID, taskID))
}

func loadTelemetryCalls(q telemetryQueryer, taskID string) (map[string]telemetryCall, error) {
	rows, err := q.Query(`SELECT id,step_id,tool,arguments,status,started_at,finished_at,updated_at FROM deep_assessment_calls WHERE task_id=?`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]telemetryCall{}
	for rows.Next() {
		c, err := scanTelemetryCall(rows)
		if err != nil {
			return nil, err
		}
		out[c.ID] = c
	}
	return out, rows.Err()
}

func loadTelemetryObservations(q telemetryQueryer, taskID string) ([]TelemetryObservation, error) {
	rows, err := q.Query(`SELECT id,task_id,step_id,call_id,technique_id,provenance,confidence,started_at,finished_at,evidence_json,created_at
		FROM deep_assessment_technique_observations WHERE task_id=? ORDER BY created_at,id`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TelemetryObservation{}
	for rows.Next() {
		var obs TelemetryObservation
		var startedAny, finishedAny, createdAny any
		var evidenceJSON string
		if err := rows.Scan(&obs.ID, &obs.TaskID, &obs.StepID, &obs.CallID, &obs.TechniqueID, &obs.Provenance, &obs.Confidence, &startedAny, &finishedAny, &evidenceJSON, &createdAny); err != nil {
			return nil, err
		}
		if t := telemetryTime(startedAny); !t.IsZero() {
			obs.StartedAt = &t
		}
		if t := telemetryTime(finishedAny); !t.IsZero() {
			obs.FinishedAt = &t
		}
		obs.CreatedAt = telemetryTime(createdAny)
		if evidenceJSON != "" {
			_ = json.Unmarshal([]byte(evidenceJSON), &obs.Evidence)
		}
		out = append(out, obs)
	}
	return out, rows.Err()
}

func loadTelemetryLinks(q telemetryQueryer, taskID string) ([]TelemetryAlertLink, error) {
	rows, err := q.Query(`SELECT id,task_id,event_id,observation_id,link_method,reason,created_by,created_at FROM deep_assessment_alert_links WHERE task_id=? ORDER BY created_at,id`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TelemetryAlertLink{}
	for rows.Next() {
		var l TelemetryAlertLink
		var createdAny any
		if err := rows.Scan(&l.ID, &l.TaskID, &l.EventID, &l.ObservationID, &l.LinkMethod, &l.Reason, &l.CreatedBy, &createdAny); err != nil {
			return nil, err
		}
		l.CreatedAt = telemetryTime(createdAny)
		out = append(out, l)
	}
	return out, rows.Err()
}

func indexCallTechniquesTx(tx *sql.Tx, taskID, stepID, callID, tool, arguments, state string, startedAt, finishedAt time.Time, cfg config.PurpleTeamConfig) error {
	if state != "completed" && state != "failed" && state != "reconciled" {
		return nil
	}
	matches := InferTechniques(tool, arguments)
	for _, match := range matches {
		evidence, _ := json.Marshal(map[string]any{"tool": tool, "rule": match.Rule})
		if _, err := tx.Exec(`INSERT OR IGNORE INTO deep_assessment_technique_observations(id,task_id,step_id,call_id,technique_id,provenance,confidence,started_at,finished_at,evidence_json,created_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?)`, "tobs:"+uuid.NewString(), taskID, stepID, callID, match.TechniqueID, TelemetryProvenanceRule, 1.0, telemetryTimeParam(startedAt), telemetryTimeParam(finishedAt), string(evidence), time.Now().UTC()); err != nil {
			return err
		}
	}
	if len(matches) == 0 {
		return nil
	}
	_, err := autoLinkUnlinkedEventsTx(tx, taskID, cfg)
	return err
}

func autoLinkUnlinkedEventsTx(tx *sql.Tx, taskID string, cfg config.PurpleTeamConfig) (int, error) {
	rows, err := tx.Query(`SELECT e.id,e.task_id,e.source_id,s.name,s.kind,e.external_id,e.status,e.disposition,e.severity,e.rule_id,e.rule_name,e.technique_ids_json,e.observables_json,e.message,e.fired_at,e.received_at,e.raw_sha256,e.raw_bytes
		FROM deep_assessment_telemetry_events e JOIN deep_assessment_telemetry_sources s ON s.id=e.source_id
		WHERE e.task_id=? AND NOT EXISTS(SELECT 1 FROM deep_assessment_alert_links l WHERE l.event_id=e.id) ORDER BY e.fired_at`, taskID)
	if err != nil {
		return 0, err
	}
	events := []TelemetryEvent{}
	for rows.Next() {
		ev, scanErr := scanTelemetryEvent(rows, true)
		if scanErr != nil {
			rows.Close()
			return 0, scanErr
		}
		events = append(events, ev)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()
	if len(events) == 0 {
		return 0, nil
	}
	task, err := loadTelemetryTask(tx, taskID)
	if err != nil {
		return 0, err
	}
	observations, err := loadTelemetryObservations(tx, taskID)
	if err != nil {
		return 0, err
	}
	calls, err := loadTelemetryCalls(tx, taskID)
	if err != nil {
		return 0, err
	}
	assets, err := loadTelemetryAssetIdentities(tx, taskID)
	if err != nil {
		return 0, err
	}
	now := time.Now().UTC()
	linked := 0
	for i := range events {
		n, linkErr := linkTelemetryEventWithDataTx(tx, taskID, task, observations, calls, assets, &events[i], cfg, now)
		if linkErr != nil {
			return linked, linkErr
		}
		linked += n
	}
	return linked, nil
}

func autoLinkTelemetryEventTx(tx *sql.Tx, taskID string, event *TelemetryEvent, cfg config.PurpleTeamConfig) (int, error) {
	task, err := loadTelemetryTask(tx, taskID)
	if err != nil {
		return 0, err
	}
	observations, err := loadTelemetryObservations(tx, taskID)
	if err != nil {
		return 0, err
	}
	calls, err := loadTelemetryCalls(tx, taskID)
	if err != nil {
		return 0, err
	}
	assets, err := loadTelemetryAssetIdentities(tx, taskID)
	if err != nil {
		return 0, err
	}
	return linkTelemetryEventWithDataTx(tx, taskID, task, observations, calls, assets, event, cfg, time.Now().UTC())
}

func linkTelemetryEventWithDataTx(tx *sql.Tx, taskID string, task *Task, observations []TelemetryObservation, calls map[string]telemetryCall, assets map[string]telemetryAssetIdentity, event *TelemetryEvent, cfg config.PurpleTeamConfig, now time.Time) (int, error) {
	candidates := autoLinkCandidates(task, observations, calls, assets, *event, cfg, now)
	if len(candidates) == 0 {
		return 0, nil
	}
	inserted := 0
	for _, obs := range candidates {
		ok, err := insertAutoAlertLinkTx(tx, taskID, event.ID, obs.ID, "unique execution-edge match within correlation window", now)
		if err != nil {
			return inserted, err
		}
		if ok {
			inserted++
		}
	}
	return inserted, nil
}

// loadTelemetryAssetIdentities returns normalized host/IP/domain identifiers for
// assets anchored to the assessment.
type telemetryAssetIdentity struct {
	ID     string
	Host   string
	IP     string
	Domain string
}

func loadTelemetryAssetIdentities(q telemetryQueryer, taskID string) (map[string]telemetryAssetIdentity, error) {
	rows, err := q.Query(`SELECT a.id,COALESCE(a.host,''),COALESCE(a.ip,''),COALESCE(a.domain,'') FROM deep_assessment_assets da JOIN assets a ON a.id=da.asset_id WHERE da.task_id=?`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]telemetryAssetIdentity{}
	for rows.Next() {
		var a telemetryAssetIdentity
		if err := rows.Scan(&a.ID, &a.Host, &a.IP, &a.Domain); err != nil {
			return nil, err
		}
		out[a.ID] = a
	}
	return out, rows.Err()
}

func normalizeObservableHost(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	raw = strings.TrimSuffix(raw, ".")
	if i := strings.LastIndex(raw, ":"); i > 0 && !strings.Contains(raw[i+1:], "]") {
		if _, err := strconv.Atoi(raw[i+1:]); err == nil {
			raw = raw[:i]
		}
	}
	return strings.Trim(raw, "[]")
}

func eventTargets(event TelemetryEvent) map[string]bool {
	targets := map[string]bool{}
	add := func(v string) {
		v = strings.ToLower(strings.TrimSpace(v))
		if v == "" {
			return
		}
		targets[v] = true
		if host := normalizeObservableHost(v); host != "" {
			targets[host] = true
		}
	}
	if event.Observables.AssetID != "" {
		targets["asset:"+event.Observables.AssetID] = true
	}
	add(event.Observables.Host)
	add(event.Observables.IP)
	if event.Observables.URL != "" {
		if host := normalizeObservableHost(event.Observables.URL); host != "" {
			targets[host] = true
		}
		if u, err := parseURL(event.Observables.URL); err == nil {
			add(u.Hostname())
			add(u.Host)
		}
	}
	return targets
}

func eventHasAssetTarget(event TelemetryEvent) bool {
	return event.Observables.AssetID != "" || event.Observables.Host != "" || event.Observables.IP != "" || event.Observables.URL != ""
}

func autoLinkCandidates(task *Task, observations []TelemetryObservation, calls map[string]telemetryCall, assets map[string]telemetryAssetIdentity, event TelemetryEvent, cfg config.PurpleTeamConfig, now time.Time) []TelemetryObservation {
	techniques := map[string]bool{}
	for _, id := range event.TechniqueIDs {
		techniques[id] = true
	}
	targets := eventTargets(event)
	fired := event.FiredAt
	skew := time.Duration(cfg.ClockSkewSeconds) * time.Second
	grace := time.Duration(cfg.CorrelationGraceSeconds) * time.Second
	candidates := []TelemetryObservation{}
	edges := map[string]bool{}
	for _, obs := range observations {
		if obs.CallID == "" {
			continue
		}
		if len(techniques) > 0 && !techniques[obs.TechniqueID] {
			continue
		}
		call, ok := calls[obs.CallID]
		if !ok || call.StepID != obs.StepID {
			continue
		}
		start, finish := call.effectiveWindow()
		if obs.StartedAt != nil && !obs.StartedAt.IsZero() {
			start = *obs.StartedAt
		}
		if obs.FinishedAt != nil && !obs.FinishedAt.IsZero() {
			finish = *obs.FinishedAt
		}
		lower := start.Add(-skew)
		upper := finish.Add(grace).Add(skew)
		open := finish.IsZero() || call.Status == "running" || call.Status == "uncertain"
		if open {
			upper = now.Add(grace).Add(skew)
		}
		if fired.Before(lower) || fired.After(upper) {
			continue
		}
		step := task.Step(obs.StepID)
		if step == nil {
			continue
		}
		if eventHasAssetTarget(event) {
			matched := false
			stepAssets := map[string]bool{}
			for _, id := range step.AssetIDs {
				stepAssets[id] = true
			}
			for _, id := range step.AssetIDs {
				if targets["asset:"+id] {
					matched = true
					break
				}
				if a, exists := assets[id]; exists {
					for _, value := range []string{a.ID, a.Host, a.IP, a.Domain} {
						norm := normalizeObservableHost(value)
						if norm != "" && targets[norm] {
							matched = true
							break
						}
					}
				}
				if matched {
					break
				}
			}
			if !matched {
				continue
			}
		}
		edges[obs.StepID+"\x00"+obs.CallID] = true
		candidates = append(candidates, obs)
	}
	if len(edges) != 1 || len(candidates) == 0 {
		return nil
	}
	return candidates
}

func parseURL(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw != "" && !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	return url.Parse(raw)
}

// Sorted string slices are used in JSON output for deterministic assertions.
func sortedStrings(values map[string]bool) []string {
	out := make([]string, 0, len(values))
	for v := range values {
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}
