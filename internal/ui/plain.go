package ui

import (
	"fmt"
	"io"
	"strings"

	"s3show/internal/config"
	"s3show/internal/scenes"
)

// PlainWriter writes the static transcript. It never emits escape sequences.
type PlainWriter struct {
	w io.Writer
}

// NewPlainWriter returns a writer for the plain transcript.
func NewPlainWriter(w io.Writer) *PlainWriter { return &PlainWriter{w: w} }

// WriteLine writes one line and a newline.
//
// Every line is cut to the width of the terminal, so nothing in the
// transcript wraps when it is pasted into a document. The transcript is
// read on a projector as well as in a terminal, and a wrapped line looks
// broken.
func (p *PlainWriter) WriteLine(s string) {
	fmt.Fprintln(p.w, clipASCII(s, plainArtWidth))
}

// Banner writes the heading of a scene.
func (p *PlainWriter) Banner(caption scenes.Caption) {
	p.WriteLine("")
	p.WriteLine("=== " + caption.Title + " ===")
	for _, l := range caption.Lines {
		p.WriteLine("    " + l)
	}
	p.WriteLine("")
}

// Transfer writes one transfer milestone.
func (p *PlainWriter) Transfer(t scenes.Progress, facilityFrom, facilityTo string) {
	switch {
	case t.Done:
		p.WriteLine(fmt.Sprintf("    [done]    %-28s %10s  checksum %s  etag %s",
			t.File, scenes.FormatBytes(t.Size), t.Checksum, t.ETag))
	case t.Backoff:
		p.WriteLine(fmt.Sprintf("    [retry]   %-28s %10s  %d%%  retrying after backoff",
			t.File, scenes.FormatBytes(t.Bytes), int(t.Percent*100)))
	default:
		p.WriteLine(fmt.Sprintf("    [....]   %-28s %10s  %3d%%  %s -> %s",
			t.File, scenes.FormatBytes(t.Bytes), int(t.Percent*100), facilityFrom, facilityTo))
	}
}

// Cat writes the streamed file.
func (p *PlainWriter) Cat(content string) {
	for _, line := range strings.Split(content, "\n") {
		p.WriteLine("    " + line)
	}
}

// Tree writes the directory tree.
//
// The tree is drawn with ASCII characters only: the tree itself is drawn
// with box drawing characters, which do not survive a projector font.
func (p *PlainWriter) Tree(lines []string) {
	for _, l := range lines {
		p.WriteLine("    " + asciiTree(l))
	}
}

// asciiTree replaces the box drawing characters of a tree line with their
// ASCII equivalents.
func asciiTree(s string) string {
	r := strings.NewReplacer(
		"├──", "|--",
		"└──", "`--",
		"│", "|",
		"─", "-",
	)
	return r.Replace(s)
}

// PlainCopyScene runs the copy scene and writes it as a static transcript.
func PlainCopyScene(w io.Writer, scen *config.Scenarios) {
	p := NewPlainWriter(w)
	p.Banner(scenes.Caption{
		Title: "COPY SCENE",
		Lines: []string{
			fmt.Sprintf("%s, %s", pluralFiles(len(scen.Transfers)), pluralFacilities(len(scen.Facilities))),
			"progress bars, throughput, ETA, chunk stream, retries with backoff, checksum and ETag",
		},
	})
	// The picture comes first: the topology of the facilities next to the
	// spinning helix, and the rows of the transfers with their bars and
	// sparklines. The plain mode is the fallback for a bad projector, so
	// it has to carry the same picture as the animated view.
	p.WriteLine("")
	PlainArt(w, scen)
	p.WriteLine("")
	sim := scenes.NewCopy(scen)
	for !sim.Done() {
		events := sim.Advance(200)
		for _, e := range events {
			switch e.Kind {
			case scenes.EventChunk, scenes.EventRetry, scenes.EventRetryCleared, scenes.EventTransferDone, scenes.EventProgress:
				if e.Transfer < 0 {
					continue
				}
				p.WriteLine("    " + e.Describe())
			case scenes.EventPacket:
				if e.Transfer < 0 {
					continue
				}
				p.WriteLine("        " + e.Describe())
			case scenes.EventLog:
				p.WriteLine("    " + e.Describe())
			case scenes.EventSceneDone:
				p.WriteLine("    " + e.Describe())
			}
		}
	}
	// The final state of every transfer, with the throughput and the ETA.
	p.WriteLine("")
	p.WriteLine("    final state:")
	for _, pr := range scenes.CopyProgress(sim) {
		p.WriteLine(fmt.Sprintf("    [ok]      %-28s %10s  %3d%%  %s/s  eta %s  etag %s",
			pr.File, scenes.FormatBytes(pr.Bytes), int(pr.Percent*100),
			scenes.FormatBytes(int64(pr.Throughput)), pr.ETA, pr.ETag))
	}
	p.WriteLine("")
}

// pluralFiles names the number of files in the copy scene.
func pluralFiles(n int) string {
	if n == 1 {
		return "1 file moves"
	}
	return fmt.Sprintf("%d files move", n)
}

// pluralFacilities names the number of facilities.
func pluralFacilities(n int) string {
	if n == 1 {
		return "1 facility"
	}
	return fmt.Sprintf("%d facilities", n)
}

// PlainCatScene runs the cat scene and writes it as a static transcript.
func PlainCatScene(w io.Writer, scen *config.Scenarios, file string) {
	p := NewPlainWriter(w)
	p.Banner(scenes.Caption{
		Title: "CAT SCENE",
		Lines: []string{
			fmt.Sprintf("streaming %s from %s", file, scen.Facilities[0].Name),
			"telemetry arrives character by character",
		},
	})
	sim := scenes.NewCat(scen, file)
	for !sim.Done() {
		for _, e := range sim.Advance(120) {
			p.WriteLine("    " + e.Describe())
		}
	}
	p.WriteLine("")
}

// PlainDNAScene runs the dna scene and writes it as a static transcript.
func PlainDNAScene(w io.Writer, scen *config.Scenarios) {
	p := NewPlainWriter(w)
	p.Banner(scenes.Caption{
		Title: "DNA SCENE",
		Lines: []string{
			fmt.Sprintf("assembling a molecule from %d files", len(scen.Transfers)),
			"each checksum is decoded into bases, and the bases pair up into a molecule",
		},
	})
	sim := scenes.NewDNA(scen)
	for !sim.Done() {
		for _, e := range sim.Advance(120) {
			p.WriteLine("    " + e.Describe())
		}
	}
	// The molecule is drawn under the pipeline that built it, so the
	// picture and the output are the same numbers.
	p.WriteLine("")
	_, files := scenes.DNAProgress(sim)
	for _, line := range Molecule(files, plainArtWidth-4) {
		p.WriteLine("    " + line)
	}
	p.WriteLine("")
}

// PlainTreeScene runs the tree scene and writes it as a static transcript.
func PlainTreeScene(w io.Writer, scen *config.Scenarios, dir string) {
	p := NewPlainWriter(w)
	p.Banner(scenes.Caption{
		Title: "TREE SCENE",
		Lines: []string{
			fmt.Sprintf("growing the directory tree of %s", dir),
			"the tree grows branch by branch",
		},
	})
	sim := scenes.NewTree(scen, dir)
	for !sim.Done() {
		for _, e := range sim.Advance(320) {
			// The tree is drawn with box drawing characters, which do not
			// survive a projector font.
			p.WriteLine("    " + asciiTree(e.Describe()))
		}
	}
	p.WriteLine("")
}
