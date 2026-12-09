package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Panel draws a titled frame around a block of lines.
//
// The frame is drawn with the glyphs of the style, so the plain ASCII set
// gives a square frame and the Unicode set a rounded one. The title sits
// in the top border.
//
// The result is exactly height lines, each of them exactly width cells
// wide. The content is clipped and padded to fit inside the frame, so a
// line that is too long is cut and a line that is too short is filled
// with spaces.
func Panel(title string, lines []string, width, height int, s Style) []string {
	if width < 4 || height < 3 {
		return nil
	}
	inner := width - 2
	out := make([]string, 0, height)

	// The top border carries the title. A title that does not fit is cut:
	// the border is closed either way, and a cut title still says what the
	// panel is.
	head := string(s.Glyphs.BoxTopLeft) + string(s.Glyphs.BoxHorizontal)
	labelled := ""
	if title != "" {
		labelled = " " + clipASCII(title, inner-4) + " "
	}
	// The border is the width of the panel: the head, the label, the
	// horizontals that fill the rest, and the corner that closes it.
	fill := width - lipgloss.Width(head) - lipgloss.Width(labelled) - 1
	if fill < 0 {
		fill = 0
	}
	out = append(out,
		s.Theme.Dim.Render(head)+
			s.Theme.Title.Render(labelled)+
			s.Theme.Dim.Render(strings.Repeat(string(s.Glyphs.BoxHorizontal), fill))+
			s.Theme.Dim.Render(string(s.Glyphs.BoxTopRight)))

	// The content, one line per row, with a border on each side.
	for i := 1; i < height-1; i++ {
		content := ""
		if i-1 < len(lines) {
			content = lines[i-1]
		}
		out = append(out,
			s.Theme.Dim.Render(string(s.Glyphs.BoxVertical))+
				padRight(clipASCII(content, inner), inner)+
				s.Theme.Dim.Render(string(s.Glyphs.BoxVertical)))
	}

	// The bottom border.
	out = append(out, s.Theme.Dim.Render(
		string(s.Glyphs.BoxBottomLeft)+
			strings.Repeat(string(s.Glyphs.BoxHorizontal), inner)+
			string(s.Glyphs.BoxBottomRight)))
	return out
}
