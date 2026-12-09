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

// catModel streams the telemetry of one file character by character.
type catModel struct {
	scen    *config.Scenarios
	file    string
	speed   float64
	theme   Theme
	style   Style
	sim     scenes.Simulation
	text    strings.Builder
	lines   []string
	width   int
	height  int
	ready   bool
	done    bool
	cursor  bool
	elapsed time.Duration
	frames  int
}

func (m catModel) Init() tea.Cmd {
	return tea.Tick(tickInterval(m.speed), func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m catModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
		m.elapsed += tickInterval(m.speed)
		for _, e := range m.sim.Advance(60) {
			if e.Kind == scenes.EventSceneDone {
				m.done = true
				continue
			}
			m.text.WriteString(e.Describe())
			m.text.WriteString("\n")
		}
		return m, tea.Tick(tickInterval(m.speed), func(t time.Time) tea.Msg { return tickMsg(t) })
	case frameMsg:
		m.frames++
		return m, frame(m.speed)
	}
	return m, nil
}

// resizeFor lays the cat scene out for a window of the given size.
func (m catModel) resizeFor(width, height int) catModel {
	m.width, m.height = width, height
	m.ready = true
	return m
}

func (m catModel) View() string {
	if !m.ready {
		return "s3show cat scene\n"
	}
	var b strings.Builder
	b.WriteString(m.theme.Title.Render("S3SHOW  cat scene"))
	b.WriteString(m.theme.Dim.Render("   q / esc / ctrl+c to quit"))
	b.WriteString("\n")
	b.WriteString(m.theme.Caption.Render(fmt.Sprintf("  streaming %s from %s", m.file, m.facilityName())))
	b.WriteString("\n\n")

	// The rows of the window: a header, a gap, the helix, a gap and the
	// telemetry. The telemetry gets what is left.
	height := m.height
	if height <= 0 {
		height = 24
	}
	helixRows := 0
	if height >= 14 {
		helixRows = 10
		if helixRows > height-10 {
			helixRows = height - 10
		}
	}
	telemetryRows := height - 6 - helixRows
	if telemetryRows < 3 {
		telemetryRows = 3
		helixRows = 0
	}

	if helixRows > 0 {
		helixWidth := m.width
		if helixWidth < 8 {
			helixWidth = 8
		}
		phase := float64(m.frames) * 0.12
		for _, line := range Helix(helixWidth, helixRows, phase, 0.8, m.style) {
			b.WriteString(m.theme.Accent.Render(line))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	content := m.text.String()
	lines := strings.Split(strings.TrimRight(content, "\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		lines = nil
	}
	// Show only the lines that fit, the newest at the bottom.
	start := 0
	if len(lines) > telemetryRows {
		start = len(lines) - telemetryRows
	}
	for _, l := range lines[start:] {
		b.WriteString("  " + m.theme.Caption.Render(clipASCII(l, maxInt(4, m.width-2))))
		b.WriteString("\n")
	}
	if m.cursor && !m.done {
		b.WriteString(m.theme.OK.Render("  _"))
		b.WriteString("\n")
	}
	b.WriteString(m.theme.Dim.Render(fmt.Sprintf("  %d lines  %.1fs elapsed  spin %.1f",
		len(lines), m.elapsed.Seconds(), float64(m.frames)*0.12)))
	return b.String()
}

// facilityName returns the facility the file is streamed from.
func (m catModel) facilityName() string {
	if len(m.scen.Facilities) == 0 {
		return "the facility"
	}
	return m.scen.Facilities[0].Name
}

// RunCatScene runs the animated cat scene.
//
// The unicode flag picks the glyph set of the artwork.
func RunCatScene(scen *config.Scenarios, file string, color bool, unicode bool, speed float64) error {
	if file == "" {
		file = config.DefaultCatFile
	}
	style := NewStyle(color, unicode)
	m := catModel{
		scen:   scen,
		file:   file,
		theme:  style.Theme,
		style:  style,
		sim:    scenes.NewCat(scen, file),
		cursor: true,
		speed:  speed,
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

// treeModel grows the directory tree branch by branch.
type treeModel struct {
	scen   *config.Scenarios
	dir    string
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

func (m treeModel) Init() tea.Cmd {
	return tea.Tick(tickInterval(m.speed), func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m treeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
		for _, e := range m.sim.Advance(160) {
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

// resizeFor lays the tree scene out for a window of the given size.
func (m treeModel) resizeFor(width, height int) treeModel {
	m.width, m.height = width, height
	m.ready = true
	return m
}

func (m treeModel) View() string {
	if !m.ready {
		return "s3show tree scene\n"
	}

	height := m.height
	if height <= 0 {
		height = 24
	}
	// The tree gets the rows, the helix is drawn next to it when there is
	// room for both.
	treeRows := height - 6
	if treeRows < 3 {
		treeRows = 3
	}
	lines := m.lines
	if len(lines) > treeRows {
		lines = lines[len(lines)-treeRows:]
	}
	treeWidth := m.width
	helixWidth := 0
	if m.width >= 100 && height >= 16 {
		// At a wide window the helix stands beside the tree.
		helixWidth = 36
		treeWidth = m.width - helixWidth
	}

	// The header is laid out first, then the tree body, then the status.
	// Each part is a line of its own so that nothing is appended to a line
	// that was padded to the width of the art.
	header := []string{
		m.theme.Title.Render("S3SHOW  tree scene") + m.theme.Dim.Render("   q / esc / ctrl+c to quit"),
		m.theme.Caption.Render(fmt.Sprintf("  growing the tree of %s", m.dir)),
		"",
	}
	body := make([]string, 0, len(lines))
	for _, l := range lines {
		body = append(body, m.treeLine(l, treeWidth))
	}
	if helixWidth > 0 && len(body) > 0 {
		helix := Helix(helixWidth, len(body), float64(m.frames)*0.12, 0.8, m.style)
		for i := range body {
			body[i] = padRight(body[i], treeWidth) + helix[i]
		}
	}
	status := fmt.Sprintf("  %d entries  spin %.1f", len(m.lines), float64(m.frames)*0.12)
	if visibleWidth(status) > m.width {
		status = clipASCII(status, m.width)
	}

	out := append(header, body...)
	out = append(out, m.theme.Dim.Render(status))
	return strings.Join(out, "\n")
}

// treeLine renders one line of the tree.
func (m treeModel) treeLine(l string, width int) string {
	if strings.HasSuffix(l, "/") {
		return m.theme.Accent.Render(clipASCII(l, maxInt(4, width)))
	}
	return m.theme.File.Render(clipASCII(l, maxInt(4, width)))
}

// RunTreeScene runs the animated tree scene.
//
// The unicode flag picks the glyph set of the artwork.
func RunTreeScene(scen *config.Scenarios, dir string, color bool, unicode bool, speed float64) error {
	style := NewStyle(color, unicode)
	m := treeModel{
		scen:  scen,
		dir:   dir,
		theme: style.Theme,
		style: style,
		sim:   scenes.NewTree(scen, dir),
		speed: speed,
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

// keep the lipgloss import honest: the tree uses it for the width clamp.
var _ = lipgloss.NewStyle
