package scenes

import (
	"strings"
	"testing"
	"unicode/utf8"

	"s3show/internal/config"
)

// runCopy drives the copy scene to its end and returns every event.
func runCopy(t *testing.T, scen *config.Scenarios) []Event {
	t.Helper()
	sim := NewCopy(scen)
	var events []Event
	for i := 0; i < 5000 && !sim.Done(); i++ {
		events = append(events, sim.Advance(120)...)
	}
	if !sim.Done() {
		t.Fatal("the copy scene did not finish")
	}
	return events
}

// TestCopyReachesTheDoneState proves every transfer of the scene ends and
// the scene reports that it is done.
func TestCopyReachesTheDoneState(t *testing.T) {
	scen := config.BuiltIn()
	events := runCopy(t, scen)

	done := 0
	sceneDone := false
	for _, e := range events {
		switch e.Kind {
		case EventTransferDone:
			done++
		case EventSceneDone:
			sceneDone = true
		}
	}
	if done != len(scen.Transfers) {
		t.Errorf("%d transfers finished, want %d", done, len(scen.Transfers))
	}
	if !sceneDone {
		t.Error("the scene did not report that it was done")
	}
}

// TestCopyReportsAChecksumAndAnETag proves every finished transfer carries
// a checksum and an ETag.
func TestCopyReportsAChecksumAndAnETag(t *testing.T) {
	scen := config.BuiltIn()
	events := runCopy(t, scen)

	seen := map[string]bool{}
	for _, e := range events {
		if e.Kind != EventTransferDone {
			continue
		}
		if !strings.Contains(e.Detail, "checksum") {
			t.Errorf("the done event of %q carries no checksum: %q", e.Text, e.Detail)
		}
		if !strings.Contains(e.Detail, "etag") {
			t.Errorf("the done event of %q carries no etag: %q", e.Text, e.Detail)
		}
		seen[e.Text] = true
	}
	if len(seen) != len(scen.Transfers) {
		t.Errorf("%d transfers reported a checksum, want %d", len(seen), len(scen.Transfers))
	}
}

// TestCopyProgressReachesEveryByte proves the transfers move the whole
// file, so the progress bars really fill up.
func TestCopyProgressReachesEveryByte(t *testing.T) {
	scen := config.BuiltIn()
	sim := NewCopy(scen)
	for i := 0; i < 5000 && !sim.Done(); i++ {
		sim.Advance(120)
	}
	progresses := CopyProgress(sim)
	if len(progresses) != len(scen.Transfers) {
		t.Fatalf("the scene reports %d transfers, want %d", len(progresses), len(scen.Transfers))
	}
	for i, p := range progresses {
		if p.Bytes != scen.Transfers[i].Size {
			t.Errorf("the transfer of %q moved %d bytes, want %d",
				p.File, p.Bytes, scen.Transfers[i].Size)
		}
		if p.Percent < 0.999 {
			t.Errorf("the transfer of %q is at %.2f%%, want 100%%", p.File, p.Percent*100)
		}
		if !p.Done {
			t.Errorf("the transfer of %q is not marked as done", p.File)
		}
		if p.Checksum == "" || p.ETag == "" {
			t.Errorf("the transfer of %q carries no checksum or etag", p.File)
		}
	}
}

// TestCopyRetriesWithABackoff proves a transfer that is configured to retry
// really reports the retry and then resumes.
func TestCopyRetriesWithABackoff(t *testing.T) {
	scen := config.BuiltIn()
	events := runCopy(t, scen)

	var retried, cleared bool
	for _, e := range events {
		switch e.Kind {
		case EventRetry:
			retried = true
			if !strings.Contains(e.Detail, "retry") {
				t.Errorf("the retry event does not say so: %q", e.Detail)
			}
			if !strings.Contains(e.Detail, "ms") {
				t.Errorf("the retry event carries no backoff: %q", e.Detail)
			}
		case EventRetryCleared:
			cleared = true
		}
	}
	if !retried {
		t.Error("no transfer reported a retry")
	}
	if !cleared {
		t.Error("no transfer reported that the retry was cleared")
	}
}

// TestCopyMovesTheFilesInParallel proves more than one transfer is on its
// way at the same time.
func TestCopyMovesTheFilesInParallel(t *testing.T) {
	scen := config.BuiltIn()
	sim := NewCopy(scen)
	// The number of transfers that are not finished yet, sampled over
	// time. More than one has to be running at some point.
	busiest := 0
	for i := 0; i < 5000 && !sim.Done(); i++ {
		sim.Advance(120)
		running := 0
		for _, p := range CopyProgress(sim) {
			if !p.Done {
				running++
			}
		}
		if running > busiest {
			busiest = running
		}
	}
	if busiest < 2 {
		t.Errorf("at most %d transfer ran at the same time, want at least 2", busiest)
	}
}

// TestCopyThroughputVaries proves the throughput is not a constant, so a
// sparkline over the run looks like real traffic.
func TestCopyThroughputVaries(t *testing.T) {
	scen := config.BuiltIn()
	sim := NewCopy(scen)
	seen := map[float64]bool{}
	for i := 0; i < 5000 && !sim.Done(); i++ {
		sim.Advance(120)
		for _, p := range CopyProgress(sim) {
			if p.Throughput > 0 {
				seen[p.Throughput] = true
			}
		}
	}
	if len(seen) < 3 {
		t.Errorf("the throughput took %d different values, want at least 3", len(seen))
	}
}

// TestCatStreamsEveryLine proves the cat scene streams the whole file and
// ends cleanly.
func TestCatStreamsEveryLine(t *testing.T) {
	scen := config.BuiltIn()
	content := CatContent(scen, config.DefaultCatFile)
	want := strings.Split(strings.TrimRight(content, "\n"), "\n")

	sim := NewCat(scen, config.DefaultCatFile)
	var got []string
	for i := 0; i < 5000 && !sim.Done(); i++ {
		for _, e := range sim.Advance(120) {
			if e.Kind == EventSceneDone {
				continue
			}
			got = append(got, e.Detail)
		}
	}
	if !sim.Done() {
		t.Fatal("the cat scene did not finish")
	}
	if len(got) != len(want) {
		t.Fatalf("the scene streamed %d lines, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d is %q, want %q", i, got[i], want[i])
		}
	}
}

// TestCatFallsBackToTheTelemetry proves a file that is not in the scenario
// still streams something believable.
func TestCatFallsBackToTheTelemetry(t *testing.T) {
	scen := config.BuiltIn()
	sim := NewCat(scen, "no-such-file")
	lines := 0
	header := ""
	for i := 0; i < 5000 && !sim.Done(); i++ {
		for _, e := range sim.Advance(120) {
			if e.Kind != EventLog {
				continue
			}
			lines++
			if lines == 1 {
				header = e.Detail
			}
		}
	}
	// The fallback streams a header line and then the telemetry.
	if lines != len(scen.Telemetry)+1 {
		t.Errorf("the scene streamed %d lines, want the %d telemetry lines and a header",
			lines, len(scen.Telemetry))
	}
	if !strings.Contains(header, "no-such-file") {
		t.Errorf("the header line does not name the file: %q", header)
	}
}

// TestTreeProducesALinePerEntry proves the tree draws every entry and
// nests them under their parent.
func TestTreeProducesALinePerEntry(t *testing.T) {
	scen := config.BuiltIn()
	lines := TreeLines(scen, "")
	// One line for the root, one for every entry.
	if len(lines) != len(scen.Tree)+1 {
		t.Errorf("the tree has %d lines, want %d", len(lines), len(scen.Tree)+1)
	}
	joined := strings.Join(lines, "\n")
	if strings.Contains(joined, "\n/\n") || strings.HasSuffix(joined, "\n/") {
		t.Error("the tree holds a bare slash line")
	}
	// Every entry shows up.
	for _, e := range scen.Tree {
		name := e.Path
		if i := strings.LastIndex(name, "/"); i >= 0 {
			name = name[i+1:]
		}
		if name == "" {
			continue
		}
		if !strings.Contains(joined, name) {
			t.Errorf("the tree does not hold the entry %q", e.Path)
		}
	}
}

// TestTreeNestsTheEntries proves every entry is drawn at the depth of its
// path, so a file sits under its directory and not at the root.
func TestTreeNestsTheEntries(t *testing.T) {
	scen := config.BuiltIn()
	lines := TreeLines(scen, "")
	// The depth of an entry is the number of separators in its path, so
	// "a/b/c" sits three levels below the root.
	want := map[string]int{}
	for _, e := range scen.Tree {
		key := strings.TrimSuffix(e.Path, "/")
		want[key] = strings.Count(key, "/")
	}
	// The rendered lines carry the path in their indentation, so the tree
	// is walked to find the line of every entry.
	found := 0
	for _, e := range scen.Tree {
		key := strings.TrimSuffix(e.Path, "/")
		depth := want[key]
		// The line holds the name of the entry at the end.
		name := key
		if i := strings.LastIndex(key, "/"); i >= 0 {
			name = key[i+1:]
		}
		for _, l := range lines {
			if !strings.Contains(l, name) {
				continue
			}
			// The branch marker tells where the name starts, and the
			// prefix in front of it is four columns per level. The
			// column is counted in runes, because the vertical bar is
			// three bytes long.
			idx := strings.Index(l, "├── ")
			marker := "├── "
			if j := strings.Index(l, "└── "); j >= 0 && (idx < 0 || j < idx) {
				idx = j
				marker = "└── "
			}
			if idx < 0 {
				continue
			}
			if !strings.HasPrefix(l[idx+len(marker):], name) {
				continue
			}
			column := utf8.RuneCountInString(l[:idx])
			if column/4 != depth {
				continue
			}
			found++
			break
		}
	}
	if found != len(scen.Tree) {
		t.Errorf("%d entries sit at the right depth, want %d", found, len(scen.Tree))
	}
}

// TestTreeNarrowsToADirectory proves the tree scene can show one subtree.
func TestTreeNarrowsToADirectory(t *testing.T) {
	scen := config.BuiltIn()
	lines := TreeLines(scen, "reports/")
	if len(lines) == 0 {
		t.Fatal("the subtree is empty")
	}
	if !strings.HasPrefix(lines[0], "reports/") {
		t.Errorf("the subtree root is %q, want reports/", lines[0])
	}
	// Every entry that belongs to the subtree shows up, and no entry from
	// outside it does.
	inside := []string{
		"december", "facility-report.pdf", "manifest.csv", "checksums.sha256",
		"november", "inventory.parquet", "summary.md",
	}
	outside := []string{"sensor-grid-2026-11-30.parquet", "oslo-index.parquet", "telemetry-2026-12-04.log"}
	joined := strings.Join(lines, "\n")
	for _, name := range inside {
		if !strings.Contains(joined, name) {
			t.Errorf("the subtree misses the entry %q", name)
		}
	}
	for _, name := range outside {
		if strings.Contains(joined, name) {
			t.Errorf("the subtree holds an entry from outside it: %q", name)
		}
	}
}

// TestTreeGrowsBranchByBranch proves the tree scene hands out one branch at
// a time instead of the whole tree at once.
func TestTreeGrowsBranchByBranch(t *testing.T) {
	scen := config.BuiltIn()
	sim := NewTree(scen, "")
	var steps, ticks int
	for i := 0; i < 5000 && !sim.Done(); i++ {
		events := sim.Advance(160)
		ticks++
		if len(events) > 1 {
			// Only the last tick may report the end of the scene.
			if events[len(events)-1].Kind != EventSceneDone {
				t.Errorf("one tick produced %d events, the tree grows branch by branch", len(events))
			}
		}
		steps += len(events)
	}
	if ticks <= 1 {
		t.Error("the whole tree arrived in a single tick")
	}
	if steps < len(scen.Tree) {
		t.Errorf("the tree produced %d lines, want at least %d", steps, len(scen.Tree))
	}
}

// TestFormatBytes proves the byte counts are rendered the way the console
// shows them.
func TestFormatBytes(t *testing.T) {
	cases := map[int64]string{
		0:          "0 B",
		512:        "512 B",
		1024:       "1.0 KiB",
		4812390:    "4.6 MiB",
		137904512:  "131.5 MiB",
		1073741824: "1.0 GiB",
	}
	for in, want := range cases {
		if got := FormatBytes(in); got != want {
			t.Errorf("the size %d is %q, want %q", in, got, want)
		}
	}
}

// TestCopyGraphFollowsTheScenarios proves the topology data follows the
// scenario file, so the diagram always shows the sites that are in play.
func TestCopyGraphFollowsTheScenarios(t *testing.T) {
	scen := config.BuiltIn()
	nodes, links := config.CopyGraph(scen)
	if len(nodes) != len(scen.Facilities) {
		t.Errorf("the graph has %d nodes, want %d", len(nodes), len(scen.Facilities))
	}
	// Several files may travel over the same pair of facilities, so they
	// share one link that counts them.
	files := 0
	for _, l := range links {
		files += l.Files
	}
	if files != len(scen.Transfers) {
		t.Errorf("the links carry %d files, want %d", files, len(scen.Transfers))
	}
	// Every pair of facilities carries at most one link per direction.
	seen := map[[2]int]bool{}
	for _, l := range links {
		key := [2]int{l.From, l.To}
		if seen[key] {
			t.Errorf("the pair %v carries two links in the same direction", key)
		}
		seen[key] = true
	}
	// A pair that trades in both directions shows up twice, once per
	// direction. Each such pair is counted once, so the two directions
	// of one pair are not counted as two pairs.
	both := 0
	for key := range seen {
		reverse := [2]int{key[1], key[0]}
		if key[0] < key[1] && seen[reverse] {
			both++
		}
	}
	if both == 0 {
		t.Error("no pair of facilities carries traffic in both directions")
	}
}
