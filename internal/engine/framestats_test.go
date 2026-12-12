package engine_test

import (
	"io"
	"testing"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/stats"
	"github.com/medivhc/tun-cake/internal/tunio"
)

// fakeStatsDevice implements tunio.StatsDevice with fixed counters.
type fakeStatsDevice struct {
	frames tunio.FrameStats
}

func (d *fakeStatsDevice) Read([]byte) (int, error)  { return 0, io.EOF }
func (d *fakeStatsDevice) Write([]byte) (int, error) { return 0, io.EOF }
func (d *fakeStatsDevice) MTU() (int, error)         { return 1500, nil }
func (d *fakeStatsDevice) Name() (string, error)     { return "fake", nil }
func (d *fakeStatsDevice) Close() error              { return nil }
func (d *fakeStatsDevice) FrameStats() tunio.FrameStats {
	return d.frames
}

func TestTUNSourceAndSinkReportFrameStats(t *testing.T) {
	want := tunio.FrameStats{
		RxPackets: 11, RxBytes: 1100,
		TxPackets: 7, TxBytes: 700,
		RxErrors: 1, TxErrors: 2,
	}
	dev := &fakeStatsDevice{frames: want}
	src := &engine.TUNSource{Device: dev}
	sink := &engine.TUNSink{Device: dev}

	if got := src.FrameStats(); got != want {
		t.Fatalf("TUNSource.FrameStats = %+v, want %+v", got, want)
	}
	if got := sink.FrameStats(); got != want {
		t.Fatalf("TUNSink.FrameStats = %+v, want %+v", got, want)
	}
}

func TestRunnerFrameStatsAttachesDeviceCounters(t *testing.T) {
	cfg := config.Default()
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	dev := &fakeStatsDevice{frames: tunio.FrameStats{
		RxPackets: 3, RxBytes: 300,
		TxPackets: 2, TxBytes: 200,
		RxErrors: 4, TxErrors: 5,
	}}
	r := engine.NewRunner(e, &engine.TUNSource{Device: dev}, &engine.TUNSink{Device: dev}, clock.NewVirtualClock(0))

	want := stats.TunFrameSnapshot{
		RxPackets: 3, RxBytes: 300,
		TxPackets: 2, TxBytes: 200,
		RxErrors: 4, TxErrors: 5,
	}
	if got := r.FrameStats(); got != want {
		t.Fatalf("Runner.FrameStats = %+v, want %+v", got, want)
	}
}

func TestRunnerFrameStatsFallsBackToSink(t *testing.T) {
	cfg := config.Default()
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	// The source is not a StatsDevice, so its reporter is all-zero; the sink
	// must supply the counters.
	dev := &fakeStatsDevice{frames: tunio.FrameStats{TxPackets: 9, TxBytes: 900}}
	r := engine.NewRunner(e, &engine.TUNSource{Device: plainDevice{}}, &engine.TUNSink{Device: dev}, clock.NewVirtualClock(0))

	want := stats.TunFrameSnapshot{TxPackets: 9, TxBytes: 900}
	if got := r.FrameStats(); got != want {
		t.Fatalf("Runner.FrameStats = %+v, want %+v", got, want)
	}
}

func TestNilRunnerFrameStatsIsZero(t *testing.T) {
	var r *engine.Runner
	if got := r.FrameStats(); got != (stats.TunFrameSnapshot{}) {
		t.Fatalf("nil Runner.FrameStats = %+v, want zero", got)
	}
}

// plainDevice implements tunio.Device without StatsDevice.
type plainDevice struct{}

func (plainDevice) Read([]byte) (int, error)  { return 0, io.EOF }
func (plainDevice) Write([]byte) (int, error) { return 0, io.EOF }
func (plainDevice) MTU() (int, error)         { return 1500, nil }
func (plainDevice) Name() (string, error)     { return "plain", nil }
func (plainDevice) Close() error              { return nil }
