//go:build windows && (amd64 || arm64)

package windows

import "testing"

// A window centers by what DWM shows of it, as Tauri's did: a 1782x1838
// window with 13px invisible borders on its sides and bottom, in a
// 6400x2580 work area, shows its frame at (2322, 377).
func TestCenteredByShownFrame(t *testing.T) {
	work := rect{0, 0, 6400, 2580}
	r := rect{0, 0, 1782, 1838}
	shown := rect{13, 0, 1769, 1825}
	x, y := centered(work, r, shown)
	if x+13 != 2322 || y != 377 {
		t.Fatalf("centered at (%d, %d), frame at (%d, %d), want the frame at (2322, 377)", x, y, x+13, y)
	}
	if x, y := centered(work, r, r); x != 2309 || y != 371 {
		t.Fatalf("a window without invisible borders centered at (%d, %d), want (2309, 371)", x, y)
	}
}
