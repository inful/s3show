// Package live runs real rclone commands and turns their failures into one
// friendly line.
package live

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"time"
)

// Error is a live mode failure that is reported to the user as one line.
type Error struct {
	Msg string
	Err error
}

// Error returns the message only.
//
// The wrapped error is kept for the program logic, but it is never shown:
// it would put "exit status 1" and Go file paths in front of the user.
func (e *Error) Error() string {
	return e.Msg
}

func (e *Error) Unwrap() error { return e.Err }

// binary returns the rclone executable, or a friendly error when it is
// missing.
func binary() (string, error) {
	path, err := exec.LookPath("rclone")
	if err != nil {
		return "", &Error{Msg: "rclone is not installed or not on PATH"}
	}
	return path, nil
}

// run executes rclone with the given arguments and returns its standard
// output.
func run(ctx context.Context, op string, args ...string) (string, error) {
	bin, err := binary()
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return stdout.String(), friendly(op, err, stderr.String())
	}
	return stdout.String(), nil
}

// runStreaming executes rclone and calls onLine for every line of its
// output as it arrives.
//
// rclone writes the content of a file and the tree of a directory to its
// standard output, so those are streamed. Its progress and its statistics
// go to the error stream, which is collected into the returned text.
func runStreaming(ctx context.Context, op string, onLine func(string), args ...string) (string, error) {
	bin, err := binary()
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", &Error{Msg: "rclone could not be started", Err: err}
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return "", &Error{Msg: "rclone could not be started", Err: err}
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		var pending string
		for {
			n, err := stdout.Read(buf)
			if n > 0 {
				pending += string(buf[:n])
				for {
					idx := strings.IndexByte(pending, '\n')
					if idx < 0 {
						break
					}
					onLine(pending[:idx])
					pending = pending[idx+1:]
				}
			}
			if err != nil {
				break
			}
		}
		if pending != "" {
			onLine(pending)
		}
	}()
	<-done
	if err := cmd.Wait(); err != nil {
		return stderr.String(), friendly(op, err, stderr.String())
	}
	return stderr.String(), nil
}

// runProgress executes rclone and calls onLine for every line of its error
// stream as it arrives.
//
// rclone writes its progress and its statistics to the error stream, so
// that is where a live progress bar has to read from. The standard output
// is collected and returned.
func runProgress(ctx context.Context, op string, onLine func(string), args ...string) (string, error) {
	bin, err := binary()
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", &Error{Msg: "rclone could not be started", Err: err}
	}
	if err := cmd.Start(); err != nil {
		return "", &Error{Msg: "rclone could not be started", Err: err}
	}
	// The error stream is read twice: once as it arrives, so the progress
	// can be drawn, and once as a whole, so the failure can be reported.
	var collected bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		var pending string
		for {
			n, err := stderr.Read(buf)
			if n > 0 {
				chunk := string(buf[:n])
				collected.WriteString(chunk)
				pending += chunk
				// A progress line ends with a carriage return, and a
				// statistics line ends with a newline. Both are a
				// complete line for the reader.
				for {
					idx := strings.IndexAny(pending, "\r\n")
					if idx < 0 {
						break
					}
					onLine(pending[:idx])
					pending = pending[idx+1:]
				}
			}
			if err != nil {
				break
			}
		}
		if pending != "" {
			onLine(pending)
		}
	}()
	<-done
	if err := cmd.Wait(); err != nil {
		return stdout.String(), friendly(op, err, collected.String())
	}
	return stdout.String(), nil
}

// timeout returns a context that gives up after the given number of seconds.
func timeout(seconds int) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), time.Duration(seconds)*time.Second)
}
