package scenes

import (
	"fmt"
	"strings"

	"s3show/internal/config"
)

// catSim streams the telemetry of one file, character by character, the way a
// remote cat would print it.
type catSim struct {
	scen    *config.Scenarios
	file    string
	content []string
	pos     int
	t       int64
	total   int64
	done    bool
}

// NewCat builds the cat scene for one file.
func NewCat(scen *config.Scenarios, file string) Simulation {
	if file == "" {
		file = config.DefaultCatFile
	}
	c := &catSim{scen: scen, file: file}
	content, ok := scen.Files[file]
	if !ok || content == "" {
		// The file is not in the scenario: stream the telemetry of the
		// facility instead, which always exists.
		var b strings.Builder
		fmt.Fprintf(&b, "# %s streamed from %s\n", file, scen.Facilities[0].Name)
		for _, l := range scen.Telemetry {
			b.WriteString(l.String())
			b.WriteString("\n")
		}
		content = b.String()
	}
	c.content = splitLines(content)
	for _, l := range c.content {
		c.total += int64(len(l)) / 6
	}
	if c.total == 0 {
		c.total = 1
	}
	return c
}

// splitLines cuts a file into its lines, keeping the line endings. A file
// that ends with a newline does not get an empty last line: the stream ends
// on the last real line.
func splitLines(content string) []string {
	lines := strings.SplitAfter(content, "\n")
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func (c *catSim) Done() bool   { return c.done }
func (c *catSim) Total() int64 { return c.total }

// Advance streams the next slice of the file.
func (c *catSim) Advance(dt int64) []Event {
	var out []Event
	c.t += dt
	// Six virtual milliseconds per character feels like a fast terminal.
	chars := int(dt / 6)
	if chars <= 0 {
		return nil
	}
	for chars > 0 && c.pos < len(c.content) {
		line := c.content[c.pos]
		c.pos++
		chars -= len(line)
		out = append(out, Event{Kind: EventLog, Detail: strings.TrimRight(line, "\n")})
	}
	if c.pos >= len(c.content) && !c.done {
		c.done = true
		out = append(out, Event{
			Kind:   EventSceneDone,
			Detail: fmt.Sprintf("cat: %s streamed, %d lines", c.file, len(c.content)),
		})
	}
	return out
}

// CatContent returns the whole file, used by the plain transcript.
func CatContent(scen *config.Scenarios, file string) string {
	if file == "" {
		file = config.DefaultCatFile
	}
	if content, ok := scen.Files[file]; ok && content != "" {
		return strings.TrimRight(content, "\n")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s streamed from %s\n", file, scen.Facilities[0].Name)
	for _, l := range scen.Telemetry {
		b.WriteString(l.String())
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
