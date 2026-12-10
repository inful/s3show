# s3show

![s3show demo](demo.gif)

s3show is a terminal showpiece for moving files between facilities over S3 with
rclone. It simulates four scenes — a parallel copy, a telemetry `cat`, a
growing directory tree and a pipeline that assembles a DNA molecule from the
files that were moved — and it can also drive the real `rclone` binary against
a real remote.

The simulated scenes need **no rclone, no S3 credentials and no network**. The
live commands run the real thing.

The files that move are the artefacts of a sequencing run — a sample sheet,
raw reads, an alignment, a variant call set, a reference and its annotations —
so the show reads as the pipeline that moves a run between sites.

## Requirements

- Go 1.24 or newer to build.
- `rclone` on your PATH, plus working remote credentials, only for the `live`
  commands.
- A terminal for the animated view. Without a terminal s3show prints the
  static transcript instead.
- A terminal that can draw box-drawing and block characters, which means a
  UTF-8 terminal. If yours cannot, use `--ascii` for the same picture in
  plain ASCII characters.

## Build

```sh
git clone https://github.com/inful/s3show.git
cd s3show
go build -o s3show ./cmd/s3show
```

The dependencies under `third_party/` are vendored, so the build needs no
network beyond the module proxy. `go build ./...` and `go vet ./...` pass and
leave the `go` directive at `1.24.0`.

### Why `third_party/` exists

The cached Bubble Tea dependency graph asks for a newer Go than the project
allows. `github.com/charmbracelet/bubbles v1.0.0`,
`github.com/charmbracelet/x/ansi v0.11.6` and
`github.com/charmbracelet/colorprofile v0.4.1` all declare `go 1.24.2`, so Go
rewrites the main module's directive to `1.24.2` on every build.

`go.mod` therefore carries local directory replaces:

```
replace github.com/charmbracelet/bubbles     => ./third_party/bubbles
replace github.com/charmbracelet/x/ansi      => ./third_party/x-ansi
replace github.com/charmbracelet/x/cellbuf   => ./third_party/x-cellbuf
replace github.com/charmbracelet/x/term      => ./third_party/x-term
replace github.com/charmbracelet/colorprofile => ./third_party/colorprofile
replace github.com/muesli/termenv            => ./third_party/termenv
replace github.com/creack/pty                => ./third_party/pty
```

The `bubbles` copy has its `go` directive set to `1.24.0`; the other four are
the lower-directive versions that were already in the local module cache. With
these replaces `go mod tidy`, `go build ./...` and `go vet ./...` all pass and
`go.mod` stays at `go 1.24.0`. Do not run `go get`, and do not drop the
replaces: Go would raise the directive again.

`termenv` is vendored for a different reason: the upstream OSC background
colour query has a 5 second timeout, which is a long silence in front of an
audience. The vendored copy asks the question only when it is wanted and
gives up quickly.

`creack/pty` is vendored because the offline build cannot fetch anything, and
`cmd/ptycap` needs a pseudo-terminal to measure the animated view on a
terminal of a known size:

```sh
go build -o .ptycap ./cmd/ptycap
./.ptycap 80 24 ./s3show copy --speed 2
```

Use `cmd/ptycap` for any measurement of the animated view, and not
`script -q`: `script` does not set the window size, so the child inherits the
parent's size and a measurement taken through it is silently wrong. It
reports the same width for every width you ask for, and a layout bug at 120
columns stays invisible. `cmd/ptycap` sets the size before the child starts.

`cmd/ptycap` also presses a key for the program it captures, because a scene
that is over waits for one. The key is a space, and a scene ignores a key it
does not know while it runs, so the space only ends the hold once the scene is
over.

## Usage

```
s3show [global options] <command> [options]
```

Global options work before **and** after the command word.

| Option | Meaning |
| --- | --- |
| `--no-color` | never use colour |
| `--ascii` | draw the artwork with ASCII characters only (for a terminal with a poor font) |
| `--plain` | print a static transcript instead of the animated view |
| `--speed FLOAT` | speed multiplier for the animated scenes (default `1.0`) |
| `--capture FILE` | also write the plain transcript to `FILE` |
| `--config FILE` | read the scenario file from `FILE` |
| `-h`, `--help` | show the help |
| `--version` | print the version |

### Commands

| Command | Options | What it does |
| --- | --- | --- |
| `demo` | | runs the copy, cat, tree and dna scenes |
| `show` | | runs the copy, cat, tree and dna scenes with captions |
| `copy` | `--from FACILITY` `--to FACILITY` `--file NAME` | runs the copy scene |
| `cat` | `--file NAME` | runs the cat scene |
| `tree` | `--dir PATH` | runs the tree scene |
| `dna` | | runs the pipeline scene that assembles a molecule |
| `live cat` | `--remote NAME` `--path P` | `rclone cat REMOTE:PATH` |
| `live copyto` | `--remote NAME` `--path P` `--src LOCAL` | `rclone copyto LOCAL REMOTE:PATH` |
| `live tree` | `--remote NAME` `--path P` | `rclone tree REMOTE:PATH` |
| `live listremotes` | | `rclone listremotes` |

### Help

```
$ ./s3show --help
s3show - show how files move between facilities over S3 with rclone

Usage:
  s3show [global options] <command> [options]

Global options (accepted before or after the command):
  --no-color            never use colour
  --ascii               draw the artwork with ASCII characters only
  --plain               print a static transcript instead of the animated view
  --speed FLOAT         speed multiplier for the animated scenes (default 1.0)
  --capture FILE        also write the plain transcript to FILE
  --config FILE         read the scenario file from FILE
  -h, --help            show this help
  --version             print the version

Commands:
  demo                  run the copy, cat, tree and dna scenes
  show                  run the copy, cat, tree and dna scenes with captions
  copy                  run the copy scene
                        --from FACILITY --to FACILITY --file NAME
  cat                   run the cat scene
                        --file NAME
  tree                  run the tree scene
                        --dir PATH
  dna                   run the pipeline scene that assembles a molecule
  live cat              rclone cat a remote file
                        --remote NAME [--path P]
  live copyto           rclone copyto a file to a remote
                        --remote NAME [--path P] [--src LOCAL]
  live tree             rclone tree a remote path
                        --remote NAME [--path P]
  live listremotes      list the configured rclone remotes

The simulated scenes need no rclone, no credentials and no network.
Live mode runs the real rclone binary.
```

## The scenes

**Copy** — several files move in parallel between the facilities. Each file
gets a progress bar, the throughput in bytes per second, the estimated time of
arrival, a stream of acknowledged chunks, a retry with a backoff when a chunk
fails, the network packets travelling between the two facilities, and finally
the checksum and the ETag. A console at the bottom scrolls the whole story.

**Cat** — the telemetry of one file is streamed character by character, with
timestamps and sources, the way a remote `cat` would print it.

**Tree** — a nested directory tree grows branch by branch, one entry per beat.

**DNA** — a pipeline reads the files that were moved, one at a time, and
decodes the checksum of each one into bases. The bases of all the files make
one strand of a molecule, and the strand that pairs with it is the
complement: A pairs with T, and C pairs with G. The molecule grows on the
left while the pipeline runs on the right, and the output it prints is the
same sequence the picture is drawn from.

The pipeline prints its output the way a sequencer does: a FASTA record per
file, the name of the record and its length, then the bases.

The molecule is drawn as a horizontal duplex. Each file is one row, so the
bases of a file stay together and the row a file made is the row it is seen
in:

```
  5'-GCTAACTTCAGTAGGGTGCTTCAA-3'
     |||||||||||||||||||||||||
  3'-CGATTGAAGTCATCCCACGAAGTT-5'
```

The two strands run in opposite directions, which is what a molecule is, and
the rungs between them are the base pairs.

Every base is drawn in the colour of its nucleotide — adenine green,
cytosine blue, guanine amber, thymine red — so a pair is a green base over
a red one and the eye reads the pairing off the colours rather than off the
letters. The bases the pipeline prints carry the same colours, so the output
and the picture are visibly the same sequence.

Each scene is framed: a titled panel around the artwork and a titled panel
around the log beside it. The frames are drawn with the glyph set of the
scene, so the plain ASCII set gives a square frame and the Unicode set a
rounded one.

The animated view is built with Bubble Tea and Lip Gloss, with Bubbles
providing the progress bar and the scrolling viewport.

### What you see on screen

The copy scene is drawn in four parts:

**The facility topology** — one framed box per facility, each carrying its
full name, for example `oslo`, `bergen`, `trondheim`, `skien` and `tromsø`.
Lines join the boxes, each line labelled with the current rate such as
`5.5 MiB/s`, and small packets travel
along the lines as the bytes move. The boxes are never abbreviated: the name
of a facility is the point of the picture. A name that will not fit is
elided with a marker rather than cut mid-word, and at a width too narrow to
hold the topology at all it is dropped instead of drawn badly.

**The spinning double helix** — a DNA-like double helix drawn to the right of
the topology, made of two strands that twist around each other and turn a
little further on every frame. It is the visual anchor of the demo and it
really does spin.

**A row per transfer** — a progress bar that fills as the bytes
arrive, a throughput sparkline that shows the rate over the last samples, the
live speed, an ETA and the route. This is what one of those rows looks like
in the plain transcript:

```
  bergen -> oslo
      sample-0421.bam           [##########]  18.1 MiB/s  eta 0.0s  ..*==%**@#
```

(In the animated view the same row is drawn with the block characters `█` and
`░` for the bar, and the file name and route are elided with `...` when they
do not fit, never cut mid-word. The fill of the bar runs from the colour of
the strand to the colour of the accent, so a bar in flight reads as a
gradient. In the plain transcript the route sits on its own line above the
file row, and a long name is elided the same way, so
`sample-0421_S1_L001_...` is how a long file name appears there. The plain
transcript's own log lines are elided harder still — they are frozen against
the baseline, so a route in one of them can read `oslo -> trondheim`.)

**The transfer console** — a panel at the bottom that scrolls and carries the
story of the transfer: the session opening, the chunks being queued and
acknowledged, the packets leaving each facility, the retries with their
backoff, and finally the checksum and the ETag that confirm the file arrived
intact. A line under it counts the transfers, the console lines and the spin
of the artwork.

The animated view is drawn in Unicode and in colour. The facility boxes have
rounded corners (`╭ ╮ ╰ ╯`), the links between them are drawn with the
diagonals `╱ ╲`, the packets travelling along a link are `●`, the progress
bars are filled with the block characters `█` and `░`, and the sparkline is a
ramp of the blocks `▁▂▃▄▅▆▇█`. The colour carries meaning rather than
decoration: the two strands of the helix are drawn in two different colours so
that the twist is readable, the four bases are drawn in the four colours of
their nucleotide, the labels are bright, the borders are dim, and the packets
are amber so that a travelling packet is easy to pick out of the picture.

The plain transcript and the `--capture` file are the exception. They carry
zero ANSI bytes and none of the glyphs of the artwork in every mode, because
those are the artifacts a person pastes into a document and they must not
depend on the reader's font or on their terminal understanding escapes. So
the show is Unicode and coloured, and the transcript is plain text, and both
are true at the same time because they are different outputs. `--ascii` does
not change the transcript either: it is already plain text.

The one thing the transcript may carry that is not ASCII is a letter from a
facility name, because the names come from the scenario: `tromsø` is spelled
with an `ø`. A letter survives a paste into a document; a box-drawing glyph
does not, so that is the line the transcript keeps.

At 80x24 the topology and the helix are drawn side by side above the console.
At 120x40 there is more room and the picture grows into it. The layout is
checked by a test at both sizes, so nothing wraps or overflows.

## Plain mode and capture

`--plain` prints a readable static transcript. It contains **zero ANSI
bytes** and none of the glyphs of the artwork, so it pipes cleanly into a file
or a pager:

```sh
./s3show show --no-color --plain > transcript.txt
```

The transcript still carries the picture. The copy scene opens with the same
facility topology and spinning double helix as the animated view, followed by
one row per transfer with its progress bar, its throughput sparkline, the
rate, the ETA and the route. It is a static frame rather than an animation,
but a washed-out projector still gets the artwork instead of a wall of log
lines. The cat, tree and dna scenes follow with their own transcripts, and
the tree is drawn with plain ASCII branches so that no font has to cope with
box-drawing characters. The molecule is drawn with letters and pipes, so it
is plain ASCII as well.

The transcript stays escape-free and free of the artwork glyphs in every
mode, including the Unicode and coloured animated view, and `--ascii` does
not change it: the transcript is already plain text, so the flag has nothing
to switch off.

`--capture FILE` writes the same plain transcript to `FILE` while the animated
view runs. The transcript is written first and the animation follows, so the
capture file is complete even if the animation is interrupted.

Colour is turned off by `--no-color`, by the `NO_COLOR` environment variable,
and automatically when the output is not a terminal.

## scenarios.json

`scenarios.json` holds the content of the demo and is meant to be edited. It is
loaded by default from the directory next to the executable, with the working
directory as the second choice and the built-in scenes as the fallback, so the
demo always has something to show.

- `facilities` — the facilities, their region, latency and uplink. Edit the
  names to rename the sites on screen.
- `transfers` — the transfer fixtures. Each one names a file, a source and a
  target facility, a size, a chunk count, a checksum, an ETag and a retry
  count. There are six, and they move in parallel. The checksum is read by
  the dna scene as well: the pipeline decodes it into bases.
- `telemetry` — the telemetry lines the cat scene streams.
- `tree` — the directory entries the tree scene grows, as flat paths.
- `files` — the contents the cat scene prints.

Load an edited copy with `--config FILE`:

```sh
./s3show show --config my-scenarios.json
```

A missing or broken scenario file gives one friendly line and a nonzero exit.
So does a scenario file that names a facility which does not exist: the
transfer is rejected by name, so a broken hand edit cannot pass silently.

```sh
$ ./s3show show --config broken.json
s3show: scenario file broken.json: transfer "sample-0421.bam" starts at the unknown facility "atlantis"
```

## Live mode

The live commands shell out to the real `rclone` binary:

| Command | rclone invocation |
| --- | --- |
| `live listremotes` | `rclone listremotes` |
| `live cat --remote R --path P` | `rclone cat R:P` |
| `live copyto --remote R --path P --src L` | `rclone copyto L R:P --stats 1s --stats-one-line` |
| `live tree --remote R --path P` | `rclone tree R:P` |

Live mode draws the real output of rclone in the same visual language as the
demo. On a terminal the rclone output appears inside a framed panel, and for
the copy the panel carries a progress bar filled from rclone's own
statistics — the percentage, the speed and the ETA are rclone's numbers, read
out of its `--stats-one-line` output, not invented. Beside the panel sits the
facility topology, or the spinning helix when there are no facilities to
show, and under the panel a status line carries the bytes read, the
transferred total, the percentage, the rate, the ETA and a throughput
sparkline.

The live panels are drawn for a wide window, and they narrow by dropping
pictures rather than by cutting them. At 120 columns the frame, the topology
and the status line all fit side by side, and the topology needs 48 cells for
the facility names to stay whole. At 74 columns and above the live copy panel
still shows all five names whole — `oslo`, `bergen`, `trondheim`, `skien`,
`tromsø` — and the panel takes the rest of the width. Below 74 the topology is dropped from the panel and the
panel keeps the whole terminal; a name is never cut to make room. The `cat`
and `listremotes` panels keep their helix down to 74 columns as well. So
present the live copy in a window of at least 74 columns, and give it 120 if
you want the widest picture.

The live view needs a terminal, because the panels move the cursor around. A
pipe or a file gets the plain transcript instead: the raw rclone output, the
remote names one per line, and no escape sequences at all, so it can be
pasted into the slides.

A missing `rclone`, a remote that is not in the config file, a path that does
not exist or any other rclone failure prints **one friendly line**, never a
traceback, and exits nonzero. The message names what went wrong, for example
`rclone is not installed or not on PATH` or
`rclone remote "doesnotexist" is not configured (known remotes: prod, staging)`.

## Keyboard and layout

In the animated view `q`, `Escape` and `Ctrl-C` leave the scene and restore the
terminal. A scene that is over holds its last frame on the screen and waits
for a key: the header of the frame says `press any key to continue`, and any
key ends the scene, so the show moves on when you are ready. The layout
follows the window size and is correct at 80x24 and at 120x40, with no
overflow.

## Stage tips

```sh
./s3show show                          # the full show
./s3show demo --speed 2                # twice as fast
./s3show copy --from bergen --to oslo --plain
./s3show cat --file sample-sheet.csv --plain
./s3show tree --dir qc/ --plain
./s3show dna --plain
./s3show --capture /tmp/s3show-demo.txt show
./s3show live listremotes
```

**Run it full screen.** The animated view is drawn for the size of the
terminal, and a terminal window that is too small loses the picture. Maximise
the window, or run it in a full screen multiplexer, before the talk starts.
Give it at least 74 columns if you intend to show the live copy: below that
its facility topology is dropped to keep the names whole, and 120 is better
still.

**If the projector washes the colour out**, use `--no-color`. The picture
does not depend on colour to read, but `--no-color` removes the background
colours that a washed-out projector turns into grey mush. The `NO_COLOR`
environment variable does the same thing.

**If the terminal has a poor font**, use `--ascii`. Some terminals cannot
draw box-drawing characters or block characters, and they render `╭` and `█`
as empty boxes or as nothing at all. `--ascii` draws the same picture with
plain ASCII characters instead, so the topology, the helix, the bars and the
sparklines all survive. The two flags are independent and combine:
`--ascii` changes the glyphs, `--no-color` changes the colours. Use both for
a terminal that is bad at both.

**If the projector is bad enough that the animation flickers**, use `--plain`.
It prints a static transcript instead of animating. The transcript contains
the same content, so you can still narrate the transfer, the tree and the
telemetry.

**For rehearsal**, `--speed` changes the pace of the animation: `--speed 2` is
twice as fast, `--speed 0.5` is half speed. Use a slower speed while you
practise talking over the animation.

**To get a transcript to paste into slides**, use `--capture`:

```sh
./s3show show --capture /tmp/rehearsal.txt
```

It writes the plain transcript to the file while the animation runs. The file
contains no escape bytes, so it pastes into a document as it is.

**Pause between the scenes.** `show` runs four scenes in order and prints a
caption before each one, for example `[scene 1/4] copying a manifest between
two facilities`. The caption tells you what is on screen and what to say about
it. Every scene holds its last frame on the screen when it is over and waits
for a key, so the finished picture stays on screen while you talk about it and
the next part starts when you press a key. Run the scenes one at a time if you
would rather control the pace yourself: `./s3show copy`, then `./s3show cat`,
then `./s3show tree`, then `./s3show dna`.

**Know the failure.** If `rclone` is not installed, or the remote is not
configured, the live commands print one friendly line and exit nonzero. They
never print a traceback, so nothing ugly can reach the screen. Check
`./s3show live listremotes` before the talk if you intend to show a live
remote.

For a live demonstration the machine needs `rclone` installed and a remote
configured with working credentials; otherwise only the simulated scenes can
run.

## Verifying a change

Two scripts check the program. `verify.sh` holds the program's own
contracts, and `verify_art.sh` holds the animated view's: colour on and off,
Unicode on and off, the plain transcript byte-identical to the pre-round
baseline, and the live panel captured through a pty.

```sh
./verify.sh
./verify_art.sh
```

Measure the animated view through `cmd/ptycap`, never `script -q` — see
"Why `third_party/` exists" above for why that matters.

## Known limits of the live commands

The live commands need `rclone` installed, a configured remote and working
credentials. Without them they fail with one friendly line and a nonzero exit
status, never a traceback.

No real transfer is performed by the checks: the live paths are verified
through their argument vectors, through the parser that reads rclone's
statistics and through their failure messages. The simulated scenes are the
part that runs everywhere, and they are the part to show on stage.
