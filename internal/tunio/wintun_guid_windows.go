//go:build windows

package tunio

import (
	"encoding/binary"

	"golang.org/x/sys/windows"
)

// wintunRequestedGUID converts the platform-neutral RFC 4122 UUID bytes into
// the GUID layout Wintun expects. The first three fields are little-endian on
// Windows; Data4 is copied verbatim.
func wintunRequestedGUID(name string) *windows.GUID {
	b := wintunAdapterGUID(name)
	return &windows.GUID{
		Data1: binary.LittleEndian.Uint32(b[0:4]),
		Data2: binary.LittleEndian.Uint16(b[4:6]),
		Data3: binary.LittleEndian.Uint16(b[6:8]),
		Data4: [8]byte{b[8], b[9], b[10], b[11], b[12], b[13], b[14], b[15]},
	}
}
