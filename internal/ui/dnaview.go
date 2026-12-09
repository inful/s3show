package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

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
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		}
		return m, nil
	case tickMsg:
		if m.done {
			return m, tea.Quit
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

	// The molecule stands on the left and the pipeline on the right. The
	// molecule is the wide part, so it gets the space it needs and the
	// pipeline takes the rest.
	moleculeWidth := width * 3 / 5
	if moleculeWidth < 24 {
		moleculeWidth = width
	}
	consoleWidth := width - moleculeWidth - 2
	if consoleWidth < 16 {
		consoleWidth = width
		moleculeWidth = width
	}

	// The rows of the window: a header, a gap, the body and a status line.
	bodyRows := height - 5
	if bodyRows < 3 {
		bodyRows = 3
	}

	_, files := scenes.DNAProgress(m.sim)
	molecule := Molecule(files, moleculeWidth)
	if len(molecule) > bodyRows {
		molecule = molecule[len(molecule)-bodyRows:]
	}

	// The console shows the newest lines, so the pipeline reads from the
	// bottom up like a log.
	console := m.lines
	if len(console) > bodyRows {
		console = console[len(console)-bodyRows:]
	}

	var b strings.Builder
	b.WriteString(m.theme.Title.Render("S3SHOW  dna scene"))
	b.WriteString(m.theme.Dim.Render("   q / esc / ctrl+c to quit"))
	b.WriteString("\n")
	b.WriteString(m.theme.Caption.Render("  assembling a molecule from the files that were moved"))
	b.WriteString("\n\n")

	rows := bodyRows
	if len(console) > rows {
		rows = len(console)
	}
	for i := 0; i < rows; i++ {
		left := ""
		if i < len(molecule) {
			left = molecule[i]
		}
		left = padRight(clipASCII(left, moleculeWidth), moleculeWidth)
		right := ""
		if i < len(console) {
			right = clipASCII(console[i], consoleWidth)
		}
		b.WriteString(m.theme.Accent.Render(left))
		b.WriteString("  ")
		b.WriteString(m.theme.File.Render(right))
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
