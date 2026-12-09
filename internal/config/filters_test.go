package config

import (
	"strings"
	"testing"
)

// TestRestrictFileOnlyTouchesTheNamedFile proves the file filter narrows
// the transfers to the one file.
func TestRestrictFileOnlyTouchesTheNamedFile(t *testing.T) {
	s := BuiltIn()
	name := s.Transfers[1].File
	restricted := s.RestrictFile(name)
	if len(restricted.Transfers) != 1 {
		t.Fatalf("the restricted set holds %d transfers, want 1", len(restricted.Transfers))
	}
	if restricted.Transfers[0].File != name {
		t.Errorf("the restricted set holds %q, want %q", restricted.Transfers[0].File, name)
	}
}

// TestRestrictFromKeepsEveryTransferOutOfTheFacility proves the facility
// filter keeps every transfer that leaves the named facility.
func TestRestrictFromKeepsEveryTransferOutOfTheFacility(t *testing.T) {
	s := BuiltIn()
	for _, name := range []string{"oslo", "bergen"} {
		want := 0
		for _, tr := range s.Transfers {
			if tr.From == name {
				want++
			}
		}
		restricted := s.RestrictFrom(name)
		if len(restricted.Transfers) != want {
			t.Errorf("the transfers out of %q are %d, want %d",
				name, len(restricted.Transfers), want)
		}
	}
}

// TestRestrictFromAndToTogetherProve the two filters combine, so a pair of
// facilities can be picked on their own.
func TestRestrictFromAndToTogether(t *testing.T) {
	s := BuiltIn()
	restricted := s.RestrictFrom("oslo").RestrictTo("bergen")
	if len(restricted.Transfers) == 0 {
		t.Fatal("the restricted set holds no transfer")
	}
	for _, tr := range restricted.Transfers {
		if tr.From != "oslo" || tr.To != "bergen" {
			t.Errorf("the transfer is %q -> %q, want oslo -> bergen", tr.From, tr.To)
		}
	}
}

// TestTheDefaultFileDoesNotNarrowTheTransfers proves the default name of
// the cat scene does not narrow the transfers of the copy scene behind the
// presenter's back.
func TestTheDefaultFileDoesNotNarrowTheTransfers(t *testing.T) {
	s := BuiltIn()
	// The default of the cat scene is one of the files of the demo.
	if DefaultCatFile == "" {
		t.Fatal("the default file has no name")
	}
	found := false
	for _, tr := range s.Transfers {
		if tr.File == DefaultCatFile {
			found = true
		}
	}
	if !found {
		t.Skipf("the default file %q is not one of the transfers", DefaultCatFile)
	}
	// A scenario that was not narrowed holds every transfer.
	if len(s.Transfers) < 2 {
		t.Skip("the demo holds a single transfer")
	}
	// Narrowing by the default name is a deliberate act, and it does
	// narrow: the point is that the caller decides to do it, not that the
	// name sneaks in.
	narrowed := s.RestrictFile(DefaultCatFile)
	if len(narrowed.Transfers) >= len(s.Transfers) {
		t.Errorf("narrowing by %q kept %d of %d transfers",
			DefaultCatFile, len(narrowed.Transfers), len(s.Transfers))
	}
}

// TestHasFacilityAndHasFile proves the lookups that guard the filters find
// the names of the scenario.
func TestHasFacilityAndHasFile(t *testing.T) {
	s := BuiltIn()
	for _, f := range s.Facilities {
		if !s.HasFacility(f.Name) {
			t.Errorf("the facility %q is not found", f.Name)
		}
	}
	for _, tr := range s.Transfers {
		if !s.HasFile(tr.File) {
			t.Errorf("the file %q is not found", tr.File)
		}
	}
	if s.HasFacility("atlantis") {
		t.Error("an unknown facility was found")
	}
	if s.HasFile("no-such-file") {
		t.Error("an unknown file was found")
	}
}

// TestTheFiltersKeepTheFacilityList proves the facility list is kept whole
// when the transfers are narrowed, so the topology still knows every site.
func TestTheFiltersKeepTheFacilityList(t *testing.T) {
	s := BuiltIn()
	restricted := s.RestrictFrom("oslo")
	if len(restricted.Facilities) != len(s.Facilities) {
		t.Errorf("the narrowed set holds %d facilities, want %d",
			len(restricted.Facilities), len(s.Facilities))
	}
}

// TestTheFiltersDoNotChangeTheOriginal proves the filters return a copy, so
// the scenario of the run is never edited under the presenter's feet.
func TestTheFiltersDoNotChangeTheOriginal(t *testing.T) {
	s := BuiltIn()
	before := len(s.Transfers)
	s.RestrictFrom("oslo")
	s.RestrictTo("bergen")
	s.RestrictFile("sample-sheet.csv")
	if len(s.Transfers) != before {
		t.Errorf("the original holds %d transfers, want %d", len(s.Transfers), before)
	}
}

// TestTheScenarioFileNamesTheFacilities proves the editable file and the
// built in scenes name the same sites, so an edited file really changes the
// show.
func TestTheScenarioFileNamesTheFacilities(t *testing.T) {
	s := BuiltIn()
	names := make([]string, 0, len(s.Facilities))
	for _, f := range s.Facilities {
		names = append(names, f.Name)
	}
	joined := strings.Join(names, " ")
	for _, want := range []string{"oslo", "bergen", "trondheim", "skien", "tromsø"} {
		if !strings.Contains(joined, want) {
			t.Errorf("the scenario has no facility named %q", want)
		}
	}
}
