//go:build windows && (amd64 || arm64)

package windows

import (
	"runtime"
	"testing"
	"unsafe"
)

// TestCenterHiddenWindow centers a window before it first shows, as
// placeInitially does, by what DWM will show of it: its frame, not its
// rectangle with the invisible borders on its sides and bottom.
func TestCenterHiddenWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// In pixels, as the app's windows: DWM's bounds are not scaled for a
	// process that does not know the DPI.
	if has(procSetProcessDpiAwarenessContext) {
		procSetProcessDpiAwarenessContext.Call(dpiAwarenessContextPerMonitorAwareV2)
	}
	hwnd := createWindow(0, "STATIC", "", wsOverlappedWindow, 0, 0, 400, 300, 0)
	if hwnd == 0 {
		t.Fatal("cannot create a window")
	}
	defer procDestroyWindow.Call(hwnd)
	w := &window{hwnd: hwnd, b: &Backend{}}
	w.Center()
	var r, shown rect
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmwaExtendedFrameBounds, uintptr(unsafe.Pointer(&shown)), unsafe.Sizeof(shown)); hr != 0 {
		t.Skip("DWM gives no frame bounds")
	}
	if shown == r {
		t.Skip("no invisible borders")
	}
	work := monitorWorkArea(w.monitor())
	above, below := shown.Top-work.Top, work.Bottom-shown.Bottom
	left, right := shown.Left-work.Left, work.Right-shown.Right
	if d := above - below; d < -1 || d > 1 {
		t.Errorf("frame %+v in work area %+v: %d above, %d below", shown, work, above, below)
	}
	if d := left - right; d < -1 || d > 1 {
		t.Errorf("frame %+v in work area %+v: %d left, %d right", shown, work, left, right)
	}
}
