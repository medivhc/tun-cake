package classify

import "testing"

// A DSCP table entry >= tinCount must fall back to tin 0 (design §4.2). The
// current tables are all in range, so exercise the shared helper directly.
func TestClampTinFallback(t *testing.T) {
	cases := []struct {
		tin   uint8
		count int
		want  uint8
	}{
		{0, 1, 0},
		{1, 1, 0},
		{3, 4, 3},
		{4, 4, 0},
		{7, 3, 0},
		{7, 8, 7},
		{2, 0, 0},
	}
	for _, tc := range cases {
		if got := clampTin(tc.tin, tc.count); got != tc.want {
			t.Fatalf("clampTin(%d, %d) = %d, want %d", tc.tin, tc.count, got, tc.want)
		}
	}
}
