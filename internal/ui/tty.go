package ui

import (
	"os"

	"github.com/mattn/go-isatty"
)

// IsTerminal reports whether the file is a terminal.
func IsTerminal(f *os.File) bool {
	return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
}
