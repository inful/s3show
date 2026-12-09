package scenes

import (
	"fmt"
	"strings"

	"s3show/internal/config"
)

// treeSim grows the directory tree branch by branch.
type treeSim struct {
	scen  *config.Scenarios
	dir   string
	lines []string
	pos   int
	t     int64
	total int64
	done  bool
}

// NewTree builds the tree scene for one directory.
func NewTree(scen *config.Scenarios, dir string) Simulation {
	t := &treeSim{scen: scen, dir: dir}
	t.lines = renderTree(selectTreeEntries(scen.Tree, dir), dir)
	t.total = int64(len(t.lines)) * 160
	if t.total == 0 {
		t.total = 1
	}
	return t
}

func (t *treeSim) Done() bool   { return t.done }
func (t *treeSim) Total() int64 { return t.total }

// Advance grows the next branch.
func (t *treeSim) Advance(dt int64) []Event {
	var out []Event
	t.t += dt
	branches := int(dt / 160)
	for branches > 0 && t.pos < len(t.lines) {
		line := t.lines[t.pos]
		t.pos++
		branches--
		out = append(out, Event{Kind: EventLog, Detail: line})
	}
	if t.pos >= len(t.lines) && !t.done {
		t.done = true
		out = append(out, Event{
			Kind:   EventSceneDone,
			Detail: fmt.Sprintf("tree: %d entries under %s", len(t.lines), treeRoot(t.dir)),
		})
	}
	return out
}

// TreeLines returns the rendered tree, used by the plain transcript.
func TreeLines(scen *config.Scenarios, dir string) []string {
	return renderTree(selectTreeEntries(scen.Tree, dir), dir)
}

func treeRoot(dir string) string {
	if dir == "" {
		return "."
	}
	return dir
}

// selectTreeEntries keeps the entries below the given directory. The
// directory itself is kept as well, so the subtree can be drawn with its own
// name as the root.
func selectTreeEntries(entries []config.TreeEntry, dir string) []config.TreeEntry {
	if dir == "" {
		return entries
	}
	key := nodeKey(dir)
	var kept []config.TreeEntry
	for _, e := range entries {
		k := nodeKey(e.Path)
		if k == key || strings.HasPrefix(k, key+"/") {
			kept = append(kept, e)
		}
	}
	if len(kept) == 0 {
		return entries
	}
	return kept
}

// treeNode is one entry of the flat scenario list, keyed by its path.
type treeNode struct {
	entry config.TreeEntry
	key   string
	dir   bool
}

// renderTree turns the flat entry list into an indented tree. The entries
// are drawn depth first, so a directory is always followed by the entries
// below it.
func renderTree(entries []config.TreeEntry, root string) []string {
	nodes, children := buildTree(entries)
	label := root
	if label == "" {
		label = "."
	} else if !strings.HasSuffix(label, "/") {
		label += "/"
	}
	out := []string{label}
	var walk func(prefix string, parent string)
	walk = func(prefix string, parent string) {
		kids := children[parent]
		for i, key := range kids {
			node := nodes[key]
			branch, next := "├── ", "│   "
			if i == len(kids)-1 {
				branch, next = "└── ", "    "
			}
			out = append(out, prefix+branch+nodeName(key)+suffix(node.entry))
			if node.dir {
				walk(prefix+next, key)
			}
		}
	}
	walk("", nodeKey(root))
	return out
}

// buildTree maps every entry to its key and to the children of its parent.
// A directory path loses its trailing slash, so the directory and the
// entries below it share one key and nest under each other.
func buildTree(entries []config.TreeEntry) (map[string]*treeNode, map[string][]string) {
	nodes := make(map[string]*treeNode, len(entries))
	order := make([]string, 0, len(entries))
	for _, e := range entries {
		key := nodeKey(e.Path)
		if key == "" {
			continue
		}
		if _, seen := nodes[key]; seen {
			continue
		}
		nodes[key] = &treeNode{entry: e, key: key, dir: e.Kind == "dir"}
		order = append(order, key)
	}
	children := map[string][]string{}
	for _, key := range order {
		parent := parentKey(key)
		// An entry whose parent is missing hangs under the nearest
		// ancestor that exists, so it never floats up to the root.
		for parent != "" {
			if _, ok := nodes[parent]; ok {
				break
			}
			parent = parentKey(parent)
		}
		children[parent] = append(children[parent], key)
	}
	return nodes, children
}

// nodeKey returns the key of a path: a directory keeps its name without the
// trailing slash.
func nodeKey(path string) string {
	return strings.TrimSuffix(strings.TrimSpace(path), "/")
}

// parentKey returns the key of the parent of a key. The top level has no
// parent, so its key is the empty string.
func parentKey(key string) string {
	if i := strings.LastIndex(key, "/"); i > 0 {
		return key[:i]
	}
	return ""
}

// nodeName returns the last segment of a key.
func nodeName(key string) string {
	if i := strings.LastIndex(key, "/"); i >= 0 {
		return key[i+1:]
	}
	return key
}

// suffix returns the size or the marker of a directory.
func suffix(e config.TreeEntry) string {
	if e.Kind == "dir" {
		return "/"
	}
	return fmt.Sprintf("  (%s)", FormatBytes(e.Size))
}
