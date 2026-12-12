//go:build !linux && !windows

package tunio

import "fmt"

// Open is implemented for Linux (wireguard/tun) and Windows (wintun). Other
// platforms keep the explicit design-D2 fallback rather than silently
// pretending a device exists.
func Open(cfg Config) (Device, error) {
	return nil, fmt.Errorf("%w: TUN is supported on Linux and Windows only", ErrUnsupported)
}
