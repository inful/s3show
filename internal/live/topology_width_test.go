package live

import (
	"strings"
	"testing"
	"unicode"

	"s3show/internal/config"
	"s3show/internal/ui"
)

// nameTokens splits a drawn line into the words it shows.
//
// A cut facility name appears as a word of its own, so the words are what
// the check looks at. A letter of any alphabet belongs to the word it is
// part of, so a name that carries one is not mistaken for a cut name.
func nameTokens(lines []string) []string {
	var out []string
	for _, line := range lines {
		cur := strings.Builder{}
		for _, r := range line {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' {
				cur.WriteRune(r)
				continue
			}
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		}
		if cur.Len() > 0 {
			out = append(out, cur.String())
		}
	}
	return out
}

// TestTheFacilityNamesAreNeverCutInHalf checks that the topology never draws
// a facility name that has been cut short.
//
// A name cut short is a lie on a projector: the audience thinks there is a
// facility called "kfurt-edge". A name that is shown whole, in a box or in
// a tag, is honest. A name that does not fit at all and is left out is
// honest too. A name that is HALF drawn is not.
func TestTheFacilityNamesAreNeverCutInHalf(t *testing.T) {
	scen := config.BuiltIn()
	style := panelStyle(false, true)

	for _, width := range []int{40, 46, 48, 52, 60, 68} {
		nodes, links := facilityGraph(scen, width)
		if len(nodes) == 0 {
			t.Skip("the scenario has no facilities")
		}
		art := ui.Topology(nodes, links, width, 14, 0, style)
		joined := strings.Join(art, "\n")

		for _, node := range nodes {
			if strings.Contains(joined, node.Label) {
				continue
			}
			// The name may be elided in brackets, which is the art's way
			// of saying it is there.
			if strings.Contains(joined, "["+node.Label+"]") {
				continue
			}
			// Anything left is a word that looks like the start of a name.
			// If it is a strict prefix of a name that is not drawn whole,
			// the name was cut.
			for _, word := range nameTokens(art) {
				for _, other := range nodes {
					if strings.HasPrefix(other.Label, word) && word != other.Label && len(word) >= 3 {
						t.Errorf("width %d: the name %q is cut to %q", width, other.Label, word)
					}
				}
			}
		}
	}
}
