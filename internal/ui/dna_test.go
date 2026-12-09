package ui

import (
	"strings"
	"testing"

	"s3show/internal/config"
	"s3show/internal/scenes"
)

// TestTheMoleculePairsEveryBase proves the drawn molecule is a molecule:
// every base is drawn over the base it pairs with.
//
// A pairs with T and C pairs with G. The rungs between the strands are
// the base pairs, so a base that is drawn over the wrong one is a picture
// of something that is not DNA.
func TestTheMoleculePairsEveryBase(t *testing.T) {
	scen := config.BuiltIn()
	lines := Molecule(scenes.DNAFiles(scen), 76)
	if len(lines) == 0 {
		t.Fatal("the molecule is empty")
	}
	if len(lines)%3 != 0 {
		t.Fatalf("the molecule is %d lines, which is not a whole number of rows", len(lines))
	}

	var top string
	for i := 0; i < len(lines); i += 3 {
		top = strings.TrimSuffix(strings.TrimPrefix(lines[i], "5'-"), "-3'")
		bottom := strings.TrimSuffix(strings.TrimPrefix(lines[i+2], "3'-"), "-5'")
		rungs := strings.TrimSpace(lines[i+1])
		if len(top) != len(bottom) {
			t.Errorf("row %d: the strand has %d bases and the partner has %d", i/3, len(top), len(bottom))
			continue
		}
		if len(rungs) != len(top) {
			t.Errorf("row %d: %d rungs for %d bases", i/3, len(rungs), len(top))
			continue
		}
		for j := 0; j < len(top); j++ {
			pair := string(top[j]) + string(bottom[j])
			if pair != "AT" && pair != "TA" && pair != "CG" && pair != "GC" {
				t.Errorf("row %d: the base pair %q is not a pair", i/3, pair)
			}
		}
	}
}

// TestTheMoleculeShowsEveryBase proves the molecule holds every base the
// pipeline decoded, so the picture and the output are the same numbers.
func TestTheMoleculeShowsEveryBase(t *testing.T) {
	scen := config.BuiltIn()
	files := scenes.DNAFiles(scen)
	lines := Molecule(files, 76)

	drawn := 0
	for i := 0; i < len(lines); i += 3 {
		drawn += len(strings.TrimSuffix(strings.TrimPrefix(lines[i], "5'-"), "-3'"))
	}
	want := 0
	for _, f := range files {
		want += len(f.Bases)
	}
	if drawn != want {
		t.Errorf("the molecule draws %d bases, want %d", drawn, want)
	}
}

// TestTheMoleculeFitsTheWidth proves no row of the molecule is wider than
// the space it was given.
func TestTheMoleculeFitsTheWidth(t *testing.T) {
	scen := config.BuiltIn()
	files := scenes.DNAFiles(scen)
	for _, width := range []int{20, 30, 40, 48, 60, 80, 120} {
		for i, line := range Molecule(files, width) {
			if w := visibleWidth(line); w > width {
				t.Errorf("width %d: line %d is %d cells wide: %q", width, i, w, line)
			}
		}
	}
}

// TestTheMoleculeKeepsTheFilesApart proves the bases of a file stay on
// one row, so the row a file made is the row it is seen in.
func TestTheMoleculeKeepsTheFilesApart(t *testing.T) {
	scen := config.BuiltIn()
	files := scenes.DNAFiles(scen)
	// A width that holds one file of the scenario.
	lines := Molecule(files, 32)
	if len(lines) != len(files)*3 {
		t.Errorf("the molecule is %d lines, want %d", len(lines), len(files)*3)
	}
	for i, f := range files {
		want := "5'-" + f.Bases + "-3'"
		if lines[i*3] != want {
			t.Errorf("row %d is %q, want %q", i, lines[i*3], want)
		}
	}
}

// TestTheDNASceneFitsTheTerminal proves the animated scene lays itself
// out inside the window at both sizes the brief names.
func TestTheDNASceneFitsTheTerminal(t *testing.T) {
	scen := testScenarios(t)
	for _, size := range []struct{ w, h int }{{80, 24}, {120, 40}} {
		dm := dnaModel{
			scen:  scen,
			theme: NewTheme(true),
			style: NewStyle(true, true),
			sim:   scenes.NewDNA(scen),
			speed: 1,
		}
		dm = dm.resizeFor(size.w, size.h)
		for i := 0; i < 200 && !dm.done; i++ {
			for _, e := range dm.sim.Advance(120) {
				if e.Kind == scenes.EventSceneDone {
					dm.done = true
					continue
				}
				dm.lines = append(dm.lines, e.Describe())
			}
		}
		view := dm.View()
		for _, line := range strings.Split(view, "\n") {
			if w := visibleWidth(line); w > size.w {
				t.Errorf("at %dx%d: line is %d cells wide: %q", size.w, size.h, w, line)
			}
		}
	}
}

// TestThePlainDNASceneCarriesTheMolecule proves the static transcript
// shows the pipeline and the molecule it built.
func TestThePlainDNASceneCarriesTheMolecule(t *testing.T) {
	scen := testScenarios(t)
	var b strings.Builder
	PlainDNAScene(&b, scen)
	out := b.String()

	if !strings.Contains(out, "DNA SCENE") {
		t.Error("the plain dna scene has no banner")
	}
	for _, f := range scenes.DNAFiles(scen) {
		if !strings.Contains(out, f.Bases) {
			t.Errorf("the plain dna scene does not carry the bases of %q", f.Name)
		}
	}
	if !strings.Contains(out, "5'-") {
		t.Error("the plain dna scene has no molecule")
	}
	// The transcript is a document, so every line has to fit the width.
	for i, line := range strings.Split(out, "\n") {
		if w := visibleWidth(line); w > plainArtWidth {
			t.Errorf("plain line %d is %d wide, want at most %d: %q", i, w, plainArtWidth, line)
		}
	}
}
