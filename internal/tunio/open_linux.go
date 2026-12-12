//go:build linux && !android

package tunio

import (
	"fmt"
	"net"

	wgtun "golang.zx2c4.com/wireguard/tun"
)

// Open attaches to or creates a Linux TUN interface with the given name/MTU.
// An existing interface is reused when the name already exists; TUNSETIFF
// attaches to it and CreateTUN re-applies the requested MTU.
func Open(cfg Config) (Device, error) {
	name := cfg.Name
	if name == "" {
		name = DefaultName
	}
	if cfg.MultiQueue {
		return nil, fmt.Errorf("%w: multi-queue TUN is not in the MVP", ErrUnsupported)
	}

	mtu := cfg.MTU
	if mtu <= 0 {
		if iface, err := net.InterfaceByName(name); err == nil {
			mtu = iface.MTU
		}
	}
	if mtu <= 0 {
		mtu = 1500
	}
	if mtu < 68 {
		return nil, fmt.Errorf("%w: %d (IPv4 minimum is 68)", ErrInvalidMTU, mtu)
	}

	dev, err := wgtun.CreateTUN(name, mtu)
	if err != nil {
		return nil, fmt.Errorf("tunio: open %q (mtu %d): %w", name, mtu, err)
	}
	return newWireguardDevice(dev), nil
}
