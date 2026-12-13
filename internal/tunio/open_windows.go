//go:build windows

package tunio

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wintun"
)

const (
	// wintunRingCapacity matches WireGuard's Windows backend: 8 MiB is large
	// enough to absorb the engine's batch bursts without becoming a second
	// unbounded queue (the driver applies backpressure once it is full).
	wintunRingCapacity = 0x800000

	// wintunTunnelType is the adapter description shown by Windows. It also
	// groups adapters in the registry so uninstall/cleanup is predictable.
	wintunTunnelType = "tun-cake"

	// wintunDLLName is the DLL the wintun package loads lazily. Its Addr()
	// helper panics when the library is missing, so Open loads the library
	// itself first and turns that failure into an ordinary error.
	wintunDLLName = "wintun.dll"
)

// loadWintunDLL verifies that name can be loaded with the same search path the
// wintun package uses (application directory + System32). The explicit check is
// important: golang.zx2c4.com/wintun resolves each proc through lazyProc.Addr()
// and panics on a missing DLL before CreateAdapter can return an error.
func loadWintunDLL(name string) error {
	handle, err := windows.LoadLibraryEx(name, 0,
		windows.LOAD_LIBRARY_SEARCH_APPLICATION_DIR|windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return fmt.Errorf("tunio: cannot load %s: copy a matching %s next to tun-cake.exe (the process must also be elevated): %w",
			name, name, err)
	}
	if err := windows.FreeLibrary(handle); err != nil {
		return fmt.Errorf("tunio: release %s handle: %w", name, err)
	}
	return nil
}

// wintunAdapterError turns the two common CreateAdapter failures into an
// actionable message. ERROR_ACCESS_DENIED is normally a non-elevated process;
// a missing DLL is handled before this point.
func wintunAdapterError(name string, err error) error {
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return fmt.Errorf("tunio: create wintun adapter %q: access denied: run tun-cake from an elevated (Administrator) prompt: %w", name, err)
	}
	return fmt.Errorf("tunio: create wintun adapter %q (wintun.dll next to the executable, elevated process): %w", name, err)
}

// Open creates or opens a Wintun adapter and starts one packet session. The
// adapter is a layer-3 interface: every Read/Write is exactly one IPv4/IPv6
// packet, with no IFF_NO_PI prefix and no GSO metadata.
//
// wintun.dll must be next to tun-cake.exe (or in the DLL search path), and the
// process must run elevated to create the adapter. Interface addresses,
// routes and the OS MTU remain Windows configuration, not data-plane state;
// see docs/PLATFORMS.md.
func Open(cfg Config) (Device, error) {
	name := cfg.Name
	if name == "" {
		name = DefaultName
	}
	if cfg.MultiQueue {
		return nil, fmt.Errorf("%w: multi-queue TUN is not supported by wintun", ErrUnsupported)
	}
	if len([]rune(name)) > wintun.AdapterNameMax {
		return nil, fmt.Errorf("tunio: wintun adapter name %q is longer than %d characters",
			name, wintun.AdapterNameMax)
	}

	mtu := cfg.MTU
	if mtu <= 0 {
		mtu = 1500
	}
	if mtu < 68 {
		return nil, fmt.Errorf("%w: %d (IPv4 minimum is 68)", ErrInvalidMTU, mtu)
	}
	if mtu > wintunPacketSizeMax {
		return nil, fmt.Errorf("%w: %d (wintun maximum is %d)", ErrInvalidMTU, mtu, wintunPacketSizeMax)
	}

	if err := loadWintunDLL(wintunDLLName); err != nil {
		return nil, err
	}
	adapter, err := wintun.CreateAdapter(name, wintunTunnelType, nil)
	if err != nil {
		return nil, wintunAdapterError(name, err)
	}
	session, err := adapter.StartSession(wintunRingCapacity)
	if err != nil {
		_ = adapter.Close()
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			return nil, fmt.Errorf("tunio: start wintun session %q: adapter is already in use by another tun-cake instance: %w", name, err)
		}
		return nil, fmt.Errorf("tunio: start wintun session %q: %w", name, err)
	}

	native := &nativeWintunSession{
		adapter:  adapter,
		session:  session,
		readWait: session.ReadWaitEvent(),
	}
	return newWintunDevice(native, name, mtu), nil
}

// nativeWintunSession translates Wintun's Windows status codes into the
// platform-neutral ring states consumed by wintunDevice.
type nativeWintunSession struct {
	adapter  *wintun.Adapter
	session  wintun.Session
	readWait windows.Handle
}

func (s *nativeWintunSession) ReceivePacket() ([]byte, error) {
	packet, err := s.session.ReceivePacket()
	if err == nil {
		return packet, nil
	}
	switch {
	case errors.Is(err, windows.ERROR_NO_MORE_ITEMS):
		return nil, errWintunRingEmpty
	case errors.Is(err, windows.ERROR_HANDLE_EOF):
		return nil, os.ErrClosed
	default:
		return nil, err
	}
}

func (s *nativeWintunSession) ReleaseReceivePacket(packet []byte) {
	// Wintun's wrapper takes &packet[0]; a zero-length ring packet is not
	// valid, but guard it so a corrupt driver response cannot panic the daemon.
	if len(packet) == 0 {
		return
	}
	s.session.ReleaseReceivePacket(packet)
}

func (s *nativeWintunSession) AllocateSendPacket(size int) ([]byte, error) {
	packet, err := s.session.AllocateSendPacket(size)
	if err == nil {
		return packet, nil
	}
	switch {
	case errors.Is(err, windows.ERROR_BUFFER_OVERFLOW):
		return nil, errWintunRingFull
	case errors.Is(err, windows.ERROR_HANDLE_EOF):
		return nil, os.ErrClosed
	default:
		return nil, err
	}
}

func (s *nativeWintunSession) SendPacket(packet []byte) {
	if len(packet) == 0 {
		return
	}
	s.session.SendPacket(packet)
}

func (s *nativeWintunSession) WaitReadable() error {
	_, err := windows.WaitForSingleObject(s.readWait, windows.INFINITE)
	return err
}

func (s *nativeWintunSession) Wake() {
	// A failed SetEvent means the session is already going away; Close will
	// observe the same state through End.
	_ = windows.SetEvent(s.readWait)
}

func (s *nativeWintunSession) End() error {
	s.session.End()
	return s.adapter.Close()
}
