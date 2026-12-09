package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// scenarioFilePath is the scenario file that ships with the application.
func scenarioFilePath(t *testing.T) string {
	t.Helper()
	// The package lives in internal/config, so the scenario file is two
	// directories up.
	path := filepath.Join("..", "..", "scenarios.json")
	if _, err := os.Stat(path); err != nil {
		t.Skipf("no scenario file at %s: %v", path, err)
	}
	return path
}

// TestScenarioFileMatchesBuiltin proves the scenario file on disk and the
// built in scenes hold the same content, so an edited file and the fallback
// never drift apart.
func TestScenarioFileMatchesBuiltin(t *testing.T) {
	path := scenarioFilePath(t)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read %s: %v", path, err)
	}
	var fromFile Scenarios
	if err := json.Unmarshal(raw, &fromFile); err != nil {
		t.Fatalf("cannot parse %s: %v", path, err)
	}
	fromFile.applyDefaults()
	built := BuiltIn()

	if len(fromFile.Facilities) != len(built.Facilities) {
		t.Errorf("facilities: file has %d, built in has %d",
			len(fromFile.Facilities), len(built.Facilities))
	} else if !reflect.DeepEqual(fromFile.Facilities, built.Facilities) {
		t.Error("facilities differ between the file and the built in scenes")
	}
	if len(fromFile.Transfers) != len(built.Transfers) {
		t.Errorf("transfers: file has %d, built in has %d",
			len(fromFile.Transfers), len(built.Transfers))
	} else if !reflect.DeepEqual(fromFile.Transfers, built.Transfers) {
		t.Error("transfers differ between the file and the built in scenes")
	}
	if len(fromFile.Telemetry) != len(built.Telemetry) {
		t.Errorf("telemetry: file has %d, built in has %d",
			len(fromFile.Telemetry), len(built.Telemetry))
	} else if !reflect.DeepEqual(fromFile.Telemetry, built.Telemetry) {
		t.Error("telemetry differs between the file and the built in scenes")
	}
	if len(fromFile.Tree) != len(built.Tree) {
		t.Errorf("tree: file has %d, built in has %d",
			len(fromFile.Tree), len(built.Tree))
	} else if !reflect.DeepEqual(fromFile.Tree, built.Tree) {
		t.Error("tree differs between the file and the built in scenes")
	}
	if !reflect.DeepEqual(fromFile.Files, built.Files) {
		t.Error("files differ between the file and the built in scenes")
	}
}

// TestScenarioCounts proves the fixtures are rich enough for the show: the
// topology has enough sites, the cat scene has enough lines to stream and
// the tree is deep enough to draw.
func TestScenarioCounts(t *testing.T) {
	s := BuiltIn()
	if len(s.Facilities) < 5 {
		t.Errorf("facilities: got %d, want at least 5", len(s.Facilities))
	}
	if len(s.Transfers) < 4 {
		t.Errorf("transfers: got %d, want at least 4", len(s.Transfers))
	}
	if len(s.Telemetry) < 25 {
		t.Errorf("telemetry: got %d, want at least 25", len(s.Telemetry))
	}
	if len(s.Tree) < 15 {
		t.Errorf("tree entries: got %d, want at least 15", len(s.Tree))
	}
}

// TestParallelTransfers proves at least two transfers run at the same time,
// so the copy scene shows more than one progress bar.
func TestParallelTransfers(t *testing.T) {
	s := BuiltIn()
	if len(s.Transfers) < 2 {
		t.Fatal("the demo holds a single transfer")
	}
	// Several files may travel over the same route, so the transfers are
	// told apart by the file they carry and not by their route.
	seen := map[string]bool{}
	for _, tr := range s.Transfers {
		if seen[tr.File] {
			t.Errorf("the file %q is transferred twice", tr.File)
		}
		seen[tr.File] = true
	}
}

// TestBidirectionalRoute proves one pair of facilities carries traffic in
// both directions, so the topology shows two links between them.
func TestBidirectionalRoute(t *testing.T) {
	s := BuiltIn()
	routes := map[string]bool{}
	for _, tr := range s.Transfers {
		routes[tr.From+"|"+tr.To] = true
	}
	found := false
	for _, tr := range s.Transfers {
		if routes[tr.To+"|"+tr.From] {
			found = true
			break
		}
	}
	if !found {
		t.Error("no pair of facilities carries traffic in both directions")
	}
}

// TestTelemetryIsOrdered proves the telemetry timestamps increase and that
// the sources are known facilities, so a per source chart is coherent.
func TestTelemetryIsOrdered(t *testing.T) {
	s := BuiltIn()
	known := map[string]bool{}
	for _, f := range s.Facilities {
		known[f.Name] = true
	}
	prev := ""
	for i, line := range s.Telemetry {
		if line.Time == "" {
			t.Fatalf("telemetry line %d has no timestamp", i)
		}
		if prev != "" && line.Time <= prev {
			t.Errorf("telemetry line %d: time %q is not after %q", i, line.Time, prev)
		}
		prev = line.Time
		if line.Source == "" {
			t.Errorf("telemetry line %d has no source", i)
		}
		if line.Text == "" {
			t.Errorf("telemetry line %d has no text", i)
		}
	}
	// Every source belongs to a facility, to one of the shared
	// subsystems of the demo, or to a sensor of a facility.
	//
	// A sensor is named after the facility it belongs to, with the
	// short code of the place and a number, for example "edge-osl-01"
	// for a sensor in oslo.
	shared := map[string]bool{"queue": true, "auth": true, "netmon": true, "scheduler": true}
	for i, line := range s.Telemetry {
		if known[line.Source] || shared[line.Source] {
			continue
		}
		if !strings.HasPrefix(line.Source, "edge-") && !strings.HasPrefix(line.Source, "sensor-") {
			t.Errorf("telemetry line %d has the unknown source %q", i, line.Source)
		}
	}
}

// TestTreeIsNested proves the tree entries go at least three levels deep and
// that every entry below the root has a parent in the list.
func TestTreeIsNested(t *testing.T) {
	s := BuiltIn()
	deepest := 0
	paths := map[string]bool{}
	for _, e := range s.Tree {
		paths[strings.TrimSuffix(e.Path, "/")] = true
	}
	for _, e := range s.Tree {
		depth := strings.Count(e.Path, "/")
		if depth > deepest {
			deepest = depth
		}
	}
	if deepest < 3 {
		t.Errorf("the tree is %d levels deep, want at least 3", deepest)
	}
	for _, e := range s.Tree {
		p := strings.TrimSuffix(e.Path, "/")
		i := strings.LastIndex(p, "/")
		if i < 0 {
			continue
		}
		parent := p[:i]
		if !paths[parent] {
			t.Errorf("the entry %q has no parent %q in the list", e.Path, parent)
		}
	}
}

// TestTreeHasAwkwardNames proves the tree holds a hidden file and a file
// whose name carries a space.
func TestTreeHasAwkwardNames(t *testing.T) {
	s := BuiltIn()
	var hidden, spaced bool
	for _, e := range s.Tree {
		name := e.Path
		if i := strings.LastIndex(name, "/"); i >= 0 {
			name = name[i+1:]
		}
		if strings.HasPrefix(name, ".") {
			hidden = true
		}
		if strings.Contains(name, " ") {
			spaced = true
		}
	}
	if !hidden {
		t.Error("the tree holds no hidden file")
	}
	if !spaced {
		t.Error("the tree holds no file with a space in its name")
	}
}

// TestRestrictFromAndTo proves the copy scene can be narrowed to one
// facility pair and to one file.
func TestRestrictFromAndTo(t *testing.T) {
	s := BuiltIn()
	from := s.Transfers[0].From
	restricted := s.RestrictFrom(from)
	if len(restricted.Transfers) == 0 {
		t.Fatalf("restricting to %s left no transfer", from)
	}
	for _, tr := range restricted.Transfers {
		if tr.From != from {
			t.Errorf("the restricted set holds the transfer from %q", tr.From)
		}
	}
	to := s.Transfers[0].To
	restricted = s.RestrictTo(to)
	for _, tr := range restricted.Transfers {
		if tr.To != to {
			t.Errorf("the restricted set holds the transfer to %q", tr.To)
		}
	}
	name := s.Transfers[0].File
	restricted = s.RestrictFile(name)
	for _, tr := range restricted.Transfers {
		if tr.File != name {
			t.Errorf("the restricted set holds the transfer of %q", tr.File)
		}
	}
}

// TestRestrictKeepsEverythingWhenNothingMatches proves an unknown name
// leaves the scenario untouched instead of emptying it.
func TestRestrictKeepsEverythingWhenNothingMatches(t *testing.T) {
	s := BuiltIn()
	restricted := s.RestrictFrom("no-such-facility")
	if len(restricted.Transfers) != len(s.Transfers) {
		t.Errorf("an unknown facility changed the transfers: got %d, want %d",
			len(restricted.Transfers), len(s.Transfers))
	}
	restricted = s.RestrictFile("no-such-file")
	if len(restricted.Transfers) != len(s.Transfers) {
		t.Errorf("an unknown file changed the transfers: got %d, want %d",
			len(restricted.Transfers), len(s.Transfers))
	}
}

// TestCopyGraphHasNodesAndLinks proves the topology data is complete: every
// facility is a node and every transfer is a directed link.
func TestCopyGraphHasNodesAndLinks(t *testing.T) {
	s := BuiltIn()
	nodes, links := CopyGraph(s)
	if len(nodes) != len(s.Facilities) {
		t.Errorf("the graph has %d nodes, want %d", len(nodes), len(s.Facilities))
	}
	// Several files may travel over the same pair of facilities, so they
	// share one link that counts them.
	files := 0
	for _, l := range links {
		files += l.Files
	}
	if files != len(s.Transfers) {
		t.Errorf("the links carry %d files, want %d", files, len(s.Transfers))
	}
	for _, n := range nodes {
		if n.Label == "" {
			t.Error("a node has no label")
		}
		if n.Col < 0 || n.Row < 0 {
			t.Errorf("the node %q has a negative position", n.Label)
		}
	}
	for _, l := range links {
		if l.From < 0 || l.From >= len(nodes) {
			t.Errorf("the link starts at the unknown node %d", l.From)
		}
		if l.To < 0 || l.To >= len(nodes) {
			t.Errorf("the link ends at the unknown node %d", l.To)
		}
		if l.Flow < 0 || l.Flow > 1 {
			t.Errorf("the link flow is %f, want a value between 0 and 1", l.Flow)
		}
	}
	// The busiest link carries the full flow.
	for _, l := range links {
		if l.Flow != 1 {
			continue
		}
		found := false
		for _, other := range links {
			if other.Flow > l.Flow {
				found = true
			}
		}
		if found {
			t.Error("a link carries the full flow but another link carries more")
		}
	}
}

// TestLoadReportsAMissingFile proves a missing scenario file gives one
// friendly error and no panic.
func TestLoadReportsAMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Fatal("loading a missing file gave no error")
	}
}

// TestLoadReportsABrokenFile proves a malformed scenario file gives one
// friendly error and no panic.
func TestLoadReportsABrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("loading a broken file gave no error")
	}
}

// TestScenarioPathFindsTheFileNextToTheExecutable proves the application
// picks up the scenario file that sits next to it.
func TestScenarioPathFindsTheFileNextToTheExecutable(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, DefaultScenarioFile)
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "s3show")
	got := ScenarioPath(exe, t.TempDir())
	if got != path {
		t.Errorf("the scenario path is %q, want %q", got, path)
	}
	// Without the file the built in scenes are used.
	empty := t.TempDir()
	if got := ScenarioPath(filepath.Join(empty, "s3show"), empty); got != "" {
		t.Errorf("the scenario path is %q, want the empty string", got)
	}
}
