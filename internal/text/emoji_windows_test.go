//go:build windows && (amd64 || arm64)

package text

import (
	"slices"
	"testing"
)

// A character with emoji presentation asked for by U+FE0F draws in the
// system's color emoji font even where the text's font has a glyph of its
// own for it, as browsers draw it: ✍️ in Microsoft YaHei UI, whose ✍ is a
// monochrome outline, is Segoe UI Emoji's writing hand.
func TestDWriteEmojiPresentation(t *testing.T) {
	s := newSystem()
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.engine().(*dwrite)
	if !e.hasSystem("Segoe UI Emoji") {
		t.Skip("no Segoe UI Emoji")
	}
	// fontOf returns the family drawing the rune at i of text.
	fontOf := func(text string, style Style, i int) string {
		r := []rune(text)
		e.resetScratch()
		for _, line := range e.shapeText(r, style, nil, 0, false, false) {
			for _, run := range line.runs {
				if run.start <= i && i < run.end {
					return faceFamily(run.font.native)
				}
			}
		}
		return ""
	}
	for _, family := range []string{"", "Microsoft YaHei UI", "Segoe UI", "Segoe UI Symbol"} {
		style := Style{Family: family, Size: 13}
		for _, c := range []struct {
			text string
			at   int
		}{{"✍️", 0}, {"Translating ✍️", 12}, {"❤️ Buy me a coffee", 0}, {"⚠️", 0}, {"⏹️", 0}, {"1️⃣", 0}} {
			if got := fontOf(c.text, style, c.at); got != "Segoe UI Emoji" {
				t.Errorf("%q in %q draws %q in %q, not Segoe UI Emoji", c.text, family, string([]rune(c.text)[c.at]), got)
			}
		}
		// Text presentation, asked for or the character's own, keeps the
		// font's glyph, and the text around an emoji its font.
		if family != "" {
			for _, c := range []struct {
				text string
				at   int
			}{{"✍︎", 0}, {"Translating ✍️", 0}, {"❤️ Buy", 3}} {
				if got := fontOf(c.text, style, c.at); got == "Segoe UI Emoji" {
					t.Errorf("%q in %q draws %q in Segoe UI Emoji", c.text, family, string([]rune(c.text)[c.at]))
				}
			}
		}
	}
}

func TestEmojiPresentation(t *testing.T) {
	for _, c := range []struct {
		text string
		want [][2]int
	}{
		{"", nil},
		{"✍", nil},
		{"✍︎", nil},
		{"✍️", [][2]int{{0, 2}}},
		{"Translating ✍️", [][2]int{{12, 14}}},
		{"❤️ Buy ⚠️", [][2]int{{0, 2}, {7, 9}}},
		{"⚠️⏹️", [][2]int{{0, 4}}},
		{"1️⃣2", [][2]int{{0, 3}}},
		{"🏳️‍🌈!", [][2]int{{0, 4}}},
		{"️", nil},
	} {
		if got := emojiPresentation([]rune(c.text)); !slices.Equal(got, c.want) {
			t.Errorf("emojiPresentation(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}
