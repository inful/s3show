package live

import (
	"strings"

	"s3show/internal/ui"
)

// The live panels are drawn with the same glyphs and the same colours as
// the demo scenes.
//
// The glyph table lives in internal/ui, next to the artwork it belongs to,
// so there is exactly one truth about what the show looks like. This file
// only adapts that style to what a live panel needs: a rectangle drawn
// around real rclone output.
//
// The colours come from ui.Theme, so the --no-color flag and the NO_COLOR
// environment variable reach every panel. The global colour profile of the
// terminal is never consulted.
//
// The live panels are a different surface from the demo scenes: a panel
// frame is a rectangle drawn around real rclone output, not a box with a
// name in it. The same CHARACTERS are used, but the shape differs.

// panelStyle builds the style the live panels are drawn with.
//
// The Unicode set is used unless the caller asks for the ASCII one, so the
// panels look like the show by default and --ascii reaches them.
func panelStyle(color, unicode bool) ui.Style {
	return ui.NewStyle(color, unicode)
}

// panelFrame draws a box around the given lines.
//
// The box is width cells wide on the outside, so every line inside it is
// width-4 cells wide. The title is written into the top border. The result
// is exactly len(lines)+2 lines, each at most width cells wide.
//
// Everything is measured in cells and not in bytes, so a frame drawn with
// the Unicode glyphs still lines up.
func panelFrame(s ui.Style, title string, lines []string, width int) []string {
	if width < 8 {
		width = 8
	}
	inner := width - 4
	if inner < 1 {
		inner = 1
	}

	out := make([]string, 0, len(lines)+2)
	out = append(out, panelTopBorder(s, title, inner, width))
	for _, line := range lines {
		body := fit(line, inner)
		out = append(out, s.Theme.Dim.Render(string(s.Glyphs.BoxVertical))+" "+padRight(body, inner)+" "+s.Theme.Dim.Render(string(s.Glyphs.BoxVertical)))
	}
	out = append(out, s.Theme.Dim.Render(string(s.Glyphs.BoxBottomLeft)+strings.Repeat(string(s.Glyphs.BoxHorizontal), width-2)+string(s.Glyphs.BoxBottomRight)))
	return out
}

// panelTopBorder draws the top border of a panel, with the title in it.
//
// The border keeps its dashes on both sides of the title, and the whole
// line is exactly as wide as the panel.
func panelTopBorder(s ui.Style, title string, inner, width int) string {
	h := string(s.Glyphs.BoxHorizontal)
	left := string(s.Glyphs.BoxTopLeft) + h
	right := h + string(s.Glyphs.BoxTopRight)

	// The width is counted in cells, not in bytes: the Unicode corners are
	// three bytes each, and a border measured in bytes would come out far
	// too wide.
	fill := width - lipglossWidth(left) - lipglossWidth(right)
	if fill < 0 {
		fill = 0
	}

	text := ""
	if title != "" {
		text = " " + title + " "
		if lipglossWidth(text) > inner {
			text = clipCells(text, inner)
		}
	}
	dashes := fill - lipglossWidth(text)
	if dashes < 0 {
		dashes = 0
		text = clipCells(text, fill)
	}
	return s.Theme.Dim.Render(left + text + strings.Repeat(h, dashes) + right)
}

// panelBar draws a progress bar of the given width.
//
// The fill of the bar is the percentage rclone printed, so the bar shows
// the real progress of the transfer and nothing else.
func panelBar(s ui.Style, fraction float64, width int) string {
	if width <= 0 {
		return ""
	}
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	filled := int(fraction*float64(width) + 0.5)
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}
	return s.Theme.Bar.Render(strings.Repeat(string(s.Glyphs.BarFill), filled)) +
		s.Theme.Dim.Render(strings.Repeat(string(s.Glyphs.BarEmpty), width-filled))
}
