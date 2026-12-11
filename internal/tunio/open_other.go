//go:build !linux

package tunio

import "fmt"

// Open is only implemented for Linux. The MVP deliberately has no fallback
// backend on other platforms (design D2).
func Open(cfg Config) (Device, error) {
	return nil, fmt.Errorf("%w: TUN is Linux-only in this MVP", ErrUnsupported)
}
