package ui

import (
	"strings"

	"s3show/internal/scenes"
)

// Molecule renders a DNA molecule as a horizontal duplex.
//
// The strand runs along the top and the strand that pairs with it runs
// along the bottom, and the rungs between them are the base pairs. The
// two strands run in opposite directions, which is what a molecule is: A
// pairs with T and C pairs with G, so the bottom strand is the complement
// of the top one.
//
// Each file is one row of the molecule, so the bases of a file stay
// together and the row that a file made is the row it is seen in. A row
// that does not fit the width is broken into as many rows as it needs.
//
// The result is a multiple of three lines, each at most width cells wide.
func Molecule(files []scenes.DNAFile, width int) []string {
	if width <= 0 {
		return nil
	}
	// "5'-" and "-3'" around the bases, and the rungs sit under them.
	const overhang = 6
	perRow := width - overhang
	if perRow < 4 {
		perRow = 4
	}

	var out []string
	for _, f := range files {
		bases := f.Bases
		for len(bases) > 0 {
			row := bases
			if len(row) > perRow {
				row = row[:perRow]
			}
			bases = bases[len(row):]
			out = append(out,
				"5'-"+row+"-3'",
				"   "+strings.Repeat("|", len(row)),
				"3'-"+scenes.Complement(row)+"-5'",
			)
		}
	}
	return out
}
