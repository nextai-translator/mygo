package markdown

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestListDiscs checks that Theme.ListDiscs draws a list's bullets as
// shapes in the text color, half an em before the items, in place of the
// muted bullet characters.
func TestListDiscs(t *testing.T) {
	const md = "- one\n- two\n"
	plain := ui.NewTester(func(c *ui.Context) { View(c, md, nil) }, 300, 100)
	if !plain.HasText("•") {
		t.Fatalf("no bullet character by default in %q", plain.Texts())
	}
	red := ui.RGB(255, 0, 0)
	o := &Options{Theme: &Theme{ListDiscs: true, Text: red, FontSize: 15, LineHeight: 1.6, ListIndent: 40.0 / 15}}
	tt := ui.NewTester(func(c *ui.Context) { View(c, md, o) }, 300, 100)
	if tt.HasText("•") {
		t.Errorf("a bullet character with ListDiscs in %q", tt.Texts())
	}
	img := tt.Image()
	b := img.Bounds()
	minX, maxX, minY, maxY := b.Max.X, b.Min.X, b.Max.Y, b.Min.Y
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Min.X+40; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if r>>8 > 200 && g>>8 < 80 && bl>>8 < 80 {
				minX, maxX, minY, maxY = min(minX, x), max(maxX, x), min(minY, y), max(maxY, y)
			}
		}
	}
	if minX > maxX {
		t.Fatal("no disc in the text color before the items")
	}
	// The first disc: 5 wide, its right edge 7.5 before the text at 40,
	// across the middle of a 24 high line.
	if minX < 26 || maxX > 34 {
		t.Errorf("discs span x %d..%d, want about 27.5..32.5", minX, maxX)
	}
	if minY < 8 || minY > 11 {
		t.Errorf("the first disc starts at y %d, want about 9.5", minY)
	}
}
