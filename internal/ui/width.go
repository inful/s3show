package ui

import (
	"github.com/charmbracelet/lipgloss"
)

// visibleWidth returns the width of a rendered line without the escape
// sequences. It is used to prove that the layout fits the terminal.
func visibleWidth(s string) int {
	return lipgloss.Width(s)
}
