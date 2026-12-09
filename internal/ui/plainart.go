package ui

import (
	"fmt"
	"io"
	"strings"

	"s3show/internal/config"
	"s3show/internal/scenes"
)

// plainArtWidth is the width the static picture is drawn at. It matches the
// 80 column terminal the brief names, so the plain transcript looks the
// same when it is pasted into a document.
const plainArtWidth = 80

// PlainArt writes a static frame of the copy scene: the topology of the
// facilities next to the spinning helix, and one row per transfer with its
// progress bar, its throughput sparkline, the rate and the ETA.
//
// The plain mode is the fallback for a projector that cannot show colour or
// cannot animate, so it has to carry the same picture as the animated view.
// Everything here is plain ASCII with no escape sequences at all.
func PlainArt(w io.Writer, scen *config.Scenarios) {
	sim := scenes.NewCopy(scen)
	// Run the simulation to the end so the bars and the sparklines show
	// real numbers rather than zeros, and sample the throughput on the
	// way so the sparklines have a history to draw. The sample is taken
	// often, because the rate of a transfer changes as the chunks arrive.
	history := make([][]float64, 0, len(scen.Transfers))
	for !sim.Done() {
		for _, e := range sim.Advance(20) {
			if e.Kind != scenes.EventProgress {
				continue
			}
			for i, pr := range scenes.CopyProgress(sim) {
				for len(history) <= i {
					history = append(history, nil)
				}
				h := append(history[i], pr.Throughput)
				if len(h) > 16 {
					h = h[len(h)-16:]
				}
				history[i] = h
			}
		}
	}
	progresses := scenes.CopyProgress(sim)

	// The transfer rows: a bar, a sparkline, the rate and the ETA.
	rows := make([]string, 0, len(progresses))
	for i, pr := range progresses {
		if i >= len(scen.Transfers) {
			break
		}
		t := scen.Transfers[i]
		var samples []float64
		if i < len(history) {
			samples = history[i]
		}
		rows = append(rows, plainTransferRow(pr, samples, t.From, t.To))
	}

	// The topology and the helix, side by side.
	//
	// The panel is as tall as the boxes of the facilities need: every
	// facility has a frame of three rows, so a panel that is shorter cuts
	// the last facilities away.
	topoWidth := plainArtWidth * 3 / 5
	helixWidth := plainArtWidth - topoWidth
	artHeight := 12
	if need := 3 * len(scen.Facilities); need > artHeight {
		artHeight = need
	}
	if artHeight > 24 {
		artHeight = 24
	}
	nodes, links := plainGraph(scen, progresses, topoWidth)
	// The plain transcript is drawn with the ASCII set and no colour, so it
	// holds no escape byte and stays byte for byte what it was.
	plain := NewPlainStyle()
	topology := Topology(nodes, links, topoWidth, artHeight, 0, plain)
	helix := Helix(helixWidth, artHeight, 0, 0.85, plain)

	for i := 0; i < artHeight; i++ {
		left := ""
		if i < len(topology) {
			left = topology[i]
		}
		right := ""
		if i < len(helix) {
			right = helix[i]
		}
		// The picture is indented by two columns, so it is two columns
		// narrower than the terminal.
		line := padRight(clipASCII(left, topoWidth), topoWidth) + right
		fmt.Fprintln(w, "  "+clipASCII(line, plainArtWidth-2))
	}
	for _, r := range rows {
		// A row can be two lines: the route over the payload.
		for _, line := range strings.Split(r, "\n") {
			fmt.Fprintln(w, "  "+clipASCII(line, plainArtWidth-2))
		}
	}
}

// plainTransferRow draws one transfer: its bar, its sparkline, the rate and
// the ETA.
//
// The row is drawn in two lines: the route over the payload. The names of
// the facilities and of the files are long, and cutting them would make
// the picture lie about what moves where.
func plainTransferRow(pr scenes.Progress, samples []float64, from, to string) string {
	const width = plainArtWidth - 2
	label := pr.File
	if len(label) > 24 {
		label = label[:21] + "..."
	}
	speed := scenes.FormatBytes(int64(pr.Throughput)) + "/s"
	eta := "eta " + pr.ETA
	spark := Sparkline(samples, 10, NewPlainStyle())
	bar := asciiBar(pr.Percent, 10)

	// The route over the payload, then the payload with its numbers.
	route := fmt.Sprintf("%s -> %s", from, to)
	row := fmt.Sprintf("%-24s  %s  %10s  %-8s  %s",
		label, bar, speed, eta, spark)
	if len(row) > width {
		row = clipASCII(row, width)
	}
	return fmt.Sprintf("%-40s\n    %s", clipASCII(route, width), row)
}

// asciiBar draws a progress bar in the given number of cells.
func asciiBar(fraction float64, width int) string {
	if width <= 0 {
		return ""
	}
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	filled := int(fraction*float64(width) + 0.5)
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}
	return "[" + strings.Repeat("#", filled) + strings.Repeat(".", width-filled) + "]"
}

// shortLabel shortens a name to fit a column, keeping the last segment of
// a name like "bergen-edge" when it has to be cut.
func shortLabel(name string, max int) string {
	if len(name) <= max {
		return name
	}
	if i := strings.Index(name, "-"); i > 0 && i+1 <= max {
		return name[:i]
	}
	return name[:max]
}

// plainGraph turns the facilities and the transfers into the nodes and the
// links of the topology picture, with the rate of every link measured by
// how much traffic it carries.
//
// It is the same graph the animated view draws, so the plain transcript and
// the animated view show the same picture.
func plainGraph(scen *config.Scenarios, progresses []scenes.Progress, panelWidth int) ([]GraphNode, []GraphLink) {
	return copyGraph(scen, progresses, panelWidth)
}
