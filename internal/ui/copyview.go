package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"s3show/internal/config"
	"s3show/internal/scenes"
)

// copyModel is the animated copy scene.
type copyModel struct {
	scen    *config.Scenarios
	theme   Theme
	style   Style
	sim     scenes.Simulation
	bars    []progress.Model
	view    viewport.Model
	log     []string
	history [][]float64
	frames  int
	speed   float64
	width   int
	height  int
	ready   bool
	done    bool
	quit    bool
}

type tickMsg time.Time
type frameMsg time.Time

func (m copyModel) Init() tea.Cmd {
	return tea.Batch(tick(m.speed), frame(m.speed))
}

// tickInterval is the delay between two updates of the animated scenes. The
// speed factor divides it, so a bigger speed means a faster scene.
func tickInterval(speed float64) time.Duration {
	if speed <= 0 {
		speed = 1
	}
	d := time.Duration(float64(60*time.Millisecond) / speed)
	if d < time.Millisecond {
		d = time.Millisecond
	}
	return d
}

func tick(speed float64) tea.Cmd {
	return tea.Tick(tickInterval(speed), func(t time.Time) tea.Msg { return tickMsg(t) })
}

func frame(speed float64) tea.Cmd {
	d := time.Duration(float64(120*time.Millisecond) / speed)
	if d < time.Millisecond {
		d = time.Millisecond
	}
	return tea.Tick(d, func(t time.Time) tea.Msg { return frameMsg(t) })
}

func (m copyModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.ready = true
		m.resize()
		return m, nil
	case tea.KeyMsg:
		if m.done {
			// The scene is over and its last frame is on the screen: any
			// key ends it, so the show can move on.
			return m, tea.Quit
		}
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			m.quit = true
			return m, tea.Quit
		}
		return m, nil
	case progress.FrameMsg:
		// The progress bars animate themselves: they need every frame
		// message, or they stay frozen.
		cmds := make([]tea.Cmd, 0, len(m.bars))
		for i := range m.bars {
			updated, cmd := m.bars[i].Update(msg)
			if bar, ok := updated.(progress.Model); ok {
				m.bars[i] = bar
			}
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
		}
		return m, tea.Batch(cmds...)
	case tickMsg:
		if m.done {
			// The animation is over: the last frame stays on the screen
			// until a key is pressed.
			return m, nil
		}
		events := m.sim.Advance(120)
		for _, e := range events {
			m.log = append(m.log, m.formatEvent(e))
			if len(m.log) > 400 {
				m.log = m.log[len(m.log)-400:]
			}
			if e.Kind == scenes.EventSceneDone {
				m.done = true
			}
		}
		return m, tea.Batch(m.updateBars(), tick(m.speed))
	case frameMsg:
		if m.done {
			return m, nil
		}
		m.frames++
		return m, frame(m.speed)
	}
	return m, nil
}

func (m copyModel) formatEvent(e scenes.Event) string {
	switch e.Kind {
	case scenes.EventRetry:
		return m.theme.Warn.Render("! ") + e.Describe()
	case scenes.EventRetryCleared:
		return m.theme.OK.Render("+ ") + e.Describe()
	case scenes.EventTransferDone:
		return m.theme.OK.Render("* ") + e.Describe()
	case scenes.EventPacket:
		return m.theme.Dim.Render("  ~ ") + e.Describe()
	default:
		return "  " + e.Describe()
	}
}

// updateBars moves the progress bars to the state of the simulation. The
// command it returns drives the animation of the bars, so it must not be
// dropped.
func (m *copyModel) updateBars() tea.Cmd {
	progresses := scenes.CopyProgress(m.sim)
	cmds := make([]tea.Cmd, 0, len(m.bars))
	for i := range m.bars {
		if i >= len(progresses) {
			break
		}
		cmds = append(cmds, m.bars[i].SetPercent(progresses[i].Percent))
	}
	// The throughput history feeds the sparklines of the rows.
	for i, pr := range progresses {
		for len(m.history) <= i {
			m.history = append(m.history, nil)
		}
		h := append(m.history[i], pr.Throughput)
		if len(h) > 32 {
			h = h[len(h)-32:]
		}
		m.history[i] = h
	}
	return tea.Batch(cmds...)
}

// resizeFor lays the copy scene out for a window of the given size.
func (m copyModel) resizeFor(width, height int) copyModel {
	m.width, m.height = width, height
	m.ready = true
	m.resize()
	return m
}

func (m *copyModel) resize() {
	width := m.width
	if width <= 0 {
		width = 80
	}
	height := m.height
	if height <= 0 {
		height = 24
	}
	m.view.Width = width
	m.view.Height = maxInt(3, height/2)
}

// copyBudget is the height budget of the copy scene: it says how many rows
// every part of the view gets. The numbers add up to the height of the
// window, so nothing is ever cut off at the bottom.
type copyBudget struct {
	width       int
	height      int
	transfers   int
	artHeight   int
	consoleRows int
}

// budget splits the window between the transfer rows, the artwork and the
// console.
func (m copyModel) budget() copyBudget {
	w, h := m.width, m.height
	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 24
	}
	lb := copyBudget{width: w, height: h}
	lb.transfers = len(m.scen.Transfers)
	if lb.transfers > 6 {
		lb.transfers = 6
	}
	// A very small window cannot show every transfer.
	if room := h - 6; lb.transfers > room {
		lb.transfers = maxInt(0, room)
	}
	// The header, two gaps and the footer are always there.
	free := h - (5 + lb.transfers)
	if free < 0 {
		free = 0
	}
	// The picture is the point of the show, so it gets its rows first and
	// the console takes what is left. Without this rule a window that is
	// 24 rows high and full of transfers would show no artwork at all.
	//
	// The picture needs three rows for every row of facility boxes, so the
	// panel is at least that tall. When the window has more rows to spare,
	// the picture grows: a taller helix reads better than a tall log.
	need := m.artHeight(h)
	artHeight := need
	if spare := free - 6; spare > need && free-need > 6 {
		artHeight = minInt(free-6, 14)
		if artHeight < need {
			artHeight = need
		}
	}
	if artHeight > free {
		artHeight = free
	}
	lb.artHeight = artHeight
	lb.consoleRows = free - lb.artHeight
	if lb.artHeight < 5 {
		// The artwork does not fit: the console takes its rows.
		lb.artHeight = 0
		lb.consoleRows = free + 1
	}
	return lb
}

// artHeight is the number of rows the picture needs: three rows for every
// row of facility boxes, and never more than the window has.
func (m copyModel) artHeight(height int) int {
	nodes, _ := m.topology()
	if len(nodes) == 0 {
		return 6
	}
	columns := 1
	for _, n := range nodes {
		if n.Col+1 > columns {
			columns = n.Col + 1
		}
	}
	rows := (len(nodes) + columns - 1) / columns
	need := rows * 3
	if need < 6 {
		need = 6
	}
	if need > height {
		need = height
	}
	return need
}

func (m copyModel) View() string {
	if !m.ready {
		return "s3show copy scene\n"
	}
	lb := m.budget()
	var b strings.Builder
	b.WriteString(m.theme.Title.Render("S3SHOW  copy scene"))
	b.WriteString(keyHint(m.theme, m.done))
	b.WriteString("\n\n")

	progresses := scenes.CopyProgress(m.sim)
	for i, pr := range progresses {
		if i >= lb.transfers {
			break
		}
		b.WriteString(m.transferLine(pr, i, lb))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	if lb.artHeight > 0 {
		for _, line := range m.artLines(lb) {
			b.WriteString(line)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	if lb.consoleRows > 0 {
		m.view.Width = lb.width
		m.view.Height = lb.consoleRows
		m.view.SetContent(strings.Join(m.log, "\n"))
		m.view.GotoBottom()
		b.WriteString(m.view.View())
		b.WriteString("\n")
	}
	b.WriteString(m.theme.Dim.Render(fmt.Sprintf("  %d transfers  %d console lines  %s",
		len(progresses), len(m.log), m.phaseLabel())))
	return b.String()
}

// phaseLabel describes the spin of the artwork.
func (m copyModel) phaseLabel() string {
	return fmt.Sprintf("spin %.1f", float64(m.frames)*0.1)
}

// transferLine renders the row of one transfer: the name, the bar, the
// throughput as a sparkline, the rate, the ETA and the state.
func (m copyModel) transferLine(pr scenes.Progress, index int, lb copyBudget) string {
	from, to := "", ""
	if index < len(m.scen.Transfers) {
		from = m.scen.Transfers[index].From
		to = m.scen.Transfers[index].To
	}
	rate := scenes.FormatBytes(int64(pr.Throughput)) + "/s"
	eta := "eta " + pr.ETA
	status := ""
	switch {
	case pr.Done:
		status = "done"
	case pr.Backoff:
		status = "retry " + strconvItoa(pr.Retries)
	}

	labelWidth := 20
	if lb.width < 70 {
		labelWidth = 14
	}
	sparkWidth := 10
	if lb.width < 60 {
		sparkWidth = 0
	}

	// The optional parts are added when there is room for them.
	//
	// The route names the two facilities the file moves between, so it is
	// the last part that goes: the rate and the ETA are dropped first, and
	// the names are never shortened to make the row fit. A route that reads
	// "oslo -> trond..." still says what moves where; a route that reads
	// "oslo -> trondheim" names a facility that is not there.
	route := from + " -> " + to
	tag := ""
	if pr.Done {
		tag = pr.ETag
	}

	fixed := labelWidth + 1 + len(rate) + 1 + len(eta) + 1
	if status != "" {
		fixed += len(status) + 1
	}
	if sparkWidth > 0 {
		fixed += sparkWidth + 1
	}
	barWidth := lb.width - fixed
	if route != "" && barWidth-6 >= lipgloss.Width(route)+1 {
		barWidth -= lipgloss.Width(route) + 1
	} else {
		// The route does not fit beside the bar, so the row gives up the
		// sparkline, the rate and the ETA before it gives up the names.
		// fitRoute returns the bar width that goes with the parts it
		// kept, so the budget is not counted twice.
		route, rate, eta, sparkWidth, barWidth = fitRoute(route, lb.width, labelWidth, status, sparkWidth, rate, eta)
	}
	if tag != "" && barWidth-6 >= lipgloss.Width(tag)+1 {
		barWidth -= lipgloss.Width(tag) + 1
	} else {
		tag = ""
	}
	if barWidth < 6 {
		// The row is too narrow: the sparkline goes first.
		sparkWidth = 0
		barWidth = rowBarWidth(route, lb.width, labelWidth, status, sparkWidth, rate, eta)
	}
	if barWidth < 4 {
		barWidth = 4
	}

	rb := &rowBuilder{width: lb.width}
	// The name of the file is cut with a mark, so the audience sees that
	// it was shortened and does not read the short form as the whole name.
	rb.add(padRight(elide(pr.File, labelWidth), labelWidth))
	rb.add(" ")
	rb.add(m.barFor(index, pr, barWidth))
	rb.add(" ")
	if sparkWidth > 0 && index < len(m.history) {
		rb.add(m.theme.Bar.Render(Sparkline(m.history[index], sparkWidth, m.style)))
		rb.add(" ")
	}
	rb.add(rate)
	rb.add(" ")
	rb.add(eta)
	rb.add(" ")
	if status != "" {
		if pr.Backoff {
			rb.add(m.theme.Warn.Render(status))
		} else {
			rb.add(m.theme.OK.Render(status))
		}
		rb.add(" ")
	}
	if route != "" {
		rb.add(m.theme.Dim.Render(route))
		rb.add(" ")
	}
	if tag != "" {
		rb.add(m.theme.Dim.Render(tag))
	}
	return lipgloss.NewStyle().MaxWidth(lb.width).Render(rb.b.String())
}

// barFor renders the bar of one transfer.
func (m copyModel) barFor(index int, pr scenes.Progress, width int) string {
	if index < len(m.bars) {
		m.bars[index].Width = width
		return m.bars[index].View()
	}
	// The fallback for a model without bars.
	filled := int(pr.Percent * float64(width))
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}
	return strings.Repeat("#", filled) + strings.Repeat(".", width-filled)
}

// artLines draws the topology of the facilities next to the spinning helix.
func (m copyModel) artLines(lb copyBudget) []string {
	topologyWidth := m.topologyWidth()
	helixWidth := lb.width - topologyWidth
	if helixWidth < 8 {
		helixWidth = 0
	}
	nodes, links := m.topology()
	phase := float64(m.frames) * 0.1
	topology := Topology(nodes, links, topologyWidth, lb.artHeight, phase, m.style)
	var helix []string
	if helixWidth > 0 {
		helix = Helix(helixWidth, lb.artHeight, phase*1.6, 0.85, m.style)
	}
	out := make([]string, 0, lb.artHeight)
	for i := 0; i < lb.artHeight; i++ {
		left := ""
		if i < len(topology) {
			left = topology[i]
		}
		left = padRight(clipASCII(left, topologyWidth), topologyWidth)
		right := ""
		if i < len(helix) {
			right = helix[i]
		}
		out = append(out, left+right)
	}
	return out
}

// topology builds the node and link list of the facilities from the
// scenario.
//
// The animated view and the plain transcript both call this, so both show
// the same picture of the network.
func (m copyModel) topology() ([]GraphNode, []GraphLink) {
	return copyGraph(m.scen, scenes.CopyProgress(m.sim), m.topologyWidth())
}

// topologyWidth is the width of the topology panel of the copy view. The
// helix stands beside it.
//
// The topology needs the room for the names of the facilities, so it gets
// the larger share of the width. The helix still gets enough columns to
// read as a molecule.
func (m copyModel) topologyWidth() int {
	w := m.width
	if w <= 0 {
		w = 80
	}
	topologyWidth := w * 3 / 5
	if topologyWidth < 24 {
		topologyWidth = w
	}
	// The helix needs at least 24 columns to look like a helix.
	if helix := w - topologyWidth; helix < 24 {
		topologyWidth = w - 24
	}
	if topologyWidth < 24 {
		topologyWidth = w
	}
	return topologyWidth
}

// copyGraph turns the facilities and the transfers of the copy scene into
// the nodes and the links of the topology picture.
//
// The facilities are spread over the grid in as many columns as fit: two
// of them share a row when their boxes fit side by side with room for the
// links between them. The names are long ("trondheim"), so a single column
// would need three rows per facility and would not fit into a panel that is
// half a terminal high.
//
// The flow of a link is the share of the traffic it carries, so the picture
// follows the transfers while they move.
func copyGraph(scen *config.Scenarios, progresses []scenes.Progress, panelWidth int) ([]GraphNode, []GraphLink) {
	facilities := scen.Facilities
	nodes := make([]GraphNode, 0, len(facilities))
	index := map[string]int{}
	labels := make([]string, 0, len(facilities))
	for _, f := range facilities {
		labels = append(labels, f.Name)
	}
	columns := graphColumns(labels, panelWidth)
	for i, f := range facilities {
		nodes = append(nodes, GraphNode{
			Label: f.Name,
			Row:   i / columns,
			Col:   i % columns,
		})
		index[f.Name] = i
	}

	type routeKey struct{ from, to string }
	var order []routeKey
	moved := map[routeKey]float64{}
	speed := map[routeKey]float64{}
	for i, t := range scen.Transfers {
		if i >= len(progresses) {
			break
		}
		key := routeKey{from: t.From, to: t.To}
		if _, seen := moved[key]; !seen {
			order = append(order, key)
		}
		moved[key] += float64(progresses[i].Bytes)
		speed[key] += progresses[i].Throughput
	}
	best := 0.0
	for _, v := range moved {
		if v > best {
			best = v
		}
	}
	links := make([]GraphLink, 0, len(order))
	for _, key := range order {
		from, okFrom := index[key.from]
		to, okTo := index[key.to]
		if !okFrom || !okTo {
			continue
		}
		flow := 0.0
		if best > 0 {
			flow = moved[key] / best
		}
		links = append(links, GraphLink{
			From:  from,
			To:    to,
			Flow:  flow,
			Label: scenes.FormatBytes(int64(speed[key])) + "/s",
		})
	}
	return nodes, links
}

// graphColumns is the number of columns the facilities are spread over.
//
// Two of them share a row when their boxes fit side by side with a gap for
// the links between them. A panel that is too narrow for two boxes keeps
// them in one column, so a name is never cut.
func graphColumns(labels []string, panelWidth int) int {
	if len(labels) == 0 {
		return 1
	}
	boxWidth := 0
	for _, l := range labels {
		if w := len(l) + 4; w > boxWidth {
			boxWidth = w
		}
	}
	// The gap is the room the links run through.
	columns := (panelWidth + 3) / (boxWidth + 3)
	if columns < 1 {
		columns = 1
	}
	if columns > len(labels) {
		columns = len(labels)
	}
	return columns
}

// rowBuilder puts parts into a line as long as they fit.
type rowBuilder struct {
	b     strings.Builder
	width int
	used  int
}

// add appends a part when it still fits into the line.
func (r *rowBuilder) add(s string) {
	w := visibleWidth(s)
	if r.used+w > r.width {
		return
	}
	r.b.WriteString(s)
	r.used += w
}

// gridPosition places the n-th facility on the grid. Three facilities form
// a triangle, four a square, and more a row of three with a second row
// below it.
// gridPosition places the i-th of n facilities in the topology.
//
// The names of the facilities are long ("dublin-coldstore"), so two of
// them rarely fit side by side in a panel that is half a terminal wide.
// The facilities are therefore spread over as many rows as there are
// names, which keeps every name on its own line and gives the links
// between them room to be drawn.
func gridPosition(i, n int) (row, col int) {
	switch {
	case n <= 1:
		return 0, 0
	case n == 2:
		return i, 0
	default:
		return i, 0
	}
}

// fitRoute makes the row of a transfer fit the width.
//
// The route names the two facilities, so the names are never shortened:
// the row gives up the sparkline, the rate and the ETA instead, in that
// order. A route that does not fit even on its own is dropped, which is
// honest, and a route that fits is shown whole.
//
// It returns the parts of the row and the width left for the bar.
func fitRoute(route string, width, labelWidth int, status string, sparkWidth int, rate, eta string) (string, string, string, int, int) {
	if route == "" {
		return route, rate, eta, sparkWidth, rowBarWidth(route, width, labelWidth, status, sparkWidth, rate, eta)
	}
	// The parts of the row in the order they are given up: first the
	// sparkline, then the rate, then the ETA. Every step keeps the route
	// whole, so the names are never the thing that is shortened.
	for _, drop := range []struct {
		spark int
		rate  bool
		eta   bool
	}{
		{sparkWidth, false, false},
		{0, false, false},
		{0, true, false},
		{0, true, true},
	} {
		r, e := rate, eta
		if drop.rate {
			r = ""
		}
		if drop.eta {
			e = ""
		}
		bar := rowBarWidth(route, width, labelWidth, status, drop.spark, r, e)
		if bar < 6 {
			continue
		}
		return route, r, e, drop.spark, bar
	}
	// The route does not fit even on its own, so it goes.
	return "", rate, eta, sparkWidth, rowBarWidth("", width, labelWidth, status, sparkWidth, rate, eta)
}

// rowBarWidth returns the width of the bar that is left over for a row.
func rowBarWidth(route string, width, labelWidth int, status string, sparkWidth int, rate, eta string) int {
	used := labelWidth + 1
	if rate != "" {
		used += lipgloss.Width(rate) + 1
	}
	if eta != "" {
		used += lipgloss.Width(eta) + 1
	}
	if status != "" {
		used += lipgloss.Width(status) + 1
	}
	if sparkWidth > 0 {
		used += sparkWidth + 1
	}
	if route != "" {
		used += lipgloss.Width(route) + 1
	}
	return width - used
}

// strconvItoa renders a small number without pulling in strconv here.
func strconvItoa(n int) string {
	if n <= 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// RunCopyScene runs the animated copy scene and returns the error of the
// Bubble Tea program.
//
// The unicode flag picks the glyph set of the artwork: the plain ASCII set
// or the Unicode set with rounded corners and blocks.
func RunCopyScene(scen *config.Scenarios, color bool, unicode bool, speed float64) error {
	style := NewStyle(color, unicode)
	m := copyModel{
		scen:  scen,
		theme: style.Theme,
		style: style,
		sim:   scenes.NewCopy(scen),
		bars:  newProgressBars(len(scen.Transfers), color),
		view:  viewport.New(80, 10),
		speed: speed,
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

// newProgressBars builds the bars of the copy scene. The fill characters
// are ASCII, so the bars survive a projector font, and the colours are
// dropped when colour is off.
//
// The fill runs from the colour of the strand to the colour of the accent,
// so a bar in flight reads as a gradient rather than as a flat block.
func newProgressBars(count int, color bool) []progress.Model {
	bars := make([]progress.Model, 0, count)
	for i := 0; i < count; i++ {
		p := progress.New(
			progress.WithWidth(28),
			progress.WithFillCharacters('#', '.'),
			progress.WithoutPercentage(),
		)
		if color {
			p = progress.New(
				progress.WithWidth(28),
				progress.WithFillCharacters('#', '.'),
				progress.WithoutPercentage(),
				progress.WithScaledGradient("#38bdf8", "#c084fc"),
				progress.WithColorProfile(termenv.TrueColor),
			)
		} else {
			// An empty colour means termenv writes no escape sequence.
			p.FullColor = ""
			p.EmptyColor = ""
		}
		bars = append(bars, p)
	}
	return bars
}
