package cvevalidation

import (
	"crypto/aes"
	"crypto/cipher"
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
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"cyberstrike-ai/internal/database"

	"github.com/google/uuid"
)

func hashDetectionToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func encryptDetectionSecret(key []byte, sourceID, plaintext string) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	aad := []byte("cve-validation\x00" + sourceID)
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), aad)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func decryptDetectionSecret(key []byte, sourceID, encoded string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}
	plain, err := gcm.Open(nil, raw[:nonceSize], raw[nonceSize:], []byte("cve-validation\x00"+sourceID))
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func detectionSourceColumns() string {
	return `id,kind,adapter,name,enabled,coverage_json,mapping_json,created_by,created_at,updated_at,last_event_at,last_error`
}

func scanDetectionSource(scanner interface{ Scan(...any) error }) (DetectionSource, error) {
	var source DetectionSource
	var enabled int
	var coverageJSON, mappingJSON string
	var createdAny, updatedAny, lastAny any
	err := scanner.Scan(&source.ID, &source.Kind, &source.Adapter, &source.Name, &enabled, &coverageJSON,
		&mappingJSON, &source.CreatedBy, &createdAny, &updatedAny, &lastAny, &source.LastError)
	if err != nil {
		return source, err
	}
	source.Enabled = enabled != 0
	source.CreatedAt = parseDBTime(createdAny)
	source.UpdatedAt = parseDBTime(updatedAny)
	source.LastEventAt = timePtrFromAny(lastAny)
	_ = json.Unmarshal([]byte(coverageJSON), &source.Coverage)
	if normalized, ok := source.Coverage.Normalized(); ok {
		source.Coverage = normalized
	}
	_ = json.Unmarshal([]byte(mappingJSON), &source.Mapping)
	if source.Mapping == nil {
		source.Mapping = map[string]any{}
	}
	return source, nil
}

func normalizeDetectionSourceInput(in DetectionSourceInput, existing *DetectionSource) (DetectionSourceInput, error) {
	if existing == nil {
		in.Name = sanitizeText(in.Name, 120)
		in.Kind = strings.ToLower(strings.TrimSpace(in.Kind))
		in.Adapter = strings.ToLower(strings.TrimSpace(in.Adapter))
		if in.Adapter == "" {
			in.Adapter = SourceAdapterGeneric
		}
		if in.Coverage == nil {
			coverage := DetectionCoverage{Mode: "assets", AssetIDs: []string{}, ProjectIDs: []string{}}
			in.Coverage = &coverage
		}
		if in.Mapping == nil {
			mapping := map[string]any{}
			in.Mapping = &mapping
		}
	} else {
		if in.Name == "" {
			in.Name = existing.Name
		} else {
			in.Name = sanitizeText(in.Name, 120)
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
	case DetectionKindSIEM, DetectionKindEDR, DetectionKindWAF:
	default:
		return in, fmt.Errorf("%w: source kind must be siem, edr, or waf", ErrInvalid)
	}
	if in.Adapter != SourceAdapterGeneric {
		return in, fmt.Errorf("%w: adapter must be generic", ErrInvalid)
	}
	if strings.TrimSpace(in.Name) == "" || len([]rune(in.Name)) > 120 {
		return in, fmt.Errorf("%w: source name is required and must be at most 120 characters", ErrInvalid)
	}
	coverage, ok := in.Coverage.Normalized()
	if !ok {
		return in, fmt.Errorf("%w: coverage must be all, assets, or projects with at most 256 IDs", ErrInvalid)
	}
	in.Coverage = &coverage
	return in, nil
}

func (s *Service) CreateDetectionSource(actor string, in DetectionSourceInput) (DetectionSourceCreated, error) {
	if !s.Config().Enabled {
		return DetectionSourceCreated{}, ErrDisabled
	}
	normalized, err := normalizeDetectionSourceInput(in, nil)
	if err != nil {
		return DetectionSourceCreated{}, err
	}
	key, err := s.DB.SecretKey()
	if err != nil {
		return DetectionSourceCreated{}, err
	}
	sourceID := "dsrc:" + uuid.NewString()
	token, err := randomSecret()
	if err != nil {
		return DetectionSourceCreated{}, err
	}
	signingSecret, err := randomSecret()
	if err != nil {
		return DetectionSourceCreated{}, err
	}
	ciphertext, err := encryptDetectionSecret(key, sourceID, signingSecret)
	if err != nil {
		return DetectionSourceCreated{}, err
	}
	coverageJSON, _ := json.Marshal(normalized.Coverage)
	mappingJSON, _ := json.Marshal(normalized.Mapping)
	enabled := true
	if normalized.Enabled != nil {
		enabled = *normalized.Enabled
	}
	now := s.now()
	source := DetectionSource{
		ID: sourceID, Kind: normalized.Kind, Adapter: normalized.Adapter, Name: normalized.Name,
		Enabled: enabled, Coverage: *normalized.Coverage, Mapping: *normalized.Mapping,
		CreatedBy: actor, CreatedAt: now, UpdatedAt: now,
	}
	if _, err = s.DB.Exec(`INSERT INTO cve_detection_sources
		(id,kind,adapter,name,enabled,coverage_json,mapping_json,token_hash,secret_ciphertext,created_by,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		source.ID, source.Kind, source.Adapter, source.Name, boolInt(enabled), string(coverageJSON), string(mappingJSON),
		hashDetectionToken(token), ciphertext, actor, now, now); err != nil {
		return DetectionSourceCreated{}, fmt.Errorf("create detection source: %w", err)
	}
	return DetectionSourceCreated{DetectionSource: source, Token: token, SigningSecret: signingSecret, WebhookPath: "/api/webhooks/cve-validation/" + sourceID}, nil
}

func (s *Service) UpdateDetectionSource(sourceID string, in DetectionSourceInput) (DetectionSource, error) {
	if !s.Config().Enabled {
		return DetectionSource{}, ErrDisabled
	}
	existing, err := s.getDetectionSource(sourceID)
	if err != nil {
		return DetectionSource{}, err
	}
	normalized, err := normalizeDetectionSourceInput(in, &existing)
	if err != nil {
		return DetectionSource{}, err
	}
	enabled := existing.Enabled
	if normalized.Enabled != nil {
		enabled = *normalized.Enabled
	}
	coverageJSON, _ := json.Marshal(normalized.Coverage)
	mappingJSON, _ := json.Marshal(normalized.Mapping)
	now := s.now()
	if _, err = s.DB.Exec(`UPDATE cve_detection_sources SET kind=?,adapter=?,name=?,enabled=?,coverage_json=?,mapping_json=?,updated_at=? WHERE id=?`,
		normalized.Kind, normalized.Adapter, normalized.Name, boolInt(enabled), string(coverageJSON), string(mappingJSON), now, sourceID); err != nil {
		return DetectionSource{}, err
	}
	existing.Kind = normalized.Kind
	existing.Adapter = normalized.Adapter
	existing.Name = normalized.Name
	existing.Enabled = enabled
	existing.Coverage = *normalized.Coverage
	existing.Mapping = *normalized.Mapping
	existing.UpdatedAt = now
	return existing, nil
}

func (s *Service) RotateDetectionSource(sourceID string) (DetectionSourceCreated, error) {
	if !s.Config().Enabled {
		return DetectionSourceCreated{}, ErrDisabled
	}
	if _, err := s.getDetectionSource(sourceID); err != nil {
		return DetectionSourceCreated{}, err
	}
	key, err := s.DB.SecretKey()
	if err != nil {
		return DetectionSourceCreated{}, err
	}
	token, err := randomSecret()
	if err != nil {
		return DetectionSourceCreated{}, err
	}
	signingSecret, err := randomSecret()
	if err != nil {
		return DetectionSourceCreated{}, err
	}
	ciphertext, err := encryptDetectionSecret(key, sourceID, signingSecret)
	if err != nil {
		return DetectionSourceCreated{}, err
	}
	now := s.now()
	if _, err = s.DB.Exec(`UPDATE cve_detection_sources SET token_hash=?,secret_ciphertext=?,updated_at=? WHERE id=?`,
		hashDetectionToken(token), ciphertext, now, sourceID); err != nil {
		return DetectionSourceCreated{}, err
	}
	source, err := s.getDetectionSource(sourceID)
	if err != nil {
		return DetectionSourceCreated{}, err
	}
	return DetectionSourceCreated{DetectionSource: source, Token: token, SigningSecret: signingSecret, WebhookPath: "/api/webhooks/cve-validation/" + sourceID}, nil
}

func (s *Service) DeleteDetectionSource(sourceID string) error {
	if !s.Config().Enabled {
		return ErrDisabled
	}
	if _, err := s.getDetectionSource(sourceID); err != nil {
		return err
	}
	var correlated int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM cve_validation_correlations c JOIN cve_detection_events e ON e.id=c.event_id WHERE e.source_id=?`, sourceID).Scan(&correlated); err != nil {
		return err
	}
	if correlated > 0 {
		return fmt.Errorf("%w: source has correlated validation evidence; disable it instead of deleting", ErrConflict)
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`DELETE FROM cve_detection_events WHERE source_id=?`, sourceID); err != nil {
		return err
	}
	if _, err = tx.Exec(`DELETE FROM cve_detection_sources WHERE id=?`, sourceID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) getDetectionSource(sourceID string) (DetectionSource, error) {
	source, err := scanDetectionSource(s.DB.QueryRow(`SELECT `+detectionSourceColumns()+` FROM cve_detection_sources WHERE id=?`, sourceID))
	if errors.Is(err, sql.ErrNoRows) {
		return DetectionSource{}, ErrNotFound
	}
	return source, err
}

func (s *Service) ListDetectionSources() ([]DetectionSource, error) {
	rows, err := s.DB.Query(`SELECT ` + detectionSourceColumns() + ` FROM cve_detection_sources ORDER BY created_at,id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DetectionSource{}
	for rows.Next() {
		source, scanErr := scanDetectionSource(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, source)
	}
	return out, rows.Err()
}

func (s *Service) detectionSourceAuth(sourceID string) (DetectionSource, string, string, error) {
	var source DetectionSource
	var tokenHash, ciphertext string
	var enabled int
	var coverageJSON, mappingJSON string
	var createdAny, updatedAny, lastAny any
	err := s.DB.QueryRow(`SELECT id,kind,adapter,name,enabled,coverage_json,mapping_json,created_by,created_at,updated_at,last_event_at,last_error,token_hash,secret_ciphertext
		FROM cve_detection_sources WHERE id=?`, sourceID).Scan(
		&source.ID, &source.Kind, &source.Adapter, &source.Name, &enabled, &coverageJSON, &mappingJSON, &source.CreatedBy,
		&createdAny, &updatedAny, &lastAny, &source.LastError, &tokenHash, &ciphertext)
	if errors.Is(err, sql.ErrNoRows) {
		return source, "", "", ErrSourceAuth
	}
	if err != nil {
		return source, "", "", err
	}
	source.Enabled = enabled != 0
	source.CreatedAt = parseDBTime(createdAny)
	source.UpdatedAt = parseDBTime(updatedAny)
	source.LastEventAt = timePtrFromAny(lastAny)
	_ = json.Unmarshal([]byte(coverageJSON), &source.Coverage)
	_ = json.Unmarshal([]byte(mappingJSON), &source.Mapping)
	if normalized, ok := source.Coverage.Normalized(); ok {
		source.Coverage = normalized
	}
	return source, tokenHash, ciphertext, nil
}

func (s *Service) AuthenticateDetectionSourceToken(sourceID, token string) (DetectionSource, error) {
	source, tokenHash, _, err := s.detectionSourceAuth(sourceID)
	if err != nil || !source.Enabled || token == "" {
		return DetectionSource{}, ErrSourceAuth
	}
	actualHash := hashDetectionToken(token)
	if subtle.ConstantTimeCompare([]byte(actualHash), []byte(tokenHash)) != 1 {
		return DetectionSource{}, ErrSourceAuth
	}
	return source, nil
}

func (s *Service) VerifyDetectionSignature(source DetectionSource, signature, timestamp string, body []byte) error {
	signature = strings.TrimSpace(signature)
	timestamp = strings.TrimSpace(timestamp)
	if signature == "" && timestamp == "" {
		return nil
	}
	if signature == "" || timestamp == "" {
		return ErrSourceAuth
	}
	unix, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return ErrSourceAuth
	}
	if delta := time.Since(time.Unix(unix, 0)); delta > 5*time.Minute || delta < -5*time.Minute {
		return ErrSourceAuth
	}
	_, _, ciphertext, err := s.detectionSourceAuth(source.ID)
	if err != nil {
		return ErrSourceAuth
	}
	key, err := s.DB.SecretKey()
	if err != nil {
		return ErrSourceAuth
	}
	secret, err := decryptDetectionSecret(key, source.ID, ciphertext)
	if err != nil {
		return ErrSourceAuth
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	provided := strings.ToLower(strings.TrimPrefix(strings.ToLower(signature), "sha256="))
	if subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) != 1 {
		return ErrSourceAuth
	}
	return nil
}

func (s *Service) AllowWebhook(sourceID string, limit int) bool {
	if limit <= 0 {
		return true
	}
	now := s.now()
	s.rateMu.Lock()
	defer s.rateMu.Unlock()
	if s.rateEntries == nil {
		s.rateEntries = map[string]rateEntry{}
	}
	entry, ok := s.rateEntries[sourceID]
	if !ok || now.Sub(entry.windowAt) > time.Minute {
		s.rateEntries[sourceID] = rateEntry{count: 1, windowAt: now}
		return true
	}
	if entry.count >= limit {
		return false
	}
	entry.count++
	s.rateEntries[sourceID] = entry
	return true
}

func (s *Service) RecordDetectionSourceError(sourceID, message string) {
	if s == nil || s.DB == nil || sourceID == "" {
		return
	}
	_, _ = s.DB.Exec(`UPDATE cve_detection_sources SET last_error=? WHERE id=?`, sanitizeText(message, 500), sourceID)
}

func normalizeDetectionEventInput(source DetectionSource, in DetectionEventInput, raw []byte) (DetectionEventInput, error) {
	in.ExternalID = sanitizeText(in.ExternalID, 200)
	in.Status = strings.ToLower(strings.TrimSpace(in.Status))
	switch in.Status {
	case DetectionEventFired, DetectionEventResolved, DetectionEventSuppressed:
	default:
		return in, fmt.Errorf("%w: status must be fired, resolved, or suppressed", ErrInvalid)
	}
	in.Disposition = strings.ToLower(strings.TrimSpace(in.Disposition))
	if in.Disposition == "" {
		in.Disposition = DispositionUnknown
	}
	switch in.Disposition {
	case DispositionBlocked, DispositionDetected, DispositionAllowed, DispositionUnknown:
	default:
		return in, fmt.Errorf("%w: disposition must be blocked, detected, allowed, or unknown", ErrInvalid)
	}
	in.Severity = sanitizeText(in.Severity, 32)
	in.Rule.ID = sanitizeText(in.Rule.ID, 160)
	in.Rule.Name = sanitizeText(in.Rule.Name, 240)
	in.Message = sanitizeText(in.Message, 2000)
	in.Observables.AssetID = sanitizeText(in.Observables.AssetID, 160)
	in.Observables.ValidationID = sanitizeText(in.Observables.ValidationID, 160)
	in.Observables.Marker = sanitizeText(in.Observables.Marker, 160)
	in.Observables.Host = sanitizeText(in.Observables.Host, 255)
	in.Observables.IP = sanitizeText(in.Observables.IP, 80)
	in.Observables.URL = sanitizeText(in.Observables.URL, 1000)
	in.Observables.Path = sanitizeText(in.Observables.Path, 1000)
	in.Observables.User = sanitizeText(in.Observables.User, 160)
	in.Observables.Process = sanitizeText(in.Observables.Process, 300)
	now := time.Now().UTC()
	if in.FiredAt.IsZero() {
		in.FiredAt = now
	} else {
		in.FiredAt = in.FiredAt.UTC()
		if in.FiredAt.After(now.Add(24*time.Hour)) || in.FiredAt.Before(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) {
			return in, fmt.Errorf("%w: fired_at is outside the accepted time range", ErrInvalid)
		}
	}
	_ = source
	_ = raw
	return in, nil
}

func detectionEventColumns(withSource bool) string {
	base := `e.id,e.source_id,e.external_id,e.status,e.disposition,e.severity,e.rule_id,e.rule_name,e.observables_json,e.message,e.fired_at,e.received_at,e.raw_sha256,e.raw_bytes`
	if withSource {
		return `e.id,e.source_id,s.name,s.kind,e.external_id,e.status,e.disposition,e.severity,e.rule_id,e.rule_name,e.observables_json,e.message,e.fired_at,e.received_at,e.raw_sha256,e.raw_bytes`
	}
	return base
}

func scanDetectionEvent(scanner interface{ Scan(...any) error }, withSource bool) (DetectionEvent, error) {
	var event DetectionEvent
	var observablesJSON string
	var firedAny, receivedAny any
	var err error
	if withSource {
		err = scanner.Scan(&event.ID, &event.SourceID, &event.SourceName, &event.SourceKind, &event.ExternalID,
			&event.Status, &event.Disposition, &event.Severity, &event.RuleID, &event.RuleName, &observablesJSON,
			&event.Message, &firedAny, &receivedAny, &event.RawSHA256, &event.RawBytes)
	} else {
		err = scanner.Scan(&event.ID, &event.SourceID, &event.ExternalID, &event.Status, &event.Disposition,
			&event.Severity, &event.RuleID, &event.RuleName, &observablesJSON, &event.Message, &firedAny, &receivedAny,
			&event.RawSHA256, &event.RawBytes)
	}
	if err != nil {
		return event, err
	}
	event.FiredAt = parseDBTime(firedAny)
	event.ReceivedAt = parseDBTime(receivedAny)
	_ = json.Unmarshal([]byte(observablesJSON), &event.Observables)
	return event, nil
}

func (s *Service) IngestDetectionEvent(source DetectionSource, in DetectionEventInput, raw []byte) (DetectionEvent, error) {
	normalized, err := normalizeDetectionEventInput(source, in, raw)
	if err != nil {
		return DetectionEvent{}, err
	}
	now := s.now()
	rawHashSum := sha256.Sum256(raw)
	rawHash := hex.EncodeToString(rawHashSum[:])
	dedupeKey := normalized.ExternalID
	if dedupeKey == "" {
		dedupeKey = rawHash
	}
	observablesJSON, _ := json.Marshal(normalized.Observables)
	var existingID string
	err = s.DB.QueryRow(`SELECT id FROM cve_detection_events WHERE source_id=? AND dedupe_key=?`, source.ID, dedupeKey).Scan(&existingID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return DetectionEvent{}, err
	}
	eventID := existingID
	if eventID == "" {
		eventID = "cevt:" + uuid.NewString()
		if _, err = s.DB.Exec(`INSERT INTO cve_detection_events
			(id,source_id,external_id,dedupe_key,status,disposition,severity,rule_id,rule_name,observables_json,message,fired_at,received_at,raw_sha256,raw_bytes)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			eventID, source.ID, normalized.ExternalID, dedupeKey, normalized.Status, normalized.Disposition, normalized.Severity,
			normalized.Rule.ID, normalized.Rule.Name, string(observablesJSON), normalized.Message, normalized.FiredAt, now,
			rawHash, len(raw)); err != nil {
			return DetectionEvent{}, fmt.Errorf("store detection event: %w", err)
		}
	} else {
		if _, err = s.DB.Exec(`UPDATE cve_detection_events SET external_id=?,status=?,disposition=?,severity=?,rule_id=?,
			rule_name=?,observables_json=?,message=?,fired_at=?,received_at=?,raw_sha256=?,raw_bytes=? WHERE id=?`,
			normalized.ExternalID, normalized.Status, normalized.Disposition, normalized.Severity, normalized.Rule.ID,
			normalized.Rule.Name, string(observablesJSON), normalized.Message, normalized.FiredAt, now, rawHash, len(raw), eventID); err != nil {
			return DetectionEvent{}, err
		}
	}
	_, _ = s.DB.Exec(`UPDATE cve_detection_sources SET last_event_at=?, last_error='' WHERE id=?`, now, source.ID)
	return s.getDetectionEvent(eventID)
}

func (s *Service) getDetectionEvent(eventID string) (DetectionEvent, error) {
	event, err := scanDetectionEvent(s.DB.QueryRow(`SELECT `+detectionEventColumns(true)+`
		FROM cve_detection_events e JOIN cve_detection_sources s ON s.id=e.source_id WHERE e.id=?`, eventID), true)
	if errors.Is(err, sql.ErrNoRows) {
		return DetectionEvent{}, ErrNotFound
	}
	if err == nil {
		var linked int
		_ = s.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM cve_validation_correlations WHERE event_id=?)`, eventID).Scan(&linked)
		event.Linked = linked != 0
	}
	return event, err
}

func (s *Service) ListDetectionEvents(filter DetectionEventFilter) (DetectionEventPage, error) {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	where := []string{"1=1"}
	args := []any{}
	if value := strings.TrimSpace(filter.SourceID); value != "" {
		where = append(where, "e.source_id = ?")
		args = append(args, value)
	}
	if value := strings.TrimSpace(filter.Status); value != "" {
		where = append(where, "e.status = ?")
		args = append(args, strings.ToLower(value))
	}
	queryArgs := append(append([]any{}, args...), filter.Limit+1, filter.Offset)
	rows, err := s.DB.Query(`SELECT `+detectionEventColumns(true)+`, EXISTS(SELECT 1 FROM cve_validation_correlations c WHERE c.event_id=e.id)
		FROM cve_detection_events e JOIN cve_detection_sources s ON s.id=e.source_id
		WHERE `+strings.Join(where, " AND ")+` ORDER BY e.fired_at DESC, e.id DESC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return DetectionEventPage{}, err
	}
	defer rows.Close()
	events := []DetectionEvent{}
	for rows.Next() {
		var event DetectionEvent
		var observablesJSON string
		var firedAny, receivedAny any
		var linked int
		if err = rows.Scan(&event.ID, &event.SourceID, &event.SourceName, &event.SourceKind, &event.ExternalID,
			&event.Status, &event.Disposition, &event.Severity, &event.RuleID, &event.RuleName, &observablesJSON,
			&event.Message, &firedAny, &receivedAny, &event.RawSHA256, &event.RawBytes, &linked); err != nil {
			return DetectionEventPage{}, err
		}
		event.FiredAt = parseDBTime(firedAny)
		event.ReceivedAt = parseDBTime(receivedAny)
		_ = json.Unmarshal([]byte(observablesJSON), &event.Observables)
		event.Linked = linked != 0
		events = append(events, event)
	}
	if err = rows.Err(); err != nil {
		return DetectionEventPage{}, err
	}
	hasMore := len(events) > filter.Limit
	if hasMore {
		events = events[:filter.Limit]
	}
	return DetectionEventPage{Events: events, NextOffset: filter.Offset + len(events), HasMore: hasMore}, nil
}

func (s *Service) ListValidationCorrelations(validationID string) ([]ValidationCorrelation, error) {
	rows, err := s.DB.Query(`SELECT c.id,c.validation_id,c.event_id,c.source_id,c.link_method,c.reason,c.matched_at,
		e.id,e.source_id,s.name,s.kind,e.external_id,e.status,e.disposition,e.severity,e.rule_id,e.rule_name,
		e.observables_json,e.message,e.fired_at,e.received_at,e.raw_sha256,e.raw_bytes
		FROM cve_validation_correlations c
		LEFT JOIN cve_detection_events e ON e.id=c.event_id
		LEFT JOIN cve_detection_sources s ON s.id=e.source_id
		WHERE c.validation_id=? ORDER BY c.matched_at,c.id`, validationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ValidationCorrelation{}
	for rows.Next() {
		var link ValidationCorrelation
		var matchedAny any
		var eventID, eventSourceID, sourceName, sourceKind, externalID, status, disposition, severity, ruleID, ruleName, observablesJSON, message, rawSHA sql.NullString
		var firedAny, receivedAny any
		var rawBytes sql.NullInt64
		if err = rows.Scan(&link.ID, &link.ValidationID, &link.EventID, &link.SourceID, &link.LinkMethod, &link.Reason,
			&matchedAny, &eventID, &eventSourceID, &sourceName, &sourceKind, &externalID, &status, &disposition,
			&severity, &ruleID, &ruleName, &observablesJSON, &message, &firedAny, &receivedAny, &rawSHA, &rawBytes); err != nil {
			return nil, err
		}
		link.MatchedAt = parseDBTime(matchedAny)
		if eventID.Valid && eventID.String != "" {
			event := &DetectionEvent{
				ID: eventID.String, SourceID: eventSourceID.String, SourceName: sourceName.String, SourceKind: sourceKind.String,
				ExternalID: externalID.String, Status: status.String, Disposition: disposition.String, Severity: severity.String,
				RuleID: ruleID.String, RuleName: ruleName.String, Message: message.String,
				FiredAt: parseDBTime(firedAny), ReceivedAt: parseDBTime(receivedAny),
				RawSHA256: rawSHA.String, RawBytes: int(rawBytes.Int64), Linked: true,
			}
			_ = json.Unmarshal([]byte(observablesJSON.String), &event.Observables)
			link.Event = event
		}
		out = append(out, link)
	}
	return out, rows.Err()
}

const gapSelect = `SELECT g.id,g.validation_id,g.cve_id,g.asset_id,g.project_id,g.kind,g.title,g.detail,g.recommendation,
	g.severity,g.status,g.retest_validation_id,g.resolution_note,g.created_by,g.created_at,g.updated_at,
	COALESCE(c.title,''),COALESCE(a.host,''),COALESCE(a.ip,''),COALESCE(p.name,'')
	FROM cve_validation_gaps g
	LEFT JOIN cve_intel c ON c.cve_id=g.cve_id
	LEFT JOIN assets a ON a.id=g.asset_id
	LEFT JOIN projects p ON p.id=g.project_id`

func scanGap(scanner interface{ Scan(...any) error }) (ControlGap, error) {
	var gap ControlGap
	var createdAny, updatedAny any
	err := scanner.Scan(&gap.ID, &gap.ValidationID, &gap.CVEID, &gap.AssetID, &gap.ProjectID, &gap.Kind,
		&gap.Title, &gap.Detail, &gap.Recommendation, &gap.Severity, &gap.Status, &gap.RetestValidationID,
		&gap.ResolutionNote, &gap.CreatedBy, &createdAny, &updatedAny, &gap.CVETitle, &gap.AssetHost, &gap.AssetIP,
		&gap.ProjectName)
	if err != nil {
		return gap, err
	}
	gap.CreatedAt = parseDBTime(createdAny)
	gap.UpdatedAt = parseDBTime(updatedAny)
	return gap, nil
}

func (s *Service) GetGap(id string) (ControlGap, error) {
	gap, err := scanGap(s.DB.QueryRow(gapSelect+` WHERE g.id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ControlGap{}, ErrNotFound
	}
	return gap, err
}

func (s *Service) ListGaps(filter GapFilter) (GapPage, error) {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	where := []string{"1=1"}
	args := []any{}
	for _, item := range []struct{ column, value string }{
		{"g.status", filter.Status}, {"g.cve_id", filter.CVEID}, {"g.project_id", filter.ProjectID}, {"g.validation_id", filter.ValidationID},
	} {
		if value := strings.TrimSpace(item.value); value != "" {
			where = append(where, item.column+" = ?")
			if item.column == "g.cve_id" {
				value = strings.ToUpper(value)
			}
			args = append(args, value)
		}
	}
	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM cve_validation_gaps g WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return GapPage{}, err
	}
	queryArgs := append(append([]any{}, args...), filter.Limit, filter.Offset)
	rows, err := s.DB.Query(gapSelect+` WHERE `+whereSQL+` ORDER BY g.updated_at DESC, g.id DESC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return GapPage{}, err
	}
	defer rows.Close()
	items := []ControlGap{}
	for rows.Next() {
		gap, scanErr := scanGap(rows)
		if scanErr != nil {
			return GapPage{}, scanErr
		}
		items = append(items, gap)
	}
	return GapPage{Items: items, Total: total, Offset: filter.Offset, Limit: filter.Limit, HasMore: filter.Offset+len(items) < total}, rows.Err()
}

func (s *Service) UpdateGap(id string, input GapUpdateInput) (ControlGap, error) {
	if !s.Config().Enabled {
		return ControlGap{}, ErrDisabled
	}
	if _, err := s.GetGap(id); err != nil {
		return ControlGap{}, err
	}
	status := strings.ToLower(strings.TrimSpace(input.Status))
	switch status {
	case "", GapStatusOpen, GapStatusInProgress, GapStatusTuned, GapStatusAcceptedRisk:
	default:
		return ControlGap{}, fmt.Errorf("%w: gap status must be open, in_progress, tuned, or accepted_risk", ErrInvalid)
	}
	now := s.now()
	if status == "" {
		_, err := s.DB.Exec(`UPDATE cve_validation_gaps SET resolution_note=?, updated_at=? WHERE id=?`, sanitizeText(input.ResolutionNote, 2000), now, id)
		if err != nil {
			return ControlGap{}, err
		}
	} else {
		_, err := s.DB.Exec(`UPDATE cve_validation_gaps SET status=?, resolution_note=?, updated_at=? WHERE id=?`,
			status, sanitizeText(input.ResolutionNote, 2000), now, id)
		if err != nil {
			return ControlGap{}, err
		}
	}
	return s.GetGap(id)
}

func (s *Service) Overview() (Overview, error) {
	cfg := s.Config()
	overview := Overview{
		Enabled: cfg.Enabled,
		Policy: PolicyView{
			Enabled: cfg.Enabled, IngestionEnabled: cfg.IngestionEnabled, SyncIntervalMinutes: cfg.SyncIntervalMinutes,
			MaxItemsPerSync: cfg.MaxItemsPerSync, AutoQueueEnabled: cfg.AutoQueueEnabled, AutoQueueMaxTier: cfg.AutoQueueMaxTier,
			ProcessingDelaySeconds: cfg.ProcessingDelaySeconds, AllowedWindowStartHourUTC: cfg.AllowedWindowStartHourUTC,
			AllowedWindowEndHourUTC: cfg.AllowedWindowEndHourUTC, AttributionHeader: cfg.AttributionHeader,
			AttributionPrefix: cfg.AttributionPrefix, MaxActionsPerRun: cfg.MaxActionsPerRun,
			MaxTargetsPerCVE: cfg.MaxTargetsPerCVE, RetentionDays: cfg.RetentionDays, BaselineIsolation: true,
			CanonicalSources: map[string]string{
				"cve_org": cfg.CVEOrgBaseURL, "nvd": cfg.NVDBaseURL, "cve_circl": cfg.CIRCLBaseURL,
				"kev": cfg.KEVFeedURL, "epss": cfg.EPSSBaseURL,
			},
		},
		Counts:              map[string]int{},
		IntelByTier:         map[string]int{},
		ValidationsByStatus: map[string]int{},
		Verdicts:            map[string]int{},
		GapsByStatus:        map[string]int{},
		BaselineIsolation:   true,
	}
	runs, err := s.listSyncRuns(1)
	if err != nil {
		return Overview{}, err
	}
	if len(runs) > 0 {
		overview.LastSync = &runs[0]
	}
	// Intel counts.
	overview.Counts["intel_total"] = s.countQuery(`SELECT COUNT(*) FROM cve_intel`)
	overview.Counts["intel_matched"] = s.countQuery(`SELECT COUNT(*) FROM cve_intel WHERE match_status='matched'`)
	overview.IntelUnmatched = s.countQuery(`SELECT COUNT(*) FROM cve_intel WHERE match_status='unmatched'`)
	for _, tier := range []string{TierCritical, TierHigh, TierMedium, TierLow} {
		overview.IntelByTier[tier] = s.countQuery(`SELECT COUNT(*) FROM cve_intel WHERE priority_tier=?`, tier)
	}
	for _, status := range []string{RequestStatusAwaitingApproval, RequestStatusQueued, RequestStatusRunning, RequestStatusAwaitingMeasurement, RequestStatusCompleted, RequestStatusRejected, RequestStatusCancelled, RequestStatusFailed} {
		overview.ValidationsByStatus[status] = s.countQuery(`SELECT COUNT(*) FROM cve_validation_requests WHERE status=?`, status)
	}
	for _, verdict := range []string{VerdictBlocked, VerdictDetected, VerdictPartial, VerdictMissed, VerdictNotMonitored, VerdictInconclusive} {
		overview.Verdicts[verdict] = s.countQuery(`SELECT COUNT(*) FROM cve_validation_requests WHERE verdict=?`, verdict)
	}
	for _, status := range []string{GapStatusOpen, GapStatusInProgress, GapStatusTuned, GapStatusRetestRequested, GapStatusRetestPassed, GapStatusRetestFailed, GapStatusAcceptedRisk} {
		overview.GapsByStatus[status] = s.countQuery(`SELECT COUNT(*) FROM cve_validation_gaps WHERE status=?`, status)
	}
	// Average detection latency across measured fired/blocked partial verdicts.
	var avg sql.NullFloat64
	_ = s.DB.QueryRow(`SELECT AVG(detection_latency_ms), COUNT(detection_latency_ms) FROM cve_validation_requests WHERE verdict IN (?,?,?) AND detection_latency_ms IS NOT NULL`,
		VerdictBlocked, VerdictDetected, VerdictPartial).Scan(&avg, &overview.DetectionSamples)
	if avg.Valid {
		value := int64(avg.Float64)
		overview.AvgDetectionLatencyMS = &value
	}
	overview.Sources = s.countQuery(`SELECT COUNT(*) FROM cve_detection_sources`)
	overview.EnabledSources = s.countQuery(`SELECT COUNT(*) FROM cve_detection_sources WHERE enabled=1`)
	overview.Events = s.countQuery(`SELECT COUNT(*) FROM cve_detection_events`)
	covered := overview.Verdicts[VerdictBlocked] + overview.Verdicts[VerdictDetected] + overview.Verdicts[VerdictPartial] + overview.Verdicts[VerdictMissed] + overview.Verdicts[VerdictNotMonitored]
	if covered > 0 {
		rate := float64(overview.Verdicts[VerdictBlocked]+overview.Verdicts[VerdictDetected]) / float64(covered)
		overview.CoverageRate = &rate
	}
	sources, err := s.ListDetectionSources()
	if err == nil {
		overview.SourcesList = sources
	}
	return overview, nil
}

func (s *Service) countQuery(query string, args ...any) int {
	var count int
	if err := s.DB.QueryRow(query, args...).Scan(&count); err != nil {
		return 0
	}
	return count
}

func (s *Service) BuildReport() (Report, error) {
	now := s.now()
	overview, err := s.Overview()
	if err != nil {
		return Report{}, err
	}
	report := Report{GeneratedAt: now}
	report.Summary = ReportSummary{
		IntelTotal: overview.Counts["intel_total"], MatchedIntel: overview.Counts["intel_matched"],
		UnmatchedIntel: overview.IntelUnmatched, ExposureByTier: overview.IntelByTier,
		ValidationsTotal: overview.countTotalValidations(overview.ValidationsByStatus),
		Verdicts:         overview.Verdicts, AvgDetectionLatencyMS: overview.AvgDetectionLatencyMS,
		DetectionSamples: overview.DetectionSamples, CoverageRate: overview.CoverageRate,
		OpenGaps:    overview.GapsByStatus[GapStatusOpen] + overview.GapsByStatus[GapStatusInProgress] + overview.GapsByStatus[GapStatusRetestFailed],
		KevExposure: s.countQuery(`SELECT COUNT(*) FROM cve_intel WHERE kev=1 AND match_status='matched'`),
	}
	// Exposure rows: highest risk matched or awareness CVEs, limited for report readability.
	rows, err := s.DB.Query(`SELECT c.cve_id,c.title,c.severity,c.priority_tier,c.priority_score,c.exploitation_status,
		c.cvss_score,c.epss_score,c.kev,(SELECT COUNT(*) FROM cve_asset_matches m WHERE m.cve_id=c.cve_id),
		(SELECT COUNT(*) FROM cve_validation_requests v WHERE v.cve_id=c.cve_id)
		FROM cve_intel c ORDER BY CASE c.priority_tier WHEN 'critical' THEN 1 WHEN 'high' THEN 2 WHEN 'medium' THEN 3 ELSE 4 END,
		c.priority_score DESC, COALESCE(c.modified_at,c.updated_at) DESC LIMIT 25`)
	if err != nil {
		return Report{}, err
	}
	for rows.Next() {
		var row ReportCVERow
		var kev int
		if err = rows.Scan(&row.CVEID, &row.Title, &row.Severity, &row.PriorityTier, &row.PriorityScore,
			&row.ExploitationStatus, &row.CVSSScore, &row.EPSSScore, &kev, &row.MatchedAssets, &row.ValidationCount); err != nil {
			rows.Close()
			return Report{}, err
		}
		row.KEV = kev != 0
		report.Exposure = append(report.Exposure, row)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return Report{}, err
	}
	validations, err := s.ListValidations(ValidationFilter{Limit: 50})
	if err != nil {
		return Report{}, err
	}
	for _, item := range validations.Items {
		label := item.AssetHost
		if label == "" {
			label = item.AssetIP
		}
		if label == "" {
			label = item.AssetID
		}
		report.Validations = append(report.Validations, ReportValidationRow{
			ID: item.ID, CVEID: item.CVEID, AssetLabel: label, Mode: item.Mode, Status: item.Status,
			Verdict: item.Verdict, DetectionLatencyMS: item.DetectionLatencyMS, BaselineIsolated: item.BaselineIsolated,
			FinishedAt: item.FinishedAt,
		})
	}
	gaps, err := s.ListGaps(GapFilter{Limit: 100})
	if err != nil {
		return Report{}, err
	}
	report.Gaps = gaps.Items
	sources, err := s.ListDetectionSources()
	if err != nil {
		return Report{}, err
	}
	for _, source := range sources {
		row := ReportSourceRow{
			ID: source.ID, Name: source.Name, Kind: source.Kind, Enabled: source.Enabled,
			LastEventAt: source.LastEventAt, LastError: source.LastError,
		}
		row.Events = s.countQuery(`SELECT COUNT(*) FROM cve_detection_events WHERE source_id=?`, source.ID)
		row.Correlations = s.countQuery(`SELECT COUNT(*) FROM cve_validation_correlations WHERE source_id=?`, source.ID)
		report.Sources = append(report.Sources, row)
	}
	return report, nil
}

func (o Overview) countTotalValidations(byStatus map[string]int) int {
	total := 0
	for _, count := range byStatus {
		total += count
	}
	return total
}

// BuildMarkdownReport renders an executive summary and technical detail for
// download or clipboard use.
func BuildMarkdownReport(report Report) string {
	var b strings.Builder
	b.WriteString("# CVE-Driven Validation Report\n\n")
	fmt.Fprintf(&b, "Generated at: %s\n\n", report.GeneratedAt.UTC().Format(time.RFC3339))
	b.WriteString("## Executive summary\n\n")
	fmt.Fprintf(&b, "- Vulnerability intelligence records: %d (matched: %d, awareness-only unmatched: %d)\n", report.Summary.IntelTotal, report.Summary.MatchedIntel, report.Summary.UnmatchedIntel)
	fmt.Fprintf(&b, "- Matched KEV exposure: %d\n", report.Summary.KevExposure)
	fmt.Fprintf(&b, "- Validation runs: %d\n", report.Summary.ValidationsTotal)
	fmt.Fprintf(&b, "- Verdicts: blocked=%d, detected=%d, partial=%d, missed=%d, not_monitored=%d, inconclusive=%d\n",
		report.Summary.Verdicts[VerdictBlocked], report.Summary.Verdicts[VerdictDetected], report.Summary.Verdicts[VerdictPartial],
		report.Summary.Verdicts[VerdictMissed], report.Summary.Verdicts[VerdictNotMonitored], report.Summary.Verdicts[VerdictInconclusive])
	if report.Summary.CoverageRate != nil {
		fmt.Fprintf(&b, "- Detection coverage rate: %.1f%%\n", *report.Summary.CoverageRate*100)
	}
	if report.Summary.AvgDetectionLatencyMS != nil {
		fmt.Fprintf(&b, "- Average detection latency: %d ms across %d samples\n", *report.Summary.AvgDetectionLatencyMS, report.Summary.DetectionSamples)
	}
	fmt.Fprintf(&b, "- Open control gaps: %d\n\n", report.Summary.OpenGaps)
	b.WriteString("## Exposure priorities\n\n")
	if len(report.Exposure) == 0 {
		b.WriteString("No vulnerability intelligence has been ingested yet.\n\n")
	} else {
		b.WriteString("| CVE | Priority | Severity | CVSS | EPSS | KEV | Exploitation | Matched assets | Validations |\n")
		b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- | --- |\n")
		for _, row := range report.Exposure {
			fmt.Fprintf(&b, "| %s | %s (%d) | %s | %.1f | %.3f | %t | %s | %d | %d |\n",
				row.CVEID, row.PriorityTier, row.PriorityScore, row.Severity, row.CVSSScore, row.EPSSScore, row.KEV,
				row.ExploitationStatus, row.MatchedAssets, row.ValidationCount)
		}
		b.WriteString("\n")
	}
	b.WriteString("## Validation results\n\n")
	if len(report.Validations) == 0 {
		b.WriteString("No validation runs recorded.\n\n")
	} else {
		b.WriteString("| Validation | CVE | Asset | Mode | Status | Verdict | Latency (ms) | Baseline isolated |\n")
		b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- |\n")
		for _, row := range report.Validations {
			latency := "-"
			if row.DetectionLatencyMS != nil {
				latency = fmt.Sprintf("%d", *row.DetectionLatencyMS)
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s | %t |\n",
				row.ID, row.CVEID, row.AssetLabel, row.Mode, row.Status, row.Verdict, latency, row.BaselineIsolated)
		}
		b.WriteString("\n")
	}
	b.WriteString("## Control gaps\n\n")
	if len(report.Gaps) == 0 {
		b.WriteString("No control gaps recorded.\n\n")
	} else {
		b.WriteString("| Gap | CVE | Asset | Kind | Status | Severity |\n")
		b.WriteString("| --- | --- | --- | --- | --- | --- |\n")
		for _, gap := range report.Gaps {
			asset := firstNonEmpty(gap.AssetHost, gap.AssetIP, gap.AssetID)
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", gap.ID, gap.CVEID, asset, gap.Kind, gap.Status, gap.Severity)
		}
		b.WriteString("\n")
	}
	b.WriteString("## Defensive sources\n\n")
	if len(report.Sources) == 0 {
		b.WriteString("No SIEM/EDR/WAF detection sources are connected.\n\n")
	} else {
		b.WriteString("| Source | Kind | Enabled | Events | Correlations | Last error |\n")
		b.WriteString("| --- | --- | --- | --- | --- | --- |\n")
		for _, source := range report.Sources {
			fmt.Fprintf(&b, "| %s | %s | %t | %d | %d | %s |\n", source.Name, source.Kind, source.Enabled, source.Events, source.Correlations, source.LastError)
		}
		b.WriteString("\n")
	}
	b.WriteString("## Methodology and safety boundaries\n\n")
	b.WriteString("- Validation plans allow only non-destructive GET/HEAD probes on the explicitly matched active asset.\n")
	b.WriteString("- Every validation request carries recognizable attribution headers and writes immutable chained action records.\n")
	b.WriteString("- Baseline runs are isolated from live alert correlation until the configured processing delay elapses.\n")
	b.WriteString("- Only connected SIEM/EDR/WAF sources covering the target asset are evaluated for missed-alert verdicts.\n")
	return b.String()
}

// sortStrings is a tiny helper retained for deterministic report ordering.
func sortStrings(values []string) []string {
	sort.Strings(values)
	return values
}

var _ = database.RBACScopeAll
