// Command s3show shows how files move between facilities over S3 with
// rclone, as a lively terminal demo.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"s3show/internal/config"
	"s3show/internal/live"
	"s3show/internal/scenes"
	"s3show/internal/ui"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	cmd, err := config.Parse(args)
	if err != nil {
		fmt.Fprintln(stderr, "s3show: "+err.Error())
		fmt.Fprintln(stderr, "run 's3show --help' for usage")
		return 2
	}
	if cmd.Global.Version {
		fmt.Fprintf(stdout, "s3show %s\n", config.Version)
		return 0
	}

	// The scenario file is read before the help, so a file that was named
	// on the command line is reported even when the run only asks for the
	// help.
	scen, err := config.Load(scenarioFile(cmd.Global.Config))
	if err != nil {
		// Without a command word there is nothing to run, so the help is
		// shown instead. A file that was named on the command line is
		// always reported.
		if cmd.Global.Config == "" && cmd.Name == "" {
			printHelp(stdout)
			return 0
		}
		fmt.Fprintln(stderr, "s3show: "+err.Error())
		return 1
	}

	if cmd.Global.Help || cmd.Name == "" {
		printHelp(stdout)
		return 0
	}

	color := ui.ColorEnabled(cmd.Global.NoColor)
	plain := cmd.Global.Plain || !ui.IsTerminal(os.Stdout)
	// The ascii flag draws the artwork with ASCII characters only. It
	// changes the glyphs, not the colours: --no-color still owns the
	// colours, and the two combine.
	unicode := !cmd.Global.Ascii

	// The capture file always receives the plain transcript.
	var capture *os.File
	if cmd.Global.Capture != "" {
		capture, err = os.Create(cmd.Global.Capture)
		if err != nil {
			fmt.Fprintf(stderr, "s3show: cannot write capture file %s: %v\n", cmd.Global.Capture, err)
			return 1
		}
		defer capture.Close()
	}

	out := stdout
	if capture != nil {
		out = io.MultiWriter(stdout, capture)
	}

	code, err := dispatch(cmd, scen, out, stdout, stderr, color, plain, unicode)
	if err != nil {
		fmt.Fprintln(stderr, "s3show: "+err.Error())
		return code
	}
	return code
}

// scenarioFile returns the scenario file to read. A file named on the
// command line is used as it is, otherwise the file next to the executable
// is looked for and the built in scenes are the fallback.
func scenarioFile(configured string) string {
	if configured != "" {
		return configured
	}
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	workDir, err := os.Getwd()
	if err != nil {
		workDir = ""
	}
	return config.ScenarioPath(exe, workDir)
}

// The scenes of the show, in the order they run.
const (
	sceneCopy = "copy"
	sceneCat  = "cat"
	sceneTree = "tree"
	sceneDNA  = "dna"
)

// dispatch runs the requested command.
func dispatch(cmd *config.Command, scen *config.Scenarios, out, stdout, stderr io.Writer, color, plain, unicode bool) (int, error) {
	switch cmd.Name {
	case "demo":
		return runScenes(cmd, scen, out, stdout, stderr, color, plain, unicode,
			[]string{sceneCopy, sceneCat, sceneTree, sceneDNA}, false)
	case "show":
		return runScenes(cmd, scen, out, stdout, stderr, color, plain, unicode,
			[]string{sceneCopy, sceneCat, sceneTree, sceneDNA}, true)
	case "copy":
		return runScenes(cmd, scen, out, stdout, stderr, color, plain, unicode,
			[]string{sceneCopy}, false)
	case "cat":
		return runScenes(cmd, scen, out, stdout, stderr, color, plain, unicode,
			[]string{sceneCat}, false)
	case "tree":
		return runScenes(cmd, scen, out, stdout, stderr, color, plain, unicode,
			[]string{sceneTree}, false)
	case "dna":
		return runScenes(cmd, scen, out, stdout, stderr, color, plain, unicode,
			[]string{sceneDNA}, false)
	case "live":
		return runLive(cmd, scen, out, stdout, color, plain, unicode)
	case "help":
		printHelp(stdout)
		return 0, nil
	default:
		return 2, fmt.Errorf("unknown command %q", cmd.Name)
	}
}

// sceneCaption is the line the presenter narrates over. The show command
// prints it before every scene, the demo command runs the same scenes
// without any narration.
type sceneCaption struct {
	text string
}

// showCaptions are the captions of the scenes of the show.
var showCaptions = []sceneCaption{
	{"copying a sequencing run between two facilities"},
	{"reading a file back out of the object store"},
	{"listing the directory tree"},
	{"assembling a molecule from the files that were moved"},
}

// writeCaption prints the caption of a scene. It is written to the plain
// transcript too, because that transcript is what the presenter pastes into
// the slides.
func writeCaption(w io.Writer, index, total int) {
	if index < 0 || index >= len(showCaptions) {
		return
	}
	fmt.Fprintf(w, "  [scene %d/%d] %s\n", index+1, total, showCaptions[index].text)
}

// runScenes runs the requested simulated scenes.
//
// The scenes are named in the order they run, so a command that runs one of
// them says which, and the show runs all of them.
func runScenes(cmd *config.Command, scen *config.Scenarios, out, stdout, stderr io.Writer, color, plain, unicode bool, scenes []string, captions bool) (int, error) {
	opts, err := config.ParseCommandOptions(cmd.Name, cmd.Options())
	if err != nil {
		return 2, err
	}
	// The cat scene streams a file. The copy scene takes the same option
	// to narrow the transfers, so the name that was given is kept apart
	// from the default: the default belongs to the cat scene only.
	file := config.DefaultCatFile
	wantedFile := ""
	dir := ""
	if v, ok := opts["file"]; ok {
		file = v
		wantedFile = v
	}
	if v, ok := opts["dir"]; ok {
		dir = v
	}
	// The copy scene can be narrowed to one facility pair and one file.
	// A name that no transfer uses is reported, so the presenter is not
	// left looking at the whole show and wondering why the filter did
	// nothing.
	if from, ok := opts["from"]; ok {
		if !scen.HasFacility(from) {
			fmt.Fprintf(stderr, "s3show: no transfer leaves the facility %q\n", from)
			return 2, nil
		}
		scen = scen.RestrictFrom(from)
	}
	if to, ok := opts["to"]; ok {
		if !scen.HasFacility(to) {
			fmt.Fprintf(stderr, "s3show: no transfer arrives at the facility %q\n", to)
			return 2, nil
		}
		scen = scen.RestrictTo(to)
	}
	// The file option belongs to the copy scene as well as to the cat
	// scene, so it narrows the transfers too. Only a name that was given
	// narrows the copy scene: the default of the cat scene must not
	// narrow the transfers behind the presenter's back.
	if wantedFile != "" && cmd.Name == "copy" {
		if !scen.HasFile(wantedFile) {
			fmt.Fprintf(stderr, "s3show: no transfer moves the file %q\n", wantedFile)
			return 2, nil
		}
		scen = scen.RestrictFile(wantedFile)
	}
	speed := cmd.Global.Speed
	if speed <= 0 {
		speed = 1
	}
	// scene counts the scenes that are about to run, so the caption can say
	// which one of them this is.
	scene := 0
	total := len(scenes)
	// caption prints the line the presenter narrates over, if the command
	// asked for captions.
	caption := func() {
		if captions {
			writeCaption(out, scene, total)
		}
		scene++
	}
	// plain writes the scene as a static transcript, and animated runs it
	// on the screen. Both take the same scene list, so the two never
	// drift apart.
	plainScene := func(name string) error {
		switch name {
		case sceneCopy:
			ui.PlainCopyScene(out, scen)
		case sceneCat:
			ui.PlainCatScene(out, scen, file)
		case sceneTree:
			ui.PlainTreeScene(out, scen, dir)
		case sceneDNA:
			ui.PlainDNAScene(out, scen)
		}
		return nil
	}
	animatedScene := func(name string) error {
		switch name {
		case sceneCopy:
			return ui.RunCopyScene(scen, color, unicode, speed)
		case sceneCat:
			return ui.RunCatScene(scen, file, color, unicode, speed)
		case sceneTree:
			return ui.RunTreeScene(scen, dir, color, unicode, speed)
		case sceneDNA:
			return ui.RunDNAScene(scen, color, unicode, speed)
		}
		return nil
	}
	if plain {
		for _, name := range scenes {
			caption()
			if err := plainScene(name); err != nil {
				return 1, err
			}
		}
		return 0, nil
	}
	// In the animated mode the transcript is written next to the animation
	// when a capture file was asked for.
	if cmd.Global.Capture != "" {
		for _, name := range scenes {
			caption()
			if err := plainScene(name); err != nil {
				return 1, err
			}
		}
		// The captions of the animated scenes are written again below, so
		// the counter starts over.
		scene = 0
	}
	for _, name := range scenes {
		caption()
		if err := animatedScene(name); err != nil {
			return 1, err
		}
	}
	return 0, nil
}

// runLive runs a live rclone command.
//
// The animated form is used when the output is a terminal and the user did
// not ask for the plain transcript, so the real output of rclone is drawn
// in the same panels as the demo.
func runLive(cmd *config.Command, scen *config.Scenarios, out, stdout io.Writer, color, plain, unicode bool) (int, error) {
	if len(cmd.Args) == 0 {
		return 2, fmt.Errorf("live needs a subcommand: cat, copyto, tree or listremotes")
	}
	sub := cmd.Args[0]
	flags, err := config.ParseCommandOptions("live "+sub, cmd.OptionsAfter(1))
	if err != nil {
		return 2, err
	}
	opts := live.Options{
		Remote: flags["remote"],
		Path:   flags["path"],
		Src:    flags["src"],
	}
	cfg := live.ViewConfig{Color: color, Plain: plain, Unicode: unicode, Scenarios: scen}
	switch sub {
	case "listremotes":
		if err := live.ListRemotesView(out, cfg); err != nil {
			return 1, err
		}
	case "cat":
		if err := live.CatView(out, opts, cfg); err != nil {
			return 1, err
		}
	case "copyto":
		if err := live.CopyToView(out, opts, cfg); err != nil {
			return 1, err
		}
	case "tree":
		if err := live.TreeView(out, opts, cfg); err != nil {
			return 1, err
		}
	default:
		return 2, fmt.Errorf("unknown live subcommand %q", sub)
	}
	return 0, nil
}

// printHelp writes the usage text.
func printHelp(w io.Writer) {
	var b strings.Builder
	b.WriteString(`s3show - show how files move between facilities over S3 with rclone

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
`)
	fmt.Fprint(w, b.String())
}

// keep the scenes package referenced from the entry point so the build keeps
// the dependency obvious.
var _ = scenes.FormatBytes
