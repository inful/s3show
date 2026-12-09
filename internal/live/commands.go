package live

import (
	"fmt"
	"io"
	"os"
	"strings"

	"s3show/internal/config"
	"s3show/internal/ui"
)

// Options are the options of one live command.
type Options struct {
	Remote string
	Path   string
	Src    string
}

// ViewConfig says how the live panels are drawn.
//
// The app computes the colour and the plain flag from the command line and
// from the terminal, and hands them down here. A live view that is not told
// about them would either lose the colours or print escape sequences into a
// plain transcript.
type ViewConfig struct {
	// Color turns the colours of the panels on.
	Color bool
	// Plain prints a static transcript instead of the animated view.
	Plain bool
	// Unicode draws the panels with the Unicode glyphs of the show.
	// When it is off the panels are drawn with the ASCII ones.
	Unicode bool
	// Scenarios hold the facilities, whose topology is drawn next to the
	// panels. It may be nil.
	Scenarios *config.Scenarios
}

// animated reports whether the live panels should be drawn.
//
// The panels move the cursor around, so they only make sense on a terminal.
// When the output is a file, or a pipe, the plain transcript is written
// instead: it can be pasted into the slides and it contains no escape
// sequence at all.
func (c ViewConfig) animated() bool {
	return !c.Plain && ui.IsTerminal(os.Stdout)
}

// ListRemotes runs rclone listremotes and writes the remotes.
//
// On a terminal the remotes are drawn in the live panels; when the output is
// a file or a pipe the names are written one per line, so the transcript
// stays plain and can be pasted into the slides.
func ListRemotes(w io.Writer) error {
	return ListRemotesView(w, ViewConfig{Color: ui.ColorEnabled(false), Unicode: true})
}

// ListRemotesView runs rclone listremotes and draws it in the live panels.
func ListRemotesView(w io.Writer, cfg ViewConfig) error {
	if !cfg.animated() {
		return listRemotesPlain(w)
	}
	style := panelStyle(cfg.Color, cfg.Unicode)
	// The rclone binary is checked before the terminal is taken over, so
	// a machine without rclone gets the friendly line instead of an
	// error about a terminal it never opened.
	if _, err := binary(); err != nil {
		return err
	}
	return runAnimated(w, style, "listremotes", "the remotes rclone knows", "remotes", false, nil,
		func(send func(liveMsg), _ func(Stats), _ func(int64)) error {
			remotes, err := listRemoteNames()
			if err != nil {
				return err
			}
			if len(remotes) == 0 {
				send(liveMsg{text: "no remotes are configured in rclone"})
				return nil
			}
			for _, r := range remotes {
				send(liveMsg{text: r})
			}
			return nil
		})
}

// listRemotesPlain writes the remotes as a static transcript.
func listRemotesPlain(w io.Writer) error {
	remotes, err := listRemoteNames()
	if err != nil {
		return err
	}
	if len(remotes) == 0 {
		fmt.Fprintln(w, "no remotes are configured in rclone")
		return nil
	}
	for _, r := range remotes {
		fmt.Fprintln(w, r)
	}
	return nil
}

// listRemoteNames runs rclone listremotes and returns the names of the
// remotes, without the trailing colon rclone puts after them.
func listRemoteNames() ([]string, error) {
	ctx, cancel := timeout(30)
	defer cancel()
	out, err := run(ctx, "listremotes", "listremotes")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		names = append(names, strings.TrimSuffix(l, ":"))
	}
	return names, nil
}

// Cat runs rclone cat and writes the file to w.
//
// On a terminal the real bytes stream into the live panels; when the output
// is a file or a pipe they are written plainly.
func Cat(w io.Writer, opts Options) error {
	return CatView(w, opts, ViewConfig{Color: ui.ColorEnabled(false), Unicode: true})
}

// CatView runs rclone cat and streams the real bytes into the live panels.
func CatView(w io.Writer, opts Options, cfg ViewConfig) error {
	if err := requireRemote(opts); err != nil {
		return err
	}
	if !cfg.animated() {
		return catPlain(w, opts)
	}
	style := panelStyle(cfg.Color, cfg.Unicode)
	target := remotePath(opts)
	// The rclone binary is checked before the terminal is taken over, so
	// a machine without rclone gets the friendly line instead of an
	// error about a terminal it never opened.
	if _, err := binary(); err != nil {
		return err
	}
	return runAnimated(w, style, "cat", "streaming "+target, "content", false, nil,
		func(send func(liveMsg), _ func(Stats), sendBytes func(int64)) error {
			ctx, cancel := timeout(600)
			defer cancel()
			var count int64
			_, err := runStreaming(ctx, "cat", func(line string) {
				count += int64(len(line)) + 1
				sendBytes(count)
				send(liveMsg{text: line})
			}, "cat", target)
			return err
		})
}

// catPlain writes the file as a static transcript.
func catPlain(w io.Writer, opts Options) error {
	ctx, cancel := timeout(600)
	defer cancel()
	target := remotePath(opts)
	out, err := run(ctx, "cat", "cat", target)
	if err != nil {
		return err
	}
	_, _ = io.WriteString(w, out)
	if out != "" && !strings.HasSuffix(out, "\n") {
		fmt.Fprintln(w)
	}
	return nil
}

// CopyTo runs rclone copyto and writes the progress to w.
//
// On a terminal the real progress is drawn in the live panels; when the
// output is a file or a pipe the final statistics are written plainly.
func CopyTo(w io.Writer, opts Options) error {
	return CopyToView(w, opts, ViewConfig{Color: ui.ColorEnabled(false), Unicode: true})
}

// CopyToView runs rclone copyto and draws its real progress in the panels.
//
// The numbers on the screen come from rclone's own statistics, which are
// parsed out of its error stream. Nothing is invented.
func CopyToView(w io.Writer, opts Options, cfg ViewConfig) error {
	if err := requireRemote(opts); err != nil {
		return err
	}
	if err := requireSource(opts); err != nil {
		return err
	}
	if !cfg.animated() {
		return copytoPlain(w, opts)
	}
	style := panelStyle(cfg.Color, cfg.Unicode)
	target := remotePath(opts)
	// The rclone binary is checked before the terminal is taken over, so
	// a machine without rclone gets the friendly line instead of an
	// error about a terminal it never opened.
	if _, err := binary(); err != nil {
		return err
	}
	return runAnimated(w, style, "copyto", "copying "+opts.Src+" to "+target, "transfer", true, cfg.Scenarios,
		func(send func(liveMsg), sendStats func(Stats), sendBytes func(int64)) error {
			ctx, cancel := timeout(3600)
			defer cancel()
			var count int64
			_, err := runProgress(ctx, "copyto", func(line string) {
				count += int64(len(line)) + 1
				sendBytes(count)
				if st, ok := ParseStats(line); ok {
					sendStats(st)
				}
			}, "copyto", opts.Src, target, "--stats", "1s", "--stats-one-line")
			return err
		})
}

// describeStats renders the statistics of a copy as one line.
func describeStats(st Stats) string {
	var parts []string
	if st.Transferred != nil {
		parts = append(parts, formatSize(*st.Transferred))
	}
	if st.Total != nil {
		parts = append(parts, "of "+formatSize(*st.Total))
	}
	if st.Percent != nil {
		parts = append(parts, fmt.Sprintf("%.0f%%", *st.Percent))
	}
	if st.Speed != nil {
		parts = append(parts, formatRate(*st.Speed))
	}
	if st.ETA != nil {
		parts = append(parts, "eta "+formatDuration(int64(st.ETA.Seconds())))
	}
	if len(parts) == 0 {
		return "rclone copyto finished"
	}
	return strings.Join(parts, "  ")
}

// copytoPlain writes the final statistics of the copy as a static
// transcript.
func copytoPlain(w io.Writer, opts Options) error {
	ctx, cancel := timeout(3600)
	defer cancel()
	target := remotePath(opts)
	var last Stats
	var found bool
	_, err := runProgress(ctx, "copyto", func(line string) {
		if st, ok := ParseStats(line); ok {
			last = st
			found = true
		}
	}, "copyto", opts.Src, target, "--stats", "1s", "--stats-one-line")
	if err != nil {
		return err
	}
	if !found {
		fmt.Fprintln(w, "rclone copyto finished")
		return nil
	}
	fmt.Fprintln(w, describeStats(last))
	return nil
}

// Tree runs rclone tree and writes the listing to w.
//
// On a terminal the real listing grows in the live panels; when the output
// is a file or a pipe it is written plainly.
func Tree(w io.Writer, opts Options) error {
	return TreeView(w, opts, ViewConfig{Color: ui.ColorEnabled(false), Unicode: true})
}

// TreeView runs rclone tree and streams the real listing into the panels.
func TreeView(w io.Writer, opts Options, cfg ViewConfig) error {
	if err := requireRemote(opts); err != nil {
		return err
	}
	if !cfg.animated() {
		return treePlain(w, opts)
	}
	style := panelStyle(cfg.Color, cfg.Unicode)
	target := remotePath(opts)
	// The rclone binary is checked before the terminal is taken over, so
	// a machine without rclone gets the friendly line instead of an
	// error about a terminal it never opened.
	if _, err := binary(); err != nil {
		return err
	}
	return runAnimated(w, style, "tree", "the tree of "+target, "listing", false, nil,
		func(send func(liveMsg), _ func(Stats), _ func(int64)) error {
			ctx, cancel := timeout(600)
			defer cancel()
			_, err := runStreaming(ctx, "tree", func(line string) {
				send(liveMsg{text: line})
			}, "tree", target)
			return err
		})
}

// treePlain writes the listing as a static transcript.
func treePlain(w io.Writer, opts Options) error {
	ctx, cancel := timeout(600)
	defer cancel()
	target := remotePath(opts)
	out, err := run(ctx, "tree", "tree", target)
	if err != nil {
		return err
	}
	_, _ = io.WriteString(w, out)
	return nil
}

// requireRemote checks that the user named a remote.
//
// When rclone is installed the configured remotes are read as well, so the
// message can name the remote that was asked for and the remotes that do
// exist. That is the difference between "something went wrong" and a line
// the person on stage can act on.
func requireRemote(opts Options) error {
	remote := strings.TrimSpace(opts.Remote)
	if remote == "" {
		return &Error{Msg: "no remote given, use --remote NAME"}
	}
	if err := checkRemote(remote); err != nil {
		return err
	}
	return nil
}

// checkRemote compares the remote the user asked for with the remotes
// rclone knows.
//
// When rclone is not installed there is nothing to compare against, so the
// check passes and the call itself reports the missing binary.
func checkRemote(remote string) error {
	if _, err := binary(); err != nil {
		return nil
	}
	known, err := listRemoteNames()
	if err != nil {
		// The list could not be read. The call that follows will report
		// the real problem.
		return nil
	}
	name := strings.TrimSuffix(remote, ":")
	for _, k := range known {
		if k == name {
			return nil
		}
	}
	return &Error{Msg: remoteNotConfiguredMessage(name, known)}
}

// requireSource checks that the user named a source file.
func requireSource(opts Options) error {
	if strings.TrimSpace(opts.Src) == "" {
		return &Error{Msg: "no source file given, use --src LOCAL"}
	}
	return nil
}

// remotePath builds the remote:path argument of rclone.
//
// A remote may be given with or without a trailing colon, and the path with
// or without a leading slash. An empty path is the root of the remote.
func remotePath(opts Options) string {
	remote := strings.TrimSuffix(strings.TrimSpace(opts.Remote), ":")
	path := strings.TrimPrefix(strings.TrimSpace(opts.Path), "/")
	if path == "" {
		return remote + ":"
	}
	return remote + ":" + path
}
