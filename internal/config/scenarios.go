package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Scenarios is the editable content that drives the simulated demo: the
// facilities involved, the files that are transferred, the telemetry stream
// and the directory tree that grows on screen.
type Scenarios struct {
	Facilities []Facility        `json:"facilities"`
	Transfers  []Transfer        `json:"transfers"`
	Telemetry  []TelemetryLine   `json:"telemetry"`
	Tree       []TreeEntry       `json:"tree"`
	Files      map[string]string `json:"files"`
}

// Facility is one site that takes part in the demo.
type Facility struct {
	Name    string `json:"name"`
	Region  string `json:"region"`
	Latency int    `json:"latency_ms"`
	Uplink  string `json:"uplink"`
}

// Transfer is one file moved between two facilities.
type Transfer struct {
	File     string `json:"file"`
	From     string `json:"from"`
	To       string `json:"to"`
	Size     int64  `json:"size"`
	Chunks   int    `json:"chunks"`
	Checksum string `json:"checksum"`
	Retries  int    `json:"retries"`
	ETag     string `json:"etag"`
}

// TelemetryLine is one line of the streamed sensor feed.
type TelemetryLine struct {
	Time   string `json:"time"`
	Source string `json:"source"`
	Text   string `json:"text"`
}

// TreeEntry is one line of the growing directory tree.
type TreeEntry struct {
	Path     string `json:"path"`
	Kind     string `json:"kind"`
	Size     int64  `json:"size"`
	Children int    `json:"children"`
}

func (s *Scenarios) applyDefaults() {
	if len(s.Facilities) == 0 {
		s.Facilities = BuiltIn().Facilities
	}
	if len(s.Transfers) == 0 {
		s.Transfers = BuiltIn().Transfers
	}
	if len(s.Telemetry) == 0 {
		s.Telemetry = BuiltIn().Telemetry
	}
	if len(s.Tree) == 0 {
		s.Tree = BuiltIn().Tree
	}
	if s.Files == nil {
		s.Files = BuiltIn().Files
	}
}

// HasFacility tells whether the scenarios know the named facility.
func (s *Scenarios) HasFacility(name string) bool {
	for _, f := range s.Facilities {
		if f.Name == name {
			return true
		}
	}
	return false
}

// HasFile tells whether the scenarios move the named file.
func (s *Scenarios) HasFile(name string) bool {
	for _, t := range s.Transfers {
		if t.File == name {
			return true
		}
	}
	return false
}

// RestrictFrom returns a copy of the scenarios with only the transfers that
// leave the given facility.
func (s *Scenarios) RestrictFrom(name string) *Scenarios {
	out := s.clone()
	var kept []Transfer
	for _, t := range out.Transfers {
		if t.From == name {
			kept = append(kept, t)
		}
	}
	if len(kept) > 0 {
		out.Transfers = kept
	}
	return out
}

// RestrictTo returns a copy of the scenarios with only the transfers that
// arrive at the given facility.
func (s *Scenarios) RestrictTo(name string) *Scenarios {
	out := s.clone()
	var kept []Transfer
	for _, t := range out.Transfers {
		if t.To == name {
			kept = append(kept, t)
		}
	}
	if len(kept) > 0 {
		out.Transfers = kept
	}
	return out
}

// RestrictFile returns a copy of the scenarios with only the given file in
// the transfers.
func (s *Scenarios) RestrictFile(name string) *Scenarios {
	out := s.clone()
	var kept []Transfer
	for _, t := range out.Transfers {
		if t.File == name {
			kept = append(kept, t)
		}
	}
	if len(kept) > 0 {
		out.Transfers = kept
	}
	return out
}

// clone returns a deep enough copy of the scenarios.
func (s *Scenarios) clone() *Scenarios {
	out := *s
	out.Facilities = append([]Facility(nil), s.Facilities...)
	out.Transfers = append([]Transfer(nil), s.Transfers...)
	out.Telemetry = append([]TelemetryLine(nil), s.Telemetry...)
	out.Tree = append([]TreeEntry(nil), s.Tree...)
	if s.Files != nil {
		out.Files = make(map[string]string, len(s.Files))
		for k, v := range s.Files {
			out.Files[k] = v
		}
	}
	return &out
}

// FacilityByName returns the named facility.
func (s *Scenarios) FacilityByName(name string) (Facility, bool) {
	for _, f := range s.Facilities {
		if f.Name == name {
			return f, true
		}
	}
	return Facility{}, false
}

// WriteFile saves the scenarios as indented JSON.
func (s *Scenarios) WriteFile(path string) error {
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, raw, 0o644)
}

// String renders one telemetry line the way the cat scene prints it.
func (t TelemetryLine) String() string {
	return fmt.Sprintf("%s  %-14s %s", t.Time, t.Source, t.Text)
}
