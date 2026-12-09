package config

import (
	"fmt"
	"sort"
)

// GraphNode is one facility of the topology diagram.
//
// The row and the column place the facility on the grid the diagram is
// drawn on: every region gets a column of its own and the facilities of a
// region are stacked in that column.
//
// The type lives here, in the neutral package, so the ui package can draw
// the topology without importing the scenes package and the scenes package
// can build the graph without importing the ui package.
type GraphNode struct {
	Label   string // the name of the facility
	Row     int    // grid row, 0-based
	Col     int    // grid column, 0-based
	Region  string // the region the facility sits in
	Latency int    // the round trip time to the hub, in milliseconds
	Uplink  string // the capacity of the uplink
}

// GraphLink is one directed edge of the topology diagram.
//
// A link joins two nodes of the node slice. When several files travel over
// the same pair of facilities they share one link, and Files counts them.
type GraphLink struct {
	From  int     // index into the node slice
	To    int     // index into the node slice
	Flow  float64 // 0 to 1, how much of the busiest link this one carries
	Label string  // for example "12.4 MiB/s"
	Files int     // how many files travel over this link
	Bytes int64   // how many bytes travel over this link
}

// CopyGraph turns the facilities and the transfers of the copy scene into
// the node and link lists of the topology diagram.
//
// The facilities are grouped by region, so the diagram shows the sites of a
// region together. The links are the directed transfer edges: one link per
// pair of facilities, carrying the traffic of every file that travels
// between them. A pair of facilities that trades files in both directions
// therefore gets two links, one per direction.
func CopyGraph(scen *Scenarios) (nodes []GraphNode, links []GraphLink) {
	if scen == nil {
		return nil, nil
	}
	facilities := make([]Facility, 0, len(scen.Facilities))
	for _, f := range scen.Facilities {
		if f.Name == "" {
			continue
		}
		facilities = append(facilities, f)
	}
	// The order is by region and then by name, so the diagram is the same
	// every time the same scenarios are loaded.
	sort.SliceStable(facilities, func(i, j int) bool {
		if facilities[i].Region != facilities[j].Region {
			return facilities[i].Region < facilities[j].Region
		}
		return facilities[i].Name < facilities[j].Name
	})

	// One column per region, the facilities of a region stacked in it.
	column := -1
	lastRegion := ""
	row := 0
	index := map[string]int{}
	for i, f := range facilities {
		if f.Region != lastRegion {
			column++
			lastRegion = f.Region
			row = 0
		} else {
			row++
		}
		index[f.Name] = i
		nodes = append(nodes, GraphNode{
			Label:   f.Name,
			Row:     row,
			Col:     column,
			Region:  f.Region,
			Latency: f.Latency,
			Uplink:  f.Uplink,
		})
	}

	// The links are the transfer edges, grouped by the pair of facilities.
	type edge struct {
		from, to int
		bytes    int64
		files    int
	}
	edges := map[edge]*edge{}
	var order []edge
	for _, t := range scen.Transfers {
		from, okFrom := index[t.From]
		to, okTo := index[t.To]
		if !okFrom || !okTo || from == to {
			continue
		}
		key := edge{from: from, to: to}
		e, seen := edges[key]
		if !seen {
			e = &edge{from: from, to: to}
			edges[key] = e
			order = append(order, key)
		}
		e.bytes += t.Size
		e.files++
	}
	// The busiest link is the reference for the flow of the others.
	var busiest int64
	for _, key := range order {
		if edges[key].bytes > busiest {
			busiest = edges[key].bytes
		}
	}
	for _, key := range order {
		e := edges[key]
		flow := 0.0
		if busiest > 0 {
			flow = float64(e.bytes) / float64(busiest)
		}
		label := FormatBytes(e.bytes) + "/s"
		if e.files > 1 {
			label = fmt.Sprintf("%d files %s", e.files, label)
		}
		links = append(links, GraphLink{
			From:  e.from,
			To:    e.to,
			Flow:  flow,
			Label: label,
			Files: e.files,
			Bytes: e.bytes,
		})
	}
	return nodes, links
}

// FormatBytes renders a byte count the way the console does.
func FormatBytes(n int64) string {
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
