package cvevalidation

import (
	"fmt"
	"strings"
	"testing"
)

func TestDetectionCoverageNormalized(t *testing.T) {
	empty, ok := DetectionCoverage{}.Normalized()
	if !ok || empty.Mode != "assets" || len(empty.AssetIDs) != 0 || len(empty.ProjectIDs) != 0 {
		t.Fatalf("empty coverage = %+v, ok=%v; want default assets mode", empty, ok)
	}

	all, ok := DetectionCoverage{Mode: "all"}.Normalized()
	if !ok || all.Mode != "all" {
		t.Fatalf("all coverage = %+v, ok=%v", all, ok)
	}

	assets, ok := DetectionCoverage{Mode: "assets", AssetIDs: []string{" a ", "a", "", "b"}}.Normalized()
	if !ok || strings.Join(assets.AssetIDs, ",") != "a,b" || len(assets.ProjectIDs) != 0 {
		t.Fatalf("assets coverage = %+v, ok=%v", assets, ok)
	}

	projects, ok := DetectionCoverage{Mode: "projects", ProjectIDs: []string{"p1", " p1 ", "p2"}, AssetIDs: []string{"ignored"}}.Normalized()
	if !ok || strings.Join(projects.ProjectIDs, ",") != "p1,p2" || len(projects.AssetIDs) != 0 {
		t.Fatalf("projects coverage = %+v, ok=%v", projects, ok)
	}

	if _, ok := (DetectionCoverage{Mode: "bogus"}).Normalized(); ok {
		t.Fatal("unknown coverage mode must be rejected")
	}
	if _, ok := (DetectionCoverage{Mode: "assets", AssetIDs: []string{strings.Repeat("a", 161)}}).Normalized(); ok {
		t.Fatal("coverage IDs longer than 160 characters must be rejected")
	}
	tooMany := make([]string, 0, 257)
	for i := 0; i < 257; i++ {
		tooMany = append(tooMany, fmt.Sprintf("id-%d", i))
	}
	if _, ok := (DetectionCoverage{Mode: "assets", AssetIDs: tooMany}).Normalized(); ok {
		t.Fatal("more than 256 coverage IDs must be rejected")
	}
}

func TestStringsTrimSpace(t *testing.T) {
	cases := map[string]string{
		"  value\t":   "value",
		"\nvalue\r\n": "value",
		"":            "",
		"   ":         "",
		"inner space": "inner space",
	}
	for input, want := range cases {
		if got := stringsTrimSpace(input); got != want {
			t.Errorf("stringsTrimSpace(%q) = %q, want %q", input, got, want)
		}
	}
}
