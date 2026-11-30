//go:build windows && (amd64 || arm64)

package windows

import (
	"runtime"
	"testing"
)

// TestTrackSizeBoundsThePage checks that a window with the system's title
// bar takes its minimum and maximum sizes as its page's, adding its frame,
// as GTK does, while one without a caption keeps them as they are.
func TestTrackSizeBoundsThePage(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd := createWindow(0, "STATIC", "", wsOverlappedWindow, 0, 0, 400, 300, 0)
	if hwnd == 0 {
		t.Fatal("cannot create a window")
	}
	defer procDestroyWindow.Call(hwnd)
	w := &window{hwnd: hwnd, b: &Backend{}}
	for _, dpi := range []int{96, 240} {
		x, y := w.trackSize(540, 600, dpi)
		wantX, wantY := w.outerSize(toPx(540, dpi), toPx(600, dpi), dpi)
		if x != wantX || y != wantY || x <= toPx(540, dpi) || y <= toPx(600, dpi) {
			t.Errorf("at %d dpi, a framed window's track size = %dx%d, want %dx%d, the page and its frame", dpi, x, y, wantX, wantY)
		}
	}
	w.frameless = true
	if x, y := w.trackSize(540, 600, 240); x != toPx(540, 240) || y != toPx(600, 240) {
		t.Errorf("a window without a caption's track size = %dx%d, want %dx%d", x, y, toPx(540, 240), toPx(600, 240))
	}
}
