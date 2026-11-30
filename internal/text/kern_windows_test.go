//go:build windows && (amd64 || arm64)

package text

import (
	"math"
	"testing"
)

// Microsoft YaHei UI kerns its Latin by its kern table only, which
// DirectWrite does not read: "Tr" comes out kerned as browsers draw it,
// on top of letter spacing, and unkerned with kerning turned off.
func TestLegacyKernTable(t *testing.T) {
	s := newSystem()
	const family = "Microsoft YaHei UI"
	s.mu.Lock()
	has := s.engine().(*dwrite).hasSystem(family)
	s.mu.Unlock()
	if !has {
		t.Skip("no Microsoft YaHei UI")
	}
	width := func(text string, spacing float32, features string) float32 {
		return s.Layout(Params{Text: text, Style: Style{Family: family, Size: 16, LetterSpacing: spacing, Features: features}}).Width
	}
	apart := width("T", 0, "") + width("r", 0, "")
	// The table's T r pair is -192 of 2048 units.
	want := apart - 192*16/2048.
	if got := width("Tr", 0, ""); math.Abs(float64(got-want)) > .05 {
		t.Errorf("Tr is %v wide, want %v (%v apart)", got, want, apart)
	}
	if got := width("Tr", -.14, ""); math.Abs(float64(got-(want-2*.14))) > .05 {
		t.Errorf("Tr spaced -0.14 is %v wide, want %v", got, want-2*.14)
	}
	if got := width("Tr", 0, "kern=0"); math.Abs(float64(got-apart)) > .05 {
		t.Errorf("Tr with kern=0 is %v wide, want %v", got, apart)
	}
	// A span in another family keeps its own: Segoe UI's GPOS kerning.
	segoe := s.Layout(Params{Text: "Tr", Style: Style{Family: "Segoe UI", Size: 16}}).Width
	mixed := s.Layout(Params{Text: "TrTr", Style: Style{Family: family, Size: 16}, Spans: EncodeSpans([]Span{{End: 2, Family: "Segoe UI"}})}).Width
	if math.Abs(float64(mixed-(segoe+want))) > .05 {
		t.Errorf("Segoe UI's Tr then YaHei's is %v wide, want %v", mixed, segoe+want)
	}
}
