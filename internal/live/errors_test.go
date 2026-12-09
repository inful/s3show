package live

import (
	"errors"
	"strings"
	"testing"
)

func TestFriendlyMessageRemoteNotConfigured(t *testing.T) {
	cases := []string{
		"Failed to load config file: section not found: doesnotexist",
		"didn't find section in config file",
		"remote not found in config file",
		"no such remote",
	}
	for _, stderr := range cases {
		msg := friendlyMessage("cat", stderr)
		if !strings.Contains(msg, "not configured") {
			t.Errorf("friendlyMessage(%q) = %q, want a message about a missing remote", stderr, msg)
		}
	}
}

func TestFriendlyMessagePermissionDenied(t *testing.T) {
	cases := []string{
		"Permission denied",
		"access denied",
		"403 Forbidden",
	}
	for _, stderr := range cases {
		msg := friendlyMessage("cat", stderr)
		if !strings.Contains(msg, "not allowed") {
			t.Errorf("friendlyMessage(%q) = %q, want a message about permissions", stderr, msg)
		}
	}
}

func TestFriendlyMessageDirectoryNotFound(t *testing.T) {
	// A missing directory also says "not found", so the narrower case has
	// to win over the wider one.
	stderr := "directory not found"
	msg := friendlyMessage("tree", stderr)
	if !strings.Contains(msg, "directory") {
		t.Errorf("friendlyMessage(%q) = %q, want a message about the directory", stderr, msg)
	}
	if strings.Contains(msg, "that path") {
		t.Errorf("friendlyMessage(%q) = %q, want the directory case, not the path case", stderr, msg)
	}
}

func TestFriendlyMessageObjectNotFound(t *testing.T) {
	cases := []string{
		"object not found",
		"file not found",
		"no such file or directory",
	}
	for _, stderr := range cases {
		msg := friendlyMessage("cat", stderr)
		if !strings.Contains(msg, "could not find that path") {
			t.Errorf("friendlyMessage(%q) = %q, want a message about the path", stderr, msg)
		}
	}
}

func TestFriendlyMessageGeneric(t *testing.T) {
	msg := friendlyMessage("copyto", "something went wrong\nmore detail")
	if msg != "rclone copyto failed: something went wrong" {
		t.Errorf("friendlyMessage = %q, want the first line of rclone's own error", msg)
	}
}

func TestFriendlyMessageEmptyStderr(t *testing.T) {
	msg := friendlyMessage("copyto", "")
	if msg != "rclone copyto failed" {
		t.Errorf("friendlyMessage = %q, want the plain failure sentence", msg)
	}
}

func TestFriendlyMessageIsAlwaysOneLine(t *testing.T) {
	stderrs := []string{
		"Failed to load config file: section not found: doesnotexist\nUsage:\n  rclone copyto <src> <dst>",
		"line one\nline two\nline three",
		"\n\n\n",
	}
	for _, stderr := range stderrs {
		msg := friendlyMessage("cat", stderr)
		if strings.ContainsAny(msg, "\n\r") {
			t.Errorf("friendlyMessage(%q) = %q, want a single line", stderr, msg)
		}
	}
}

func TestFriendlyErrorCarriesNoGoChain(t *testing.T) {
	cause := errors.New("exit status 1")
	err := friendly("cat", cause, "something went wrong")
	if !strings.Contains(err.Error(), "rclone cat failed") {
		t.Errorf("error = %q, want a message about rclone", err.Error())
	}
	if !errors.Is(err, cause) {
		t.Error("the cause should still be reachable for the program logic")
	}
}

func TestRemoteNotConfiguredMessage(t *testing.T) {
	msg := remoteNotConfiguredMessage("doesnotexist", []string{"prod", "staging"})
	if !strings.Contains(msg, "doesnotexist") {
		t.Errorf("message = %q, want it to name the remote", msg)
	}
	if !strings.Contains(msg, "prod, staging") {
		t.Errorf("message = %q, want it to name the known remotes", msg)
	}
	if strings.Contains(msg, "\n") {
		t.Errorf("message = %q, want a single line", msg)
	}
}

func TestRemoteNotConfiguredMessageNoRemotes(t *testing.T) {
	msg := remoteNotConfiguredMessage("prod", nil)
	if !strings.Contains(msg, "prod") {
		t.Errorf("message = %q, want it to name the remote", msg)
	}
	if strings.Contains(msg, "\n") {
		t.Errorf("message = %q, want a single line", msg)
	}
}

func TestMissingBinaryMessageIsOneLine(t *testing.T) {
	if strings.ContainsAny(missingBinaryMessage, "\n\r") {
		t.Errorf("message = %q, want a single line", missingBinaryMessage)
	}
}
