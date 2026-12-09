package live

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"s3show/internal/ui"
)

// The animated panel is the part of the show that plays on stage with real
// rclone output, so it has to be right in two ways at once: it must be
// coloured when the colour is on, and it must fit the terminal in CELLS.
//
// The plain transcript is the opposite: it must carry no escape sequence and
// no non-ASCII byte, because it is pasted into the slides.

// renderPanel draws a live panel and returns the lines.
//
// The size is given, so the test can check the panel against a known
// terminal.
func renderPanel(style ui.Style, title string, lines []string, width, height int) []string {
	m := liveModel{
		style:   style,
		title:   "S3SHOW  live",
		caption: "streaming prod:reports/2026",
		panel:   title,
		state:   &liveState{},
		width:   width,
		height:  height,
		ready:   true,
	}
	return strings.Split(m.View(), "\n")
}

// TestAnimatedPanelIsColouredWhenColourIsOn checks that the animated panel
// really carries colour.
//
// The panel is the animated view, so it is drawn with the colours of the
// theme. Without them the live copy would look flat on the projector.
//
// lipgloss only writes an escape sequence when the colour profile says so,
// and the profile of a test is the plain one. The profile is forced here, so
// the test asks the question "does the theme carry colour when colour is
// on". The app never forces it: --no-color and NO_COLOR decide, and the
// terminal's own profile is never consulted for that decision.
func TestAnimatedPanelIsColouredWhenColourIsOn(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(old)

	style := panelStyle(true, true)
	lines := renderPanel(style, "transfer", []string{"Transferred: 1.234 GiB / 2.000 GiB"}, 100, 24)
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "\x1b[") {
		t.Errorf("the coloured panel has no escape sequence:\n%s", joined)
	}
}

// TestAnimatedPanelHasNoEscapeWhenColourIsOff checks that the panel carries
// no escape sequence when the colour is off.
//
// The --no-color flag and the NO_COLOR environment variable both reach the
// theme, so a panel drawn without colour must be plain text.
func TestAnimatedPanelHasNoEscapeWhenColourIsOff(t *testing.T) {
	style := panelStyle(false, true)
	lines := renderPanel(style, "transfer", []string{"Transferred: 1.234 GiB / 2.000 GiB"}, 100, 24)
	joined := strings.Join(lines, "\n")
	if strings.Contains(joined, "\x1b[") {
		t.Errorf("the uncoloured panel has an escape sequence:\n%q", joined)
	}
}

// TestAnimatedPanelFitsTheTerminalInCells checks that no line of the
// animated panel is wider than the terminal.
//
// The width is counted in CELLS and not in bytes: the Unicode glyphs of the
// show are more than one byte each, and a line that fits in bytes can be
// twice as wide on the screen.
func TestAnimatedPanelFitsTheTerminalInCells(t *testing.T) {
	sizes := []struct {
		width  int
		height int
	}{
		{80, 24},
		{120, 40},
	}
	contents := [][]string{
		{"Transferred:   	  1.234 GiB / 2.000 GiB, 61%, 12.5 MiB/s, ETA 12s"},
		{"a line that is much shorter than the panel"},
		{"a line that is exactly as long as the inner width of the panel and then some more text"},
	}

	for _, unicode := range []bool{false, true} {
		for _, size := range sizes {
			for _, content := range contents {
				style := panelStyle(false, unicode)
				lines := renderPanel(style, "transfer", content, size.width, size.height)
				for i, line := range lines {
					if got := lipgloss.Width(line); got > size.width {
						t.Errorf("unicode=%v %dx%d: line %d is %d cells wide, want at most %d: %q",
							unicode, size.width, size.height, i, got, size.width, line)
					}
				}
			}
		}
	}
}

// TestPanelFrameIsTheSameWidthOnEveryLine checks that the frame of a panel
// lines up.
//
// A frame whose top border is wider than its sides is immediately visible on
// the projector, so every line of the panel has to be exactly as wide.
func TestPanelFrameIsTheSameWidthOnEveryLine(t *testing.T) {
	for _, unicode := range []bool{false, true} {
		for _, width := range []int{20, 40, 80, 100} {
			style := panelStyle(false, unicode)
			lines := panelFrame(style, "transfer", []string{"short", "a longer line of content"}, width)
			if len(lines) != 4 {
				t.Fatalf("unicode=%v width=%d: the panel has %d lines, want 4", unicode, width, len(lines))
			}
			want := lipgloss.Width(lines[0])
			for i, line := range lines {
				if got := lipgloss.Width(line); got != want {
					t.Errorf("unicode=%v width=%d: line %d is %d cells wide, want %d: %q",
						unicode, width, i, got, want, line)
				}
			}
			if want != width {
				t.Errorf("unicode=%v width=%d: the panel is %d cells wide, want %d", unicode, width, want, width)
			}
		}
	}
}

// TestPanelFrameClosesWhenItIsNarrow checks that a panel that is too narrow
// for its own corners still closes.
//
// The corners must never overlap or vanish, and the frame must stay the
// same width on every line.
func TestPanelFrameClosesWhenItIsNarrow(t *testing.T) {
	for _, unicode := range []bool{false, true} {
		for _, width := range []int{1, 2, 3, 4, 5, 8} {
			style := panelStyle(false, unicode)
			lines := panelFrame(style, "transfer", []string{"content"}, width)
			want := lipgloss.Width(lines[0])
			for i, line := range lines {
				if got := lipgloss.Width(line); got != want {
					t.Errorf("unicode=%v width=%d: line %d is %d cells wide, want %d: %q",
						unicode, width, i, got, want, line)
				}
			}
			if want < 4 {
				t.Errorf("unicode=%v width=%d: the frame is %d cells wide, want at least 4", unicode, width, want)
			}
		}
	}
}

// TestPanelTitleDoesNotBreakTheBorder checks that the title sits in the top
// border and that the border keeps its dashes on both sides.
func TestPanelTitleDoesNotBreakTheBorder(t *testing.T) {
	for _, unicode := range []bool{false, true} {
		style := panelStyle(false, unicode)
		top := panelTopBorder(style, "transfer", 40, 60)
		if !strings.Contains(top, "transfer") {
			t.Errorf("unicode=%v: the top border has no title: %q", unicode, top)
		}
		if lipgloss.Width(top) != 60 {
			t.Errorf("unicode=%v: the top border is %d cells wide, want 60: %q", unicode, lipgloss.Width(top), top)
		}
		// The title is surrounded by a dash run on both sides. The title
		// itself is padded with spaces, so the character right next to it
		// is a space; the border still has its dashes on both sides.
		before, after, found := strings.Cut(top, "transfer")
		if !found {
			t.Fatalf("unicode=%v: no title in %q", unicode, top)
		}
		if !strings.Contains(before, string(style.Glyphs.BoxHorizontal)) {
			t.Errorf("unicode=%v: no dash before the title: %q", unicode, top)
		}
		// After the title comes the space that pads it, and then the
		// dashes of the rest of the border.
		rest := strings.TrimLeft(after, " ")
		if !strings.HasPrefix(rest, string(style.Glyphs.BoxHorizontal)) {
			t.Errorf("unicode=%v: no dash after the title: %q", unicode, top)
		}
	}
}

// TestPanelBarUsesTheGlyphsOfTheStyle checks that the bar is drawn with the
// characters of the style and that it is as wide as it was asked to be.
func TestPanelBarUsesTheGlyphsOfTheStyle(t *testing.T) {
	for _, unicode := range []bool{false, true} {
		style := panelStyle(false, unicode)
		bar := panelBar(style, 0.5, 20)
		if lipgloss.Width(bar) != 20 {
			t.Errorf("unicode=%v: the bar is %d cells wide, want 20: %q", unicode, lipgloss.Width(bar), bar)
		}
		filled := strings.Count(bar, string(style.Glyphs.BarFill))
		empty := strings.Count(bar, string(style.Glyphs.BarEmpty))
		if filled != 10 || empty != 10 {
			t.Errorf("unicode=%v: the bar has %d filled and %d empty cells, want 10 and 10: %q",
				unicode, filled, empty, bar)
		}
	}
}

// TestPlainLivePathIsAsciiAndEscapeFree checks that the plain live path
// carries no escape sequence and no non-ASCII byte.
//
// The plain transcript is pasted into the slides, so it has to survive
// whatever the machine that shows it can do.
func TestPlainLivePathIsAsciiAndEscapeFree(t *testing.T) {
	withFakeRclone(t)
	commands := []func(w *bytes.Buffer) error{
		func(w *bytes.Buffer) error { return ListRemotes(w) },
		func(w *bytes.Buffer) error { return Cat(w, Options{Remote: "prod"}) },
		func(w *bytes.Buffer) error { return Tree(w, Options{Remote: "prod"}) },
		func(w *bytes.Buffer) error { return CopyTo(w, Options{Remote: "prod", Src: "/etc/hosts"}) },
	}
	for _, run := range commands {
		var out bytes.Buffer
		if err := run(&out); err != nil {
			t.Fatalf("a command failed: %v", err)
		}
		if bytes.ContainsRune(out.Bytes(), 0x1b) {
			t.Errorf("the transcript has an escape byte: %q", out.String())
		}
		for i, r := range out.String() {
			if r > utf8.RuneSelf {
				t.Errorf("the transcript has a non-ASCII rune %q at %d: %q", r, i, out.String())
			}
		}
	}
}
