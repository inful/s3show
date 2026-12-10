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
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/creack/pty"
)

// timeout bounds the capture. The scenes are animated, so the child may not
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
	// CI is dropped on purpose. A library that draws colour asks the
	// terminal whether it is one, and termenv answers "no" whenever CI is
	// set, so the capture would show a program that has colour turned off
	// on a terminal that has it on. The capture is about what the program
	// draws on a terminal, so the child is given a terminal's environment.
	cmd.Env = append(cmd.Env, "CI=")
	// The child needs its own session with the pty as its controlling
	// terminal, or it cannot ask the terminal about its size.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "ptycap: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "ptycap: %s at %dx%d\n", os.Args[3], cols, rows)

	// The scenes hold their last frame on the screen until a key is
	// pressed, so the harness presses one for them. A space is harmless
	// while a scene runs: a scene ignores a key it does not know, so the
	// space only ends the hold once the scene is over.
	stopKeys := make(chan struct{})
	defer close(stopKeys)
	go pressKeys(ptmx, stopKeys)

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
	chunks := make(chan []byte, 64)
	go readChunks(ptmx, chunks)

	for {
		select {
		case <-done:
			// The child is gone: take what it drew last and stop.
			finish(chunks, 250*time.Millisecond)
			return
		case <-deadline:
			_ = cmd.Process.Kill()
			finish(chunks, 250*time.Millisecond)
			return
		case chunk, ok := <-chunks:
			if !ok {
				return
			}
			if _, werr := os.Stdout.Write(chunk); werr != nil {
				return
			}
		}
	}
}

// pressKeys presses a space for the program under the test, until the
// capture is over.
//
// The key goes to the master side of the pty, so it reaches the program as
// input. The program under the test reads it as a keypress and acts on it
// only when it is waiting for one.
func pressKeys(ptmx *os.File, stop <-chan struct{}) {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			if _, err := ptmx.Write([]byte(" ")); err != nil {
				return
			}
		}
	}
}

// readChunks copies what the pty holds into the channel until the pty
// gives an error, which is what happens once the child is gone.
func readChunks(ptmx *os.File, out chan<- []byte) {
	defer close(out)
	buf := make([]byte, 32*1024)
	for {
		n, err := ptmx.Read(buf)
		if n > 0 {
			chunk := make([]byte, n)
			copy(chunk, buf[:n])
			out <- chunk
		}
		if err != nil {
			return
		}
	}
}

// finish copies the last of the output out.
//
// The wait is bounded on purpose: the read on the pty blocks while the
// parent holds the slave side open, and nothing closes it now that the
// child has gone. A read that is only checked between reads would wait
// forever, so the deadline is what ends the capture.
func finish(chunks <-chan []byte, wait time.Duration) {
	stop := time.After(wait)
	for {
		select {
		case chunk, ok := <-chunks:
			if !ok {
				return
			}
			if _, werr := os.Stdout.Write(chunk); werr != nil {
				return
			}
		case <-stop:
			return
		}
	}
}
