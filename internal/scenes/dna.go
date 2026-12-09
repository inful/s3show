package scenes

import (
	"fmt"
	"strings"

	"s3show/internal/config"
)

// The bases of DNA, in the order two bits encode them: a hexadecimal digit
// holds four bits and a base holds two.
const dnaAlphabet = "ACGT"

// The complement of each base: A pairs with T, and C pairs with G.
var dnaComplement = map[byte]byte{
	'A': 'T',
	'T': 'A',
	'C': 'G',
	'G': 'C',
}

// DNAFile is one file of the pipeline: the file that was moved, where it
// was moved to, and the bases its checksum decoded to.
type DNAFile struct {
	Name     string
	From     string
	To       string
	Checksum string
	Bases    string
}

// Record is the name of the sequence the file decoded to.
//
// It is the name a FASTA record carries, so the pipeline output reads like
// the output of a sequencer rather than a list of file names. The extension
// is not part of the name: a record is named after what it holds, not after
// the file it came from.
func (f DNAFile) Record() string {
	name := f.Name
	// A compressed file carries two extensions ("sample.vcf.gz"), and both
	// are part of how the file is stored rather than what it holds.
	if strings.HasSuffix(name, ".gz") {
		name = strings.TrimSuffix(name, ".gz")
	}
	if i := strings.LastIndex(name, "."); i > 0 {
		name = name[:i]
	}
	return name
}

// Partner returns the strand that pairs with this file's strand.
//
// The two strands of a molecule run in opposite directions, so the partner
// of a base is the base it pairs with: A with T, and C with G.
func (f DNAFile) Partner() string { return Complement(f.Bases) }

// dnaSim is the simulation behind the DNA scene: a pipeline reads the
// files that were transferred, decodes the checksum of each one into bases,
// and the bases of all the files make one strand of the molecule.
type dnaSim struct {
	files  []DNAFile
	pos    int
	t      int64
	total  int64
	done   bool
	paired int
	// strand is the sequence of bases read so far. It grows as the
	// pipeline reads the files.
	strand string
}

// NewDNA builds the DNA scene.
//
// Every transfer of the scenario is a file of the pipeline. The file is read
// at the facility it was copied to, its checksum is decoded into bases, and
// the bases of all the files make one strand of the molecule.
func NewDNA(scen *config.Scenarios) Simulation {
	d := &dnaSim{files: DNAFiles(scen)}
	// The pipeline reads one file at a time and each read takes a while, so
	// the scene has a length the viewer can pace itself against.
	d.total = int64(len(d.files)) * 900
	if d.total == 0 {
		d.total = 1
	}
	return d
}

func (d *dnaSim) Done() bool   { return d.done }
func (d *dnaSim) Total() int64 { return d.total }

// Advance moves the pipeline on.
func (d *dnaSim) Advance(dt int64) []Event {
	var out []Event
	d.t += dt
	// A file is read every 900 virtual milliseconds. Each read reports
	// what it did and then hands over the bases it decoded.
	const perFile = 900
	for d.pos < len(d.files) && d.t >= int64(d.pos+1)*perFile {
		f := d.files[d.pos]
		d.pos++
		out = append(out, Event{
			Kind:   EventLog,
			Detail: fmt.Sprintf("pipeline: reading %s from %s", f.Name, f.To),
		})
		out = append(out, Event{
			Kind:   EventLog,
			Detail: fmt.Sprintf("pipeline: verified %s, decoded %d bases", f.Checksum, len(f.Bases)),
		})
		out = append(out, Event{
			Kind:   EventLog,
			Detail: fmt.Sprintf(">%s %d bp", f.Record(), len(f.Bases)),
		})
		out = append(out, Event{
			Kind:   EventLog,
			Detail: f.Bases,
		})
		d.paired += len(f.Bases)
		d.strand += f.Bases
	}
	if d.pos >= len(d.files) && !d.done {
		d.done = true
		out = append(out, Event{
			Kind:   EventSceneDone,
			Detail: fmt.Sprintf("dna: %d files read, %d bases assembled", len(d.files), d.paired),
		})
	}
	return out
}

// DNAProgress returns the strand the pipeline has assembled so far, and
// the files it was assembled from.
//
// The animated view draws the molecule from it, so the picture and the
// pipeline output are the same numbers.
func DNAProgress(s Simulation) (string, []DNAFile) {
	d, ok := s.(*dnaSim)
	if !ok {
		return "", nil
	}
	return d.strand, d.files[:d.pos]
}

// BasesFromChecksum decodes a checksum into a sequence of bases.
//
// The checksum is the one the pipeline verified, so the sequence it decodes
// to is a property of the file that was moved. The checksum carries an
// algorithm in front of the hex digits ("sha256:9c1f..."), and only the
// digits are the sequence.
func BasesFromChecksum(checksum string) string {
	hex := checksum
	if i := strings.LastIndex(hex, ":"); i >= 0 {
		hex = hex[i+1:]
	}
	var b strings.Builder
	for _, r := range hex {
		v, ok := hexValue(r)
		if !ok {
			continue
		}
		b.WriteByte(dnaAlphabet[(v>>2)&3])
		b.WriteByte(dnaAlphabet[v&3])
	}
	return b.String()
}

// hexValue returns the value of a hexadecimal digit.
func hexValue(r rune) (int, bool) {
	switch {
	case r >= '0' && r <= '9':
		return int(r - '0'), true
	case r >= 'a' && r <= 'f':
		return int(r-'a') + 10, true
	case r >= 'A' && r <= 'F':
		return int(r-'A') + 10, true
	}
	return 0, false
}

// Complement returns the strand that pairs with the given one.
func Complement(bases string) string {
	var b strings.Builder
	for i := 0; i < len(bases); i++ {
		if c, ok := dnaComplement[bases[i]]; ok {
			b.WriteByte(c)
			continue
		}
		b.WriteByte(bases[i])
	}
	return b.String()
}

// DNAFiles returns the files the pipeline reads, in the order it reads
// them, with the bases each one decoded to.
//
// The plain transcript draws the molecule from this, so the picture and the
// pipeline output are the same numbers.
func DNAFiles(scen *config.Scenarios) []DNAFile {
	out := make([]DNAFile, 0, len(scen.Transfers))
	for _, tr := range scen.Transfers {
		out = append(out, DNAFile{
			Name:     tr.File,
			From:     tr.From,
			To:       tr.To,
			Checksum: tr.Checksum,
			Bases:    BasesFromChecksum(tr.Checksum),
		})
	}
	return out
}
