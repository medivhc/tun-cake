package engine_test

import (
	"context"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
)

// sliceSource replays a fixed set of packets and then reports EOF.
type sliceSource struct {
	mu     sync.Mutex
	frames [][]byte
	idx    int
}

func (s *sliceSource) ReadPacket(b *pkt.Buffer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.idx >= len(s.frames) {
		return io.EOF
	}
	b.SetData(append([]byte(nil), s.frames[s.idx]...))
	s.idx++
	return nil
}

type errSource struct {
	err error
}

func (s errSource) ReadPacket(*pkt.Buffer) error { return s.err }

type failSink struct {
	count int
}

func (s *failSink) WritePacket(*pkt.Buffer) error {
	s.count++
	return errors.New("sink full")
}

func TestRunRejectsIncompleteRunner(t *testing.T) {
	ctx := context.Background()
	var nilRunner *engine.Runner
	if err := nilRunner.Run(ctx); err == nil {
		t.Fatal("nil runner ran")
	}
	cfg := config.Default()
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, r := range map[string]*engine.Runner{
		"missing engine": {Source: &sliceSource{}, Sink: &failSink{}},
		"missing source": {Engine: e, Sink: &failSink{}},
		"missing sink":   {Engine: e, Source: &sliceSource{}},
	} {
		if err := r.Run(ctx); err == nil {
			t.Errorf("%s: runner started", name)
		}
	}
}

func TestRunnerReportsSourceReadError(t *testing.T) {
	cfg := config.Default()
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	boom := errors.New("device unplugged")
	r := engine.NewRunner(e, errSource{err: boom}, &failSink{}, nil)

	var stages []string
	r.OnError = func(stage string, err error) {
		stages = append(stages, stage)
		if !errors.Is(err, boom) {
			t.Errorf("OnError err = %v", err)
		}
	}

	errc := make(chan error, 1)
	go func() { errc <- r.Run(context.Background()) }()
	select {
	case got := <-errc:
		if !errors.Is(got, boom) {
			t.Fatalf("Run returned %v, want %v", got, boom)
		}
	case <-time.After(time.Second):
		t.Fatal("Run did not return the source error")
	}
	if len(stages) != 1 || stages[0] != "source.read" {
		t.Fatalf("error stages = %v", stages)
	}
}

func TestRunnerContinuesAfterSinkWriteError(t *testing.T) {
	cfg := config.Default()
	cfg.MTU = 1500
	e, err := engine.New(cfg, clock.SystemClock{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	frames := [][]byte{packet(64), packet(80), packet(100)}
	sink := &failSink{}
	r := engine.NewRunner(e, &sliceSource{frames: frames}, sink, nil)

	var mu sync.Mutex
	var stages []string
	r.OnError = func(stage string, err error) {
		mu.Lock()
		stages = append(stages, stage)
		mu.Unlock()
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()

	deadline := time.After(3 * time.Second)
	for {
		mu.Lock()
		sawWrite := len(stages) > 0 && stages[0] == "sink.write"
		mu.Unlock()
		if sawWrite && sink.count >= len(frames) {
			break
		}
		select {
		case <-deadline:
			t.Fatalf("sink errors observed: %v (count=%d)", stages, sink.count)
		case <-time.After(time.Millisecond):
		}
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v after write errors", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not stop after the source closed")
	}

	mu.Lock()
	defer mu.Unlock()
	for _, stage := range stages {
		if stage != "sink.write" {
			t.Fatalf("unexpected error stage %q", stage)
		}
	}
}

func TestRunnerDefaultsFillZeroValues(t *testing.T) {
	cfg := config.Default()
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	r := engine.NewRunner(e, &sliceSource{}, &failSink{}, nil)
	r.IngressQueue = 0
	r.BatchSize = 0
	r.Pool = nil
	if err := r.Run(context.Background()); err != nil {
		t.Fatalf("empty source returned %v", err)
	}
	if r.IngressQueue <= 0 || r.BatchSize <= 0 || r.Pool == nil {
		t.Fatalf("defaults not applied: queue=%d batch=%d pool=%v",
			r.IngressQueue, r.BatchSize, r.Pool)
	}
}
