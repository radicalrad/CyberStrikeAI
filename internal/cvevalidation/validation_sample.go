package cvevalidation

// ValidateDetectionEventSample validates an operator-supplied sample locally
// without storing an event or accessing detection sources.
func ValidateDetectionEventSample(sample DetectionEventInput) error {
	probe := DetectionSource{ID: "local-test", Kind: DetectionKindSIEM}
	_, err := normalizeDetectionEventInput(probe, sample, nil)
	return err
}
