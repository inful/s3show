package scenes

import (
	"fmt"

	"s3show/internal/config"
)

// copySim is the simulation behind the copy scene: several files move in
// parallel between facilities, each chunk is acknowledged, some chunks are
// retried with a backoff, and every transfer ends with a checksum and an
// ETag.
//
// The transfers run on one virtual clock. Each transfer has a span, the time
// it needs to finish, and the chunks it acknowledges follow the clock, so the
// files really do move next to each other instead of one after the other.
type copySim struct {
	scen      *config.Scenarios
	transfers []transferState
	t         int64 // virtual milliseconds
	total     int64
	started   bool
	finished  bool
}

type transferState struct {
	cfg      config.Transfer
	chunk    int
	bytes    int64
	retries  int
	backoff  int64
	started  bool
	done     bool
	checksum string
	etag     string
	// span is the virtual time the transfer needs, elapsed the time it has
	// been running and rate the bytes per second it reached.
	span    int64
	elapsed int64
	rate    float64
}

// NewCopy builds the copy scene.
func NewCopy(scen *config.Scenarios) Simulation {
	c := &copySim{scen: scen}
	for _, t := range scen.Transfers {
		c.transfers = append(c.transfers, transferState{
			cfg:      t,
			checksum: t.Checksum,
			etag:     t.ETag,
		})
	}
	// Every transfer takes a share of the scene. The biggest file takes the
	// longest, so the bars finish in a believable order.
	longest := int64(1)
	for _, t := range scen.Transfers {
		if t.Size > longest {
			longest = t.Size
		}
	}
	for i := range c.transfers {
		if c.transfers[i].cfg.Size <= 0 {
			c.transfers[i].cfg.Size = 1
		}
		if c.transfers[i].cfg.Chunks <= 0 {
			c.transfers[i].cfg.Chunks = 1
		}
		span := 2400 + 4800*c.transfers[i].cfg.Size/longest
		c.transfers[i].span = span
		c.total += span
	}
	if c.total == 0 {
		c.total = 1
	}
	return c
}

func (c *copySim) Done() bool   { return c.finished }
func (c *copySim) Total() int64 { return c.total }

// Advance moves the simulation by dt virtual milliseconds.
func (c *copySim) Advance(dt int64) []Event {
	var out []Event
	c.t += dt
	if !c.started {
		c.started = true
		out = append(out, Event{Kind: EventLog, Detail: "copy: opening session to the object stores"})
		for i, t := range c.transfers {
			from, _ := c.scen.FacilityByName(t.cfg.From)
			to, _ := c.scen.FacilityByName(t.cfg.To)
			out = append(out, Event{
				Kind:     EventLog,
				Transfer: i,
				Text:     t.cfg.File,
				Detail: fmt.Sprintf("copy: %s -> %s  %s -> %s  (%s)",
					t.cfg.File, t.cfg.To, t.cfg.From, t.cfg.To,
					describeFacilities(from, to)),
			})
		}
	}

	for i := range c.transfers {
		t := &c.transfers[i]
		if t.done {
			continue
		}
		if !t.started {
			t.started = true
			out = append(out, Event{
				Kind:     EventLog,
				Transfer: i,
				Text:     t.cfg.File,
				Detail: fmt.Sprintf("copy: %s queued, %d chunks, %s",
					t.cfg.File, t.cfg.Chunks, FormatBytes(t.cfg.Size)),
			})
		}
		t.elapsed += dt
		if t.backoff > 0 {
			t.backoff -= dt
			if t.backoff <= 0 {
				t.backoff = 0
				out = append(out, Event{
					Kind:     EventRetryCleared,
					Transfer: i,
					Text:     t.cfg.File,
					Detail:   fmt.Sprintf("retry cleared: %s resumed after backoff", t.cfg.File),
				})
			}
			continue
		}
		if t.elapsed > 0 {
			// Bytes per second of virtual time.
			t.rate = float64(t.bytes) / (float64(t.elapsed) / 1000.0)
		}

		// The clock decides how many chunks the transfer has acknowledged.
		progress := float64(t.elapsed) / float64(t.span)
		if progress > 1 {
			progress = 1
		}
		target := int(progress * float64(t.cfg.Chunks))
		for t.chunk < target {
			t.chunk++
			// The chunk sizes add up exactly to the file size, so the last
			// chunk carries the remainder.
			chunkSize := t.cfg.Size / int64(t.cfg.Chunks)
			if t.chunk == t.cfg.Chunks {
				chunkSize = t.cfg.Size - t.bytes
				if chunkSize < 0 {
					chunkSize = 0
				}
			}
			t.bytes += chunkSize
			if t.bytes > t.cfg.Size {
				t.bytes = t.cfg.Size
			}
			// The configured retries happen on the first chunks.
			if t.retries < t.cfg.Retries && t.chunk <= t.cfg.Retries {
				t.retries++
				t.backoff = 250
				out = append(out, Event{
					Kind:     EventRetry,
					Transfer: i,
					Text:     t.cfg.File,
					Detail: fmt.Sprintf("chunk %d/%d of %s failed, retry %d in 250ms",
						t.chunk, t.cfg.Chunks, t.cfg.File, t.retries),
				})
				break
			}
			out = append(out, Event{
				Kind:     EventChunk,
				Transfer: i,
				Text:     t.cfg.File,
				Detail: fmt.Sprintf("chunk %d/%d acknowledged for %s",
					t.chunk, t.cfg.Chunks, t.cfg.File),
			})
			out = append(out, Event{
				Kind:     EventPacket,
				Transfer: i,
				Text:     t.cfg.File,
				Detail: fmt.Sprintf("%s -> %s  packet %d  %s",
					t.cfg.From, t.cfg.To, t.chunk, FormatBytes(chunkSize)),
			})
		}

		// A progress milestone every quarter of the transfer.
		quarter := t.cfg.Chunks / 4
		if quarter > 0 && t.chunk > 0 && t.chunk%quarter == 0 && t.chunk < t.cfg.Chunks {
			out = append(out, Event{
				Kind:     EventProgress,
				Transfer: i,
				Text:     t.cfg.File,
				Detail: fmt.Sprintf("%s: %d%%  %s/s  eta %s",
					t.cfg.File, int(percent(t)), FormatBytes(int64(t.rate)), etaOf(t)),
			})
		}

		if t.chunk >= t.cfg.Chunks && t.backoff == 0 {
			t.done = true
			out = append(out, Event{
				Kind:     EventTransferDone,
				Transfer: i,
				Text:     t.cfg.File,
				Detail: fmt.Sprintf("transfer complete: %s  %s  checksum %s  etag %s",
					t.cfg.File, FormatBytes(t.cfg.Size), t.checksum, t.etag),
			})
		}
	}

	allDone := true
	for _, t := range c.transfers {
		if !t.done {
			allDone = false
			break
		}
	}
	if allDone && !c.finished {
		c.finished = true
		out = append(out, Event{
			Kind: EventSceneDone,
			Detail: fmt.Sprintf("copy: %d transfers complete, %s moved in total",
				len(c.transfers), FormatBytes(c.totalBytes())),
		})
	}
	return out
}

func (c *copySim) totalBytes() int64 {
	var n int64
	for _, t := range c.transfers {
		n += t.cfg.Size
	}
	return n
}

func percent(t *transferState) float64 {
	if t.cfg.Size <= 0 {
		return 0
	}
	return float64(t.bytes) / float64(t.cfg.Size) * 100
}

// etaOf returns the remaining virtual time of a transfer.
func etaOf(t *transferState) string {
	if t.rate <= 0 {
		return "0s"
	}
	remaining := float64(t.cfg.Size-t.bytes) / t.rate
	return fmt.Sprintf("%.1fs", remaining)
}

// Progress reports the state of one transfer for the animated view.
type Progress struct {
	File       string
	Bytes      int64
	Size       int64
	Percent    float64
	Retries    int
	Backoff    bool
	Done       bool
	Throughput float64
	ETA        string
	ETag       string
	Checksum   string
}

// CopyProgress returns the progress of every transfer of the copy scene.
func CopyProgress(s Simulation) []Progress {
	c, ok := s.(*copySim)
	if !ok {
		return nil
	}
	out := make([]Progress, 0, len(c.transfers))
	for i := range c.transfers {
		t := &c.transfers[i]
		p := Progress{
			File:       t.cfg.File,
			Bytes:      t.bytes,
			Size:       t.cfg.Size,
			Retries:    t.retries,
			Backoff:    t.backoff > 0,
			Done:       t.done,
			Throughput: t.rate,
			ETA:        etaOf(t),
			ETag:       t.etag,
			Checksum:   t.checksum,
		}
		if t.cfg.Size > 0 {
			p.Percent = float64(t.bytes) / float64(t.cfg.Size)
		}
		out = append(out, p)
	}
	return out
}

func describeFacilities(from, to config.Facility) string {
	if from.Name == "" || to.Name == "" {
		return "two facilities"
	}
	return fmt.Sprintf("%s rtt %dms %s, %s rtt %dms %s",
		from.Name, from.Latency, from.Uplink, to.Name, to.Latency, to.Uplink)
}
