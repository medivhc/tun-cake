//go:build windows

package clock

import (
	"errors"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows uses QueryPerformanceCounter (QPC) as its monotonic time source.
// The counter frequency is fixed for the boot and QPC never follows wall-clock
// adjustments, so converting it to nanoseconds gives the engine a stable
// Timestamp space.
var (
	qpcProc = windows.NewLazySystemDLL("kernel32.dll").NewProc("QueryPerformanceCounter")
	qpfProc = windows.NewLazySystemDLL("kernel32.dll").NewProc("QueryPerformanceFrequency")

	qpcOnce sync.Once
	qpcFreq uint64
	qpcErr  error
)

func queryPerformanceFrequency() (uint64, error) {
	qpcOnce.Do(func() {
		var freq int64
		ok, _, callErr := qpfProc.Call(uintptr(unsafe.Pointer(&freq)))
		if ok == 0 {
			if callErr != nil {
				qpcErr = callErr
			} else {
				qpcErr = errors.New("clock: QueryPerformanceFrequency failed")
			}
			return
		}
		if freq <= 0 {
			qpcErr = errors.New("clock: QueryPerformanceFrequency returned a non-positive value")
			return
		}
		qpcFreq = uint64(freq)
	})
	return qpcFreq, qpcErr
}

// systemNow implements Clock.Now on Windows.
func systemNow() Timestamp {
	freq, err := queryPerformanceFrequency()
	if err != nil {
		// This should be unreachable on supported Windows versions. Falling
		// back to the wall clock keeps the daemon alive, at the cost of the
		// monotonic guarantee.
		return Timestamp(time.Now().UnixNano())
	}
	var counter int64
	ok, _, _ := qpcProc.Call(uintptr(unsafe.Pointer(&counter)))
	if ok == 0 || counter < 0 {
		return Timestamp(time.Now().UnixNano())
	}
	return qpcTimestamp(uint64(counter), freq)
}

// qpcTimestamp converts a QPC tick count to nanoseconds without multiplying
// the whole counter first, which would overflow int64 on long-running hosts.
func qpcTimestamp(counter, frequency uint64) Timestamp {
	if frequency == 0 {
		return 0
	}
	const nanosPerSecond = uint64(time.Second)
	seconds := counter / frequency
	remainder := counter % frequency
	return Timestamp(seconds*nanosPerSecond + remainder*nanosPerSecond/frequency)
}
