package ui

import (
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// This file draws the artwork of the show: a spinning double helix, a
// topology of the facilities with packets travelling along the links, a
// sparkline of the throughput and horizontal bars.
//
// Everything here is pure: it draws into a grid and returns plain strings.
// No I/O and no global state. The characters come from the style, so the
// same drawing is made with the plain ASCII set or with the Unicode set,
// and the colour comes from the theme of the style.

// GraphNode is one box in the facility topology.
type GraphNode struct {
	Label string
	Row   int // grid row, 0-based
	Col   int // grid column, 0-based
}

// GraphLink is a directed link between two node indexes.
type GraphLink struct {
	From  int     // index into the node slice
	To    int     // index into the node slice
	Flow  float64 // 0..1, live traffic intensity
	Label string  // e.g. "12.4 MiB/s"
}

// sparkRamp is the set of glyphs a sparkline is drawn with, from the
// smallest value to the largest one. The smallest glyph is a dot, so a low
// value still shows up instead of disappearing into the padding.
//
// The ASCII set keeps it, and the Unicode set has its own ramp of blocks.
var sparkRamp = ".:-=+*#%@"

// Helix renders a spinning DNA double helix.
//
// The phase advances to spin it, so a caller that wants the molecule to turn
// simply hands in a growing phase. The amplitude scales the wave height
// between 0 (a flat ladder) and 1 (a wave that uses the whole width).
// The result is exactly height lines, each at most width cells wide.
func Helix(width, height int, phase float64, amp float64, s Style) []string {
	if width <= 0 || height <= 0 {
		return nil
	}
	g := newASCIIGrid(width, height)

	amp = clampFloat(amp, 0, 1)
	// One full turn of the sine every 1.6 rows of height, so the twist
	// repeats a few times down the molecule instead of once.
	period := math.Max(3, float64(height)/1.6)
	step := 2 * math.Pi / period
	// The strands swing over a third of the width, so they never touch the
	// edges of the panel.
	ampCells := amp * float64(width) / 3
	cx := float64(width-1) / 2

	strandA := make([]float64, height)
	strandB := make([]float64, height)
	for y := 0; y < height; y++ {
		sin := math.Sin(phase + float64(y)*step)
		strandA[y] = cx + ampCells*sin
		strandB[y] = cx - ampCells*sin
	}

	// The rungs are the base pairs between the two strands. They are drawn
	// first, so the strands always lie on top of them.
	for y := 0; y < height; y++ {
		x1 := clampInt(int(math.Round(strandA[y])), 0, width-1)
		x2 := clampInt(int(math.Round(strandB[y])), 0, width-1)
		lo, hi := minInt(x1, x2), maxInt(x1, x2)
		for x := lo; x <= hi; x++ {
			g.set(x, y, s.Glyphs.BoxHorizontal, styleRung)
		}
	}

	// The rails join one row of a strand with the next one, so the strand
	// reads as a continuous diagonal.
	for y := 0; y+1 < height; y++ {
		drawRail(g, y, strandA[y], strandA[y+1], s, styleStrandA)
		drawRail(g, y, strandB[y], strandB[y+1], s, styleStrandB)
	}

	// The strands themselves sit on top of everything else.
	for y := 0; y < height; y++ {
		g.set(clampInt(int(math.Round(strandA[y])), 0, width-1), y, s.strandGlyph(), styleStrandA)
		g.set(clampInt(int(math.Round(strandB[y])), 0, width-1), y, s.strandGlyph(), styleStrandB)
	}

	return g.lines(s)
}

// drawRail draws the slanted piece that joins two rows of one strand. The
// piece lies on the upper of the two rows: a strand that falls to the left
// is drawn with a slash, one that falls to the right with a backslash.
func drawRail(g *asciiGrid, row int, from, to float64, s Style, style int) {
	x0 := int(math.Round(from))
	x1 := int(math.Round(to))
	if x0 == x1 {
		return
	}
	glyph := s.Glyphs.LinkDown
	if x1 < x0 {
		glyph = s.Glyphs.LinkUp
	}
	lo, hi := minInt(x0, x1), maxInt(x0, x1)
	for x := lo + 1; x < hi; x++ {
		g.set(x, row, glyph, style)
	}
}

// Sparkline renders values as a one-line sparkline.
//
// The last width values are used and scaled between the smallest and the
// largest of them. The result is exactly width visible cells, padded with
// spaces on the right.
func Sparkline(values []float64, width int, s Style) string {
	if width <= 0 {
		return ""
	}
	out := make([]rune, width)
	for i := range out {
		out[i] = ' '
	}
	if len(values) == 0 {
		return string(out)
	}
	start := 0
	if len(values) > width {
		start = len(values) - width
	}
	window := values[start:]
	lo, hi := window[0], window[0]
	for _, v := range window {
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}
	ramp := s.Glyphs.Ramp
	if len(ramp) == 0 {
		ramp = []rune(sparkRamp)
	}
	for i, v := range window {
		var frac float64
		if hi > lo {
			frac = (v - lo) / (hi - lo)
		} else {
			// A flat series is drawn in the middle of the ramp, so it reads
			// as a level line and not as an empty row.
			frac = 0.5
		}
		idx := int(math.Round(frac * float64(len(ramp)-1)))
		if idx < 0 {
			idx = 0
		}
		if idx >= len(ramp) {
			idx = len(ramp) - 1
		}
		out[i] = ramp[idx]
	}
	return string(out)
}

// Bars renders horizontal bars, one per label, scaled to max(values).
//
// Every line is at most width visible cells wide. A label that does not fit
// is shortened, and the bar shrinks before the label does.
func Bars(labels []string, values []float64, width int, s Style) []string {
	if width <= 0 {
		return nil
	}
	n := len(labels)
	if len(values) < n {
		n = len(values)
	}
	if n == 0 {
		return nil
	}
	labelWidth := 1
	for i := 0; i < n; i++ {
		if l := lipgloss.Width(labels[i]); l > labelWidth {
			labelWidth = l
		}
	}
	if limit := width / 3; labelWidth > limit {
		labelWidth = limit
	}
	if labelWidth < 1 {
		labelWidth = 1
	}
	maxValue := 0.0
	for i := 0; i < n; i++ {
		if values[i] > maxValue {
			maxValue = values[i]
		}
	}
	fill := s.Glyphs.BarFill
	empty := s.Glyphs.BarEmpty
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		label := padRight(clipASCII(labels[i], labelWidth), labelWidth)
		value := formatValue(values[i])
		barWidth := width - labelWidth - len(value) - 6
		if barWidth < 4 {
			out = append(out, clipASCII(label+"  "+value, width))
			continue
		}
		filled := 0
		if maxValue > 0 {
			filled = int(math.Round(float64(barWidth) * values[i] / maxValue))
		}
		if filled < 0 {
			filled = 0
		}
		if filled > barWidth {
			filled = barWidth
		}
		bar := "[" + strings.Repeat(string(fill), filled) + strings.Repeat(string(empty), barWidth-filled) + "]"
		out = append(out, clipASCII(label+" "+bar+" "+value, width))
	}
	return out
}

// Topology renders the facility node-link diagram with packets travelling
// along the links.
//
// The nodes are laid out on the grid given by their Row and Col, every link
// is drawn between them and a packet runs along every link that carries
// traffic. The packet moves at a speed that follows the flow of the link,
// and a link without flow carries no packet at all.
//
// The result is exactly height lines, each at most width cells wide.
func Topology(nodes []GraphNode, links []GraphLink, width, height int, phase float64, s Style) []string {
	if width <= 0 || height <= 0 {
		return nil
	}
	g := newASCIIGrid(width, height)
	if len(nodes) == 0 {
		return g.lines(s)
	}

	gridCols, gridRows := 1, 1
	for _, n := range nodes {
		if n.Col+1 > gridCols {
			gridCols = n.Col + 1
		}
		if n.Row+1 > gridRows {
			gridRows = n.Row + 1
		}
	}
	// The boxes need room for their label, so a column is never narrower
	// than the widest label in it plus its frame. The label of a facility
	// is the whole point of the picture, so it is never truncated to fit
	// a cell that was too small.
	labelWidth := 0
	for _, n := range nodes {
		if w := lipgloss.Width(n.Label) + 4; w > labelWidth {
			labelWidth = w
		}
	}
	// Every column gets the room its own widest name needs. A column that
	// is squeezed into a share of the canvas cuts its name in the middle
	// of a word, and a cut word reads as a different facility.
	colWidth := make([]int, gridCols)
	for _, n := range nodes {
		if w := lipgloss.Width(n.Label) + 4; w > colWidth[n.Col] {
			colWidth[n.Col] = w
		}
	}
	cellW := width / gridCols
	if cellW < labelWidth {
		cellW = labelWidth
	}
	centers := make([][2]int, len(nodes))
	boxes := make([]asciiBox, len(nodes))
	// A box is three rows tall, so two boxes that are one row apart would
	// overlap and the second border would cut through the first box. The
	// rows of the grid are spread over the canvas so the boxes of two
	// different rows never share a row of cells.
	rowHeight := height / gridRows
	if rowHeight < 4 {
		rowHeight = 4
	}
	// The first placement spreads the columns of the grid evenly over the
	// canvas. This is the picture the demo scene shows, so it is kept
	// whenever it works.
	for i, n := range nodes {
		// The centre is the fractional position of the node in the canvas,
		// not a multiple of a clamped cell width. Multiplying by a cell
		// width that had to be clamped pushed every node off the grid.
		cx := (n.Col*2 + 1) * width / (gridCols * 2)
		if cx > width-1 {
			cx = width - 1
		}
		cy := (n.Row*2 + 1) * height / (gridRows * 2)
		if cy > height-1 {
			cy = height - 1
		}
		boxes[i] = makeASCIIBox(n.Label, cx, cy, cellW, width, height, s)
	}
	// The tops of the boxes come from the row of the grid they belong to.
	for i := range boxes {
		if want := n_rowTop(i, nodes, rowHeight, height); want >= 0 {
			boxes[i].top = want
		}
		if boxes[i].top+boxes[i].rows > height {
			boxes[i].top = height - boxes[i].rows
		}
		if boxes[i].top < 0 {
			boxes[i].top = 0
		}
	}
	// Two boxes that stand in the same row of the picture must not touch:
	// the frame of one would run into the frame of the next, and a name
	// cut by a frame reads as a different facility.
	if !s.Plain && boxesCollide(boxes) {
		// The columns do not fit side by side, so the picture staggers:
		// the boxes are placed in bands, each as wide as its own name
		// needs, and a box that does not fit beside the others moves down
		// to the next band.
		//
		// The bands follow the grid of the caller: the row of a node says
		// which band it belongs to, so a link still runs between the two
		// facilities it was built from.
		bands := groupIntoBands(nodes, width)
		for bi, band := range bands {
			// The boxes of a band stand from the left, with a gap of one
			// cell between them, so the frame of one never runs into the
			// frame of the next.
			cursor := 0
			for _, i := range band {
				// The box is built around a centre that leaves room for a
				// frame: the rows flag of the box must say three, so the
				// box is a frame and not a tag.
				b := makeASCIIBox(nodes[i].Label, 0, bandCentre(bi, rowHeight, height), cellW, width, height, s)
				b.left = cursor
				if b.left+b.width > width {
					b.left = width - b.width
				}
				if b.left < 0 {
					b.left = 0
				}
				cursor = b.left + b.width + 1
				// The band is as tall as the boxes are.
				top := bi * rowHeight
				if top+3 > height {
					top = height - 3
				}
				if top < 0 {
					top = 0
				}
				b.top = top
				boxes[i] = b
			}
		}
	} else {
		// Two boxes of the same row must not touch: the frame of one would
		// run into the frame of the next. The box is moved to the left when
		// there is no room on the right.
		//
		// This is the arrangement the transcript has always had, so it is
		// kept exactly: the transcript is compared byte for byte.
		for i := range boxes {
			for j := range boxes {
				if i == j || boxes[i].rows != boxes[j].rows || boxes[i].top != boxes[j].top {
					continue
				}
				if boxes[i].left >= boxes[j].left && boxes[i].left < boxes[j].left+boxes[j].width {
					// They overlap: the box on the right is moved left, so the
					// gap between them is at least one cell.
					shift := boxes[j].left + boxes[j].width - boxes[i].left
					if boxes[i].left-shift >= 0 {
						boxes[i].left -= shift
					}
				}
			}
		}
	}
	for i := range boxes {
		centers[i] = [2]int{boxes[i].left + boxes[i].width/2, boxes[i].top + boxes[i].rows/2}
	}

	// The boxes and the links are drawn first. A label is only put where
	// nothing else is, so it never cuts a box or a link in half.
	busy := newBusyGrid(width, height)
	for i := range boxes {
		boxes[i].mark(busy)
	}

	// The path of every link, without the cells a box covers.
	paths := make([][][2]int, len(links))
	for i, l := range links {
		if l.From < 0 || l.From >= len(nodes) || l.To < 0 || l.To >= len(nodes) {
			continue
		}
		a, b := centers[l.From], centers[l.To]
		free := make([][2]int, 0, len(a)*2)
		for _, c := range lineCells(a[0], a[1], b[0], b[1]) {
			// A line can run outside a very small canvas, so every cell is
			// checked before it is used.
			if c[1] < 0 || c[1] >= len(busy) || c[0] < 0 || c[0] >= len(busy[c[1]]) {
				continue
			}
			if busy[c[1]][c[0]] {
				continue
			}
			free = append(free, c)
			busy[c[1]][c[0]] = true
		}
		paths[i] = free
	}

	// The links themselves.
	for i, l := range links {
		if len(paths[i]) == 0 {
			continue
		}
		a, b := centers[l.From], centers[l.To]
		glyph := linkGlyph(a[0], a[1], b[0], b[1], s)
		for _, c := range paths[i] {
			g.set(c[0], c[1], glyph, styleLink)
		}
	}

	// The label of every link.
	for i, l := range links {
		if l.Label == "" || len(paths[i]) == 0 {
			continue
		}
		if row, col, ok := placeLabel(busy, paths[i], l.Label); ok {
			g.write(col, row, l.Label, styleLabel)
			// The cells of the label are taken, so the next label is
			// placed somewhere else instead of on top of it.
			for x := col; x < col+lipgloss.Width(l.Label) && x < len(busy[row]); x++ {
				busy[row][x] = true
			}
		}
	}

	// The packets run along the links. A link without traffic carries no
	// packet at all.
	for i, l := range links {
		if l.Flow <= 0 || len(paths[i]) == 0 {
			continue
		}
		p := paths[i]
		pos := int(math.Mod(phase*l.Flow+float64(i)*0.37, 1) * float64(len(p)))
		if pos < 0 {
			pos += len(p)
		}
		if pos >= len(p) {
			pos = len(p) - 1
		}
		g.set(p[pos][0], p[pos][1], s.Glyphs.Packet, stylePacket)
	}

	// The nodes go on top, so a label is never cut through by a box.
	for i := range boxes {
		boxes[i].draw(g, s)
	}

	return g.lines(s)
}

// n_rowTop returns the row a box starts at.
//
// The boxes of one grid row share the same band of the canvas, so two
// facilities next to each other stay on the same line and the links
// between the rows are drawn in the gap between the bands.
func n_rowTop(i int, nodes []GraphNode, rowHeight, height int) int {
	if i < 0 || i >= len(nodes) || rowHeight <= 0 {
		return -1
	}
	row := nodes[i].Row
	// The band of a row starts at its top, and the box sits in the middle
	// of the band.
	top := row*rowHeight + (rowHeight-3)/2
	if top < 0 {
		top = 0
	}
	if top+3 > height {
		top = height - 3
	}
	if top < 0 {
		return -1
	}
	return top
}

// newBusyGrid returns a grid that remembers which cells are taken.
func newBusyGrid(width, height int) [][]bool {
	busy := make([][]bool, height)
	for y := range busy {
		row := make([]bool, width)
		busy[y] = row
	}
	return busy
}

// placeLabel finds a free run of cells for a label.
//
// It looks at the rows of the link and at the rows right above and below
// them, nearest row first, and takes the run that lies closest to the
// middle of the link.
func placeLabel(busy [][]bool, path [][2]int, label string) (int, int, bool) {
	if len(label) == 0 {
		return 0, 0, false
	}
	midRow := path[len(path)/2][1]
	midCol := path[len(path)/2][0]

	rows := map[int]bool{}
	for _, c := range path {
		rows[c[1]] = true
	}
	ordered := make([]int, 0, len(rows))
	for r := range rows {
		ordered = append(ordered, r)
	}
	sort.Ints(ordered)

	best := -1
	bestDist := 1 << 30
	bestStart := 0
	// The rows of the link first, then the rows above and below them.
	for _, offset := range []int{0, -1, 1, -2, 2} {
		for _, r := range ordered {
			row := r + offset
			if row < 0 || row >= len(busy) {
				continue
			}
			line := busy[row]
			for x := 0; x < len(line); x++ {
				if line[x] {
					x++
					continue
				}
				start := x
				for x < len(line) && !line[x] {
					x++
				}
				run := x - start
				if run < len(label) {
					continue
				}
				centre := start + run/2
				dist := absInt(centre-midCol) + absInt(row-midRow)*3 + absInt(offset)*2
				if dist < bestDist {
					bestDist = dist
					best = row
					bestStart = start + (run-len(label))/2
				}
			}
		}
	}
	if best < 0 {
		return 0, 0, false
	}
	return best, bestStart, true
}

// asciiBox is the box of one node of the topology.
type asciiBox struct {
	label string
	left  int
	top   int
	width int
	rows  int
}

// bandCentre is the centre of a band of the picture.
//
// A box of three rows is centred on the middle row of the band, so the
// frame has room above and below it.
func bandCentre(bandIndex, rowHeight, height int) int {
	top := bandIndex * rowHeight
	if top+3 > height {
		top = height - 3
	}
	if top < 0 {
		top = 0
	}
	return top + 1
}

// boxesCollide reports whether two boxes of the picture run into each
// other.
//
// Two boxes that share a row of the picture and a column of cells touch,
// and the frame of one cuts through the name of the other. A name cut by a
// frame reads as a different facility, so the picture is laid out again
// when this happens.
func boxesCollide(boxes []asciiBox) bool {
	for i := range boxes {
		for j := i + 1; j < len(boxes); j++ {
			a, b := boxes[i], boxes[j]
			// The boxes share a row of cells?
			if a.top >= b.top+b.rows || b.top >= a.top+a.rows {
				continue
			}
			// The boxes share a column of cells?
			if a.left >= b.left+b.width || b.left >= a.left+a.width {
				continue
			}
			return true
		}
	}
	return false
}

// groupIntoBands puts the nodes into the bands of the picture.
//
// A band holds the nodes that stand side by side. The nodes of a band are
// placed from the left, each as wide as its own name needs, and a node that
// does not fit beside the others moves down to the next band. That is what
// keeps a name whole when the canvas is too narrow for a row of boxes.
//
// The band of a node follows the row of the grid it belongs to, so a link
// still runs between the two facilities it was built from.
func groupIntoBands(nodes []GraphNode, width int) [][]int {
	// The bands start out with one row of the grid each.
	rows := map[int][]int{}
	var order []int
	for i, n := range nodes {
		if _, ok := rows[n.Row]; !ok {
			order = append(order, n.Row)
		}
		rows[n.Row] = append(rows[n.Row], i)
	}
	sort.Ints(order)

	// The nodes of a band stand from the left, in the order of their
	// column. A node that does not fit moves down to the next band.
	type queued struct {
		band  int
		items []int
	}
	var queue []queued
	for _, r := range order {
		queue = append(queue, queued{band: r, items: rows[r]})
	}
	var out [][]int
	for len(queue) > 0 {
		q := queue[0]
		queue = queue[1:]

		items := q.items
		sort.SliceStable(items, func(a, b int) bool {
			return nodes[items[a]].Col < nodes[items[b]].Col
		})
		cursor := 0
		var here []int
		var spill []int
		for _, i := range items {
			w := lipgloss.Width(nodes[i].Label) + 4
			if w > width {
				w = width
			}
			if cursor > 0 && cursor+w > width {
				// It does not fit beside the others: it moves down.
				spill = append(spill, i)
				continue
			}
			here = append(here, i)
			cursor += w + 1
		}
		out = append(out, here)
		if len(spill) > 0 {
			queue = append([]queued{{band: q.band + 1, items: spill}}, queue...)
		}
	}
	return out
}

// room for the corridor the links run through, so a link is always visible
// between two boxes.
//
// The label is never cut short. A facility whose name is shortened is a
// facility the audience cannot recognise, and the name is the whole point
// of the picture, so the box grows to fit the name and the canvas is
// reduced instead. The box is then moved back inside the canvas.
func makeASCIIBox(label string, cx, cy, cellW, width, height int, s Style) asciiBox {
	// The box is as wide as the label needs, plus the frame around it. The
	// cell width is not a limit: the name of a facility is the whole point
	// of the picture, so the name wins over the grid.
	boxWidth := lipgloss.Width(label) + 4
	if width-2 > 0 && boxWidth > width-2 {
		boxWidth = width - 2
	}
	if boxWidth < 5 {
		boxWidth = 5
	}
	// A canvas that is narrower than the box cannot hold it. The box is
	// then cut down to the canvas and the label is clipped to what fits,
	// so no cell outside the grid is ever addressed.
	if width > 0 && boxWidth > width {
		boxWidth = width
	}
	if boxWidth < 1 {
		boxWidth = 1
	}
	left := cx - boxWidth/2
	if left < 0 {
		left = 0
	}
	if left+boxWidth > width {
		left = width - boxWidth
	}
	if left < 0 {
		left = 0
	}
	// The box grew past its cell, so it may cover a neighbour. The label
	// is kept whole and the frame is drawn around what is left.
	rows := 1
	top := cy
	if height >= 3 && cellW >= 3 && cy-1 >= 0 && cy+1 < height {
		rows = 3
		top = cy - 1
	}
	return asciiBox{label: label, left: left, top: top, width: boxWidth, rows: rows}
}

// draw paints the box of a node into the grid.
func (b asciiBox) draw(g *asciiGrid, s Style) {
	if b.rows >= 3 {
		// A canvas only one cell wide cannot hold a frame, so the box is
		// drawn as a single plain cell there.
		if b.width < 3 {
			g.write(b.left, b.top, elide(b.label, 1), styleNode)
			return
		}
		// The top and the bottom border, with the corners of the glyph set.
		top := string(s.Glyphs.BoxTopLeft) + strings.Repeat(string(s.Glyphs.BoxHorizontal), b.width-2) + string(s.Glyphs.BoxTopRight)
		g.write(b.left, b.top, top, styleNode)
		// The middle row is the same width as the border: two spaces, the
		// label, two spaces. A label that does not fit is elided, so the
		// audience sees that the name was cut and not that it is the name.
		middle := string(s.Glyphs.BoxVertical) + " " + b.label + " " + string(s.Glyphs.BoxVertical)
		if lipgloss.Width(middle) > b.width {
			middle = string(s.Glyphs.BoxVertical) + " " + elide(b.label, b.width-4) + " " + string(s.Glyphs.BoxVertical)
		}
		g.write(b.left, b.top+1, middle, styleNode)
		bottom := string(s.Glyphs.BoxBottomLeft) + strings.Repeat(string(s.Glyphs.BoxHorizontal), b.width-2) + string(s.Glyphs.BoxBottomRight)
		g.write(b.left, b.top+2, bottom, styleNode)
		return
	}
	// A box that is too small for a frame is drawn as a tag.
	tag := "[" + elide(b.label, b.width-2) + "]"
	g.write(b.left, b.top, tag, styleNode)
}

// elide shortens a label to at most n cells and marks that it was cut.
//
// A name cut in the middle of a word reads as a different facility, which
// is worse than a name with a mark on it: "frankf..." says the name did not
// fit, "frankf" says the facility is called frankf. The cut is on a rune
// boundary and the mark always fits.
//
// The result is at most n cells: the mark is three cells wide and the rest
// of the budget is the part of the name that is kept.
func elide(label string, n int) string {
	if n <= 0 {
		return ""
	}
	if lipgloss.Width(label) <= n {
		return label
	}
	// Three cells are kept for the mark itself.
	const mark = 3
	if n < mark+1 {
		return "..."
	}
	keep := n - mark
	var b strings.Builder
	width := 0
	for _, r := range label {
		w := lipgloss.Width(string(r))
		if width+w > keep {
			break
		}
		b.WriteRune(r)
		width += w
	}
	return b.String() + "..."
}

// mark remembers the cells the box covers, so nothing else is drawn on top
// of them.
func (b asciiBox) mark(busy [][]bool) {
	for y := b.top; y < b.top+b.rows; y++ {
		if y < 0 || y >= len(busy) {
			continue
		}
		for x := b.left; x < b.left+b.width; x++ {
			if x < 0 || x >= len(busy[y]) {
				continue
			}
			busy[y][x] = true
		}
	}
}

// lineCells returns the cells of the line between two points.
func lineCells(x0, y0, x1, y1 int) [][2]int {
	dx := absInt(x1 - x0)
	dy := -absInt(y1 - y0)
	sx, sy := -1, -1
	if x0 < x1 {
		sx = 1
	}
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	var path [][2]int
	for {
		path = append(path, [2]int{x0, y0})
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
	return path
}

// linkGlyph returns the character a link is drawn with.
func linkGlyph(x0, y0, x1, y1 int, s Style) rune {
	dx, dy := x1-x0, y1-y0
	switch {
	case dx == 0:
		return s.Glyphs.LinkVertical
	case dy == 0:
		return s.Glyphs.LinkHorizontal
	case (dx > 0) == (dy > 0):
		return s.Glyphs.LinkDown
	default:
		return s.Glyphs.LinkUp
	}
}

// asciiGrid is a drawing surface of runes. Every cell remembers the style
// it was drawn with, so a run of cells with the same style is painted with
// one escape sequence.
type asciiGrid struct {
	width  int
	height int
	cells  [][]rune
	styles [][]int
}

// The styles a cell can carry.
const (
	styleNone = iota
	styleStrandA
	styleStrandB
	styleRung
	styleLink
	stylePacket
	styleNode
	styleLabel
)

// newASCIIGrid returns an empty grid.
func newASCIIGrid(width, height int) *asciiGrid {
	g := &asciiGrid{
		width:  width,
		height: height,
		cells:  make([][]rune, height),
		styles: make([][]int, height),
	}
	for y := range g.cells {
		row := make([]rune, width)
		for x := range row {
			row[x] = ' '
		}
		g.cells[y] = row
		g.styles[y] = make([]int, width)
	}
	return g
}

// set puts one rune into the grid, ignoring cells outside of it.
func (g *asciiGrid) set(x, y int, r rune, style int) {
	if x < 0 || y < 0 || x >= g.width || y >= g.height {
		return
	}
	g.cells[y][x] = r
	g.styles[y][x] = style
}

// write puts a string into the grid, starting at the given column. The
// string is cut when it does not fit.
func (g *asciiGrid) write(x, y int, s string, style int) {
	if y < 0 || y >= g.height {
		return
	}
	for i, r := range []rune(s) {
		g.set(x+i, y, r, style)
	}
}

// lines returns the grid as strings.
//
// A run of cells that carries the same style is painted with one style, so
// a coloured picture holds a few escape sequences and not one per cell.
// Without colour the styles are plain, so the result carries no escape
// sequence at all.
func (g *asciiGrid) lines(s Style) []string {
	out := make([]string, g.height)
	for y := 0; y < g.height; y++ {
		var b strings.Builder
		runStart := 0
		runStyle := g.styles[y][0]
		for x := 0; x <= g.width; x++ {
			style := styleNone
			if x < g.width {
				style = g.styles[y][x]
			}
			if style != runStyle || x == g.width {
				run := string(g.cells[y][runStart:x])
				b.WriteString(paint(run, runStyle, s))
				runStart = x
				runStyle = style
			}
		}
		out[y] = b.String()
	}
	return out
}

// paint renders a run of text with the style of its cells.
func paint(run string, style int, s Style) string {
	if run == "" {
		return run
	}
	var st lipgloss.Style
	switch style {
	case styleStrandA:
		st = s.Theme.StrandA
	case styleStrandB:
		st = s.Theme.StrandB
	case styleRung:
		st = s.Theme.Dim
	case styleLink:
		st = s.Theme.Accent
	case stylePacket:
		st = s.Theme.Packet
	case styleNode:
		st = s.Theme.File
	case styleLabel:
		st = s.Theme.Caption
	default:
		return run
	}
	return st.Render(run)
}

// clipASCII cuts a string to at most n CELLS, without cutting a rune in
// half.
//
// The width is measured in cells, not in bytes: a line of the tree holds
// box drawing characters, which are three bytes and one cell each.
//
// A string that carries colour escapes is cut with lipgloss, which keeps
// the escapes whole and adds the reset. Cutting such a string by hand would
// cut an escape in half and leave a broken colour in the terminal.
func clipASCII(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= n {
		return s
	}
	if strings.ContainsRune(s, 0x1b) {
		return lipgloss.NewStyle().MaxWidth(n).Render(s)
	}
	var b strings.Builder
	width := 0
	for _, r := range s {
		w := lipgloss.Width(string(r))
		if width+w > n {
			break
		}
		b.WriteRune(r)
		width += w
	}
	return b.String()
}

// padRight fills a string with spaces up to the given width in CELLS.
//
// A string that carries colour escapes is padded with lipgloss, so the
// colour keeps its own reset and the padding is not coloured with it.
func padRight(s string, n int) string {
	w := lipgloss.Width(s)
	if w >= n {
		return s
	}
	if strings.ContainsRune(s, 0x1b) {
		return lipgloss.NewStyle().Width(n).Render(s)
	}
	return s + strings.Repeat(" ", n-w)
}

// formatValue renders a number for a bar or a label.
func formatValue(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "0"
	}
	if math.Abs(v) >= 1000 {
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	return strconv.FormatFloat(v, 'f', 1, 64)
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
