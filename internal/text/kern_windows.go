//go:build windows && (amd64 || arm64)

package text

import (
	"encoding/binary"
	"slices"
	"unsafe"
)

// Kerning from a font's legacy kern table. DirectWrite kerns text by the
// kern feature of a font's GPOS table only, while browsers (HarfBuzz),
// Core Text and Pango fall back to the kern table where GPOS has none.
// Fonts that have only the table, Microsoft YaHei UI's Latin among them,
// the system's UI font on a Chinese Windows, come out of DirectWrite as
// wide as unkerned: "Tr" at 16 DIPs 1.5 wider than a browser draws it.
// The table's pairs are laid out as each first character's trailing
// spacing, so lines break, carets go and glyphs draw where the kerning
// puts them. DirectWrite draws a run apart where the spacing changes; the
// runs are joined again, as they were one run unkerned.

var iidIDWriteFontFace1 = guid{0xa71efdb4, 0x9fdb, 0x4838, [8]byte{0xad, 0x90, 0xcf, 0xc3, 0xbe, 0x8c, 0x3d, 0xaf}}

const (
	// IDWriteFontFace
	faceTryGetFontTable  = 12
	faceReleaseFontTable = 13
	// IDWriteFontFace1
	face1GetKerningPairAdjustments = 25
	face1HasKerningPairs           = 26
)

// legacyKern is a face that DirectWrite leaves unkerned while its kern
// table has pairs: face1 its IDWriteFontFace1, em its design units per em.
type legacyKern struct {
	face1 uintptr
	em    float32
}

// openTypeTag is a table or feature tag in DWRITE_MAKE_OPENTYPE_TAG's
// byte order.
func openTypeTag(s string) uint32 {
	return uint32(s[0]) | uint32(s[1])<<8 | uint32(s[2])<<16 | uint32(s[3])<<24
}

// kernOf returns how a face kerns by its kern table, nil when DirectWrite
// kerns it already or it has no pairs.
func (e *dwrite) kernOf(key faceKey) *legacyKern {
	if k, ok := e.kerns[key]; ok {
		return k
	}
	var k *legacyKern
	if face := e.faceOf(key); face != 0 && e.hasTable(face, "kern") && !gposKerns(e.table(face, "GPOS")) {
		if f1 := queryInterface(face, &iidIDWriteFontFace1); f1 != 0 {
			if call(f1, face1HasKerningPairs)&0xffffffff != 0 {
				var m dwFontMetrics
				call(face, faceGetMetrics, uintptr(unsafe.Pointer(&m)))
				k = &legacyKern{face1: f1, em: float32(max(m.designUnitsPerEm, 1))}
			} else {
				release(f1)
			}
		}
	}
	e.kerns[key] = k
	return k
}

// faceOf returns the face of a family, weight and style, kept in e.faces.
func (e *dwrite) faceOf(key faceKey) uintptr {
	face, ok := e.faces[key]
	if !ok {
		face = e.matchFace(e.collection(key.custom), key.family, key.weight, key.italic)
		e.faces[key] = face
	}
	return face
}

// hasTable reports whether a face has an OpenType table.
func (e *dwrite) hasTable(face uintptr, tag string) bool {
	var data, ctx uintptr
	var size uint32
	var exists int32
	if failed(call(face, faceTryGetFontTable, uintptr(openTypeTag(tag)), uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&ctx)), uintptr(unsafe.Pointer(&exists)))) {
		return false
	}
	if exists != 0 {
		call(face, faceReleaseFontTable, ctx)
	}
	return exists != 0
}

// table returns a copy of a face's OpenType table, nil if it has none.
func (e *dwrite) table(face uintptr, tag string) []byte {
	var data, ctx uintptr
	var size uint32
	var exists int32
	if failed(call(face, faceTryGetFontTable, uintptr(openTypeTag(tag)), uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&ctx)), uintptr(unsafe.Pointer(&exists)))) || exists == 0 {
		return nil
	}
	defer call(face, faceReleaseFontTable, ctx)
	if data == 0 || size == 0 {
		return nil
	}
	return append([]byte(nil), unsafe.Slice((*byte)(ptr(data)), size)...)
}

// gposKerns reports whether a GPOS table has a kern feature, which
// DirectWrite applies.
func gposKerns(gpos []byte) bool {
	if len(gpos) < 10 {
		return false
	}
	list := int(binary.BigEndian.Uint16(gpos[6:]))
	if list == 0 || list+2 > len(gpos) {
		return false
	}
	n := int(binary.BigEndian.Uint16(gpos[list:]))
	for i := range n {
		at := list + 2 + 6*i
		if at+6 > len(gpos) {
			return false
		}
		if string(gpos[at:at+4]) == "kern" {
			return true
		}
	}
	return false
}

// kernsOff reports whether a feature list turns kerning off.
func kernsOff(list string) bool {
	for _, f := range features(list) {
		if f.tag == [4]byte{'k', 'e', 'r', 'n'} {
			return f.value == 0
		}
	}
	return false
}

// kern lays out the kern table's pairs of the runes of text, as typeset
// styled them, as the trailing spacing of each pair's first rune, on top
// of its letter spacing, and reports whether any pair was. units are the
// code unit of each rune.
func (e *dwrite) kern(layout uintptr, style Style, spans []Span, text []rune, units []uint32) (kerned bool) {
	e.kerned = e.kerned[:0]
	if len(text) < 2 {
		return false
	}
	// What each rune is drawn in, as typeset sets it: spans change the
	// family, weight, style, size, spacing and features of their runes.
	type runeStyle struct {
		key     faceKey
		size    float32
		spacing float32
		off     bool
	}
	family, custom := e.family(style.Family)
	base := runeStyle{faceKey{family, custom, style.weight(), style.Italic}, style.FontSize(), style.LetterSpacing, kernsOff(style.Features)}
	styleAt := func(si int) runeStyle {
		if si >= len(spans) {
			return base
		}
		sp := spans[si]
		s := base
		if sp.Family != "" {
			s.key.family, s.key.custom = e.family(sp.Family)
		}
		if sp.Weight > 0 {
			s.key.weight = min(sp.Weight, 999)
		}
		s.key.italic = s.key.italic || sp.Italic
		if sp.Size > 0 {
			s.size = sp.Size
		}
		if sp.LetterSpacing != 0 || sp.SpacingSet {
			s.spacing = sp.LetterSpacing
		}
		s.off = s.off || kernsOff(sp.Features)
		return s
	}
	// Runs of runes of one style, kerned within.
	si := 0
	for from := 0; from < len(text); {
		for si < len(spans) && spans[si].End <= from {
			si++
		}
		to := len(text)
		if si < len(spans) {
			to = max(from+1, min(spans[si].End, len(text)))
		}
		s := styleAt(si)
		if !s.off {
			if k := e.kernOf(s.key); k != nil {
				kerned = e.kernRun(layout, k, text[from:to], units[from:], s.size, s.spacing, from) || kerned
			}
		}
		from = to
	}
	return kerned
}

// kernRun kerns runes of one face, at a size and letter spacing, the code
// unit of each in units, and reports whether any pair was. at is the
// first rune's in the paragraph, kept in e.kerned with those kerned.
func (e *dwrite) kernRun(layout uintptr, k *legacyKern, text []rune, units []uint32, size, spacing float32, at int) (kerned bool) {
	if len(text) < 2 {
		return false
	}
	cps := make([]uint32, len(text))
	for i, r := range text {
		if r >= 0x20 {
			cps[i] = uint32(r)
		}
	}
	glyphs := make([]uint16, len(text))
	call(k.face1, faceGetGlyphIndices, uintptr(unsafe.Pointer(&cps[0])), uintptr(len(cps)), uintptr(unsafe.Pointer(&glyphs[0])))
	adjust := make([]int32, len(text))
	l1 := queryInterface(layout, &iidIDWriteTextLayout1)
	if l1 == 0 {
		return false
	}
	defer release(l1)
	// Pairs within each stretch of runes the face has glyphs for: those
	// it does not fall back to other faces, which kern on their own.
	for from := 0; from < len(text); {
		if glyphs[from] == 0 {
			from++
			continue
		}
		to := from + 1
		for to < len(text) && glyphs[to] != 0 {
			to++
		}
		if to-from > 1 {
			clear(adjust[from:to])
			call(k.face1, face1GetKerningPairAdjustments, uintptr(to-from), uintptr(unsafe.Pointer(&glyphs[from])), uintptr(unsafe.Pointer(&adjust[from])))
			for i := from; i < to-1; i++ {
				if adjust[i] == 0 {
					continue
				}
				trailing := spacing + float32(adjust[i])*size/k.em
				r := uintptr(units[i]) | uintptr(units[i+1]-units[i])<<32
				method[func(this uintptr, leading, trailing, minAdvance float32, r uintptr) uintptr](l1, layout1SetCharacterSpacing)(l1, 0, trailing, 0, r)
				e.kerned = append(e.kerned, at+i)
				kerned = true
			}
		}
		from = to
	}
	return kerned
}

// joinKernedRuns joins the left-to-right runs of each line that follow on
// in one font where DirectWrite drew them apart at a rune kerned, the runes
// e.kerned.
func (e *dwrite) joinKernedRuns(lines []shapedLine) {
	kernedAt := func(i int) bool {
		_, ok := slices.BinarySearch(e.kerned, i)
		return ok
	}
	for li := range lines {
		runs := lines[li].runs
		if len(runs) < 2 {
			continue
		}
		out := runs[:1]
		for _, r := range runs[1:] {
			last := &out[len(out)-1]
			if r.font == last.font && r.start == last.end && (kernedAt(r.start) || kernedAt(r.start-1)) &&
				!runsRTL(*last) && !runsRTL(r) && len(r.glyphs) > 0 && len(last.glyphs) > 0 {
				glyphs := e.glyphRoom(len(last.glyphs) + len(r.glyphs))
				copy(glyphs, last.glyphs)
				copy(glyphs[len(last.glyphs):], r.glyphs)
				last.glyphs, last.end = glyphs, r.end
				continue
			}
			out = append(out, r)
		}
		lines[li].runs = out
	}
}

// runsRTL reports whether a run goes right to left.
func runsRTL(r shapedRun) bool { return len(r.glyphs) > 0 && r.glyphs[0].RTL }
