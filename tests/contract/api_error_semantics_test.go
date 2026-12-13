package contract_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/linkio"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/runtimeexport"
	"github.com/medivhc/tun-cake/internal/session"
	"github.com/medivhc/tun-cake/internal/tunio"
)

// TestAPIErrorSemanticsContract pins the error contract documented in
// docs/contracts.md: callers branch on sentinel errors with errors.Is, invalid
// configuration is rejected up front with a "config:" message, and constructors
// never return a usable object together with an error.
func TestAPIErrorSemanticsContract(t *testing.T) {
	t.Run("config", func(t *testing.T) {
		valid := config.Default()
		if err := valid.Validate(); err != nil {
			t.Fatalf("config.Default() must validate: %v", err)
		}

		cases := []struct {
			name  string
			mut   func(*config.Config)
			token string
		}{
			{"negative-mtu", func(c *config.Config) { c.MTU = -1 }, "MTU must be >= 0"},
			{"mtu-below-ipv4", func(c *config.Config) { c.MTU = 67 }, "below the IPv4 minimum 68"},
			{"rate-truncates", func(c *config.Config) { c.RateBits = 7 }, "truncates to 0 B/s"},
			{"zero-interval", func(c *config.Config) { c.Interval = 0 }, "interval must be > 0"},
			{"zero-target", func(c *config.Config) { c.Target = 0 }, "target must be > 0"},
			{"target-above-interval", func(c *config.Config) { c.Target = c.Interval + 1 }, "exceeds interval"},
			{"flow-mode", func(c *config.Config) { c.FlowMode = 99 }, "invalid flow mode"},
			{"tin-mode", func(c *config.Config) { c.TinMode = 99 }, "invalid tin mode"},
			{"atm-mode", func(c *config.Config) { c.ATMMode = 99 }, "invalid ATM mode"},
			{"ack-filter", func(c *config.Config) { c.ACKFilter = 99 }, "invalid ack filter mode"},
			{"zero-limit", func(c *config.Config) { c.Limit = 0 }, "limit must be > 0"},
			{"zero-batch", func(c *config.Config) { c.BatchSize = 0 }, "batch size must be > 0"},
			{"zero-ingress", func(c *config.Config) { c.IngressQueue = 0 }, "ingress queue must be > 0"},
			{"negative-stats", func(c *config.Config) { c.StatsInterval = -1 }, "stats interval must be >= 0"},
			{"negative-timeout", func(c *config.Config) { c.ConnTimeout = -1 }, "connection timeout must be >= 0"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				cfg := config.Default()
				tc.mut(&cfg)
				err := cfg.Validate()
				if err == nil {
					t.Fatalf("Validate accepted %+v", cfg)
				}
				if !strings.HasPrefix(err.Error(), "config: ") {
					t.Errorf("validation error %q lacks the config: prefix", err)
				}
				if !strings.Contains(err.Error(), tc.token) {
					t.Errorf("validation error %q does not contain %q", err, tc.token)
				}
			})
		}

		// Parsers accept CLI aliases case-insensitively and return the zero
		// enum plus a contextual error for unknown names.
		if got, err := config.ParseFlowMode("TRIPLE"); err != nil || got != config.FlowTriple {
			t.Errorf("ParseFlowMode(TRIPLE) = %v, %v", got, err)
		}
		if got, err := config.ParseTinMode("be"); err != nil || got != config.TinBestEffort {
			t.Errorf("ParseTinMode(be) = %v, %v", got, err)
		}
		parsers := []struct {
			name string
			call func(string) error
			want string
		}{
			{"flow", func(s string) error { _, err := config.ParseFlowMode(s); return err }, "unknown flow mode"},
			{"tin", func(s string) error { _, err := config.ParseTinMode(s); return err }, "unknown tin mode"},
			{"atm", func(s string) error { _, err := config.ParseATMMode(s); return err }, "unknown ATM mode"},
			{"ack", func(s string) error { _, err := config.ParseACKFilterMode(s); return err }, "unknown ack-filter mode"},
		}
		for _, p := range parsers {
			err := p.call("definitely-not-a-mode")
			if err == nil || !strings.Contains(err.Error(), p.want) || !strings.Contains(err.Error(), "definitely-not-a-mode") {
				t.Errorf("%s parser error = %v, want %q with the input quoted", p.name, err, p.want)
			}
			if !strings.HasPrefix(err.Error(), "config: ") {
				t.Errorf("%s parser error %q lacks the config: prefix", p.name, err)
			}
		}

		// LoadBytes fills defaults and parses enums/durations, but deliberately
		// does not validate. Validation is a separate, explicit step.
		parsed, err := config.LoadBytes([]byte(`{"mtu":-1,"interval":"250ms","flow_mode":"triple"}`))
		if err != nil {
			t.Fatalf("LoadBytes rejected a parseable document: %v", err)
		}
		if parsed.MTU != -1 || parsed.Interval.String() != "250ms" || parsed.FlowMode != config.FlowTriple {
			t.Errorf("LoadBytes parsed unexpected config: %+v", parsed)
		}
		if err := parsed.Validate(); err == nil || !strings.Contains(err.Error(), "MTU must be >= 0") {
			t.Errorf("LoadBytes must leave validation to the caller; Validate = %v", err)
		}
		if empty, err := config.LoadBytes([]byte(" \n\t")); err != nil || !reflect.DeepEqual(empty, config.Default()) {
			t.Errorf("blank document = %+v, %v; want Default()", empty, err)
		}
		if _, err := config.LoadBytes([]byte(`{"nope":1}`)); err == nil || !strings.Contains(err.Error(), "unknown key") {
			t.Errorf("unknown key error = %v", err)
		}
		if _, err := config.LoadBytes([]byte(`{`)); err == nil || !strings.Contains(err.Error(), "parse JSON") {
			t.Errorf("bad JSON error = %v", err)
		}
		if _, err := config.LoadBytes([]byte(`{"interval":"soon"}`)); err == nil ||
			!strings.Contains(err.Error(), "interval:") || !strings.Contains(err.Error(), "bad duration") {
			t.Errorf("bad duration error = %v, want an interval: prefix", err)
		}

		missing := filepath.Join(t.TempDir(), "missing.json")
		if _, err := config.LoadFile(missing); err == nil ||
			!errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "config: read") {
			t.Errorf("LoadFile(%s) = %v, want a wrapped fs.ErrNotExist", missing, err)
		}
	})

	t.Run("pkt", func(t *testing.T) {
		var nilBuf *pkt.Buffer
		if err := nilBuf.Parse(); !errors.Is(err, pkt.ErrMalformed) {
			t.Errorf("nil buffer Parse = %v, want pkt.ErrMalformed", err)
		}

		cases := map[string]*pkt.Buffer{
			"empty":       {Data: nil, Len: 0},
			"short-ipv4":  {Data: []byte{0x45, 0, 0}, Len: 3},
			"bad-version": {Data: []byte{0x00, 0, 0, 0}, Len: 4},
			"bad-ihl":     {Data: append([]byte{0x40}, make([]byte, 19)...), Len: 20},
			"len-exceeds": {Data: make([]byte, 20), Len: 21},
			"bad-tcp-hdr": {Data: ipv4TCP(), Len: 40},
		}
		for name, b := range cases {
			err := b.Parse()
			if !errors.Is(err, pkt.ErrMalformed) {
				t.Errorf("%s: Parse = %v, want pkt.ErrMalformed", name, err)
			}
			if b.Info.Parsed {
				t.Errorf("%s: failed Parse left Info.Parsed=true", name)
			}
		}

		// A valid header parses and fills Info; callers rely on the sentinel
		// only for malformed input, never for truncated-but-valid metadata.
		ok := &pkt.Buffer{Data: ipv4UDP(), Len: 28}
		if err := ok.Parse(); err != nil {
			t.Fatalf("valid IPv4/UDP header rejected: %v", err)
		}
		if !ok.Info.Parsed || ok.Info.IPVersion != 4 || !ok.Info.HasPorts || ok.Info.DPort != 53 {
			t.Errorf("valid packet parsed as %+v", ok.Info)
		}
	})

	t.Run("engine", func(t *testing.T) {
		bad := config.Default()
		bad.Limit = 0
		if _, err := engine.New(bad, nil, nil); err == nil ||
			err.Error() != bad.Validate().Error() {
			t.Errorf("engine.New error = %v, want config.Validate() = %v", err, bad.Validate())
		}

		eng, err := engine.New(config.Default(), nil, nil)
		if err != nil {
			t.Fatalf("engine.New(Default) = %v", err)
		}
		if b, err := eng.Dequeue(0); b != nil || err != nil {
			t.Errorf("empty Dequeue = (%v, %v), want (nil, nil)", b, err)
		}

		res, err := eng.Enqueue(nil, 0)
		if err == nil || !strings.Contains(err.Error(), "engine: nil buffer") {
			t.Errorf("Enqueue(nil) = %+v, %v", res, err)
		}
		if res.Queued || res.Dropped {
			t.Errorf("Enqueue(nil) result = %+v, want the zero value", res)
		}
		if got := eng.Stats().Global.Snapshot().Drops; got != 0 {
			t.Errorf("Enqueue(nil) counted %d drops", got)
		}

		res, err = eng.Enqueue(&pkt.Buffer{Data: []byte{0}, Len: 1}, 0)
		if !errors.Is(err, pkt.ErrMalformed) {
			t.Errorf("malformed Enqueue error = %v, want pkt.ErrMalformed", err)
		}
		if !res.Dropped {
			t.Errorf("malformed Enqueue result = %+v, want Dropped=true", res)
		}
		if got := eng.Stats().Global.Snapshot().Drops; got != 1 {
			t.Errorf("malformed Enqueue counted %d drops, want 1", got)
		}

		// Reconfigure is validate-first: a rejected config leaves the active
		// config and derived buffer limit untouched.
		before := eng.Config()
		limit := eng.BufferLimit()
		bad = before
		bad.BatchSize = 0
		if err := eng.Reconfigure(bad); err == nil || !strings.Contains(err.Error(), "batch size") {
			t.Errorf("Reconfigure(bad) = %v", err)
		}
		if eng.Config() != before || eng.BufferLimit() != limit {
			t.Errorf("rejected Reconfigure mutated engine: config=%+v limit=%d", eng.Config(), eng.BufferLimit())
		}
	})

	t.Run("session", func(t *testing.T) {
		if _, err := session.New(session.Options{}); err == nil ||
			err.Error() != "session: nil device factory" {
			t.Errorf("New(empty) = %v", err)
		}

		open := func() (tunio.Device, error) { return nil, errors.New("no device") }
		bad := config.Default()
		bad.Interval = 0
		if _, err := session.New(session.Options{Open: open, Config: bad}); err == nil ||
			err.Error() != bad.Validate().Error() {
			t.Errorf("New(bad config) = %v, want %v", err, bad.Validate())
		}

		sup, err := session.New(session.Options{Open: open, Config: config.Default()})
		if err != nil || sup == nil {
			t.Fatalf("New(valid) = %v, %v", sup, err)
		}

		var nilSup *session.Supervisor
		if err := nilSup.Run(context.Background()); err == nil ||
			err.Error() != "session: nil supervisor" {
			t.Errorf("nil Supervisor.Run = %v", err)
		}
	})

	t.Run("tunio-sentinels", func(t *testing.T) {
		for _, err := range []error{tunio.ErrUnsupported, tunio.ErrInvalidMTU} {
			if err == nil || !strings.HasPrefix(err.Error(), "tunio: ") {
				t.Errorf("tunio sentinel %v lacks the tunio: prefix", err)
			}
		}
	})

	t.Run("linkio", func(t *testing.T) {
		if err := (&linkio.TUNSink{}).WritePacket(nil); !errors.Is(err, linkio.ErrNotImplemented) {
			t.Errorf("TUNSink without device = %v, want linkio.ErrNotImplemented", err)
		}
		if err := (&linkio.UDPTunnel{}).WritePacket(nil); !errors.Is(err, linkio.ErrNotImplemented) {
			t.Errorf("UDPTunnel = %v, want linkio.ErrNotImplemented", err)
		}
		if err := (&linkio.RAW{}).WritePacket(nil); !errors.Is(err, linkio.ErrNotImplemented) {
			t.Errorf("RAW = %v, want linkio.ErrNotImplemented", err)
		}
		var d linkio.Discard
		if err := d.WritePacket([]byte{1, 2, 3}); err != nil || d.Packets != 1 || d.Bytes != 3 {
			t.Errorf("Discard = %v, packets=%d bytes=%d", err, d.Packets, d.Bytes)
		}
	})

	t.Run("control", func(t *testing.T) {
		if _, err := control.SelectFlows(nil, control.FlowFilter{Tin: control.AllTins - 1}, "", 0); err == nil ||
			!strings.Contains(err.Error(), "invalid tin") {
			t.Errorf("SelectFlows(bad tin) = %v", err)
		}
		if _, err := control.SelectFlows(nil, control.FlowFilter{Tin: control.AllTins}, "bogus", 0); err == nil ||
			!strings.Contains(err.Error(), "unknown sort key") || !strings.Contains(err.Error(), control.SortTin) {
			t.Errorf("SelectFlows(bad sort) = %v", err)
		}
		res, err := control.SelectFlows(nil, control.FlowFilter{Tin: control.AllTins}, "", 0)
		if err != nil || res.Total != 0 || res.Shown != 0 || res.Flows == nil || len(res.Flows) != 0 {
			t.Errorf("SelectFlows(empty) = %+v, %v; want an empty non-nil slice", res, err)
		}

		if _, err := control.Listen(nil, ""); err == nil || !strings.Contains(err.Error(), "nil publisher") {
			t.Errorf("Listen(nil, \"\") = %v", err)
		}
		pub := control.NewPublisher(config.Default(), "", "contract", 1)
		if _, err := control.Listen(pub, ""); err == nil || !strings.Contains(err.Error(), "empty socket path") {
			t.Errorf("Listen(pub, \"\") = %v", err)
		}
	})

	t.Run("runtimeexport", func(t *testing.T) {
		if _, err := runtimeexport.Open(runtimeexport.Options{}); err == nil ||
			!strings.Contains(err.Error(), "empty path") {
			t.Errorf("Open(no path) = %v", err)
		}
		if _, err := runtimeexport.Open(runtimeexport.Options{Path: "x", Interval: -1}); err == nil ||
			!strings.Contains(err.Error(), "interval must be >= 0") {
			t.Errorf("Open(negative interval) = %v", err)
		}
		path := filepath.Join(t.TempDir(), "runtime.jsonl")
		w, err := runtimeexport.Open(runtimeexport.Options{Path: path})
		if err != nil {
			t.Fatalf("Open(valid) = %v", err)
		}
		if err := w.Close(); err != nil {
			t.Errorf("Close = %v", err)
		}
		if err := w.Close(); err != nil {
			t.Errorf("second Close = %v, want nil (idempotent)", err)
		}
		if _, err := os.Stat(path); err != nil {
			t.Errorf("export file missing after Close: %v", err)
		}
	})
}

// TestContractsDocumented keeps docs/contracts.md aligned with the error
// semantics the contract tests pin. It is intentionally a string check: the
// document is the operator/contributor-facing index, not generated output.
func TestContractsDocumented(t *testing.T) {
	body := readContractText(t, filepath.Join("docs", "contracts.md"))
	for _, want := range []string{
		"pkt.ErrMalformed",
		"tunio.ErrUnsupported",
		"tunio.ErrInvalidMTU",
		"linkio.ErrNotImplemented",
		"engine.ErrNotImplemented",
		"aqm.ErrNotImplemented",
		"errors.Is",
		"config: MTU must be >= 0",
		"config: unknown flow mode",
		"engine: nil buffer",
		"engine: nil TUN source",
		"session: nil device factory",
		"session: nil supervisor",
		"control: unknown sort key",
		"runtimeexport: empty path",
		"io.ErrShortBuffer",
		"io.ErrShortWrite",
		"context.Canceled",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("docs/contracts.md is missing %q", want)
		}
	}
}

// ipv4UDP builds a minimal 28-byte IPv4/UDP frame: IHL 5, UDP, total length
// 28, destination port 53.
func ipv4UDP() []byte {
	p := make([]byte, 28)
	p[0] = 0x45
	p[2], p[3] = 0, 28
	p[8] = 64
	p[9] = 17 // UDP
	copy(p[12:16], []byte{10, 0, 0, 1})
	copy(p[16:20], []byte{10, 0, 0, 2})
	p[20], p[21] = 0x30, 0x39 // source port 12345
	p[22], p[23] = 0, 53
	p[24], p[25] = 0, 8
	return p
}

// ipv4TCP builds a 40-byte IPv4 frame whose TCP data offset is below the
// 20-byte minimum, so Parse must return ErrMalformed rather than trusting it.
func ipv4TCP() []byte {
	p := make([]byte, 40)
	p[0] = 0x45
	p[2], p[3] = 0, 40
	p[9] = 6        // TCP
	p[20+12] = 0x10 // data offset 1 word = 4 bytes (< 20)
	return p
}
