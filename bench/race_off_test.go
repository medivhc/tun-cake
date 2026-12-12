//go:build !race

package bench

// raceEnabled reports whether the test binary was built with the race
// detector. Wall-clock budgets are meaningless under -race, which adds
// 10-25x instrumentation overhead.
const raceEnabled = false
