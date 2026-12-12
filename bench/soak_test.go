package bench

import (
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
)

func TestRunSoakStreamsForDuration(t *testing.T) {
	profile := Profile{
		Name:     "soak-test",
		Flows:    16,
		Sizes:    []int{64, 512, 1500},
		Pattern:  CBR,
		Interval: 10 * time.Microsecond,
		Seed:     12345,
		ECT:      true,
	}
	start := time.Now()
	res, err := RunSoak(profile, config.Default(), SoakOptions{
		Duration:    80 * time.Millisecond,
		Batch:       512,
		SampleEvery: 64,
	})
	if err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)
	if elapsed < 80*time.Millisecond {
		t.Fatalf("soak returned after %s, want >= 80ms", elapsed)
	}
	if res.Mode != "soak" || res.Processed == 0 || res.Delivered == 0 {
		t.Fatalf("result = mode=%q processed=%d delivered=%d", res.Mode, res.Processed, res.Delivered)
	}
	if res.Memory.HeapAllocEnd == 0 || res.Memory.TotalAllocDelta == 0 {
		t.Fatalf("memory stats not populated: %+v", res.Memory)
	}
	if res.Latency.Samples == 0 || res.Latency.Samples > int(res.Delivered) {
		t.Fatalf("samples = %d delivered = %d", res.Latency.Samples, res.Delivered)
	}
}

func TestRunSoakMaxPackets(t *testing.T) {
	profile := Profile{
		Name:     "soak-cap",
		Flows:    4,
		Sizes:    []int{512},
		Pattern:  CBR,
		Interval: time.Microsecond,
		ECT:      true,
	}
	res, err := RunSoak(profile, config.Default(), SoakOptions{
		Duration:   time.Second,
		Batch:      128,
		MaxPackets: 300,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Processed != 300 {
		t.Fatalf("processed = %d, want 300", res.Processed)
	}
}

func TestRunSoakValidation(t *testing.T) {
	profile := Profile{Name: "bad", Flows: 1, Sizes: []int{512}}
	if _, err := RunSoak(profile, config.Default(), SoakOptions{Duration: 0}); err == nil {
		t.Fatal("expected error for zero duration")
	}
}
