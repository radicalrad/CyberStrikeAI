package cvevalidation

import (
	"context"
	"errors"
	"testing"
)

type fakeMatchAdvisor struct {
	calls       int
	assessments []MatchAssessment
	err         error
	lastRecords []MatchCandidate
}

func (f *fakeMatchAdvisor) AssessMatches(_ context.Context, _ IntelRecord, candidates []MatchCandidate) ([]MatchAssessment, error) {
	f.calls++
	f.lastRecords = candidates
	if f.err != nil {
		return nil, f.err
	}
	return f.assessments, nil
}

func TestParseLLMMatchAssessmentsValidatesOutput(t *testing.T) {
	candidates := []MatchCandidate{{AssetID: "asset-1"}, {AssetID: "asset-2"}}
	content := "```json\n{\"assessments\":[" +
		"{\"asset_id\":\"asset-1\",\"affects\":true,\"confidence\":2.5,\"reason\":\"  runs httpd  \"}," +
		"{\"asset_id\":\"asset-1\",\"affects\":false,\"confidence\":0.1,\"reason\":\"duplicate\"}," +
		"{\"asset_id\":\"asset-unknown\",\"affects\":true,\"confidence\":0.9,\"reason\":\"outside scope\"}," +
		"{\"asset_id\":\"asset-2\",\"affects\":false,\"confidence\":-1,\"reason\":\"\"}]}\n```"
	got, err := parseLLMMatchAssessments(content, candidates)
	if err != nil {
		t.Fatalf("parseLLMMatchAssessments() error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("assessments = %+v, want 2", got)
	}
	if got[0].AssetID != "asset-1" || got[0].Confidence != 1 || got[0].Reason != "runs httpd" {
		t.Fatalf("first assessment = %+v", got[0])
	}
	if got[1].Confidence != 0 {
		t.Fatalf("negative confidence was not clamped: %+v", got[1])
	}
	if _, err := parseLLMMatchAssessments("not json", candidates); err == nil {
		t.Fatal("expected an error for a non-JSON response")
	}
}

func TestSelectLLMCandidatesPrefersDeterministicThenOverlap(t *testing.T) {
	record := IntelRecord{
		CVEID:            "CVE-2024-0001",
		Title:            "Apache HTTP Server issue",
		AffectedProducts: []AffectedProduct{{Vendor: "apache", Product: "http server"}},
	}
	assets := []matchAsset{
		{ID: "asset-det", Host: "det.example.com"},
		{ID: "asset-apache", Title: "Apache httpd 2.4.49"},
		{ID: "asset-unrelated", Title: "Jenkins CI"},
	}
	deterministic := []assetMatchResult{{AssetID: "asset-det", Confidence: 0.9}}
	got := selectLLMCandidates(record, assets, deterministic, 2)
	if len(got) != 2 || got[0].ID != "asset-det" || got[1].ID != "asset-apache" {
		t.Fatalf("candidates = %+v, want [asset-det asset-apache]", got)
	}
}

func TestMergeLLMAssessmentsNeverDropsDeterministic(t *testing.T) {
	matches := []assetMatchResult{{
		AssetID: "asset-1", Confidence: 0.72,
		Evidence: map[string]any{"reason": "product_token_match"},
	}}
	assets := map[string]matchAsset{"asset-1": {ID: "asset-1"}, "asset-2": {ID: "asset-2"}, "asset-3": {ID: "asset-3"}}
	assessments := []MatchAssessment{
		{AssetID: "asset-1", Affects: false, Confidence: 0.9, Reason: "version differs"},
		{AssetID: "asset-2", Affects: true, Confidence: 0.95, Reason: "runs affected product"},
		{AssetID: "asset-3", Affects: true, Confidence: 0.4, Reason: "weak"},
	}
	got, confirmed, rejected, added := mergeLLMAssessments(matches, assessments, assets)
	if confirmed != 0 || rejected != 1 || added != 1 {
		t.Fatalf("stats = confirmed %d rejected %d added %d", confirmed, rejected, added)
	}
	byID := map[string]assetMatchResult{}
	for _, match := range got {
		byID[match.AssetID] = match
	}
	if _, ok := byID["asset-1"]; !ok {
		t.Fatal("deterministic match was dropped after an LLM rejection")
	}
	if byID["asset-1"].Evidence["llm"].(map[string]any)["verdict"] != "rejected" {
		t.Fatalf("rejection evidence missing: %+v", byID["asset-1"].Evidence)
	}
	if byID["asset-2"].Confidence > llmMaxAddedConfidence || byID["asset-2"].Evidence["source"] != "llm" {
		t.Fatalf("LLM-only match = %+v", byID["asset-2"])
	}
	if _, ok := byID["asset-3"]; ok {
		t.Fatal("low-confidence LLM-only match was added")
	}
}

func TestMatchIntelUsesLLMAdvisorForSemanticMatch(t *testing.T) {
	svc := newTestService(t)
	cfg := svc.Config()
	cfg.LLMMatchingEnabled = true
	svc.SetConfig(cfg)
	insertAsset(t, svc, matchAsset{
		ID: "asset-httpd", ProjectID: "project-1", Host: "example.com", Protocol: "https", Port: 443,
		Title: "Apache httpd 2.4.49", Criticality: "high", Status: "active",
	})
	record, err := svc.upsertIntel(IntelRecord{
		CVEID: "CVE-2024-0001", Title: "Apache RCE", CVSSScore: 9.8,
		AffectedProducts: []AffectedProduct{{Vendor: "apache", Product: "http server", Versions: []string{"2.4.49"}}},
	})
	if err != nil {
		t.Fatalf("upsertIntel() error: %v", err)
	}
	advisor := &fakeMatchAdvisor{assessments: []MatchAssessment{{
		AssetID: "asset-httpd", Affects: true, Confidence: 0.9, Reason: "asset runs Apache httpd",
	}}}
	svc.SetMatchAdvisor(advisor)

	outcome, err := svc.MatchIntel(context.Background(), record.CVEID)
	if err != nil {
		t.Fatalf("MatchIntel() error: %v", err)
	}
	if advisor.calls != 1 {
		t.Fatalf("advisor calls = %d, want 1", advisor.calls)
	}
	if !outcome.LLMUsed || outcome.LLMAdded != 1 || outcome.MatchedCount != 1 || outcome.CreatedAwaiting != 1 {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
	matches, err := svc.ListAssetMatches(record.CVEID)
	if err != nil || len(matches) != 1 || matches[0].AssetID != "asset-httpd" {
		t.Fatalf("asset matches = (%+v, %v)", matches, err)
	}
	if matches[0].Evidence["source"] != "llm" || matches[0].Confidence > llmMaxAddedConfidence {
		t.Fatalf("unexpected LLM match evidence: %+v", matches[0])
	}
}

func TestMatchIntelLLMFailureKeepsDeterministicMatches(t *testing.T) {
	svc := newTestService(t)
	cfg := svc.Config()
	cfg.LLMMatchingEnabled = true
	svc.SetConfig(cfg)
	insertAsset(t, svc, matchAsset{
		ID: "asset-1", ProjectID: "project-1", Host: "example.com", Protocol: "https",
		Title: "Apache HTTP Server 2.4.49", Status: "active",
	})
	record, err := svc.upsertIntel(IntelRecord{
		CVEID: "CVE-2024-0002", Title: "Apache RCE",
		AffectedProducts: []AffectedProduct{{Vendor: "apache", Product: "http server"}},
	})
	if err != nil {
		t.Fatalf("upsertIntel() error: %v", err)
	}
	svc.SetMatchAdvisor(&fakeMatchAdvisor{err: errors.New("model timeout")})

	outcome, err := svc.MatchIntel(context.Background(), record.CVEID)
	if err != nil {
		t.Fatalf("MatchIntel() error: %v", err)
	}
	if outcome.LLMUsed || outcome.LLMError != "model timeout" || outcome.MatchedCount != 1 {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
}

func TestMatchIntelLLMDisabledDoesNotCallAdvisor(t *testing.T) {
	svc := newTestService(t)
	insertAsset(t, svc, matchAsset{ID: "asset-1", Host: "example.com", Protocol: "https", Title: "Apache HTTP Server", Status: "active"})
	record, err := svc.upsertIntel(IntelRecord{
		CVEID: "CVE-2024-0003", AffectedProducts: []AffectedProduct{{Vendor: "apache", Product: "http server"}},
	})
	if err != nil {
		t.Fatalf("upsertIntel() error: %v", err)
	}
	advisor := &fakeMatchAdvisor{}
	svc.SetMatchAdvisor(advisor)
	if _, err := svc.MatchIntel(context.Background(), record.CVEID); err != nil {
		t.Fatalf("MatchIntel() error: %v", err)
	}
	if advisor.calls != 0 {
		t.Fatalf("advisor calls = %d, want 0 when LLM matching is disabled", advisor.calls)
	}
}
