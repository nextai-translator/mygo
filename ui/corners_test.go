package ui

import (
	"bytes"
	"runtime"
	"testing"
)

// TestSetContinuousCorners draws circular corners, as a browser draws
// border-radius, once the app turns continuous ones off, and Apple's
// again on macOS once it turns them back on.
func TestSetContinuousCorners(t *testing.T) {
	defer SetContinuousCorners(true)
	white, red := RGB(255, 255, 255), RGB(255, 0, 0)
	draw := func() []byte {
		return coreRender(func(c *context) {
			coreColumn(c).Background(white).Padding(10).Children(func() {
				coreBox(c).Size(60, 60).Radius(20).Background(red)
			})
		}, 80, 80, 1).Pix
	}
	SetContinuousCorners(false)
	if continuousCorners {
		t.Fatal("corners are continuous after SetContinuousCorners(false)")
	}
	circular := draw()
	img := coreRender(func(c *context) {
		coreColumn(c).Background(white).Padding(10).Children(func() {
			coreBox(c).Size(60, 60).Radius(20).Background(red)
		})
	}, 80, 80, 1)
	// The arc's center is at 30, 30, 20 away: the pixel at 13, 13 is 23
	// away along the diagonal, the one at 18, 18 is 18.
	nearPixel(t, img, 13, 13, [3]int{255, 255, 255})
	nearPixel(t, img, 18, 18, [3]int{255, 0, 0})
	SetContinuousCorners(true)
	if continuous := !bytes.Equal(draw(), circular); continuous != (runtime.GOOS == "darwin") {
		t.Errorf("corners differ from circular ones: %v, want %v", continuous, runtime.GOOS == "darwin")
	}
}
