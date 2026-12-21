package handler

import "testing"

// TestOpenAPIFragmentsDoNotCollide proves that no key is defined twice across
// fragments: a duplicate would be silently overwritten during the merge and
// drop a documented path or schema.
func TestOpenAPIFragmentsDoNotCollide(t *testing.T) {
	cases := []struct {
		name     string
		builders []func() map[string]interface{}
		merged   map[string]interface{}
	}{
		{name: "paths", builders: openAPIPathFragments, merged: openAPIPaths()},
		{name: "schemas", builders: openAPISchemaFragments, merged: openAPISchemas()},
	}
	for _, tc := range cases {
		total := 0
		for index, build := range tc.builders {
			fragment := build()
			if len(fragment) == 0 {
				t.Fatalf("%s fragment %d is empty", tc.name, index)
			}
			total += len(fragment)
		}
		if total != len(tc.merged) {
			t.Fatalf("%s: %d fragment keys collapsed into %d merged keys (duplicate key across fragments)", tc.name, total, len(tc.merged))
		}
	}
}

// TestOpenAPISpecKeepsKeySections spot-checks that representative entries from
// every domain survived the split.
func TestOpenAPISpecKeepsKeySections(t *testing.T) {
	paths := openAPIPaths()
	for _, key := range []string{
		"/api/auth/login",
		"/api/conversations",
		"/api/batch-tasks",
		"/api/projects",
		"/api/vulnerabilities",
		"/api/config",
		"/api/knowledge/items",
		"/api/webshell/connections",
		"/api/deep-assessments/{id}/telemetry",
		"/api/cve-validation/overview",
		"/api/webhooks/cve-validation/{sourceId}",
	} {
		if paths[key] == nil {
			t.Fatalf("path %q missing after split", key)
		}
	}
	schemas := openAPISchemas()
	for _, key := range []string{
		"Conversation", "Vulnerability", "ConfigResponse",
		"DeepAssessmentTelemetrySource", "CVEValidationRequest", "CVEDetectionEvent",
	} {
		if schemas[key] == nil {
			t.Fatalf("schema %q missing after split", key)
		}
	}
}
