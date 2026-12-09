package live

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Stats holds the transfer numbers that rclone prints while it works.
//
// Every field is a pointer because rclone's own output is partial in
// different ways from build to build: one line may carry the percentage and
// the speed but no ETA, another may carry the byte counts and no percentage.
// A nil field means "rclone did not say".
type Stats struct {
	Transferred *int64         // bytes transferred so far
	Total       *int64         // total bytes, nil when rclone does not know it
	Percent     *float64       // 0..100
	Speed       *int64         // bytes per second
	ETA         *time.Duration // time left, nil when rclone does not know it
}

// The shape of rclone's own statistics line:
//
//	Transferred:   	  1.234 GiB / 2.000 GiB, 61%, 12.5 MiB/s, ETA 12s
//
// The byte pair comes first, then the percentage, then the speed and
// finally the ETA. The unit of a size may be missing on the left hand side
// ("0 / 0 Bytes"), so the group is optional there.
// statsUnit is the unit of a size as rclone prints it: the binary units
// KiB, MiB and so on, and plain bytes as B or Bytes.
const statsUnit = `([KMGTPE]i?B|Bytes?|B)`

var (
	statsPairRe  = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*` + statsUnit + `?\s*/\s*([0-9]+(?:\.[0-9]+)?)\s*` + statsUnit)
	statsPctRe   = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*%`)
	statsSpeedRe = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*` + statsUnit + `\s*/\s*s`)
	statsETARe   = regexp.MustCompile(`(?i)ETA\s*([^\s,]+)`)
	statsDurRe   = regexp.MustCompile(`^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+(?:\.[0-9]+)?)s)?$`)
)

// statsNoise marks the lines of the statistics block that do not describe
// the transfer itself. Parsing them would mix the check counter into the
// byte counts.
var statsNoise = []string{"Checks:", "Errors:", "Elapsed time:", "Deleted:", "Renamed:"}

// ParseStats reads one line of rclone's own statistics.
//
// The full line rclone prints with --stats-one-line is
//
//	Transferred:   	  1.234 GiB / 2.000 GiB, 61%, 12.5 MiB/s, ETA 12s
//
// and some builds print only the percentage and the speed, such as
//
//	45%, 3.2 MiB/s
//
// It reports whether the line carried any usable number. A line of another
// part of the statistics block, such as the check counter, is ignored.
func ParseStats(line string) (Stats, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return Stats{}, false
	}
	for _, noise := range statsNoise {
		if strings.Contains(trimmed, noise) {
			return Stats{}, false
		}
	}

	body := trimmed
	if idx := strings.Index(trimmed, "Transferred:"); idx >= 0 {
		body = trimmed[idx+len("Transferred:"):]
	}

	var st Stats

	if m := statsPairRe.FindStringSubmatch(body); m != nil {
		transferred := sizeBytes(mustFloat(m[1]), m[2])
		total := sizeBytes(mustFloat(m[3]), m[4])
		st.Transferred = &transferred
		st.Total = &total
	}
	if m := statsPctRe.FindStringSubmatch(body); m != nil {
		pct := mustFloat(m[1])
		st.Percent = &pct
	}
	if m := statsSpeedRe.FindStringSubmatch(body); m != nil {
		speed := sizeBytes(mustFloat(m[1]), m[2])
		st.Speed = &speed
	}
	if m := statsETARe.FindStringSubmatch(body); m != nil {
		if eta, ok := parseDuration(m[1]); ok {
			st.ETA = &eta
		}
	}

	if st.Transferred == nil && st.Total == nil && st.Percent == nil && st.Speed == nil && st.ETA == nil {
		return Stats{}, false
	}
	return st, true
}

// sizeBytes turns a number and a unit into a number of bytes.
//
// The units are the binary ones rclone prints: KiB, MiB, GiB and so on, plus
// B and Bytes for plain bytes.
func sizeBytes(value float64, unit string) int64 {
	multiplier := int64(1)
	switch strings.ToUpper(unit) {
	case "KIB":
		multiplier = 1 << 10
	case "MIB":
		multiplier = 1 << 20
	case "GIB":
		multiplier = 1 << 30
	case "TIB":
		multiplier = 1 << 40
	case "PIB":
		multiplier = 1 << 50
	case "EIB":
		multiplier = 1 << 60
	}
	return int64(value * float64(multiplier))
}

// parseDuration reads the duration rclone prints after "ETA".
//
// It knows the shapes rclone uses, "12s", "1m30s" and "1h2m3s", and treats
// the dash rclone prints for an unknown estimate as no estimate at all.
func parseDuration(s string) (time.Duration, bool) {
	if s == "" || s == "-" {
		return 0, false
	}
	m := statsDurRe.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	var d time.Duration
	if m[1] != "" {
		h, _ := strconv.Atoi(m[1])
		d += time.Duration(h) * time.Hour
	}
	if m[2] != "" {
		min, _ := strconv.Atoi(m[2])
		d += time.Duration(min) * time.Minute
	}
	if m[3] != "" {
		sec, _ := strconv.ParseFloat(m[3], 64)
		d += time.Duration(sec * float64(time.Second))
	}
	if d < 0 {
		return 0, false
	}
	return d, true
}

// mustFloat reads a number that the regular expressions already matched.
func mustFloat(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}
