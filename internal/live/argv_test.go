package live

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeRclone puts a fake rclone on the PATH.
//
// The fake writes down the arguments it was called with, one invocation per
// line, so a test can check the argument vector of every command. It also
// answers the four commands with something plausible, so the commands run
// to the end.
//
// The fake lives in the temporary directory of the test, so it is removed
// with it and never touches the machine.
func fakeRclone(t *testing.T) (binDir string, logPath string) {
	t.Helper()
	dir := t.TempDir()
	logPath = filepath.Join(dir, "argv.log")
	script := `#!/bin/sh
printf '%s\n' "$*" >> "` + logPath + `"
case "$1" in
  listremotes)
    echo "prod:"
    echo "staging:"
    ;;
  cat)
    printf 'the real content\n'
    ;;
  tree)
    echo "."
    echo "|-- manifest.csv"
    ;;
  copyto)
    echo "Transferred:   	  1.234 GiB / 2.000 GiB, 61%, 12.5 MiB/s, ETA 12s" >&2
    ;;
esac
exit 0
`
	path := filepath.Join(dir, "rclone")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("cannot write the fake rclone: %v", err)
	}
	return dir, logPath
}

// rcloneCalls returns the argument vectors the fake rclone was called with.
func rcloneCalls(t *testing.T, logPath string) []string {
	t.Helper()
	raw, err := os.ReadFile(logPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatalf("cannot read the argument log: %v", err)
	}
	var calls []string
	for _, line := range strings.Split(strings.TrimRight(string(raw), "\n"), "\n") {
		if line != "" {
			calls = append(calls, line)
		}
	}
	return calls
}

// withFakeRclone puts the fake rclone on the PATH for the duration of the
// test.
func withFakeRclone(t *testing.T) string {
	t.Helper()
	binDir, logPath := fakeRclone(t)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return logPath
}

// TestCommandArgumentVectors checks that every command calls rclone with
// the arguments the contract names.
//
// A change in the plumbing must not be able to drop the subcommand again:
// rclone would then answer "no command given", which no unit test of the
// helpers would ever see.
func TestCommandArgumentVectors(t *testing.T) {
	cases := []struct {
		name string
		run  func(w *bytes.Buffer) error
		want string
	}{
		{
			name: "listremotes",
			run: func(w *bytes.Buffer) error {
				return ListRemotes(w)
			},
			want: "listremotes",
		},
		{
			name: "cat",
			run: func(w *bytes.Buffer) error {
				return Cat(w, Options{Remote: "prod", Path: "reports/2026"})
			},
			want: "cat prod:reports/2026",
		},
		{
			name: "tree",
			run: func(w *bytes.Buffer) error {
				return Tree(w, Options{Remote: "prod"})
			},
			want: "tree prod:",
		},
		{
			name: "copyto",
			run: func(w *bytes.Buffer) error {
				return CopyTo(w, Options{Remote: "prod", Path: "out/file.dat", Src: "/etc/hosts"})
			},
			want: "copyto /etc/hosts prod:out/file.dat --stats 1s --stats-one-line",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			logPath := withFakeRclone(t)
			var out bytes.Buffer
			if err := c.run(&out); err != nil {
				t.Fatalf("the command failed: %v", err)
			}
			calls := rcloneCalls(t, logPath)
			found := false
			for _, call := range calls {
				if call == c.want {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("rclone was not called with %q; the calls were %q", c.want, calls)
			}
		})
	}
}

// TestEveryCommandCallsRcloneWithASubcommand guards against a call that
// reaches rclone without a command at all.
func TestEveryCommandCallsRcloneWithASubcommand(t *testing.T) {
	logPath := withFakeRclone(t)
	var out bytes.Buffer
	if err := ListRemotes(&out); err != nil {
		t.Fatalf("listremotes failed: %v", err)
	}
	if err := Cat(&out, Options{Remote: "prod"}); err != nil {
		t.Fatalf("cat failed: %v", err)
	}
	if err := Tree(&out, Options{Remote: "prod"}); err != nil {
		t.Fatalf("tree failed: %v", err)
	}
	if err := CopyTo(&out, Options{Remote: "prod", Src: "/etc/hosts"}); err != nil {
		t.Fatalf("copyto failed: %v", err)
	}
	for _, call := range rcloneCalls(t, logPath) {
		if strings.TrimSpace(call) == "" {
			t.Error("rclone was called without any argument")
		}
	}
}

// TestCopyToAsksForStatisticsOftenEnough checks that the copy asks rclone for
// its statistics every second.
//
// Without the interval rclone only prints its statistics once a minute, so
// the progress bar of the live view would stay empty for the whole transfer.
func TestCopyToAsksForStatisticsOftenEnough(t *testing.T) {
	logPath := withFakeRclone(t)
	var out bytes.Buffer
	if err := CopyTo(&out, Options{Remote: "prod", Src: "/etc/hosts"}); err != nil {
		t.Fatalf("copyto failed: %v", err)
	}
	calls := rcloneCalls(t, logPath)
	for _, call := range calls {
		if strings.HasPrefix(call, "copyto") {
			if !strings.Contains(call, "--stats 1s") {
				t.Errorf("the copy was called with %q, want the statistics every second", call)
			}
			return
		}
	}
	t.Errorf("rclone was never called for the copy; the calls were %q", calls)
}

// TestPlainOutputHasNoEscapeBytes checks that the plain transcript of every
// command contains no escape sequence.
func TestPlainOutputHasNoEscapeBytes(t *testing.T) {
	withFakeRclone(t)
	commands := []func(w *bytes.Buffer) error{
		func(w *bytes.Buffer) error { return ListRemotes(w) },
		func(w *bytes.Buffer) error { return Cat(w, Options{Remote: "prod"}) },
		func(w *bytes.Buffer) error { return Tree(w, Options{Remote: "prod"}) },
		func(w *bytes.Buffer) error { return CopyTo(w, Options{Remote: "prod", Src: "/etc/hosts"}) },
	}
	for _, run := range commands {
		var out bytes.Buffer
		if err := run(&out); err != nil {
			t.Fatalf("a command failed: %v", err)
		}
		if bytes.ContainsRune(out.Bytes(), 0x1b) {
			t.Errorf("the transcript contains an escape byte: %q", out.String())
		}
	}
}
