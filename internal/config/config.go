// Package config holds the command line contract of s3show: global options,
// command names and the scenario data that drives the simulated demo.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Version is the released version of the application.
const Version = "1.0.0"

// Global options that may appear before or after the command word.
type Global struct {
	NoColor bool
	// Ascii draws the artwork with plain ASCII characters only. It changes
	// the glyphs, not the colours.
	Ascii   bool
	Plain   bool
	Speed   float64
	Capture string
	Config  string
	Help    bool
	Version bool
}

// Command is a parsed invocation: global options plus the command and its
// own options.
type Command struct {
	Global Global
	Name   string
	Args   []string
	// Extra holds the options that belong to the command itself, such as
	// --remote or --from. They are validated per command.
	Extra []string
}

// UsageError is returned for a malformed command line. The caller prints the
// message and exits with a nonzero status.
type UsageError struct{ Msg string }

func (e *UsageError) Error() string { return e.Msg }

func usagef(format string, args ...any) error {
	return &UsageError{Msg: fmt.Sprintf(format, args...)}
}

// Defaults are the values used when a flag is not given.
const (
	DefaultSpeed   = 1.0
	DefaultCatFile = "sample-sheet.csv"
)

// Parse reads the argument list. Global options are accepted before and after
// the command word.
func Parse(args []string) (*Command, error) {
	cmd := &Command{Global: Global{Speed: DefaultSpeed}}
	// positional holds the words that are not options. A double dash ends
	// the option parsing, so the words after it are positional as well.
	var positional []string
	endOfOptions := false

	for i := 0; i < len(args); i++ {
		a := args[i]
		if endOfOptions {
			positional = append(positional, a)
			continue
		}
		switch {
		case a == "--":
			endOfOptions = true
		case strings.HasPrefix(a, "--"):
			name := strings.TrimPrefix(a, "--")
			value := ""
			hasValue := false
			if eq := strings.Index(name, "="); eq >= 0 {
				name, value, hasValue = name[:eq], name[eq+1:], true
			}
			switch name {
			case "no-color":
				cmd.Global.NoColor = true
				if hasValue {
					return nil, usagef("flag --no-color takes no value")
				}
			case "ascii":
				// The flag draws the artwork with ASCII characters only.
				// It changes the glyphs, not the colours, so it takes
				// no value and combines with --no-color.
				cmd.Global.Ascii = true
				if hasValue {
					return nil, usagef("flag --ascii takes no value")
				}
			case "plain":
				cmd.Global.Plain = true
				if hasValue {
					return nil, usagef("flag --plain takes no value")
				}
			case "help":
				cmd.Global.Help = true
				if hasValue {
					return nil, usagef("flag --help takes no value")
				}
			case "version":
				cmd.Global.Version = true
				if hasValue {
					return nil, usagef("flag --version takes no value")
				}
			case "speed", "capture", "config":
				if !hasValue {
					if i+1 >= len(args) {
						return nil, usagef("flag --%s needs a value", name)
					}
					// A value that looks like another option means the
					// value was forgotten. The speed flag is the
					// exception: a negative number is a number, and it
					// gets its own message.
					next := args[i+1]
					if name != "speed" && strings.HasPrefix(next, "-") && next != "-" {
						return nil, usagef("flag --%s needs a value", name)
					}
					i++
					value = next
				}
				switch name {
				case "speed":
					f, err := strconv.ParseFloat(value, 64)
					if err != nil {
						return nil, usagef("flag --speed needs a number, got %q", value)
					}
					if f <= 0 {
						return nil, usagef("flag --speed needs a positive number, got %q", value)
					}
					cmd.Global.Speed = f
				case "capture":
					cmd.Global.Capture = value
				case "config":
					cmd.Global.Config = value
				}
			default:
				// Not a global option: it belongs to the command and is
				// validated once the command is known. Every command option
				// takes a value, so the next word is taken as its value.
				if hasValue {
					cmd.Extra = append(cmd.Extra, "--"+name+"="+value)
				} else {
					value = ""
					if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
						i++
						value = args[i]
					}
					cmd.Extra = append(cmd.Extra, "--"+name+"="+value)
				}
			}
		case strings.HasPrefix(a, "-") && len(a) > 1:
			switch a {
			case "-h":
				cmd.Global.Help = true
			default:
				return nil, usagef("unknown flag %s", a)
			}
		default:
			positional = append(positional, a)
		}
	}
	for i, p := range positional {
		if cmd.Name == "" {
			cmd.Name = p
		} else {
			cmd.Args = append(cmd.Args, p)
		}
		_ = i
	}
	if cmd.Name == "" {
		if cmd.Global.Version {
			return cmd, nil
		}
		// Without a command word there is nothing to run, so unknown options
		// are errors rather than command options.
		if len(cmd.Extra) > 0 {
			name := strings.TrimPrefix(cmd.Extra[0], "--")
			if eq := strings.Index(name, "="); eq >= 0 {
				name = name[:eq]
			}
			return nil, usagef("unknown flag --%s", name)
		}
		cmd.Global.Help = true
		return cmd, nil
	}
	// Now that the command is known, the options that belong to it can be
	// checked. The live command keeps its options for its subcommand, so
	// they are checked there.
	if cmd.Name != "live" {
		if _, err := ParseCommandOptions(cmd.Name, cmd.Extra); err != nil {
			return nil, err
		}
	}
	return cmd, nil
}

// Options returns the arguments that carry the options of the command: the
// options that were written after the command word plus the ones that were
// written before it.
func (c *Command) Options() []string {
	return c.OptionsAfter(0)
}

// OptionsAfter returns the options of the command, skipping the first n
// positional words. The live command uses it to skip its subcommand.
func (c *Command) OptionsAfter(n int) []string {
	out := make([]string, 0, len(c.Extra)+len(c.Args))
	out = append(out, c.Extra...)
	if n < len(c.Args) {
		out = append(out, c.Args[n:]...)
	}
	return out
}

// ParseCommandOptions reads the options of a leaf command. The command word
// itself and its subcommand have already been removed from the argument list.
// Only the options the command knows are accepted.
func ParseCommandOptions(name string, args []string) (map[string]string, error) {
	known, err := knownOptions(name)
	if err != nil {
		return nil, err
	}
	flags := map[string]string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "--") {
			return nil, usagef("%s takes options only, got %q", name, a)
		}
		key := strings.TrimPrefix(a, "--")
		value := ""
		hasValue := false
		if eq := strings.Index(key, "="); eq >= 0 {
			key, value, hasValue = key[:eq], key[eq+1:], true
		}
		if !known[key] {
			return nil, usagef("unknown option --%s for %s", key, name)
		}
		if !hasValue {
			if i+1 >= len(args) {
				return nil, usagef("option --%s needs a value", key)
			}
			i++
			value = args[i]
		}
		if value == "" {
			return nil, usagef("option --%s needs a value", key)
		}
		flags[key] = value
	}
	return flags, nil
}

// knownOptions returns the options a command accepts.
func knownOptions(name string) (map[string]bool, error) {
	switch name {
	case "demo", "show", "help":
		return map[string]bool{}, nil
	case "copy":
		return map[string]bool{"from": true, "to": true, "file": true}, nil
	case "cat":
		return map[string]bool{"file": true}, nil
	case "tree":
		return map[string]bool{"dir": true}, nil
	case "dna":
		return map[string]bool{}, nil
	case "live cat":
		return map[string]bool{"remote": true, "path": true}, nil
	case "live copyto":
		return map[string]bool{"remote": true, "path": true, "src": true}, nil
	case "live tree":
		return map[string]bool{"remote": true, "path": true}, nil
	case "live listremotes":
		return map[string]bool{}, nil
	default:
		return nil, usagef("unknown command %q", name)
	}
}

// Load reads the scenario file. An empty path returns the built in scenes so
// the demo never depends on the file being present.
func Load(path string) (*Scenarios, error) {
	if path == "" {
		return BuiltIn(), nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read scenario file %s: %w", path, err)
	}
	var s Scenarios
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("cannot parse scenario file %s: %w", path, err)
	}
	s.applyDefaults()
	if err := s.Validate(); err != nil {
		return nil, fmt.Errorf("scenario file %s: %w", path, err)
	}
	return &s, nil
}

// Validate checks that the scenario hangs together.
//
// A transfer that names a facility which does not exist is the mistake that
// is easiest to make when the file is edited by hand, and it breaks the
// picture silently: the facility is missing from the topology while the
// transfer still names it. It is caught here, with a line that says which
// facility is missing.
func (s *Scenarios) Validate() error {
	known := make(map[string]bool, len(s.Facilities))
	for _, f := range s.Facilities {
		if f.Name == "" {
			return fmt.Errorf("a facility has no name")
		}
		known[f.Name] = true
	}
	for _, t := range s.Transfers {
		if !known[t.From] {
			return fmt.Errorf("transfer %q starts at the unknown facility %q", t.File, t.From)
		}
		if !known[t.To] {
			return fmt.Errorf("transfer %q ends at the unknown facility %q", t.File, t.To)
		}
	}
	return nil
}

// DefaultScenarioFile is the name of the scenario file the application looks
// for next to its executable.
const DefaultScenarioFile = "scenarios.json"

// ScenarioPath returns the scenario file to use when the user did not name
// one.
//
// The file next to the executable wins, so the demo can be edited by hand
// where it is run from. The working directory is the second choice, and the
// built in scenes are the fallback, so the demo always has something to
// show.
func ScenarioPath(executable, workDir string) string {
	candidates := make([]string, 0, 2)
	if executable != "" {
		candidates = append(candidates, filepath.Join(filepath.Dir(executable), DefaultScenarioFile))
	}
	if workDir != "" {
		candidates = append(candidates, filepath.Join(workDir, DefaultScenarioFile))
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	return ""
}
