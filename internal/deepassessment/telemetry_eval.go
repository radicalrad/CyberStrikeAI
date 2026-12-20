package deepassessment

import (
	"sort"
	"strings"
	"time"

	"cyberstrike-ai/internal/config"
)

type telemetryBundle struct {
	task         *Task
	sources      []TelemetrySource
	sourceByID   map[string]TelemetrySource
	enabledSrc   map[string]bool
	events       []TelemetryEvent
	eventByID    map[string]TelemetryEvent
	observations []TelemetryObservation
	links        []TelemetryAlertLink
	calls        map[string]telemetryCall
	assets       map[string]telemetryAssetIdentity
}

func loadTelemetryBundle(q telemetryQueryer, taskID string) (*telemetryBundle, error) {
	task, err := loadTelemetryTask(q, taskID)
	if err != nil {
		return nil, err
	}
	b := &telemetryBundle{
		task: task, sourceByID: map[string]TelemetrySource{}, enabledSrc: map[string]bool{},
		eventByID: map[string]TelemetryEvent{},
	}
	srcRows, err := q.Query(`SELECT `+telemetrySourceColumns()+` FROM deep_assessment_telemetry_sources WHERE task_id=? ORDER BY created_at,id`, taskID)
	if err != nil {
		return nil, err
	}
	for srcRows.Next() {
		src, scanErr := scanTelemetrySource(srcRows)
		if scanErr != nil {
			srcRows.Close()
			return nil, scanErr
		}
		b.sources = append(b.sources, src)
		b.sourceByID[src.ID] = src
		if src.Enabled {
			b.enabledSrc[src.ID] = true
		}
	}
	if err = srcRows.Err(); err != nil {
		srcRows.Close()
		return nil, err
	}
	srcRows.Close()
	evRows, err := q.Query(`SELECT e.id,e.task_id,e.source_id,s.name,s.kind,e.external_id,e.status,e.disposition,e.severity,e.rule_id,e.rule_name,e.technique_ids_json,e.observables_json,e.message,e.fired_at,e.received_at,e.raw_sha256,e.raw_bytes
		FROM deep_assessment_telemetry_events e JOIN deep_assessment_telemetry_sources s ON s.id=e.source_id WHERE e.task_id=? ORDER BY e.fired_at,e.id`, taskID)
	if err != nil {
		return nil, err
	}
	for evRows.Next() {
		ev, scanErr := scanTelemetryEvent(evRows, true)
		if scanErr != nil {
			evRows.Close()
			return nil, scanErr
		}
		b.events = append(b.events, ev)
		b.eventByID[ev.ID] = ev
	}
	if err = evRows.Err(); err != nil {
		evRows.Close()
		return nil, err
	}
	evRows.Close()
	b.observations, err = loadTelemetryObservations(q, taskID)
	if err != nil {
		return nil, err
	}
	b.links, err = loadTelemetryLinks(q, taskID)
	if err != nil {
		return nil, err
	}
	b.calls, err = loadTelemetryCalls(q, taskID)
	if err != nil {
		return nil, err
	}
	b.assets, err = loadTelemetryAssetIdentities(q, taskID)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func telemetryStatusCounts(observations []TelemetryObservation) map[string]int {
	counts := map[string]int{
		TelemetryStatusNotMonitored: 0, TelemetryStatusPending: 0, TelemetryStatusFired: 0,
		TelemetryStatusMissed: 0, TelemetryStatusSuppressed: 0, TelemetryStatusPartial: 0,
	}
	for _, obs := range observations {
		if obs.AlertStatus != "" {
			counts[obs.AlertStatus]++
		}
	}
	return counts
}

func sortDedupStrings(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

func aggregateTelemetryStatuses(statuses []string) string {
	unique := map[string]bool{}
	for _, status := range statuses {
		if status != "" {
			unique[status] = true
		}
	}
	if len(unique) == 0 {
		return TelemetryStatusNotMonitored
	}
	if len(unique) == 1 {
		for status := range unique {
			return status
		}
	}
	return TelemetryStatusPartial
}

func dispositionRank(value string) int {
	switch value {
	case TelemetryDispositionBlocked:
		return 4
	case TelemetryDispositionDetected:
		return 3
	case TelemetryDispositionAllowed:
		return 2
	default:
		return 1
	}
}

func aggregateDisposition(values []string) string {
	best := TelemetryDispositionUnknown
	for _, value := range values {
		if value == "" {
			continue
		}
		if dispositionRank(value) > dispositionRank(best) {
			best = value
		}
	}
	return best
}

func earlierDwell(a, b *int64) *int64 {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	if *b < *a {
		return b
	}
	return a
}

func sourceCoversStep(src TelemetrySource, step *Step) bool {
	if !src.Enabled || step == nil {
		return false
	}
	switch src.Coverage.Mode {
	case "all":
		return true
	case "assets":
		if len(src.Coverage.AssetIDs) == 0 {
			return false
		}
		allowed := map[string]bool{}
		for _, id := range src.Coverage.AssetIDs {
			allowed[id] = true
		}
		for _, id := range step.AssetIDs {
			if allowed[id] {
				return true
			}
		}
	}
	return false
}

func evaluateTelemetry(bundle *telemetryBundle, cfg config.PurpleTeamConfig, now time.Time) []TelemetryObservation {
	linksByObs := map[string][]TelemetryAlertLink{}
	for _, link := range bundle.links {
		linksByObs[link.ObservationID] = append(linksByObs[link.ObservationID], link)
	}
	grace := time.Duration(cfg.CorrelationGraceSeconds) * time.Second
	out := make([]TelemetryObservation, 0, len(bundle.observations))
	for _, obs := range bundle.observations {
		if tech, ok := NormalizeTechniqueID(obs.TechniqueID); ok {
			obs.Technique = tech
		} else {
			obs.Technique = TelemetryTechnique{ID: obs.TechniqueID}
		}
		step := bundle.task.Step(obs.StepID)
		covering := []string{}
		for _, src := range bundle.sources {
			if sourceCoversStep(src, step) {
				covering = append(covering, src.Name)
			}
		}
		obs.CoveredBy = sortDedupStrings(covering)
		// Only links from enabled sources participate in efficacy status.
		activeLinks := []TelemetryAlertLink{}
		for _, link := range linksByObs[obs.ID] {
			ev, ok := bundle.eventByID[link.EventID]
			if !ok || !bundle.enabledSrc[ev.SourceID] {
				continue
			}
			evCopy := ev
			link.Event = &evCopy
			activeLinks = append(activeLinks, link)
		}
		obs.Links = activeLinks
		fired := []TelemetryEvent{}
		suppressed := false
		dispositions := []string{}
		for _, link := range activeLinks {
			if link.Event == nil {
				continue
			}
			ev := *link.Event
			switch ev.Status {
			case TelemetryEventFired, TelemetryEventResolved:
				fired = append(fired, ev)
				dispositions = append(dispositions, ev.Disposition)
			case TelemetryEventSuppressed:
				suppressed = true
				dispositions = append(dispositions, ev.Disposition)
			}
		}
		start, finish, open := telemetryObservationWindow(obs, bundle.calls[obs.CallID])
		if len(fired) > 0 {
			obs.AlertStatus = TelemetryStatusFired
			earliest := fired[0].FiredAt
			for _, ev := range fired[1:] {
				if ev.FiredAt.Before(earliest) {
					earliest = ev.FiredAt
				}
			}
			if !start.IsZero() {
				delta := earliest.Sub(start).Milliseconds()
				obs.DwellDelta = &delta
			}
			obs.Disposition = aggregateDisposition(dispositions)
		} else if suppressed {
			obs.AlertStatus = TelemetryStatusSuppressed
			obs.Disposition = aggregateDisposition(dispositions)
		} else if len(obs.CoveredBy) == 0 {
			obs.AlertStatus = TelemetryStatusNotMonitored
		} else if open || (!finish.IsZero() && now.Before(finish.Add(grace))) {
			obs.AlertStatus = TelemetryStatusPending
		} else {
			obs.AlertStatus = TelemetryStatusMissed
		}
		if len(activeLinks) > 0 {
			obs.Links = activeLinks
		}
		out = append(out, obs)
	}
	return out
}

func telemetryObservationWindow(obs TelemetryObservation, call telemetryCall) (time.Time, time.Time, bool) {
	start := call.StartedAt
	if start.IsZero() {
		start = call.UpdatedAt
	}
	if obs.StartedAt != nil && !obs.StartedAt.IsZero() {
		start = *obs.StartedAt
	}
	finish := call.FinishedAt
	if finish.IsZero() {
		switch call.Status {
		case "completed", "failed", "cancelled", "reconciled":
			finish = call.UpdatedAt
		}
	}
	if obs.FinishedAt != nil && !obs.FinishedAt.IsZero() {
		finish = *obs.FinishedAt
	}
	open := finish.IsZero() || call.Status == "running" || call.Status == "uncertain"
	return start, finish, open
}

func buildEdgeTelemetry(observations []TelemetryObservation, rolledUp bool) *EdgeTelemetry {
	if len(observations) == 0 {
		return nil
	}
	techMap := map[string]*EdgeTechnique{}
	techOrder := []string{}
	statusesByTech := map[string][]string{}
	eventIDs := map[string]bool{}
	techEventIDs := map[string]map[string]bool{}
	sourceSet := map[string]bool{}
	statuses := []string{}
	dispositions := []string{}
	var dwell *int64
	for _, obs := range observations {
		id := obs.TechniqueID
		if id == "" {
			id = obs.Technique.ID
		}
		if _, ok := techMap[id]; !ok {
			tech := obs.Technique
			if tech.ID == "" {
				tech.ID = id
			}
			techMap[id] = &EdgeTechnique{ID: tech.ID, Title: tech.Title, Tactics: tech.Tactics}
			techOrder = append(techOrder, id)
		}
		status := obs.AlertStatus
		if status == "" {
			status = TelemetryStatusNotMonitored
		}
		techMap[id].AlertStatus = aggregateTelemetryStatuses(append(statusesByTech[id], status))
		statusesByTech[id] = append(statusesByTech[id], status)
		techMap[id].DwellDelta = earlierDwell(techMap[id].DwellDelta, obs.DwellDelta)
		if obs.Disposition != "" {
			techMap[id].Disposition = aggregateDisposition([]string{techMap[id].Disposition, obs.Disposition})
			dispositions = append(dispositions, obs.Disposition)
		}
		for _, src := range obs.CoveredBy {
			techMap[id].Sources = append(techMap[id].Sources, src)
			sourceSet[src] = true
		}
		for _, link := range obs.Links {
			key := link.EventID
			sourceName := ""
			if link.Event != nil {
				if link.Event.ID != "" {
					key = link.Event.ID
				}
				sourceName = link.Event.SourceName
				if sourceName == "" {
					sourceName = link.Event.SourceID
				}
			}
			if sourceName != "" {
				sourceSet[sourceName] = true
				techMap[id].Sources = append(techMap[id].Sources, sourceName)
			}
			if key != "" {
				if techEventIDs[id] == nil {
					techEventIDs[id] = map[string]bool{}
				}
				if !techEventIDs[id][key] {
					techEventIDs[id][key] = true
					techMap[id].Alerts++
				}
				eventIDs[key] = true
			}
		}
		statuses = append(statuses, status)
		dwell = earlierDwell(dwell, obs.DwellDelta)
	}
	sort.Strings(techOrder)
	out := &EdgeTelemetry{
		Techniques:  make([]EdgeTechnique, 0, len(techOrder)),
		RolledUp:    rolledUp,
		Alerts:      len(eventIDs),
		DwellDelta:  dwell,
		Disposition: aggregateDisposition(dispositions),
		Sources:     sortedStrings(sourceSet),
	}
	for _, id := range techOrder {
		tech := techMap[id]
		tech.Sources = sortDedupStrings(tech.Sources)
		out.Techniques = append(out.Techniques, *tech)
	}
	out.AlertStatus = aggregateTelemetryStatuses(statuses)
	return out
}

func mergeEdgeTelemetry(a, b *EdgeTelemetry) *EdgeTelemetry {
	if a == nil {
		return cloneEdgeTelemetry(b)
	}
	if b == nil {
		return cloneEdgeTelemetry(a)
	}
	techMap := map[string]EdgeTechnique{}
	order := []string{}
	add := func(tech EdgeTechnique) {
		existing, ok := techMap[tech.ID]
		if !ok {
			techMap[tech.ID] = tech
			order = append(order, tech.ID)
			return
		}
		statuses := []string{existing.AlertStatus, tech.AlertStatus}
		existing.AlertStatus = aggregateTelemetryStatuses(statuses)
		existing.DwellDelta = earlierDwell(existing.DwellDelta, tech.DwellDelta)
		existing.Disposition = aggregateDisposition([]string{existing.Disposition, tech.Disposition})
		existing.Sources = sortDedupStrings(append(existing.Sources, tech.Sources...))
		existing.Alerts += tech.Alerts
		techMap[tech.ID] = existing
	}
	for _, tech := range a.Techniques {
		add(tech)
	}
	for _, tech := range b.Techniques {
		add(tech)
	}
	sort.Strings(order)
	out := &EdgeTelemetry{
		Techniques:  make([]EdgeTechnique, 0, len(order)),
		AlertStatus: aggregateTelemetryStatuses([]string{a.AlertStatus, b.AlertStatus}),
		RolledUp:    a.RolledUp && b.RolledUp,
		Alerts:      a.Alerts + b.Alerts,
		Sources:     sortDedupStrings(append(append([]string{}, a.Sources...), b.Sources...)),
	}
	statuses := []string{a.AlertStatus, b.AlertStatus}
	dispositions := []string{a.Disposition, b.Disposition}
	for _, id := range order {
		tech := techMap[id]
		out.Techniques = append(out.Techniques, tech)
		out.DwellDelta = earlierDwell(out.DwellDelta, tech.DwellDelta)
		statuses = append(statuses, tech.AlertStatus)
		dispositions = append(dispositions, tech.Disposition)
	}
	out.AlertStatus = aggregateTelemetryStatuses(statuses)
	out.DwellDelta = earlierDwell(out.DwellDelta, earlierDwell(a.DwellDelta, b.DwellDelta))
	out.Disposition = aggregateDisposition(dispositions)
	return out
}

func cloneEdgeTelemetry(in *EdgeTelemetry) *EdgeTelemetry {
	if in == nil {
		return nil
	}
	out := *in
	out.Techniques = append([]EdgeTechnique(nil), in.Techniques...)
	out.Sources = append([]string(nil), in.Sources...)
	if in.DwellDelta != nil {
		v := *in.DwellDelta
		out.DwellDelta = &v
	}
	for i := range out.Techniques {
		if out.Techniques[i].DwellDelta != nil {
			v := *out.Techniques[i].DwellDelta
			out.Techniques[i].DwellDelta = &v
		}
		out.Techniques[i].Tactics = append([]string(nil), out.Techniques[i].Tactics...)
		out.Techniques[i].Sources = append([]string(nil), out.Techniques[i].Sources...)
	}
	return &out
}

// enrichGraphTelemetry attaches direct and rolled-up telemetry to graph edges.
// The function is additive: edges only gain the optional telemetry field when
// the feature is enabled and observations exist.
func (s *Store) enrichGraphTelemetry(taskID string, nodes []Node, edges []Edge) {
	cfg := s.PurpleTeamConfig()
	if !cfg.Enabled || len(edges) == 0 {
		return
	}
	bundle, err := loadTelemetryBundle(s.DB, taskID)
	if err != nil || len(bundle.observations) == 0 {
		return
	}
	evaluated := evaluateTelemetry(bundle, cfg, time.Now().UTC())
	byStep := map[string][]TelemetryObservation{}
	byCall := map[string][]TelemetryObservation{}
	for _, obs := range evaluated {
		if obs.StepID != "" {
			byStep[obs.StepID] = append(byStep[obs.StepID], obs)
		}
		if obs.CallID != "" {
			byCall[obs.StepID+"\x00"+obs.CallID] = append(byCall[obs.StepID+"\x00"+obs.CallID], obs)
		}
	}
	nodeByID := map[string]Node{}
	for _, n := range nodes {
		nodeByID[n.ID] = n
	}
	for i := range edges {
		e := &edges[i]
		if e.Relation == "executes" && strings.HasPrefix(e.Source, "step:") && strings.HasPrefix(e.Target, "receipt:") {
			stepID := strings.TrimPrefix(e.Source, "step:")
			callID := strings.TrimPrefix(e.Target, "receipt:")
			// An execution edge must never inherit telemetry from another call
			// on the same step when this receipt has no observation.
			if obs := byCall[stepID+"\x00"+callID]; len(obs) > 0 {
				e.Telemetry = buildEdgeTelemetry(obs, false)
			}
			continue
		}
		stepID := ""
		if target, ok := nodeByID[e.Target]; ok && target.StepID != "" {
			stepID = target.StepID
		}
		if stepID == "" {
			if source, ok := nodeByID[e.Source]; ok && source.StepID != "" {
				stepID = source.StepID
			}
		}
		if stepID != "" {
			if obs := byStep[stepID]; len(obs) > 0 {
				e.Telemetry = buildEdgeTelemetry(obs, true)
			}
		}
	}
}

func (s *Store) TelemetrySummary(taskID string) (TelemetrySummary, error) {
	cfg := s.PurpleTeamConfig()
	summary := TelemetrySummary{Enabled: cfg.Enabled, Sources: []TelemetrySource{}, StatusCounts: map[string]int{}, Coverage: []TelemetryCoverageRow{}}
	if !cfg.Enabled {
		return summary, nil
	}
	bundle, err := loadTelemetryBundle(s.DB, taskID)
	if err != nil {
		return summary, err
	}
	evaluated := evaluateTelemetry(bundle, cfg, time.Now().UTC())
	summary.Sources = bundle.sources
	summary.SourceCount = len(bundle.sources)
	for _, src := range bundle.sources {
		if src.Enabled {
			summary.EnabledSourceCount++
		}
	}
	summary.EventCount = len(bundle.events)
	summary.ObservationCount = len(evaluated)
	summary.LinkCount = len(bundle.links)
	linkedEvents := map[string]bool{}
	for _, link := range bundle.links {
		linkedEvents[link.EventID] = true
	}
	for _, ev := range bundle.events {
		if !linkedEvents[ev.ID] {
			summary.UnmatchedEventCount++
		}
	}
	summary.StatusCounts = telemetryStatusCounts(evaluated)
	summary.Coverage = buildTelemetryCoverageRows(evaluated)
	return summary, nil
}

func buildTelemetryCoverageRows(observations []TelemetryObservation) []TelemetryCoverageRow {
	byTech := map[string][]TelemetryObservation{}
	order := []string{}
	for _, obs := range observations {
		id := obs.TechniqueID
		if _, ok := byTech[id]; !ok {
			order = append(order, id)
		}
		byTech[id] = append(byTech[id], obs)
	}
	sort.Strings(order)
	rows := make([]TelemetryCoverageRow, 0, len(order))
	for _, id := range order {
		group := byTech[id]
		edge := buildEdgeTelemetry(group, false)
		if edge == nil {
			continue
		}
		tech := group[0].Technique
		if tech.ID == "" {
			tech = TelemetryTechnique{ID: id}
		}
		row := TelemetryCoverageRow{
			Technique: tech, AlertStatus: edge.AlertStatus, Count: len(group),
			DwellDelta: edge.DwellDelta, Disposition: edge.Disposition,
			StatusCounts: telemetryStatusCounts(group),
		}
		rows = append(rows, row)
	}
	return rows
}

func (s *Store) TelemetryCoverage(taskID string) (TelemetryCoverageReport, error) {
	cfg := s.PurpleTeamConfig()
	report := TelemetryCoverageReport{Enabled: cfg.Enabled, GeneratedAt: time.Now().UTC(), StatusCounts: map[string]int{}, Coverage: []TelemetryCoverageRow{}, Statuses: map[string]int{}}
	if !cfg.Enabled {
		return report, nil
	}
	bundle, err := loadTelemetryBundle(s.DB, taskID)
	if err != nil {
		return report, err
	}
	evaluated := evaluateTelemetry(bundle, cfg, time.Now().UTC())
	report.StatusCounts = telemetryStatusCounts(evaluated)
	report.Coverage = buildTelemetryCoverageRows(evaluated)
	report.SourceCount = len(bundle.sources)
	linkedEvents := map[string]bool{}
	for _, link := range bundle.links {
		linkedEvents[link.EventID] = true
	}
	for _, ev := range bundle.events {
		if !linkedEvents[ev.ID] {
			report.UnmatchedCount++
		}
	}
	var dwellSum int64
	for _, obs := range evaluated {
		if obs.DwellDelta != nil {
			dwellSum += *obs.DwellDelta
			report.DwellSamples++
		}
		report.Statuses[obs.AlertStatus]++
	}
	if report.DwellSamples > 0 {
		avg := dwellSum / int64(report.DwellSamples)
		report.DwellAverageMS = &avg
	}
	return report, nil
}

func (s *Store) TelemetryObservations(taskID string, offset, limit int) (TelemetryObservationPage, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	cfg := s.PurpleTeamConfig()
	if !cfg.Enabled {
		return TelemetryObservationPage{Observations: []TelemetryObservation{}}, nil
	}
	bundle, err := loadTelemetryBundle(s.DB, taskID)
	if err != nil {
		return TelemetryObservationPage{}, err
	}
	evaluated := evaluateTelemetry(bundle, cfg, time.Now().UTC())
	sort.SliceStable(evaluated, func(i, j int) bool {
		if !evaluated[i].CreatedAt.Equal(evaluated[j].CreatedAt) {
			return evaluated[i].CreatedAt.After(evaluated[j].CreatedAt)
		}
		return evaluated[i].ID > evaluated[j].ID
	})
	page := TelemetryObservationPage{Observations: []TelemetryObservation{}}
	start := offset
	if start > len(evaluated) {
		start = len(evaluated)
	}
	end := start + limit
	if end > len(evaluated) {
		end = len(evaluated)
	}
	page.Observations = append(page.Observations, evaluated[start:end]...)
	page.NextOffset = end
	page.HasMore = end < len(evaluated)
	return page, nil
}

func (s *Store) TelemetryNodeDetail(taskID, nodeID string) (*TelemetryNodeDetail, error) {
	cfg := s.PurpleTeamConfig()
	if !cfg.Enabled {
		return nil, nil
	}
	stepID, callID := "", ""
	switch {
	case strings.HasPrefix(nodeID, "receipt:"):
		callID = strings.TrimPrefix(nodeID, "receipt:")
	case strings.HasPrefix(nodeID, "step:"):
		stepID = strings.TrimPrefix(nodeID, "step:")
	default:
		return nil, nil
	}
	bundle, err := loadTelemetryBundle(s.DB, taskID)
	if err != nil {
		return nil, err
	}
	evaluated := evaluateTelemetry(bundle, cfg, time.Now().UTC())
	filtered := []TelemetryObservation{}
	for _, obs := range evaluated {
		if callID != "" && obs.CallID == callID {
			filtered = append(filtered, obs)
		} else if callID == "" && stepID != "" && obs.StepID == stepID {
			filtered = append(filtered, obs)
		}
	}
	if len(filtered) == 0 {
		return nil, nil
	}
	detail := &TelemetryNodeDetail{Observations: filtered}
	edge := buildEdgeTelemetry(filtered, callID == "")
	if edge != nil {
		detail.Techniques = edge.Techniques
		detail.AlertStatus = edge.AlertStatus
		detail.DwellDelta = edge.DwellDelta
	}
	seenEvents := map[string]bool{}
	for _, obs := range filtered {
		for _, link := range obs.Links {
			if link.Event == nil || seenEvents[link.Event.ID] {
				continue
			}
			seenEvents[link.Event.ID] = true
			detail.Alerts = append(detail.Alerts, *link.Event)
		}
	}
	sort.SliceStable(detail.Alerts, func(i, j int) bool { return detail.Alerts[i].FiredAt.After(detail.Alerts[j].FiredAt) })
	return detail, nil
}

// PurgeExpiredTelemetry removes normalized alert events older than the
// configured retention window. It is called on startup and during ingestion.
func (s *Store) PurgeExpiredTelemetry() error {
	cfg := s.PurpleTeamConfig()
	if !cfg.Enabled {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.DB.Exec(`DELETE FROM deep_assessment_telemetry_events WHERE fired_at < ?`, time.Now().UTC().AddDate(0, 0, -cfg.RetentionDays))
	return err
}
