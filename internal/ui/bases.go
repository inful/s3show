package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// The bases of DNA, in the colours a sequencer draws them: adenine green,
// cytosine blue, guanine amber and thymine red.
//
// A pair is then a green base over a red one, and the eye reads the pairing
// off the colours instead of off the letters.
const (
	baseA = 'A'
	baseC = 'C'
	baseG = 'G'
	baseT = 'T'
)

// baseClass returns the kind of a character for the colouring: the base it
// names, or nothing for the characters that are not bases.
func baseClass(c byte) byte {
	switch c {
	case baseA, baseC, baseG, baseT:
		return c
	}
	return 0
}

// baseStyle returns the style of a base.
//
// A character that is not a base gets the dim style: it is the frame of the
// strand, not the strand itself.
func baseStyle(c byte, theme Theme) lipgloss.Style {
	switch baseClass(c) {
	case baseA:
		return theme.BaseA
	case baseC:
		return theme.BaseC
	case baseG:
		return theme.BaseG
	case baseT:
		return theme.BaseT
	}
	return theme.Dim
}

// colourBases paints the bases of a string and dims the rest of it.
//
// The bases of one kind share a single escape sequence, so a strand does not
// become a string of escape sequences.
func colourBases(s string, theme Theme) string {
	var b strings.Builder
	b.Grow(len(s) + 16)
	i := 0
	for i < len(s) {
		j := i + 1
		for j < len(s) && baseClass(s[j]) == baseClass(s[i]) {
			j++
		}
		b.WriteString(baseStyle(s[i], theme).Render(s[i:j]))
		i = j
	}
	return b.String()
}

// isBases reports whether a line holds nothing but bases, which is what a
// sequence line of the pipeline output looks like.
func isBases(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if baseClass(s[i]) == 0 {
			return false
		}
	}
	return true
}
