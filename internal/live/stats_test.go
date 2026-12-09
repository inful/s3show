package live

import (
	"testing"
	"time"
)

func TestParseStatsFullLine(t *testing.T) {
	line := "Transferred:   \t  1.234 GiB / 2.000 GiB, 61%, 12.5 MiB/s, ETA 12s"
	st, ok := ParseStats(line)
	if !ok {
		t.Fatalf("ParseStats(%q) reported no numbers", line)
	}
	if st.Transferred == nil {
		t.Fatal("transferred bytes missing")
	}
	want := bytesOf(1.234, "GiB")
	if got := *st.Transferred; got < want-1024 || got > want+1024 {
		t.Errorf("transferred = %d, want about %d", got, want)
	}
	if st.Total == nil {
		t.Fatal("total bytes missing")
	}
	if wantTotal := int64(2.0 * (1 << 30)); *st.Total != wantTotal {
		t.Errorf("total = %d, want %d", *st.Total, wantTotal)
	}
	if st.Percent == nil {
		t.Fatal("percent missing")
	}
	if *st.Percent != 61 {
		t.Errorf("percent = %v, want 61", *st.Percent)
	}
	if st.Speed == nil {
		t.Fatal("speed missing")
	}
	wantSpeed := bytesOf(12.5, "MiB")
	if got := *st.Speed; got < wantSpeed-1024 || got > wantSpeed+1024 {
		t.Errorf("speed = %d, want about %d", got, wantSpeed)
	}
	if st.ETA == nil {
		t.Fatal("eta missing")
	}
	if *st.ETA != 12*time.Second {
		t.Errorf("eta = %v, want 12s", *st.ETA)
	}
}

func TestParseStatsPercentOnly(t *testing.T) {
	st, ok := ParseStats(" 45%, 3.2 MiB/s")
	if !ok {
		t.Fatal("ParseStats reported no numbers")
	}
	if st.Percent == nil || *st.Percent != 45 {
		t.Errorf("percent = %v, want 45", st.Percent)
	}
	if st.Speed == nil {
		t.Fatal("speed missing")
	}
	wantSpeed := bytesOf(3.2, "MiB")
	if got := *st.Speed; got < wantSpeed-1024 || got > wantSpeed+1024 {
		t.Errorf("speed = %d, want about %d", got, wantSpeed)
	}
	if st.Transferred != nil {
		t.Errorf("transferred = %v, want nil", *st.Transferred)
	}
	if st.ETA != nil {
		t.Errorf("eta = %v, want nil", *st.ETA)
	}
}

// bytesOf is the number of bytes in the given amount of the given unit.
func bytesOf(value float64, unit string) int64 {
	return sizeBytes(value, unit)
}

func TestParseStatsUnits(t *testing.T) {
	cases := []struct {
		line string
		want int64
	}{
		{"Transferred: 512 B / 1.000 KiB, 50%", 512},
		{"Transferred: 1.000 KiB / 2.000 KiB, 50%", 1024},
		{"Transferred: 1.000 MiB / 2.000 MiB, 50%", 1 << 20},
		{"Transferred: 1.000 GiB / 2.000 GiB, 50%", 1 << 30},
		{"Transferred: 1.000 TiB / 2.000 TiB, 50%", 1 << 40},
	}
	for _, c := range cases {
		st, ok := ParseStats(c.line)
		if !ok {
			t.Errorf("ParseStats(%q) reported no numbers", c.line)
			continue
		}
		if st.Transferred == nil || *st.Transferred != c.want {
			t.Errorf("ParseStats(%q).Transferred = %v, want %d", c.line, st.Transferred, c.want)
		}
	}
}

func TestParseStatsNoUnitOnLeft(t *testing.T) {
	// rclone prints "0 / 0 Bytes" when nothing was transferred yet.
	st, ok := ParseStats("Transferred: 0 / 0 Bytes, 0%, 0 Bytes/s")
	if !ok {
		t.Fatal("ParseStats reported no numbers")
	}
	if st.Transferred == nil || *st.Transferred != 0 {
		t.Errorf("transferred = %v, want 0", st.Transferred)
	}
	if st.Total == nil || *st.Total != 0 {
		t.Errorf("total = %v, want 0", st.Total)
	}
}

func TestParseStatsETA(t *testing.T) {
	cases := []struct {
		text string
		want time.Duration
		ok   bool
	}{
		{"Transferred: 1 MiB / 2 MiB, 50%, 1 MiB/s, ETA 12s", 12 * time.Second, true},
		{"Transferred: 1 MiB / 2 MiB, 50%, 1 MiB/s, ETA 1m30s", 90 * time.Second, true},
		{"Transferred: 1 MiB / 2 MiB, 50%, 1 MiB/s, ETA 1h2m3s", time.Hour + 2*time.Minute + 3*time.Second, true},
		{"Transferred: 1 MiB / 2 MiB, 50%, 1 MiB/s, ETA -", 0, false},
	}
	for _, c := range cases {
		st, ok := ParseStats(c.text)
		if !ok {
			t.Errorf("ParseStats(%q) reported no numbers", c.text)
			continue
		}
		if c.ok {
			if st.ETA == nil {
				t.Errorf("ParseStats(%q).ETA missing", c.text)
				continue
			}
			if *st.ETA != c.want {
				t.Errorf("ParseStats(%q).ETA = %v, want %v", c.text, *st.ETA, c.want)
			}
		} else if st.ETA != nil {
			t.Errorf("ParseStats(%q).ETA = %v, want nil", c.text, *st.ETA)
		}
	}
}

func TestParseStatsIgnoresOtherLines(t *testing.T) {
	lines := []string{
		"",
		"   ",
		"Checks: 3 / 3, 100%",
		"Errors: 0",
		"Elapsed time: 1.2s",
		"Transferred:",
	}
	for _, line := range lines {
		if st, ok := ParseStats(line); ok {
			t.Errorf("ParseStats(%q) = %+v, want no numbers", line, st)
		}
	}
}
