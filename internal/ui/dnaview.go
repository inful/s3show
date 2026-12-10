package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"s3show/internal/config"
	"s3show/internal/scenes"
)

// dnaModel runs the pipeline that reads the files and assembles them into
// a molecule.
//
// The molecule is drawn on the left and the pipeline on the right, so the
// picture of what was built sits beside the story of how it was built.
type dnaModel struct {
	scen   *config.Scenarios
	speed  float64
	theme  Theme
	style  Style
	sim    scenes.Simulation
	lines  []string
	width  int
	height int
	ready  bool
	done   bool
	frames int
}

func (m dnaModel) Init() tea.Cmd {
	return tea.Tick(tickInterval(m.speed), func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m dnaModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.ready = true
		return m, nil
	case tea.KeyMsg:
		if m.done {
			// The scene is over and its last frame is on the screen: any
			// key ends it, so the show can move on.
			return m, tea.Quit
		}
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		}
		return m, nil
	case tickMsg:
		if m.done {
			// The animation is over: the last frame stays on the screen
			// until a key is pressed.
			return m, nil
		}
		for _, e := range m.sim.Advance(120) {
			if e.Kind == scenes.EventSceneDone {
				m.done = true
				continue
			}
			m.lines = append(m.lines, e.Describe())
		}
		return m, tea.Tick(tickInterval(m.speed), func(t time.Time) tea.Msg { return tickMsg(t) })
	case frameMsg:
		if m.done {
			return m, nil
		}
		m.frames++
		return m, frame(m.speed)
	}
	return m, nil
}

// resizeFor lays the dna scene out for a window of the given size.
func (m dnaModel) resizeFor(width, height int) dnaModel {
	m.width, m.height = width, height
	m.ready = true
	return m
}

func (m dnaModel) View() string {
	if !m.ready {
		return "s3show dna scene\n"
	}

	height := m.height
	if height <= 0 {
		height = 24
	}
	width := m.width
	if width <= 0 {
		width = 80
	}

	// The rows of the window: a header, a gap, the body and a status line.
	// The body fills the rest of the window, so the picture stands in the
	// window instead of floating in it.
	bodyRows := height - 4
	if bodyRows < 3 {
		bodyRows = 3
	}

	_, files := scenes.DNAProgress(m.sim)
	// The panel is as wide as the molecule it holds, so the picture is not
	// stranded in a field of empty frame. The molecule is measured first,
	// then drawn at the width its own panel gives it.
	moleculeWidth := 0
	for _, f := range files {
		if w := lipgloss.Width(f.Bases) + 6; w > moleculeWidth {
			moleculeWidth = w
		}
	}
	moleculeWidth += 4
	if moleculeWidth > width*3/5 {
		moleculeWidth = width * 3 / 5
	}
	consoleWidth := width - moleculeWidth - 2
	if consoleWidth < 16 {
		consoleWidth = width
		moleculeWidth = width
	}

	molecule := Molecule(files, moleculeWidth-4)
	// The bases carry the colour of their nucleotide, so a pair is a green
	// base over a red one and the eye reads the pairing off the colours.
	for i, line := range molecule {
		molecule[i] = colourBases(line, m.theme)
	}

	// The console shows the newest lines, so the pipeline reads from the
	// bottom up like a log. A line that holds nothing but bases is a
	// sequence, and it gets the same colours as the molecule.
	console := make([]string, 0, len(m.lines))
	for _, l := range m.lines {
		if isBases(l) {
			console = append(console, colourBases(l, m.theme))
			continue
		}
		console = append(console, l)
	}
	console = alignBottom(console, bodyRows-2)
	var b strings.Builder
	b.WriteString(m.theme.Title.Render("S3SHOW  dna scene"))
	b.WriteString(keyHint(m.theme, m.done))
	b.WriteString("\n")
	b.WriteString(m.theme.Caption.Render("  assembling a molecule from the files that were moved"))
	b.WriteString("\n\n")

	// The two panels stand side by side. The frame is drawn with the
	// glyphs of the style, so the plain ASCII set gives a square frame.
	//
	// Both panels are as tall as the window. The molecule sits at the top
	// of its panel and grows as the pipeline reads the files, and the
	// console sits at the bottom of its panel and grows upward, so the
	// two read as a picture and a log.
	left := Panel("molecule", molecule, moleculeWidth, bodyRows, m.style)
	right := Panel("pipeline", console, consoleWidth, bodyRows, m.style)

	for i := 0; i < bodyRows; i++ {
		l := ""
		if i < len(left) {
			l = left[i]
		}
		r := ""
		if i < len(right) {
			r = right[i]
		}
		b.WriteString(l)
		b.WriteString("  ")
		b.WriteString(r)
		b.WriteString("\n")
	}

	strand, _ := scenes.DNAProgress(m.sim)
	b.WriteString(m.theme.Dim.Render(fmt.Sprintf("  %d bases  %d files  spin %.1f",
		len(strand), len(m.scen.Transfers), float64(m.frames)*0.12)))
	return b.String()
}

// RunDNAScene runs the animated dna scene.
//
// The unicode flag picks the glyph set of the artwork.
func RunDNAScene(scen *config.Scenarios, color bool, unicode bool, speed float64) error {
	style := NewStyle(color, unicode)
	m := dnaModel{
		scen:  scen,
		theme: style.Theme,
		style: style,
		sim:   scenes.NewDNA(scen),
		speed: speed,
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
