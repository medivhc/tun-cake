package contract_test

import (
	"strings"
	"testing"
)

// TestAndroidStreamLossProbeReportsUnreachableRoute pins the P49 fix. Closing
// the VpnService fd can remove the demo 10.8.0.0/24 route, so the negative
// stream-loss probe may fail each send() with ENETUNREACH. The probe must keep
// going, emit the stable "traffic probe complete" line with send_errors and
// forwarded=false, and the host script must keep asserting that line instead
// of timing out waiting for a line that never came.
func TestAndroidStreamLossProbeReportsUnreachableRoute(t *testing.T) {
	const activity = "android/app/src/main/java/com/medivhc/tuncake/demo/MainActivity.kt"
	source := readContractText(t, activity)
	for _, want := range []string{
		"sendErrors++",
		"firstSendError",
		"traffic probe complete sent=$PACKET_COUNT send_errors=$sendErrors",
		"forwarded=$forwarded",
		"traffic probe send errors=$sendErrors",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("%s is missing %q", activity, want)
		}
	}

	script := readContractText(t, "scripts/e2e-android.sh")
	for _, want := range []string{
		"traffic probe complete",
		"forwarded=false",
		"stream-loss traffic probe did not finish",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("scripts/e2e-android.sh is missing %q", want)
		}
	}
}
