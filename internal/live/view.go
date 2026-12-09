package live

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"s3show/internal/config"
	"s3show/internal/ui"
)

// The live panels are drawn in the same visual language as the demo scenes:
// a framed panel that grows as the data arrives, the spinning helix next to
// it, and a status line under it. The artwork itself comes from the shared
// layer in internal/ui, so the live view and the demo scenes look the same.
//
// The colours come from ui.Theme, so the --no-color flag and the NO_COLOR
// environment variable reach every panel. The global colour profile of the
// terminal is never consulted.
//
// The plain mode never uses this model: it writes the transcript directly,
// so it can contain no escape sequence at all.

// liveMsg carries something the rclone process read.
type liveMsg struct {
	text string
	err  error
	// done marks the end of the command, whether it failed or not.
	done bool
}

// statsMsg carries the transfer statistics of the running copy.
type statsMsg struct {
	stats Stats
}

// bytesMsg carries the number of bytes that arrived.
type bytesMsg struct {
	count int64
}

// frameMsg advances the animation of the artwork.
type frameMsg time.Time

// liveState is the part of the model that the rclone goroutine writes to.
//
// It lives behind a pointer, so the model itself can be copied by value the
// way Bubble Tea does, without copying the lock.
type liveState struct {
	mu sync.Mutex
	// lines are the lines of the main panel.
	lines []string
	// stats is the latest transfer statistics rclone printed.
	stats Stats
	// bytes is the number of bytes that arrived.
	bytes int64
	// err is the failure of the rclone call, if it failed.
	err error
	// done marks the end of the command.
	done bool
	// spark holds the throughput history of the copy.
	spark []float64
}

// liveModel is the animated view of a live rclone command.
//
// The rclone process runs in its own goroutine and pushes what it read into
// the model through the Bubble Tea program, so the screen keeps updating
// while the copy is running.
type liveModel struct {
	style   ui.Style
	title   string
	caption string
	// panel is the name in the border of the main panel.
	panel string
	// showBar turns the progress bar on. Only the copy has one.
	showBar bool
	// state is the shared state the rclone goroutine writes to.
	state *liveState

	// scen holds the facilities, whose topology is drawn next to the
	// panels. The graph itself is built once the width is known, because
	// the number of columns follows from it.
	scen  *config.Scenarios
	graph []ui.GraphNode
	links []ui.GraphLink

	width  int
	height int
	ready  bool
	frames int
}

// Init starts the animation of the artwork.
func (m liveModel) Init() tea.Cmd {
	return liveFrame()
}

// liveFrame makes the artwork turn.
func liveFrame() tea.Cmd {
	return tea.Tick(120*time.Millisecond, func(t time.Time) tea.Msg { return frameMsg(t) })
}

// Update handles the messages of the model.
func (m liveModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
	case liveMsg:
		m.state.mu.Lock()
		if msg.err != nil {
			m.state.err = msg.err
			m.state.done = true
		}
		if msg.done {
			m.state.done = true
		}
		if msg.text != "" {
			m.state.lines = append(m.state.lines, msg.text)
		}
		m.state.mu.Unlock()
		return m, nil
	case statsMsg:
		m.state.mu.Lock()
		m.state.stats = msg.stats
		if msg.stats.Speed != nil {
			m.state.spark = append(m.state.spark, float64(*msg.stats.Speed))
			if len(m.state.spark) > 64 {
				m.state.spark = m.state.spark[len(m.state.spark)-64:]
			}
		}
		m.state.mu.Unlock()
		return m, nil
	case bytesMsg:
		m.state.mu.Lock()
		m.state.bytes = msg.count
		m.state.mu.Unlock()
		return m, nil
	case frameMsg:
		m.frames++
		m.state.mu.Lock()
		done := m.state.done
		m.state.mu.Unlock()
		if done {
			return m, tea.Quit
		}
		return m, liveFrame()
	}
	return m, nil
}

// View renders the screen of a live command.
func (m liveModel) View() string {
	if !m.ready {
		return "s3show live\n"
	}

	m.state.mu.Lock()
	lines := make([]string, len(m.state.lines))
	copy(lines, m.state.lines)
	stats := m.state.stats
	count := m.state.bytes
	err := m.state.err
	done := m.state.done
	spark := make([]float64, len(m.state.spark))
	copy(spark, m.state.spark)
	m.state.mu.Unlock()

	width := m.width
	if width <= 0 {
		width = 80
	}
	height := m.height
	if height <= 0 {
		height = 24
	}

	var b strings.Builder
	b.WriteString(m.style.Theme.Title.Render("S3SHOW  live"))
	b.WriteString(m.style.Theme.Dim.Render("   q / esc / ctrl+c to quit"))
	b.WriteString("\n")
	if m.caption != "" {
		b.WriteString(m.style.Theme.Caption.Render("  " + m.caption))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	// The header, the gap and the status line are always there. The panel
	// and the artwork share what is left.
	panelRows := height - 5
	if panelRows < 3 {
		panelRows = 3
	}
	// The artwork is a column to the right of the panel, and it shrinks as
	// the terminal narrows: a picture in a frame should get smaller rather
	// than disappear. It is only dropped when the panel cannot spare the
	// room, because the panel is the thing that carries the output.
	//
	// The topology needs at least nameArtWidth cells for the names of the
	// facilities to stay whole: a name of 17 characters needs a box of 19
	// around it, and two boxes side by side need the gap the links run
	// through. Below that the names are cut, and a cut name is worse than
	// no picture, so the column is dropped instead.
	artWidth := 0
	if width >= 60 && height >= 14 {
		artWidth = width * 3 / 5
		if artWidth < nameArtWidth {
			artWidth = nameArtWidth
		}
		if artWidth > width-minPanelWidth {
			artWidth = width - minPanelWidth
		}
		if artWidth < nameArtWidth {
			// There is not enough room for the names to stay whole, so
			// there is no picture. The panel keeps the terminal.
			artWidth = 0
		}
	}
	panelWidth := width
	if artWidth > 0 {
		panelWidth = width - artWidth
	}

	body := m.panelLines(lines, panelWidth-4, panelRows-2)
	if m.showBar {
		// The progress bar sits at the top of the panel, above the lines
		// that rclone printed.
		body = append([]string{m.barRow(stats, panelWidth-4)}, body...)
		if len(body) > panelRows-2 {
			body = body[:panelRows-2]
		}
		// The copy prints its statistics on one line, so the panel would
		// stay one row high and the topology beside it would be cut down
		// to three rows. The panel keeps room for the artwork.
		for len(body) < minArtRows && len(body) < panelRows-2 {
			body = append(body, "")
		}
	}
	panel := panelFrame(m.style, m.panel, body, panelWidth)

	// The artwork is a column to the right of the panel. The two are put
	// together line by line, so the panel keeps its frame and the artwork
	// never sits on top of it. The artwork is exactly as tall as the
	// panel, so no row of it is ever cut in half.
	var art []string
	if artWidth > 0 {
		art = m.art(artWidth, len(panel))
	}
	for i := range panel {
		line := panel[i]
		if i < len(art) {
			line = padRight(line, panelWidth) + art[i]
		}
		b.WriteString(line)
		b.WriteString("\n")
	}

	b.WriteString(m.statusLine(stats, spark, count, err, done))
	return b.String()
}

// minArtRows is the number of rows the artwork beside the panel needs.
//
// A panel that is shorter than this would cut the artwork down to a few
// rows, so the copy panel keeps at least this many rows.
const minArtRows = 9

// The width of the artwork column beside the panel.
//
// nameArtWidth is the width the topology needs for the names of the
// facilities to stay whole. The column is that wide or wider, and the
// panel keeps the rest.
const (
	// nameArtWidth is the width the topology needs so that no facility
	// name is cut in half: a name of 17 characters needs a box of 19
	// around it, and the second box of the row needs the gap the links
	// run through. It is a floor, so a name edited into the scenario
	// file is never cut either.
	nameArtWidth = 48
	// minPanelWidth is the width the panel keeps whatever the terminal is.
	// Below it the artwork column goes and the panel keeps the terminal.
	minPanelWidth = 26
)

// barRow renders the progress bar of the copy.
//
// The fill of the bar is the percentage rclone printed, so the bar shows the
// real progress of the transfer and nothing else.
func (m liveModel) barRow(st Stats, width int) string {
	if width < 8 {
		width = 8
	}
	fraction := 0.0
	if st.Percent != nil {
		fraction = *st.Percent / 100
	}
	percent := 0.0
	if st.Percent != nil {
		percent = *st.Percent
	}

	// The bar takes what is left after the numbers, which are never cut.
	figures := fmt.Sprintf("%3.0f%%", percent)
	if st.Speed != nil {
		figures += "  " + formatRate(*st.Speed)
	}
	if st.ETA != nil {
		figures += "  eta " + formatDuration(int64(st.ETA.Seconds()))
	}
	// The width is counted in cells and not in bytes: the bar is drawn with
	// the block glyphs of the style, and a row measured in bytes comes out
	// a cell short.
	barWidth := width - lipglossWidth(figures) - 2
	if barWidth < 4 {
		barWidth = 4
	}
	return panelBar(m.style, fraction, barWidth) + "  " + figures
}

// panelLines keeps the last lines that fit into the panel.
func (m liveModel) panelLines(lines []string, width, rows int) []string {
	if width < 1 {
		width = 1
	}
	if rows < 1 {
		rows = 1
	}
	if len(lines) > rows {
		lines = lines[len(lines)-rows:]
	}
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		out = append(out, fit(l, width))
	}
	return out
}

// art draws the topology of the facilities next to the panel.
//
// The topology is drawn when there are facilities to show, and the helix
// takes its place when there are none.
func (m liveModel) art(width, height int) []string {
	if width <= 0 || height <= 0 {
		return nil
	}
	phase := float64(m.frames) * 0.12
	// The graph is built from the width the column has, so the boxes are
	// never narrower than the names in them.
	if m.scen != nil {
		graph, links := facilityGraph(m.scen, width)
		if len(graph) > 0 {
			return ui.Topology(graph, links, width, height, phase, m.style)
		}
	}
	return ui.Helix(width, height, phase*1.6, 0.85, m.style)
}

// statusLine renders the line under the panels.
func (m liveModel) statusLine(stats Stats, spark []float64, count int64, err error, done bool) string {
	var parts []string
	if count > 0 {
		parts = append(parts, fmt.Sprintf("%s read", formatSize(count)))
	}
	if stats.Transferred != nil {
		parts = append(parts, formatSize(*stats.Transferred))
	}
	if stats.Percent != nil {
		parts = append(parts, fmt.Sprintf("%.0f%%", *stats.Percent))
	}
	if stats.Speed != nil {
		parts = append(parts, formatRate(*stats.Speed))
	}
	if stats.ETA != nil {
		parts = append(parts, "eta "+formatDuration(int64(stats.ETA.Seconds())))
	}
	if len(spark) > 1 {
		parts = append(parts, ui.Sparkline(spark, 10, m.style))
	}
	if err != nil {
		parts = append(parts, "failed")
	}
	if len(parts) == 0 {
		parts = append(parts, "running")
	}
	if done {
		parts = append(parts, "done")
	}
	parts = append(parts, fmt.Sprintf("spin %.1f", float64(m.frames)*0.12))
	return m.style.Theme.Dim.Render("  " + strings.Join(parts, "  "))
}

// runAnimated runs the animated view of a live command.
//
// The work is done by the given function, which pushes what it read into the
// program. The function returns the error of the rclone call, if it failed.
// The graph is the facility topology drawn next to the panels.
//
// The error of the work is returned to the caller, so a failed rclone call
// still ends in one friendly line and a nonzero exit code.
func runAnimated(w io.Writer, style ui.Style, title, caption, panel string, showBar bool, scen *config.Scenarios, work func(send func(liveMsg), sendStats func(Stats), sendBytes func(int64)) error) error {
	m := liveModel{
		style:   style,
		title:   title,
		caption: caption,
		panel:   panel,
		showBar: showBar,
		state:   &liveState{},
		scen:    scen,
	}
	// The program writes to the terminal itself, the same way the demo
	// scenes do. Handing it an arbitrary writer makes Bubble Tea unable
	// to ask for the size of the window, and the panels would never be
	// told how much room they have.
	p := tea.NewProgram(m, tea.WithAltScreen())
	errc := make(chan error, 1)
	go func() {
		err := work(
			func(msg liveMsg) { p.Send(msg) },
			func(st Stats) { p.Send(statsMsg{stats: st}) },
			func(n int64) { p.Send(bytesMsg{count: n}) },
		)
		errc <- err
		// The error ends the program, so the panels do not stay on the
		// screen when the command is over.
		p.Send(liveMsg{err: err, done: true})
	}()
	_, runErr := p.Run()
	workErr := <-errc
	if workErr != nil {
		return workErr
	}
	return runErr
}

// fit shortens a string to the given number of cells.
func fit(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(s)
}

// padRight fills a string with spaces up to n cells.
func padRight(s string, n int) string {
	if lipgloss.Width(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-lipgloss.Width(s))
}

// lipglossWidth is the number of cells a string takes on the screen.
//
// The width is counted in cells and not in bytes: the Unicode glyphs of the
// show are more than one byte each, and a frame measured in bytes would come
// out far too wide.
func lipglossWidth(s string) int {
	return lipgloss.Width(s)
}

// clipCells shortens a string to at most n cells.
//
// The cut is made on a rune boundary, so a rune is never cut in half.
func clipCells(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= n {
		return s
	}
	return lipgloss.NewStyle().MaxWidth(n).Render(s)
}

// formatSize renders a number of bytes the way the demo scenes do.
func formatSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

// formatRate renders a number of bytes per second.
func formatRate(n int64) string {
	return formatSize(n) + "/s"
}

// formatDuration renders a duration the way the demo scenes do.
func formatDuration(d int64) string {
	if d < 0 {
		d = 0
	}
	switch {
	case d < 60:
		return fmt.Sprintf("%ds", d)
	case d < 3600:
		return fmt.Sprintf("%dm%02ds", d/60, d%60)
	default:
		return fmt.Sprintf("%dh%02dm", d/3600, (d%3600)/60)
	}
}

// facilityGraph builds the topology of the facilities of the scenario, so
// the live view can show where the data is going.
//
// The columns are worked out from the width the column has, the same way
// the demo scene does it: a box is as wide as the name in it, so the number
// of columns follows from the width. A fixed layout would put three boxes
// side by side in a narrow column, and the names would be cut short.
func facilityGraph(scen *config.Scenarios, width int) ([]ui.GraphNode, []ui.GraphLink) {
	if scen == nil {
		return nil, nil
	}
	facilities := make([]config.Facility, 0, len(scen.Facilities))
	for _, f := range scen.Facilities {
		if f.Name == "" {
			continue
		}
		facilities = append(facilities, f)
	}
	columns := graphColumns(facilities, width)

	nodes := make([]ui.GraphNode, 0, len(facilities))
	index := map[string]int{}
	for i, f := range facilities {
		nodes = append(nodes, ui.GraphNode{Label: f.Name, Row: i / columns, Col: i % columns})
		index[f.Name] = i
	}

	// Several files may travel over the same pair of facilities, so the
	// links are grouped by that pair: one line per direction, not one line
	// per file.
	type pair struct{ from, to int }
	seen := map[pair]bool{}
	links := make([]ui.GraphLink, 0)
	for _, t := range scen.Transfers {
		from, ok := index[t.From]
		if !ok {
			continue
		}
		to, ok := index[t.To]
		if !ok {
			continue
		}
		key := pair{from: from, to: to}
		if seen[key] {
			continue
		}
		seen[key] = true
		links = append(links, ui.GraphLink{From: from, To: to})
	}
	return nodes, links
}

// graphColumns is the number of columns of boxes that fit in the given
// width.
//
// A box is as wide as the name in it plus the frame around it, and the gap
// between two boxes is the room the links run through.
func graphColumns(facilities []config.Facility, width int) int {
	if len(facilities) == 0 {
		return 1
	}
	boxWidth := 0
	for _, f := range facilities {
		if w := lipgloss.Width(f.Name) + 4; w > boxWidth {
			boxWidth = w
		}
	}
	columns := (width + 3) / (boxWidth + 3)
	if columns < 1 {
		columns = 1
	}
	if columns > len(facilities) {
		columns = len(facilities)
	}
	return columns
}
