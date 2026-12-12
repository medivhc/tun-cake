//go:build android

package tunio

import "fmt"

// Open is intentionally unavailable on Android: the VpnService application
// owns interface creation and passes the resulting descriptor to OpenFD. There
// is no /dev/net/tun that an unprivileged app could open directly.
func Open(cfg Config) (Device, error) {
	return nil, fmt.Errorf("%w: Android uses VpnService.establish() + OpenFD", ErrUnsupported)
}
