package tunio_test

import (
	"errors"
	"testing"

	"github.com/medivhc/tun-cake/internal/tunio"
)

func TestOpenPlaceholder(t *testing.T) {
	if _, err := tunio.Open(tunio.Config{Name: "tun-cake0"}); !errors.Is(err, tunio.ErrNotImplemented) {
		t.Fatalf("Open error = %v", err)
	}
}

func TestEventBits(t *testing.T) {
	if tunio.EventUp|tunio.EventDown != 3 || tunio.EventMTUUpdate != 4 {
		t.Fatal("event bits changed")
	}
}
