package contract_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
	"github.com/medivhc/tun-cake/internal/stats"
)

// windowsSmokeMetricPattern extracts the value-capturing regex that
// scripts/e2e-windows.ps1 applies to the daemon's /metrics body. The test
// runs on every platform: it needs neither wintun.dll nor an adapter because
// it drives the real HTTP handler with a synthetic snapshot.
func windowsSmokeMetricPattern(t *testing.T) *regexp.Regexp {
	t.Helper()
	script := readContractText(t, "scripts/e2e-windows.ps1")
	meta := regexp.MustCompile(`\[regex\]::Match\(\$metrics,\s*"([^"]*tun_cake_packets_total[^"]*)"\)`)
	m := meta.FindStringSubmatch(script)
	if m == nil {
		t.Fatal("scripts/e2e-windows.ps1 no longer parses tun_cake_packets_total with [regex]::Match")
	}
	re, err := regexp.Compile(m[1])
	if err != nil {
		t.Fatalf("e2e-windows.ps1 metric pattern %q: %v", m[1], err)
	}
	return re
}

// TestWindowsSmokeMetricContract pins the Windows acceptance script to the
// daemon's actual Prometheus rendering. Counters are formatted with %g, so a
// packet count of 1e6 is written as "1e+06"; a digits-only pattern would make
// the real-Wintun smoke fail after a long run even though the data plane is
// healthy. Values below and above the exponent boundary are checked so the
// script keeps working for both short and long sessions.
func TestWindowsSmokeMetricContract(t *testing.T) {
	pattern := windowsSmokeMetricPattern(t)

	for _, packets := range []uint64{200, 999_999, 1_000_000, 1_048_576} {
		pub := control.NewPublisher(config.Default(), "", "contract", 1)
		pub.PublishAt(stats.Snapshot{
			Global: stats.CounterSnapshot{Packets: packets},
		}, time.Now())
		h := control.NewHTTPHandler(pub, "contract")

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("packets=%d: /metrics status = %d", packets, rec.Code)
		}

		m := pattern.FindStringSubmatch(rec.Body.String())
		if m == nil {
			t.Fatalf("e2e-windows.ps1 pattern %q does not match /metrics for packets=%d:\n%s",
				pattern, packets, rec.Body.String())
		}
		got, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			t.Fatalf("packets=%d: parsed %q: %v", packets, m[1], err)
		}
		if uint64(got) != packets {
			t.Fatalf("packets=%d: script would read %v", packets, got)
		}
	}
}
