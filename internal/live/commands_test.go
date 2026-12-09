package live

import (
	"strings"
	"testing"
	"time"
)

func TestRemotePath(t *testing.T) {
	cases := []struct {
		name string
		opts Options
		want string
	}{
		{"remote only", Options{Remote: "prod"}, "prod:"},
		{"remote with colon", Options{Remote: "prod:"}, "prod:"},
		{"path", Options{Remote: "prod", Path: "reports/2026"}, "prod:reports/2026"},
		{"path with slash", Options{Remote: "prod", Path: "/reports/2026"}, "prod:reports/2026"},
		{"colon and slash", Options{Remote: "prod:", Path: "/reports"}, "prod:reports"},
		{"spaces", Options{Remote: " prod ", Path: " a/b "}, "prod:a/b"},
		{"empty path is the root", Options{Remote: "prod", Path: ""}, "prod:"},
		{"empty path with slash", Options{Remote: "prod", Path: "/"}, "prod:"},
	}
	for _, c := range cases {
		if got := remotePath(c.opts); got != c.want {
			t.Errorf("%s: remotePath(%+v) = %q, want %q", c.name, c.opts, got, c.want)
		}
	}
}

func TestRequireRemoteWithoutRemote(t *testing.T) {
	err := requireRemote(Options{})
	if err == nil {
		t.Fatal("a missing remote must be an error")
	}
	if !strings.Contains(err.Error(), "--remote") {
		t.Errorf("error = %q, want it to name the flag", err.Error())
	}
	if strings.ContainsAny(err.Error(), "\n\r") {
		t.Errorf("error = %q, want a single line", err.Error())
	}
}

func TestRequireSourceWithoutSource(t *testing.T) {
	err := requireSource(Options{Remote: "prod"})
	if err == nil {
		t.Fatal("a missing source must be an error")
	}
	if !strings.Contains(err.Error(), "--src") {
		t.Errorf("error = %q, want it to name the flag", err.Error())
	}
	if strings.ContainsAny(err.Error(), "\n\r") {
		t.Errorf("error = %q, want a single line", err.Error())
	}
}

func TestDescribeStats(t *testing.T) {
	transferred := int64(1324997410)
	total := int64(2147483648)
	percent := 61.0
	speed := int64(13107200)
	eta := 12 * time.Second
	st := Stats{Transferred: &transferred, Total: &total, Percent: &percent, Speed: &speed, ETA: &eta}
	line := describeStats(st)
	for _, want := range []string{"1.2 GiB", "2.0 GiB", "61%", "12.5 MiB/s", "12s"} {
		if !strings.Contains(line, want) {
			t.Errorf("describeStats = %q, want it to contain %q", line, want)
		}
	}
}

func TestDescribeStatsWithoutNumbers(t *testing.T) {
	if line := describeStats(Stats{}); line != "rclone copyto finished" {
		t.Errorf("describeStats = %q, want the plain sentence", line)
	}
}
