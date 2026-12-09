package scenes

import (
	"strings"
	"testing"

	"s3show/internal/config"
)

// TestRenderTreeNests checks that the flat entry list is rendered as a real
// tree: directories keep their name, nested entries sit under their
// directory, and nothing is orphaned to the root.
func TestRenderTreeNests(t *testing.T) {
	entries := []config.TreeEntry{
		{Path: "manifest.csv", Kind: "file", Size: 10},
		{Path: "reports/", Kind: "dir"},
		{Path: "reports/2026/", Kind: "dir"},
		{Path: "reports/2026/summary.md", Kind: "file", Size: 20},
		{Path: "raw/", Kind: "dir"},
		{Path: "raw/checksums.sha256", Kind: "file", Size: 30},
	}

	lines := renderTree(entries, "")
	joined := strings.Join(lines, "\n")

	for _, want := range []string{
		"reports/",
		"2026/",
		"raw/",
		"summary.md",
		"checksums.sha256",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("tree is missing %q:\n%s", want, joined)
		}
	}

	// A bare slash is a directory whose name was lost; it must not appear.
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		trimmed = strings.TrimPrefix(trimmed, "├── ")
		trimmed = strings.TrimPrefix(trimmed, "└── ")
		trimmed = strings.TrimLeft(trimmed, "│ ")
		if trimmed == "/" {
			t.Errorf("tree has a nameless directory entry: %q", line)
		}
	}

	// summary.md lives under reports/2026/, so it must sit deeper in the
	// tree than the top level entries. Depth is the number of ancestor
	// levels, counted by how many branch prefixes ("│   ") precede the
	// name. The node's own branch ("├── " / "└── ") is not counted.
	depth := func(name string) int {
		for _, line := range lines {
			if !strings.Contains(line, name) {
				continue
			}
			trimmed := strings.TrimLeft(line, " ")
			level := 0
			for strings.HasPrefix(trimmed, "│   ") {
				level++
				trimmed = trimmed[4:]
			}
			return level
		}
		return -1
	}
	if d := depth("summary.md"); d <= depth("manifest.csv") {
		t.Errorf("summary.md (depth %d) should be deeper than manifest.csv (depth %d)",
			d, depth("manifest.csv"))
	}
}

// TestNodeKey checks that a directory and the entries below it share one
// key: the trailing slash is dropped so "reports/" and "reports/x" nest.
func TestNodeKey(t *testing.T) {
	cases := map[string]string{
		"manifest.csv":                "manifest.csv",
		"reports/":                    "reports",
		"reports/summary.md":          "reports/summary.md",
		"reports/2026/december/x.pdf": "reports/2026/december/x.pdf",
	}
	for in, want := range cases {
		if got := nodeKey(in); got != want {
			t.Errorf("nodeKey(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestParentKey checks the parent rule directly.
func TestParentKey(t *testing.T) {
	cases := map[string]string{
		"manifest.csv":       "",
		"reports":            "",
		"reports/summary.md": "reports",
		"reports/2026":       "reports",
		"reports/2026/a.md":  "reports/2026",
	}
	for in, want := range cases {
		if got := parentKey(in); got != want {
			t.Errorf("parentKey(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestNodeName checks that a directory keeps its name instead of collapsing
// to an empty string.
func TestNodeName(t *testing.T) {
	cases := map[string]string{
		"manifest.csv":                "manifest.csv",
		"reports":                     "reports",
		"reports/summary.md":          "summary.md",
		"reports/2026/december/x.pdf": "x.pdf",
	}
	for in, want := range cases {
		if got := nodeName(in); got != want {
			t.Errorf("nodeName(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestTreeNoNamelessDirs checks the built in scenario renders without a
// single nameless directory, which is what the broken tree produced.
func TestTreeNoNamelessDirs(t *testing.T) {
	for _, line := range TreeLines(config.BuiltIn(), "") {
		trimmed := strings.TrimSpace(line)
		trimmed = strings.TrimPrefix(trimmed, "├── ")
		trimmed = strings.TrimPrefix(trimmed, "└── ")
		trimmed = strings.TrimLeft(trimmed, "│ ")
		if trimmed == "/" {
			t.Errorf("built in tree has a nameless directory entry: %q", line)
		}
	}
}
