// Command ptycap runs a program on a pseudo-terminal of a given size and
// copies what it drew to stdout.
//
// It exists because "script -q" does NOT set the terminal window size: the
// child sees the wrong width and lays itself out for the wrong terminal, so
// a measurement taken through it is quietly wrong. This sets the window size
// before the child starts, so the program under test sees exactly the size
// asked for.
//
// Usage:
//
//	ptycap <cols> <rows> <program> [args...]
//
// The size actually given to the child is printed to stderr, so a caller can
// see that the harness took effect.
package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/creack/pty"
)

// timeout bounds the capture. The scenes are animated, so the child does not
// exit on its own; it is stopped once the frames have been drawn.
const timeout = 20 * time.Second

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: ptycap <cols> <rows> <program> [args...]")
		os.Exit(2)
	}
	cols, err := strconv.Atoi(os.Args[1])
	if err != nil || cols <= 0 {
		fmt.Fprintln(os.Stderr, "ptycap: the width must be a positive number")
		os.Exit(2)
	}
	rows, err := strconv.Atoi(os.Args[2])
	if err != nil || rows <= 0 {
		fmt.Fprintln(os.Stderr, "ptycap: the height must be a positive number")
		os.Exit(2)
	}

	ptmx, tty, err := pty.Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ptycap: open pty: %v\n", err)
		os.Exit(1)
	}
	defer ptmx.Close()
	defer tty.Close()

	// The size has to be set BEFORE the child starts, or the child reads the
	// default size on its first terminal query.
	if err := pty.Setsize(ptmx, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)}); err != nil {
		fmt.Fprintf(os.Stderr, "ptycap: set size: %v\n", err)
		os.Exit(1)
	}

	cmd := exec.Command(os.Args[3], os.Args[4:]...)
	cmd.Stdin = tty
	cmd.Stdout = tty
	cmd.Stderr = tty
	cmd.Env = append(os.Environ(),
		"TERM=xterm-256color",
		fmt.Sprintf("COLUMNS=%d", cols),
		fmt.Sprintf("LINES=%d", rows),
	)
	// The child needs its own session with the pty as its controlling
	// terminal, or it cannot ask the terminal about its size.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "ptycap: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "ptycap: %s at %dx%d\n", os.Args[3], cols, rows)

	// Stop the child when the capture is over: the scenes animate forever.
	stop := make(chan struct{})
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		select {
		case <-stop:
		case <-sig:
		}
		_ = cmd.Process.Kill()
	}()
	defer close(stop)

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	deadline := time.After(timeout)
	buf := make([]byte, 32*1024)
	for {
		select {
		case <-done:
			// Take whatever is still buffered in the pty.
			drain(ptmx, buf)
			return
		case <-deadline:
			_ = cmd.Process.Kill()
			drain(ptmx, buf)
			return
		default:
		}
		n, err := ptmx.Read(buf)
		if n > 0 {
			if _, werr := os.Stdout.Write(buf[:n]); werr != nil {
				return
			}
			continue
		}
		if err != nil {
			if err == io.EOF {
				return
			}
			return
		}
	}
}

// drain copies whatever the pty still holds into stdout.
func drain(ptmx *os.File, buf []byte) {
	for {
		n, err := ptmx.Read(buf)
		if n > 0 {
			if _, werr := os.Stdout.Write(buf[:n]); werr != nil {
				return
			}
			continue
		}
		if err != nil {
			return
		}
	}
}
