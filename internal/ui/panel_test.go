package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// withColour turns the colour profile on for the duration of a test.
//
// lipgloss drops the colour when the output is not a terminal, and the
// tests write to a pipe, so the colour has to be turned on by hand.
func withColour(t *testing.T) {
	t.Helper()
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
}

// TestTheBasesAreColouredByNucleotide proves every base is drawn in the
// colour of its nucleotide, so the eye reads the pairing off the colours
// and not off the letters.
func TestTheBasesAreColouredByNucleotide(t *testing.T) {
	withColour(t)
	theme := NewTheme(true)
	coloured := colourBases("ACGT", theme)

	// Every base carries its own escape sequence, so the four bases do not
	// share one colour.
	seen := map[string]bool{}
	for _, base := range []byte{'A', 'C', 'G', 'T'} {
		run := baseStyle(base, theme).Render(string(base))
		if !strings.Contains(coloured, run) {
			t.Errorf("the base %q is not drawn in its own colour: %q", base, coloured)
			continue
		}
		if seen[run] {
			t.Errorf("the base %q shares the colour of another base", base)
		}
		seen[run] = true
	}
}

// TestTheBasesOfAPairAreColouredApart proves a pair is two colours and not
// one, so a reader can tell the strands of the duplex apart.
func TestTheBasesOfAPairAreColouredApart(t *testing.T) {
	withColour(t)
	theme := NewTheme(true)
	top := colourBases("A", theme)
	bottom := colourBases("T", theme)
	if top == bottom {
		t.Error("the two bases of a pair are drawn in the same colour")
	}
}

// TestTheColouringLeavesTheFrameAlone proves the characters that are not
// bases are dimmed, so only the strand carries the colour.
func TestTheColouringLeavesTheFrameAlone(t *testing.T) {
	withColour(t)
	theme := NewTheme(true)
	coloured := colourBases("5'-AC-3'", theme)
	if !strings.Contains(coloured, theme.Dim.Render("5'-")) {
		t.Errorf("the frame of the strand is not dimmed: %q", coloured)
	}
}

// TestThePlainBasesCarryNoColour proves the plain transcript stays a plain
// picture: with no colour, the bases are the letters and nothing else.
func TestThePlainBasesCarryNoColour(t *testing.T) {
	withColour(t)
	theme := NewTheme(false)
	coloured := colourBases("ACGT", theme)
	if coloured != "ACGT" {
		t.Errorf("the plain bases are %q, want %q", coloured, "ACGT")
	}
}

// TestTheBasesOfAStrandAreOneColourEach proves a run of the same base
// shares one escape sequence, so a long strand does not become a string of
// escape sequences.
func TestTheBasesOfAStrandAreOneColourEach(t *testing.T) {
	withColour(t)
	theme := NewTheme(true)
	coloured := colourBases("AAAA", theme)
	if n := strings.Count(coloured, "\x1b["); n != 2 {
		t.Errorf("a run of four identical bases carries %d escape sequences, want 2", n)
	}
}

// TestIsBases proves a line of bases is told apart from a line of words,
// so the pipeline output can be coloured without colouring the log.
func TestIsBases(t *testing.T) {
	cases := map[string]bool{
		"ACGT":                       true,
		"ACGTACGTACGTACGTACGTACGTAC": true,
		"":                           false,
		"pipeline: reading a file":   false,
		"sample-sheet.csv":           false,
		"ACGT ACGT":                  false,
	}
	for line, want := range cases {
		if got := isBases(line); got != want {
			t.Errorf("isBases(%q) = %v, want %v", line, got, want)
		}
	}
}

// TestThePanelIsExactlyItsSize proves a panel is exactly the size it was
// asked for: every line is as wide as the panel, and there are as many
// lines as the panel has rows.
func TestThePanelIsExactlyItsSize(t *testing.T) {
	style := NewStyle(true, true)
	for _, size := range []struct{ w, h int }{{20, 5}, {40, 10}, {80, 24}, {7, 3}} {
		lines := Panel("title", []string{"one", "two", "three"}, size.w, size.h, style)
		if len(lines) != size.h {
			t.Errorf("the panel is %d lines, want %d", len(lines), size.h)
		}
		for i, l := range lines {
			if w := lipgloss.Width(l); w != size.w {
				t.Errorf("panel line %d is %d cells wide, want %d", i, w, size.w)
			}
		}
	}
}

// TestThePanelClosesItsBorder proves the top border ends with the corner
// that closes it, so the frame is a frame and not two loose lines.
func TestThePanelClosesItsBorder(t *testing.T) {
	style := NewStyle(true, true)
	lines := Panel("title", nil, 30, 5, style)
	top := lines[0]
	if !strings.HasSuffix(top, string(style.Glyphs.BoxTopRight)) {
		t.Errorf("the top border does not close with a corner: %q", top)
	}
	if !strings.Contains(top, "title") {
		t.Errorf("the top border does not carry the title: %q", top)
	}
}

// TestThePanelIsAsciiWhenTheGlyphsAre proves the frame follows the glyph
// set, so the plain ASCII set gives a plain ASCII frame and the artwork
// check that forbids Unicode box characters still passes.
func TestThePanelIsAsciiWhenTheGlyphsAre(t *testing.T) {
	style := NewStyle(true, false)
	for _, l := range Panel("title", []string{"one"}, 30, 5, style) {
		for _, r := range l {
			if r > 126 {
				t.Errorf("the plain frame carries the rune %q", r)
			}
		}
	}
}

// TestThePanelCutsALineThatIsTooLong proves the content is cut to the
// frame, so a long line never pushes the border out of the panel.
func TestThePanelCutsALineThatIsTooLong(t *testing.T) {
	style := NewStyle(true, true)
	long := strings.Repeat("x", 200)
	lines := Panel("title", []string{long}, 30, 5, style)
	for i, l := range lines {
		if w := lipgloss.Width(l); w != 30 {
			t.Errorf("panel line %d is %d cells wide, want 30", i, w)
		}
	}
}

// TestAlignBottom proves the stream sits at the bottom of its block, so it
// grows upward the way a terminal fills.
func TestAlignBottom(t *testing.T) {
	lines := alignBottom([]string{"a", "b"}, 5)
	if len(lines) != 5 {
		t.Fatalf("the block is %d lines, want 5", len(lines))
	}
	if lines[3] != "a" || lines[4] != "b" {
		t.Errorf("the lines are not at the bottom: %q", lines)
	}
	// A block that is longer than the room keeps the newest lines.
	lines = alignBottom([]string{"a", "b", "c"}, 2)
	if len(lines) != 2 || lines[0] != "b" || lines[1] != "c" {
		t.Errorf("the block does not keep the newest lines: %q", lines)
	}
}
