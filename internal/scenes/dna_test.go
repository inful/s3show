package scenes

import (
	"strings"
	"testing"

	"s3show/internal/config"
)

// TestBasesFromChecksum proves the checksum decodes into bases.
//
// A hexadecimal digit holds four bits and a base holds two, so a digit
// gives two bases, and every base is one of the four.
func TestBasesFromChecksum(t *testing.T) {
	cases := map[string]int{
		"sha256:9c1f4b2ae7d0": 24,
		"sha256:0":            2,
		"":                    0,
	}
	for checksum, want := range cases {
		bases := BasesFromChecksum(checksum)
		if len(bases) != want {
			t.Errorf("BasesFromChecksum(%q) gave %d bases, want %d", checksum, len(bases), want)
		}
		for _, b := range bases {
			if !strings.ContainsRune("ACGT", b) {
				t.Errorf("BasesFromChecksum(%q) gave the base %q, which is not a base", checksum, b)
			}
		}
	}
}

// TestBasesFromChecksumIsDeterministic proves the same checksum always
// gives the same sequence, so the molecule is the same every run.
func TestBasesFromChecksumIsDeterministic(t *testing.T) {
	const checksum = "sha256:9c1f4b2ae7d0"
	first := BasesFromChecksum(checksum)
	for i := 0; i < 10; i++ {
		if got := BasesFromChecksum(checksum); got != first {
			t.Fatalf("the checksum decoded to %q and then to %q", first, got)
		}
	}
}

// TestComplementPairsTheBases proves the partner strand is the complement
// of the strand it pairs with.
//
// A pairs with T and C pairs with G. A molecule is only a molecule when
// every base is paired with the right one.
func TestComplementPairsTheBases(t *testing.T) {
	cases := map[string]string{
		"ACGT": "TGCA",
		"AAAA": "TTTT",
		"CCCC": "GGGG",
		"":     "",
	}
	for in, want := range cases {
		if got := Complement(in); got != want {
			t.Errorf("Complement(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestComplementIsItsOwnInverse proves pairing the partner gives the
// strand back, so a molecule can be read from either side.
func TestComplementIsItsOwnInverse(t *testing.T) {
	const strand = "GCTAACTTCAGTAGGGTGCTTCAA"
	if got := Complement(Complement(strand)); got != strand {
		t.Errorf("pairing the partner gave %q, want %q", got, strand)
	}
}

// TestDNAFilesCoverEveryTransfer proves the pipeline reads every file that
// was moved, and only those.
func TestDNAFilesCoverEveryTransfer(t *testing.T) {
	scen := config.BuiltIn()
	files := DNAFiles(scen)
	if len(files) != len(scen.Transfers) {
		t.Fatalf("the pipeline reads %d files, want %d", len(files), len(scen.Transfers))
	}
	for i, f := range files {
		tr := scen.Transfers[i]
		if f.Name != tr.File {
			t.Errorf("file %d is %q, want %q", i, f.Name, tr.File)
		}
		if f.Bases == "" {
			t.Errorf("file %q decoded into no bases", f.Name)
		}
	}
}

// TestTheRecordIsNamedAfterWhatItHolds proves the sequence is named the
// way a FASTA record is named: after the sample, not after the file.
//
// The extension is not part of the name, because a record is named after
// what it holds rather than after the file it came from.
func TestTheRecordIsNamedAfterWhatItHolds(t *testing.T) {
	cases := map[string]string{
		"sample-0421.bam":                  "sample-0421",
		"sample-0422.vcf.gz":               "sample-0422",
		"reference.fasta.gz":               "reference",
		"sample-0421_S1_L001_R1_001.fastq": "sample-0421_S1_L001_R1_001",
		"annotations.gff3":                 "annotations",
		"noextension":                      "noextension",
	}
	for file, want := range cases {
		f := DNAFile{Name: file}
		if got := f.Record(); got != want {
			t.Errorf("the record of %q is %q, want %q", file, got, want)
		}
	}
}

// TestDNASceneReachesTheDoneState proves the pipeline finishes and says
// what it built.
func TestDNASceneReachesTheDoneState(t *testing.T) {
	scen := config.BuiltIn()
	sim := NewDNA(scen)
	var out []Event
	for i := 0; i < 5000 && !sim.Done(); i++ {
		out = append(out, sim.Advance(120)...)
	}
	if !sim.Done() {
		t.Fatal("the pipeline did not finish")
	}
	done := false
	for _, e := range out {
		if e.Kind == EventSceneDone {
			done = true
			if !strings.Contains(e.Detail, "bases assembled") {
				t.Errorf("the done event does not say what was assembled: %q", e.Detail)
			}
		}
	}
	if !done {
		t.Error("the scene did not report that it was done")
	}
}

// TestDNASceneReportsEveryFile proves each file of the pipeline is read
// and its bases are handed over, so the output and the molecule hold the
// same numbers.
func TestDNASceneReportsEveryFile(t *testing.T) {
	scen := config.BuiltIn()
	sim := NewDNA(scen)
	var out []Event
	for i := 0; i < 5000 && !sim.Done(); i++ {
		out = append(out, sim.Advance(120)...)
	}
	// Every file is announced and its record is printed.
	printed := map[string]bool{}
	for _, e := range out {
		if e.Kind != EventLog {
			continue
		}
		if strings.HasPrefix(e.Detail, ">") {
			printed[strings.Fields(strings.TrimPrefix(e.Detail, ">"))[0]] = true
		}
	}
	for _, f := range DNAFiles(scen) {
		if !printed[f.Record()] {
			t.Errorf("the record %q was never printed", f.Record())
		}
	}
}

// TestDNAProgressGrowsWithTheFiles proves the strand is built as the
// pipeline reads the files, and holds every base at the end.
func TestDNAProgressGrowsWithTheFiles(t *testing.T) {
	scen := config.BuiltIn()
	sim := NewDNA(scen)

	var last string
	for i := 0; i < 5000 && !sim.Done(); i++ {
		sim.Advance(120)
		strand, _ := DNAProgress(sim)
		if len(strand) < len(last) {
			t.Fatalf("the strand shrank from %d bases to %d", len(last), len(strand))
		}
		last = strand
	}
	total := 0
	for _, f := range DNAFiles(scen) {
		total += len(f.Bases)
	}
	if len(last) != total {
		t.Errorf("the strand holds %d bases, want %d", len(last), total)
	}
}
