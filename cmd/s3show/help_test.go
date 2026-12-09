package main

import (
	"bytes"
	"strings"
	"testing"
)

// helpText returns the help the binary prints.
func helpText(t *testing.T) string {
	t.Helper()
	var b bytes.Buffer
	printHelp(&b)
	return b.String()
}

// TestTheHelpListsTheAsciiFlag proves the new global option is in the
// help, so the README can quote it.
func TestTheHelpListsTheAsciiFlag(t *testing.T) {
	help := helpText(t)
	if !strings.Contains(help, "--ascii") {
		t.Error("the help does not mention the ascii flag")
	}
}

// TestTheAsciiLineIsInTheGlobalBlock proves the ascii flag sits with the
// other global options, not under a command.
func TestTheAsciiLineIsInTheGlobalBlock(t *testing.T) {
	help := helpText(t)
	start := strings.Index(help, "Global options")
	if start < 0 {
		t.Fatal("the help has no global options block")
	}
	end := strings.Index(help, "Commands:")
	if end < 0 || end < start {
		t.Fatal("the help has no commands block")
	}
	block := help[start:end]
	if !strings.Contains(block, "--ascii") {
		t.Error("the ascii flag is not in the global options block")
	}
	// The line is written like its neighbours.
	var line string
	for _, l := range strings.Split(block, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "--ascii") {
			line = l
		}
	}
	if line == "" {
		t.Fatal("the ascii line is missing")
	}
	if !strings.HasPrefix(line, "  --ascii ") {
		t.Errorf("the ascii line is indented like the others: %q", line)
	}
}
