// Package scenes holds the simulated demo: the copy, cat and tree scenes.
// A scene is a deterministic simulation that produces milestones as virtual
// time advances, so the animated view and the plain transcript show the same
// content.
package scenes

import (
	"s3show/internal/config"
)

// EventKind classifies a milestone produced by a scene.
type EventKind int

const (
	// EventLog is a console line.
	EventLog EventKind = iota
	// EventChunk reports progress of one transfer.
	EventChunk
	// EventRetry reports a failed chunk and its backoff.
	EventRetry
	// EventRetryCleared reports that a transfer recovered.
	EventRetryCleared
	// EventPacket is a network packet between two facilities.
	EventPacket
	// EventProgress reports how far a transfer has come.
	EventProgress
	// EventTransferDone reports a finished transfer with its checksum.
	EventTransferDone
	// EventSceneDone reports that the scene has finished.
	EventSceneDone
)

// Event is one milestone of a scene.
type Event struct {
	Kind     EventKind
	Transfer int    // index of the transfer, or -1 for scene wide events
	Text     string // short label, for example the file name
	Detail   string // the full line to show
}

// Describe renders the event as a single console line.
func (e Event) Describe() string {
	if e.Detail != "" {
		return e.Detail
	}
	return e.Text
}

// Simulation is a scene that can be advanced by a clock.
type Simulation interface {
	// Advance moves the simulation forward and returns the milestones that
	// happened in that slice of time.
	Advance(dt int64) []Event
	// Done reports whether the scene has finished.
	Done() bool
	// Total returns the expected length of the scene in virtual milliseconds.
	Total() int64
}

// Caption is the heading shown above a scene.
type Caption struct {
	Title string
	Lines []string
}

// FormatBytes renders a byte count the way the console does.
func FormatBytes(n int64) string {
	return config.FormatBytes(n)
}
