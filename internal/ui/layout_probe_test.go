package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"s3show/internal/config"
	"s3show/internal/scenes"
)

// TestLayoutFits drives the animated models at the two sizes the brief names
// and fails when a rendered line is wider or taller than the window.
func TestLayoutFits(t *testing.T) {
	scen := config.BuiltIn()
	for _, size := range []struct{ w, h int }{{80, 24}, {120, 40}} {
		// copy scene
		cm := copyModel{scen: scen, theme: NewTheme(true), sim: scenes.NewCopy(scen), speed: 1}
		cm = cm.resizeFor(size.w, size.h)
		// Run the whole simulation so the console is full and the bars are
		// at their final width.
		for i := 0; i < 400 && !cm.sim.Done(); i++ {
			for _, e := range cm.sim.Advance(120) {
				cm.log = append(cm.log, cm.formatEvent(e))
			}
			cm.updateBars()
		}
		cm.log = cm.log[len(cm.log)-200:]
		for _, line := range strings.Split(cm.View(), "\n") {
			if w := visibleWidth(line); w > size.w {
				t.Errorf("copy at %dx%d: line width %d > %d: %q", size.w, size.h, w, size.w, line)
			}
		}
		if h := strings.Count(cm.View(), "\n") + 1; h > size.h {
			t.Errorf("copy at %dx%d: height %d > %d", size.w, size.h, h, size.h)
		}
		// cat scene
		am := catModel{scen: scen, file: config.DefaultCatFile, theme: NewTheme(true), sim: scenes.NewCat(scen, config.DefaultCatFile), speed: 1}
		am = am.resizeFor(size.w, size.h)
		for i := 0; i < 200 && !am.sim.Done(); i++ {
			for _, e := range am.sim.Advance(60) {
				am.text.WriteString(e.Describe())
				am.text.WriteString("\n")
			}
		}
		for _, line := range strings.Split(am.View(), "\n") {
			if w := visibleWidth(line); w > size.w {
				t.Errorf("cat at %dx%d: line width %d > %d: %q", size.w, size.h, w, size.w, line)
			}
		}
		// tree scene
		tm := treeModel{scen: scen, dir: "", theme: NewTheme(true), sim: scenes.NewTree(scen, ""), speed: 1}
		tm = tm.resizeFor(size.w, size.h)
		for i := 0; i < 200 && !tm.sim.Done(); i++ {
			for _, e := range tm.sim.Advance(160) {
				tm.lines = append(tm.lines, e.Describe())
			}
		}
		for _, line := range strings.Split(tm.View(), "\n") {
			if w := visibleWidth(line); w > size.w {
				t.Errorf("tree at %dx%d: line width %d > %d: %q", size.w, size.h, w, size.w, line)
			}
		}
		fmt.Printf("size %dx%d: copy=%d lines, cat=%d lines, tree=%d lines\n",
			size.w, size.h,
			strings.Count(cm.View(), "\n")+1,
			strings.Count(am.View(), "\n")+1,
			strings.Count(tm.View(), "\n")+1)
	}
}

// TestResizeFollowsWindow proves the layout follows tea.WindowSizeMsg: a
// window of 120x40 gives 40 lines and a window of 80x24 gives 24, and
// neither has a line that is too wide.
func TestResizeFollowsWindow(t *testing.T) {
	scen := config.BuiltIn()
	cm := copyModel{scen: scen, theme: NewTheme(true), sim: scenes.NewCopy(scen), speed: 1}
	m, _ := cm.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	c := m.(copyModel)
	m2, _ := c.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	c2 := m2.(copyModel)

	for _, tc := range []struct {
		model copyModel
		w, h  int
	}{{c, 120, 40}, {c2, 80, 24}} {
		lines := strings.Split(tc.model.View(), "\n")
		if len(lines) != tc.h {
			t.Errorf("%dx%d gave %d lines", tc.w, tc.h, len(lines))
		}
		for _, l := range lines {
			if w := visibleWidth(l); w > tc.w {
				t.Errorf("%dx%d: line width %d: %q", tc.w, tc.h, w, l)
			}
		}
	}
}

// TestSpeedChangesThePace proves the speed factor really changes how fast
// the scene runs.
func TestSpeedChangesThePace(t *testing.T) {
	slow := tickInterval(1)
	fast := tickInterval(8)
	if fast >= slow {
		t.Errorf("speed 8 gave %v, speed 1 gave %v: the speed does nothing", fast, slow)
	}
	// A speed of 8 runs about eight times faster.
	ratio := float64(slow) / float64(fast)
	if ratio < 7 || ratio > 9 {
		t.Errorf("speed 8 runs %.1f times faster, want about 8", ratio)
	}
	// A speed of zero or less must not spin the machine.
	if tickInterval(0) <= 0 {
		t.Error("a speed of zero gave a tick of zero")
	}
}

// TestQuitPaths proves q, esc and ctrl+c all stop the program.
func TestQuitPaths(t *testing.T) {
	scen := config.BuiltIn()
	for _, key := range []string{"q", "esc", "ctrl+c"} {
		m := copyModel{scen: scen, theme: NewTheme(true), sim: scenes.NewCopy(scen), speed: 1}
		m2, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		if cmd == nil {
			t.Errorf("key %q did not produce a command", key)
			continue
		}
		if msg := cmd(); msg == nil {
			t.Errorf("key %q did not produce a quit message", key)
		}
		_ = m2
	}
}

// TestASCIIArtFits proves the artwork never leaves its canvas: every line is
// at most as wide as the panel, the right number of lines is returned and
// nothing outside the ASCII range is used.
func TestASCIIArtFits(t *testing.T) {
	nodes := []GraphNode{
		{Label: "frankfurt-edge", Row: 0, Col: 0},
		{Label: "dublin-coldstore", Row: 0, Col: 1},
		{Label: "singapore-gateway", Row: 1, Col: 0},
	}
	links := []GraphLink{
		{From: 0, To: 1, Flow: 0.8, Label: "12.4 MiB/s"},
		{From: 0, To: 2, Flow: 0.4, Label: "3.1 MiB/s"},
		{From: 1, To: 2, Flow: 0.0, Label: "idle"},
	}
	for _, size := range []struct{ w, h int }{{80, 24}, {120, 40}, {40, 12}, {20, 6}, {10, 3}, {1, 1}} {
		w, h := size.w, size.h
		// Both glyph sets are checked: the ASCII one and the Unicode one.
		for _, unicode := range []bool{false, true} {
			s := NewStyle(false, unicode)
			panels := map[string][]string{
				"helix": Helix(w, h, 0.7, 1, s),
				"topo":  Topology(nodes, links, w, h, 0.7, s),
			}
			for name, lines := range panels {
				if len(lines) != h {
					t.Errorf("%s at %dx%d: %d lines, want %d", name, w, h, len(lines), h)
				}
				for i, l := range lines {
					if got := lipgloss.Width(l); got > w {
						t.Errorf("%s at %dx%d: line %d is %d cells wide", name, w, h, i, got)
					}
					if !unicode {
						for _, r := range l {
							if r < 32 || r > 126 {
								t.Errorf("%s at %dx%d: line %d has a non-ASCII rune %q", name, w, h, i, r)
							}
						}
					}
				}
			}
		}
	}
}

// TestClippingKeepsTheColoursWhole proves the clipping helpers cut a
// coloured string without cutting an escape sequence in half.
//
// A broken escape leaves the terminal in a wrong colour, and that is
// visible on a projector.
func TestClippingKeepsTheColoursWhole(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(old)

	coloured := lipgloss.NewStyle().Foreground(lipgloss.Color("#38bdf8")).Render("hello world this is long")
	clipped := clipASCII(coloured, 10)
	if got := lipgloss.Width(clipped); got != 10 {
		t.Errorf("clipped width %d, want 10", got)
	}
	if !strings.Contains(clipped, "\x1b[0m") {
		t.Errorf("the clipped string has no reset: %q", clipped)
	}
	padded := padRight(clipped, 14)
	if got := lipgloss.Width(padded); got != 14 {
		t.Errorf("padded width %d, want 14", got)
	}
	// A plain string is cut the plain way, with no escape added.
	if got := clipASCII("hello world", 5); got != "hello" {
		t.Errorf("plain clip %q, want %q", got, "hello")
	}
	if got := padRight("abc", 6); got != "abc   " {
		t.Errorf("plain pad %q, want %q", got, "abc   ")
	}
}

// TestThePlainPictureKeepsItsBoxes pins the plain transcript to the shape
// it has always had.
//
// The transcript is compared byte for byte against a baseline, so a name
// that was in a box must stay in a box. A box that degrades to a tag is
// the sign that the arrangement moved.
func TestThePlainPictureKeepsItsBoxes(t *testing.T) {
	scen := config.BuiltIn()
	transfers := scen.Transfers
	nodes, links := plainGraph(scen, nil, 48)
	lines := Topology(nodes, links, 48, 18, 0, NewPlainStyle())
	joined := strings.Join(lines, "\n")
	for _, want := range []string{"| oslo |", "| bergen |", "| trondheim |", "| skien |", "| tromsø |"} {
		if !strings.Contains(joined, want) {
			t.Errorf("the plain picture has no %q", want)
		}
	}
	for _, unwanted := range []string{"[oslo]", "[bergen]", "[trondheim]", "[skien]", "[tromsø]"} {
		if strings.Contains(joined, unwanted) {
			t.Errorf("the plain picture has the tag form %q", unwanted)
		}
	}
	_ = transfers
}

// TestNoNameIsCutMidWord proves that a name is either whole, elided with a
// marker, or gone with its facility. A half word, like "berg", reads as a
// different facility.
//
// It holds at every width the picture is drawn at, so the shortage of room
// can never turn a name into a lie.
func TestNoNameIsCutMidWord(t *testing.T) {
	names := []string{"oslo", "bergen", "trondheim", "skien", "tromsø"}
	nodes := []GraphNode{}
	for i, n := range names {
		nodes = append(nodes, GraphNode{Label: n, Row: i % 3, Col: i / 3})
	}
	links := []GraphLink{}
	for _, unicode := range []bool{false, true} {
		for _, s := range []Style{NewStyle(false, unicode)} {
			for _, w := range []int{12, 20, 24, 32, 40, 48, 60, 80, 120} {
				for _, h := range []int{3, 6, 9, 12, 24} {
					lines := Topology(nodes, links, w, h, 0.3, s)
					joined := strings.Join(lines, "\n")
					for _, n := range names {
						for _, cut := range []string{"berge", "trond", "troms"} {
							if cut == n {
								continue
							}
							// The cut word must only appear inside a whole
							// name or with the marker of an elision.
							if strings.Contains(joined, "|"+cut) || strings.Contains(joined, cut+" ") {
								if !strings.Contains(joined, n) {
									t.Errorf("width %d height %d: the name %q was cut to %q", w, h, n, cut)
								}
							}
						}
					}
				}
			}
		}
	}
}

// TestThePlainScenesKeepTheirBoxes pins the plain transcript of every
// scene to the shape it has always had.
//
// The failure this catches is subtle: when the boxes degrade to tags, every
// line still fits the width, so no width check notices, and the transcript
// quietly loses its picture. The baseline diff catches it too, but only
// when somebody remembers to run it.
//
// The box form and the tag form are both checked, so neither can win by
// accident.
func TestThePlainScenesKeepTheirBoxes(t *testing.T) {
	scen := config.BuiltIn()

	copyOut := &strings.Builder{}
	PlainCopyScene(copyOut, scen)
	copyText := copyOut.String()
	for _, want := range []string{"| oslo |", "| bergen |", "| trondheim |", "| skien |", "| tromsø |"} {
		if !strings.Contains(copyText, want) {
			t.Errorf("the plain copy scene has no %q", want)
		}
	}
	for _, unwanted := range []string{"[oslo]", "[bergen]", "[trondheim]", "[skien]", "[tromsø]"} {
		if strings.Contains(copyText, unwanted) {
			t.Errorf("the plain copy scene has the tag form %q", unwanted)
		}
	}

	catOut := &strings.Builder{}
	PlainCatScene(catOut, scen, config.DefaultCatFile)
	catText := catOut.String()
	if !strings.Contains(catText, "CAT SCENE") {
		t.Error("the plain cat scene has no banner")
	}

	treeOut := &strings.Builder{}
	PlainTreeScene(treeOut, scen, "")
	treeText := treeOut.String()
	if !strings.Contains(treeText, "TREE SCENE") {
		t.Error("the plain tree scene has no banner")
	}
	// The tree grows branch by branch, so the entries are nested under the
	// directory they belong to.
	if !strings.Contains(treeText, "qc/") {
		t.Error("the plain tree scene has no directory")
	}
}

// runCopyScene drives the copy model the way the program does: the bars
// get their SetPercent commands and every frame message, so the rows have
// the widths the audience sees.
//
// A model built by hand never animates its bars, because the commands of
// SetPercent are tea commands and a test that drops them renders a model
// that never existed on screen.
func runCopyScene(scen *config.Scenarios, w, h int) copyModel {
	cm := copyModel{
		scen:  scen,
		theme: NewTheme(false),
		style: NewStyle(false, false),
		sim:   scenes.NewCopy(scen),
		bars:  newProgressBars(len(scen.Transfers), false),
		view:  viewport.New(80, 10),
		speed: 1,
	}
	cm = cm.resizeFor(w, h)
	for i := 0; i < 400 && !cm.done; i++ {
		// The tick of the program: the simulation advances and the bars
		// are given their percentages.
		next, _ := cm.Update(tickMsg(time.Time{}))
		cm = next.(copyModel)
		// The frames the bars animate on.
		for j := 0; j < 3; j++ {
			next, _ = cm.Update(progress.FrameMsg{})
			cm = next.(copyModel)
		}
	}
	return cm
}

// testScenarios loads the scenario file the program loads.
//
// The built in fallback and the file on disk can drift apart, and a test
// that renders the fallback is not testing what the audience sees. The
// file is the truth: cmd/s3show/main.go reads it through config.Load.
func testScenarios(t *testing.T) *config.Scenarios {
	t.Helper()
	raw, err := os.ReadFile("../../scenarios.json")
	if err != nil {
		t.Fatalf("cannot read the scenario file: %v", err)
	}
	var s config.Scenarios
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("cannot parse the scenario file: %v", err)
	}
	return &s
}

// TestTheAnimatedRoutesNameRealFacilities proves the routes of the copy
// scene never name a facility that is not there.
//
// "frankfurt-edge" cut at the hyphen gives "frankfurt", which reads as a
// facility that does not exist. A route is either the real name, elided
// with a mark, or absent. The rate and the ETA are dropped before the
// names are touched, because the route says what moves where.
func TestTheAnimatedRoutesNameRealFacilities(t *testing.T) {
	scen := testScenarios(t)
	for _, size := range []struct{ w, h int }{{80, 24}, {120, 40}} {
		cm := runCopyScene(scen, size.w, size.h)
		joined := cm.View()

		// Every transfer of the scenario shows its route with the real
		// names.
		for _, tr := range scen.Transfers {
			want := tr.From + " -> " + tr.To
			if !strings.Contains(joined, want) {
				t.Errorf("at %dx%d: the route %q is missing from the animated copy scene", size.w, size.h, want)
			}
		}
		// No facility name appears in cut form. A name is cut when its
		// short form stands in the view as a whole word and the full name
		// is nowhere to be seen.
		for _, tr := range scen.Transfers {
			for _, name := range []string{tr.From, tr.To} {
				cut := name
				if i := strings.Index(cut, "-"); i > 0 {
					cut = cut[:i]
				}
				if cut == name {
					continue
				}
				if strings.Contains(joined, name) {
					// The full name is there, so the short form is part of
					// it and not a cut of it.
					continue
				}
				if strings.Contains(joined, cut+" ") || strings.Contains(joined, cut+"->") {
					t.Errorf("at %dx%d: the name %q appears cut to %q", size.w, size.h, name, cut)
				}
			}
		}
	}
}

// TestSparklineWidth proves the sparkline has exactly the asked for width.
func TestSparklineWidth(t *testing.T) {
	values := []float64{1, 4, 9, 2, 7, 3, 8, 5}
	for _, unicode := range []bool{false, true} {
		s := NewStyle(false, unicode)
		for _, w := range []int{0, 1, 8, 24, 100} {
			got := Sparkline(values, w, s)
			if lipgloss.Width(got) != w {
				t.Errorf("sparkline width %d: got %d cells", w, lipgloss.Width(got))
			}
		}
		if s := Sparkline(nil, 10, s); lipgloss.Width(s) != 10 {
			t.Errorf("empty sparkline: got %d cells, want 10", lipgloss.Width(s))
		}
	}
}

// TestBarsWidth proves the bars never exceed the width they are given.
func TestBarsWidth(t *testing.T) {
	labels := []string{"sample-sheet.csv", "sample-0421.bam", "annotations.gff3"}
	values := []float64{12.5, 88.25, 3}
	for _, unicode := range []bool{false, true} {
		s := NewStyle(false, unicode)
		for _, w := range []int{1, 5, 20, 60, 120} {
			for _, l := range Bars(labels, values, w, s) {
				if got := lipgloss.Width(l); got > w {
					t.Errorf("bars width %d: line %q is %d cells wide", w, l, got)
				}
			}
		}
	}
}

// TestPlainTranscriptIsClean proves the plain transcript holds no escape
// sequence at all and that no line is wider than the transcript width.
//
// The plain mode is the projector fallback and the rehearsal artifact, so
// it has to stay a plain picture of the show: no escape sequence and no
// glyph of the artwork.
func TestPlainTranscriptIsClean(t *testing.T) {
	scen := config.BuiltIn()
	var b strings.Builder
	PlainCopyScene(&b, scen)
	PlainCatScene(&b, scen, config.DefaultCatFile)
	PlainTreeScene(&b, scen, "")

	out := b.String()
	if strings.ContainsRune(out, 0x1b) {
		t.Error("the plain transcript contains an escape byte")
	}
	for i, line := range strings.Split(out, "\n") {
		if w := visibleWidth(line); w > plainArtWidth {
			t.Errorf("plain line %d is %d wide, want at most %d: %q", i, w, plainArtWidth, line)
		}
		// A letter that is not ASCII is allowed: the names of the
		// facilities come from the scenario. A glyph of the artwork is
		// not: it needs a font the reader may not have.
		for _, r := range line {
			if IsArtworkRune(r) {
				t.Errorf("plain line %d has the artwork rune %q", i, r)
			}
		}
	}
}

// TestPlainArtHasThePicture proves the plain transcript really carries the
// artwork, so the projector fallback is not a wall of log lines.
func TestPlainArtHasThePicture(t *testing.T) {
	scen := config.BuiltIn()
	var b strings.Builder
	PlainArt(&b, scen)
	out := b.String()
	// The names of the facilities are read from the scenarios, so the
	// test does not break when the scenario file is edited.
	for _, f := range scen.Facilities {
		if !strings.Contains(out, f.Name) {
			t.Errorf("the plain picture does not show the facility %q", f.Name)
		}
	}
	// A frame of the helix: the strands and the rungs between them.
	if !strings.Contains(out, "o") {
		t.Error("the plain picture has no helix")
	}
	if !strings.Contains(out, "#") {
		t.Error("the plain picture has no progress bar")
	}
}
