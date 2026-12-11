package engine_test

import "testing"

// Issue #2 test baseline. These are intentionally skipped in W-02 and become
// real assertions in W-15, when testgen and the deterministic trace harness
// land. Keeping them here pins the MVP scenarios and their expected shape.
func TestMVPConstantRate(t *testing.T) {
	t.Skip("pending: tc constant bandwidth (W-15)")
}

func TestMVPMultiFlowSynthetic(t *testing.T) {
	t.Skip("pending: multi-flow synthetic packets (W-15)")
}
