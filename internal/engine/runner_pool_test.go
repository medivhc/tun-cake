package engine_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
)

// TestRunnerPoolSizedByMTU guards the P11 memory fix: the ingress queue holds
// thousands of read buffers, so reserving the maximum IPv4 datagram (64 KiB)
// per buffer multiplied RSS by ~40x on a 1500-byte link. NewRunner must size
// the pool from the configured MTU.
func TestRunnerPoolSizedByMTU(t *testing.T) {
	cfg := config.Default()
	cfg.MTU = 1500
	e, err := engine.New(cfg, clock.SystemClock{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	r := engine.NewRunner(e, &sliceSource{}, discardSink{}, nil)
	b := r.Pool.Get()
	defer r.Pool.Put(b)
	if got := cap(b.Data); got != cfg.MTU {
		t.Fatalf("pool buffer capacity = %d, want %d", got, cfg.MTU)
	}

	// An unknown MTU keeps the conservative protocol maximum.
	cfg2 := config.Default()
	cfg2.MTU = 0
	e2, err := engine.New(cfg2, clock.SystemClock{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	r2 := engine.NewRunner(e2, &sliceSource{}, discardSink{}, nil)
	b2 := r2.Pool.Get()
	defer r2.Pool.Put(b2)
	if got := cap(b2.Data); got != 65535 {
		t.Fatalf("unknown-MTU pool capacity = %d, want 65535", got)
	}
}
