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
//
// The streamed text is held in a slice of lines, not in a
// strings.Builder. Bubble Tea copies the model on every update, and a
// builder that has been written to cannot be copied by value: it panics
// with "illegal use of non-zero Builder copied by value". A slice of lines
// is copied freely.
type catModel struct {
	scen    *config.Scenarios
	file    string
	speed   float64
	theme   Theme
	style   Style
	sim     scenes.Simulation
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
		m.elapsed += tickInterval(m.speed)
		for _, e := range m.sim.Advance(60) {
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
	b.WriteString(keyHint(m.theme, m.done))
	b.WriteString("\n")
	b.WriteString(m.theme.Caption.Render(fmt.Sprintf("  streaming %s from %s", m.file, m.facilityName())))
	b.WriteString("\n\n")

	// The rows of the window: a header, a gap, the two panels and a
	// status line. The telemetry panel is as tall as the lines it holds,
	// and the picture takes what is left, so the picture grows into the
	// space the short file does not need.
	height := m.height
	if height <= 0 {
		height = 24
	}

	streamed := len(m.lines)
	lines := m.lines
	if m.cursor && !m.done {
		lines = append(lines, "_")
	}

	// The telemetry panel is as tall as the stream it holds, with a little
	// room for the lines that are still to come. It leaves the picture at
	// least one row of its own.
	telemetryRows := len(lines) + 2
	if telemetryRows > height-7 {
		telemetryRows = height - 7
	}
	if telemetryRows < 3 {
		telemetryRows = 3
	}
	// The header, the gap above the panels, the two frames and the status
	// line take the rest, so the panels end on the last row of the window.
	helixRows := height - 6 - telemetryRows
	if helixRows < 0 {
		helixRows = 0
	}

	if helixRows > 0 {
		helixWidth := m.width
		if helixWidth < 8 {
			helixWidth = 8
		}
		phase := float64(m.frames) * 0.12
		helix := Helix(helixWidth, helixRows, phase, 0.8, m.style)
		for _, line := range Panel("helix", helix, m.width, helixRows+2, m.style) {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}

	// The telemetry sits at the bottom of its panel, so the stream grows
	// upward the way a terminal fills.
	lines = alignBottom(lines, telemetryRows-2)
	for _, line := range Panel(m.file, lines, m.width, telemetryRows, m.style) {
		b.WriteString(line)
		b.WriteString("\n")
	}
	b.WriteString(m.theme.Dim.Render(fmt.Sprintf("  %d lines  %.1fs elapsed  spin %.1f",
		streamed, m.elapsed.Seconds(), float64(m.frames)*0.12)))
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
		for _, e := range m.sim.Advance(160) {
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
	treeRows := height - 4
	if treeRows < 3 {
		treeRows = 3
	}
	lines := m.lines
	if len(lines) > treeRows-2 {
		lines = lines[len(lines)-(treeRows-2):]
	}
	treeWidth := m.width
	helixWidth := 0
	if m.width >= 100 && height >= 16 {
		// At a wide window the helix stands beside the tree.
		helixWidth = 36
		treeWidth = m.width - helixWidth - 2
	}

	// The header is laid out first, then the tree body, then the status.
	// Each part is a line of its own so that nothing is appended to a line
	// that was padded to the width of the art.
	header := []string{
		m.theme.Title.Render("S3SHOW  tree scene") + keyHint(m.theme, m.done),
		m.theme.Caption.Render(fmt.Sprintf("  growing the tree of %s", m.dir)),
		"",
	}

	body := make([]string, 0, len(lines))
	for _, l := range lines {
		body = append(body, m.treeLine(l, treeWidth))
	}
	// The tree is framed, so the frame takes two columns and two rows.
	treePanel := Panel("tree", body, treeWidth, treeRows, m.style)
	if helixWidth > 0 {
		helix := Helix(helixWidth, treeRows-2, float64(m.frames)*0.12, 0.8, m.style)
		helixPanel := Panel("molecule", helix, helixWidth, treeRows, m.style)
		for i := range treePanel {
			treePanel[i] = treePanel[i] + "  " + helixPanel[i]
		}
	}

	status := fmt.Sprintf("  %d entries  spin %.1f", len(m.lines), float64(m.frames)*0.12)
	if visibleWidth(status) > m.width {
		status = clipASCII(status, m.width)
	}

	out := append(header, treePanel...)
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

// alignBottom puts the lines at the bottom of a block of the given height.
//
// The stream of the cat scene grows upward, the way a terminal fills: the
// newest line is the one at the bottom.
func alignBottom(lines []string, height int) []string {
	if height < 0 {
		height = 0
	}
	if len(lines) > height {
		lines = lines[len(lines)-height:]
	}
	out := make([]string, height)
	copy(out[height-len(lines):], lines)
	return out
}

// keep the lipgloss import honest: the tree uses it for the width clamp.
var _ = lipgloss.NewStyle
