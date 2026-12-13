package contract_test

import (
	"strings"
	"testing"
)

// TestAndroidEmulatorPreflightFailsFast pins the P46 preflight: the APK must be
// built and proven to carry the x86_64 slice, and the AVD filesystem must clear
// the free-disk floor, before the emulator process is launched. P45 bounded the
// boot wait; P46 avoids the boot entirely when the inputs cannot work, so a
// missing ABI or a full disk costs seconds instead of minutes plus a partial
// AVD initialisation.
func TestAndroidEmulatorPreflightFailsFast(t *testing.T) {
	const rel = "scripts/e2e-android-emulator.sh"
	source := readContractText(t, rel)

	launch := strings.Index(source, `"$EMULATOR" "${EMU_ARGS[@]}"`)
	if launch < 0 {
		t.Fatalf("%s has no `\"$EMULATOR\" \"${EMU_ARGS[@]}\"` launch line", rel)
	}

	for _, want := range []string{
		"--min-free-mb",
		"ANDROID_EMULATOR_MIN_FREE_MB",
		"only ${avail_mb} MB free on",
		"preflight: APK has the x86_64 slice",
		"lib/x86_64/libgojni.so",
		"--data-image",
		"--partition-size",
		"ANDROID_EMULATOR_DATA_IMAGE",
		`-data "$DATA_IMAGE"`,
		`-partition-size "$PARTITION_MB"`,
	} {
		if !strings.Contains(source, want) {
			t.Errorf("%s is missing %q", rel, want)
		}
	}

	for _, stage := range []struct {
		name   string
		marker string
	}{
		{"AAR/APK build", "build-android-aar.sh"},
		{"APK x86_64 slice check", "preflight: APK has the x86_64 slice"},
		{"AVD free-disk check", "only ${avail_mb} MB free on"},
	} {
		at := strings.Index(source, stage.marker)
		if at < 0 {
			t.Errorf("%s is missing the %s marker %q", rel, stage.name, stage.marker)
			continue
		}
		if at > launch {
			t.Errorf("%s runs the %s after the emulator launch; preflight must fail before booting", rel, stage.name)
		}
	}

	// --min-free-mb is documented in --help and validated as an integer, so a
	// typo cannot silently disable the disk guard.
	usage := source[:strings.Index(source, "fail() {")]
	if !strings.Contains(usage, "--min-free-mb <mb>") {
		t.Errorf("%s help text does not document --min-free-mb", rel)
	}
	for _, want := range []string{"--data-image <path>", "--partition-size <mb>"} {
		if !strings.Contains(usage, want) {
			t.Errorf("%s help text does not document %s", rel, want)
		}
	}
	if !strings.Contains(source, `fail "--min-free-mb must be a non-negative integer"`) {
		t.Errorf("%s does not validate --min-free-mb as an integer", rel)
	}
	if !strings.Contains(source, `fail "--partition-size must be an integer >= 512"`) {
		t.Errorf("%s does not validate --partition-size", rel)
	}
}
