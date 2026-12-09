// Package ui renders the scenes: an animated Bubble Tea view and a plain
// transcript that contains no escape sequences at all.
package ui

import (
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Theme holds the colours used by the animated view.
type Theme struct {
	Title   lipgloss.Style
	Caption lipgloss.Style
	OK      lipgloss.Style
	Warn    lipgloss.Style
	Dim     lipgloss.Style
	File    lipgloss.Style
	Accent  lipgloss.Style
	Bar     lipgloss.Style

	// The colours of the artwork. The two strands of the helix get a
	// colour each, so the twist is readable, and the packets get their
	// own.
	StrandA lipgloss.Style
	StrandB lipgloss.Style
	Packet  lipgloss.Style

	// The colours of the bases, one for each nucleotide: adenine green,
	// cytosine blue, guanine amber and thymine red.
	BaseA lipgloss.Style
	BaseC lipgloss.Style
	BaseG lipgloss.Style
	BaseT lipgloss.Style
}

// NewTheme builds the theme. When colour is off, every style is plain.
func NewTheme(color bool) Theme {
	if !color {
		plain := lipgloss.NewStyle()
		return Theme{
			Title: plain, Caption: plain, OK: plain, Warn: plain, Dim: plain,
			File: plain, Accent: plain, Bar: plain,
			StrandA: plain, StrandB: plain, Packet: plain,
			BaseA: plain, BaseC: plain, BaseG: plain, BaseT: plain,
		}
	}
	return Theme{
		Title:   lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7dd3fc")),
		Caption: lipgloss.NewStyle().Italic(true).Foreground(lipgloss.Color("#94a3b8")),
		OK:      lipgloss.NewStyle().Foreground(lipgloss.Color("#4ade80")),
		Warn:    lipgloss.NewStyle().Foreground(lipgloss.Color("#fbbf24")),
		Dim:     lipgloss.NewStyle().Foreground(lipgloss.Color("#64748b")),
		File:    lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#e2e8f0")),
		Accent:  lipgloss.NewStyle().Foreground(lipgloss.Color("#c084fc")),
		Bar:     lipgloss.NewStyle().Foreground(lipgloss.Color("#38bdf8")),

		StrandA: lipgloss.NewStyle().Foreground(lipgloss.Color("#38bdf8")),
		StrandB: lipgloss.NewStyle().Foreground(lipgloss.Color("#f472b6")),
		Packet:  lipgloss.NewStyle().Foreground(lipgloss.Color("#fbbf24")),

		BaseA: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#4ade80")),
		BaseC: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#60a5fa")),
		BaseG: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#fbbf24")),
		BaseT: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#fb7185")),
	}
}

// ColorEnabled decides whether colour may be used. The --no-color flag, the
// NO_COLOR environment variable and a non terminal output all turn colour off.
func ColorEnabled(noColorFlag bool) bool {
	if noColorFlag {
		return false
	}
	if _, set := os.LookupEnv("NO_COLOR"); set {
		return false
	}
	return IsTerminal(os.Stdout)
}

// Strip removes every escape sequence from a string.
func Strip(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			j := i + 1
			if j < len(s) && s[j] == '[' {
				j++
				for j < len(s) && !isTerminator(s[j]) {
					j++
				}
				if j < len(s) {
					j++
				}
				i = j
				continue
			}
			if j < len(s) && s[j] == ']' {
				for j < len(s) && s[j] != 0x07 {
					j++
				}
				if j < len(s) {
					j++
				}
				i = j
				continue
			}
			i++
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func isTerminator(c byte) bool {
	return c >= 0x40 && c <= 0x7e
}
