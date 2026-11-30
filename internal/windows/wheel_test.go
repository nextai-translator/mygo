//go:build windows && (amd64 || arm64)

package windows

import (
	"math"
	"testing"
)

// A notch scrolls what Chromium scrolls a web page: 100 DIPs at the
// default 3 lines, a third of that a line.
func TestWheelDistanceMatchesChromium(t *testing.T) {
	for _, c := range []struct {
		delta float64
		lines int
		want  float64
	}{
		{120, 3, 100},
		{-120, 3, -100},
		{600, 3, 500},
		{120, 1, 100.0 / 3},
		{40, 3, 100.0 / 3},
	} {
		if got := wheelDistance(c.delta, c.lines); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("wheelDistance(%v, %d) = %v, want %v", c.delta, c.lines, got, c.want)
		}
	}
}
