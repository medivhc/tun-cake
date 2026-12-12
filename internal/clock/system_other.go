//go:build !windows

package clock

import "time"

// systemNow returns the Unix-nanosecond wall clock used by the existing
// Unix-like builds. time.Now also carries a monotonic reading, which
// time.Timer uses for the actual firing decision.
func systemNow() Timestamp { return Timestamp(time.Now().UnixNano()) }
