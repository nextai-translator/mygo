package ui

import "testing"

// With ThumbHover, a kept bar's thumb takes its Hover color only while the
// pointer is over the thumb, across the track's width, and its Active
// color, at its width, while dragged; a pointer moving onto the thumb or
// off it paints the window again.
func TestScrollbarThumbHover(t *testing.T) {
	thumb, hover, active := RGB(200, 10, 20), RGB(30, 200, 40), RGB(40, 50, 220)
	tt := coreNewTester(func(c *context) {
		sc := coreScroll(c).Size(100, 100).KeepScrollbars(true).ScrollbarStyle(ScrollbarStyle{
			TrackWidth: 20, ThumbWidth: 8, MinLength: 40, Thumb: thumb, Hover: hover, Active: active, ThumbHover: true,
		})
		sc.Children(func() { coreBox(c).Size(100, 1000) })
	}, 140, 140)
	defer tt.rt.close()
	pixel := func(x, y float32) Color {
		img := tt.Image()
		s := float32(img.Bounds().Dx()) / 140
		c := img.RGBAAt(int(x*s), int(y*s))
		return Color{R: c.R, G: c.G, B: c.B, A: c.A}
	}
	// The thumb is at x 86 to 94 of the track at x 80 to 100, y 2 to 42.
	tt.Move(50, 50)
	tt.Frame()
	if got := pixel(90, 20); got != thumb {
		t.Fatalf("the thumb with the pointer over the content is %v, want %v", got, thumb)
	}
	tt.Move(90, 70)
	if got := pixel(90, 20); got != thumb {
		t.Errorf("the thumb with the pointer over the track is %v, want %v", got, thumb)
	}
	// Beside the thumb, within the track: the pointer moving alone paints.
	tt.Move(82, 20)
	if got := pixel(90, 20); got != hover {
		t.Errorf("the thumb under the pointer is %v, want %v", got, hover)
	}
	tt.Move(90, 70)
	if got := pixel(90, 20); got != thumb {
		t.Errorf("the thumb the pointer left is %v, want %v", got, thumb)
	}
	tt.Move(90, 20)
	tt.Press(90, 20)
	tt.Frame()
	if got := pixel(90, 20); got != active {
		t.Errorf("the dragged thumb is %v, want %v", got, active)
	}
	if got := pixel(85, 20); got == active {
		t.Error("the dragged thumb grew wider")
	}
	tt.Release(90, 20)
	tt.Move(50, 50)
	if got := pixel(90, 20); got != thumb {
		t.Errorf("the thumb with the pointer back over the content is %v, want %v", got, thumb)
	}
}
