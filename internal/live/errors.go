package live

import (
	"fmt"
	"strings"
)

// friendly turns an rclone failure into a single readable sentence.
//
// The mapping is a pure function of the operation and the text rclone wrote
// to its error stream, so it can be tested without rclone installed.
//
// The order of the cases matters. The specific cases come first, because
// rclone's own wording overlaps: a missing directory also says "not found",
// so the wider case would otherwise swallow the narrower one.
func friendly(op string, err error, stderr string) error {
	return &Error{Msg: friendlyMessage(op, stderr), Err: err}
}

// friendlyMessage is the message part of a failed rclone call.
//
// It never contains a newline, so the failure is reported as exactly one
// line, and it never contains a Go error chain: the caller sees a sentence
// about rclone, not "exit status 1" and not a path in the Go source.
func friendlyMessage(op string, stderr string) string {
	msg := strings.TrimSpace(stderr)
	lower := strings.ToLower(msg)

	switch {
	case strings.Contains(lower, "didn't find section in config file"),
		strings.Contains(lower, "section not found"),
		strings.Contains(lower, "not found in config file"),
		strings.Contains(lower, "no such remote"):
		return fmt.Sprintf("rclone remote not configured for %s", op)
	case strings.Contains(lower, "permission denied"),
		strings.Contains(lower, "access denied"),
		strings.Contains(lower, "forbidden"):
		return fmt.Sprintf("rclone was not allowed to read that for %s", op)
	case strings.Contains(lower, "directory not found"),
		strings.Contains(lower, "couldn't find directory"),
		strings.Contains(lower, "is a directory"):
		return fmt.Sprintf("rclone could not find that directory for %s", op)
	case strings.Contains(lower, "object not found"),
		strings.Contains(lower, "not found"),
		strings.Contains(lower, "no such file"):
		return fmt.Sprintf("rclone could not find that path for %s", op)
	}

	if first := firstLine(msg); first != "" {
		return fmt.Sprintf("rclone %s failed: %s", op, first)
	}
	return fmt.Sprintf("rclone %s failed", op)
}

// firstLine returns the first line of rclone's error text, trimmed, and
// without the trailing colon rclone sometimes ends a line with.
func firstLine(msg string) string {
	for _, line := range strings.Split(msg, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		return strings.TrimRight(line, ":")
	}
	return ""
}

// missingBinaryMessage is the line that is printed when the rclone binary
// cannot be found on the PATH.
const missingBinaryMessage = "rclone is not installed or not on PATH"

// remoteNotConfiguredMessage is the line that is printed when the remote the
// user asked for is not in the rclone configuration file.
//
// The known remotes are named, so the user can see what to pick instead.
func remoteNotConfiguredMessage(remote string, known []string) string {
	if len(known) == 0 {
		return fmt.Sprintf("rclone remote %q is not configured (no remotes are configured yet)", remote)
	}
	return fmt.Sprintf("rclone remote %q is not configured (known remotes: %s)",
		remote, strings.Join(known, ", "))
}
