package ui

// Glyphs is the set of characters the artwork is drawn with.
//
// Every glyph is exactly one cell wide, so one glyph fills one cell of the
// drawing grid.
type Glyphs struct {
	BoxTopLeft, BoxTopRight, BoxBottomLeft, BoxBottomRight rune
	BoxHorizontal, BoxVertical                             rune
	LinkHorizontal, LinkVertical                           rune
	LinkUp, LinkDown, Cross                                rune
	Packet                                                 rune
	BarFill, BarEmpty                                      rune
	Ramp                                                   []rune // low to high
	Dot                                                    rune
}

// asciiGlyphs is the glyph set of the plain transcript.
//
// These are the bytes the artwork has always used. The plain transcript is
// compared byte for byte, so they must not change.
func asciiGlyphs() Glyphs {
	return Glyphs{
		BoxTopLeft:     '+',
		BoxTopRight:    '+',
		BoxBottomLeft:  '+',
		BoxBottomRight: '+',
		BoxHorizontal:  '-',
		BoxVertical:    '|',
		LinkHorizontal: '-',
		LinkVertical:   '|',
		LinkUp:         '/',
		LinkDown:       '\\',
		Cross:          '+',
		Packet:         '*',
		BarFill:        '#',
		BarEmpty:       '.',
		Ramp:           []rune(".:-=+*#%@"),
		Dot:            '.',
	}
}

// unicodeGlyphs is the glyph set with the rounded box corners and the
// block characters.
func unicodeGlyphs() Glyphs {
	return Glyphs{
		BoxTopLeft:     '╭',
		BoxTopRight:    '╮',
		BoxBottomLeft:  '╰',
		BoxBottomRight: '╯',
		BoxHorizontal:  '─',
		BoxVertical:    '│',
		LinkHorizontal: '─',
		LinkVertical:   '│',
		LinkUp:         '╱',
		LinkDown:       '╲',
		Cross:          '┼',
		Packet:         '●',
		BarFill:        '█',
		BarEmpty:       '░',
		Ramp:           []rune("▁▂▃▄▅▆▇█"),
		Dot:            '·',
	}
}

// IsArtworkRune reports whether the rune is one of the characters the
// artwork is drawn with.
//
// The plain transcript is a document that is pasted into other documents, so
// it must not carry the glyphs of the show: they need a font the reader may
// not have. Letters are allowed, because the names of the facilities come
// from the scenario and a name may carry a letter that is not ASCII.
func IsArtworkRune(r rune) bool {
	switch {
	case r >= 0x2500 && r <= 0x257F: // box drawing
		return true
	case r >= 0x2580 && r <= 0x259F: // block elements
		return true
	case r >= 0x25A0 && r <= 0x25FF: // geometric shapes
		return true
	case r == 0x00B7: // middle dot
		return true
	}
	return false
}

// Style is how the artwork is drawn: the glyphs and the colours.
type Style struct {
	Glyphs Glyphs
	Theme  Theme

	// Plain marks the static transcript. The transcript is a document: a
	// fixed, readable picture that is compared byte for byte, so it keeps
	// the arrangement it has always had. The animated view is free to
	// arrange itself to fit the terminal.
	Plain bool
}

// NewStyle builds the style. The colour turns the colours on, the unicode
// picks the Unicode glyph set. A style without unicode gives the plain
// ASCII set.
//
// A style without colour draws every run in the plain text, so it never
// writes an escape sequence.
func NewStyle(color bool, unicode bool) Style {
	g := asciiGlyphs()
	if unicode {
		g = unicodeGlyphs()
	}
	return Style{Glyphs: g, Theme: NewTheme(color)}
}

// NewPlainStyle builds the style of the static transcript: the ASCII glyph
// set, no colour and the arrangement the transcript has always had.
//
// The transcript is a document that is compared byte for byte, so it is not
// rearranged to fit a terminal.
func NewPlainStyle() Style {
	return Style{Glyphs: asciiGlyphs(), Theme: NewTheme(false), Plain: true}
}

// strandGlyph is the character a strand of the helix is drawn with.
//
// The ASCII set draws it with the letter "o", the way the artwork has
// always been drawn: the plain transcript is compared byte for byte, so
// that byte must not change. The Unicode set draws it with a middot.
func (s Style) strandGlyph() rune {
	if s.Glyphs.BoxTopLeft == '+' {
		return 'o'
	}
	return s.Glyphs.Dot
}
