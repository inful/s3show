package config

import (
	"strings"
	"testing"
)

// TestGlobalOptionsBeforeAndAfterTheCommand proves the global options mean
// the same thing on either side of the command word.
func TestGlobalOptionsBeforeAndAfterTheCommand(t *testing.T) {
	before, err := Parse([]string{"--no-color", "--plain", "--speed", "8", "demo"})
	if err != nil {
		t.Fatalf("parsing before the command failed: %v", err)
	}
	after, err := Parse([]string{"demo", "--no-color", "--plain", "--speed", "8"})
	if err != nil {
		t.Fatalf("parsing after the command failed: %v", err)
	}
	if before.Name != after.Name {
		t.Errorf("the command differs: %q and %q", before.Name, after.Name)
	}
	if before.Global != after.Global {
		t.Errorf("the global options differ: %+v and %+v", before.Global, after.Global)
	}
	if !before.Global.NoColor || !before.Global.Plain {
		t.Error("the global options were not applied")
	}
	if before.Global.Speed != 8 {
		t.Errorf("the speed is %v, want 8", before.Global.Speed)
	}
}

// TestGlobalOptionsInAnyOrder proves the options can be mixed freely.
func TestGlobalOptionsInAnyOrder(t *testing.T) {
	cmd, err := Parse([]string{"--speed", "4", "demo", "--plain", "--no-color"})
	if err != nil {
		t.Fatalf("parsing failed: %v", err)
	}
	if cmd.Name != "demo" {
		t.Errorf("the command is %q, want demo", cmd.Name)
	}
	if cmd.Global.Speed != 4 || !cmd.Global.Plain || !cmd.Global.NoColor {
		t.Errorf("the global options are %+v", cmd.Global)
	}
}

// TestSpeedInEqualsForm proves --speed=8 is the same as --speed 8.
func TestSpeedInEqualsForm(t *testing.T) {
	cmd, err := Parse([]string{"demo", "--speed=8"})
	if err != nil {
		t.Fatalf("parsing failed: %v", err)
	}
	if cmd.Global.Speed != 8 {
		t.Errorf("the speed is %v, want 8", cmd.Global.Speed)
	}
}

// TestSpeedRejectsABadValue proves a speed that is not a number is an error
// and not a panic.
func TestSpeedRejectsABadValue(t *testing.T) {
	for _, v := range []string{"fast", "", "0", "-2"} {
		if _, err := Parse([]string{"demo", "--speed", v}); err == nil {
			t.Errorf("the speed %q was accepted", v)
		}
	}
}

// TestSpeedWithoutAValueIsAnError proves the flag does not swallow the next
// option as its value.
func TestSpeedWithoutAValueIsAnError(t *testing.T) {
	if _, err := Parse([]string{"demo", "--speed"}); err == nil {
		t.Error("a speed flag without a value was accepted")
	}
}

// TestCaptureDoesNotSwallowTheNextOption proves --capture needs a value and
// does not take the following option as its file name.
func TestCaptureDoesNotSwallowTheNextOption(t *testing.T) {
	if _, err := Parse([]string{"demo", "--capture", "--plain"}); err == nil {
		t.Error("a capture flag without a value was accepted")
	}
	cmd, err := Parse([]string{"demo", "--capture", "out.txt"})
	if err != nil {
		t.Fatalf("parsing failed: %v", err)
	}
	if cmd.Global.Capture != "out.txt" {
		t.Errorf("the capture file is %q, want out.txt", cmd.Global.Capture)
	}
}

// TestARepeatedFlagKeepsItsValue proves a flag that is given twice does not
// break the parsing.
func TestARepeatedFlagKeepsItsValue(t *testing.T) {
	cmd, err := Parse([]string{"demo", "--plain", "--no-color", "--no-color"})
	if err != nil {
		t.Fatalf("parsing failed: %v", err)
	}
	if !cmd.Global.Plain || !cmd.Global.NoColor {
		t.Errorf("the global options are %+v", cmd.Global)
	}
}

// TestAnUnknownFlagIsAnError proves an unknown option is reported and does
// not panic.
func TestAnUnknownFlagIsAnError(t *testing.T) {
	if _, err := Parse([]string{"demo", "--nope"}); err == nil {
		t.Error("an unknown flag was accepted")
	}
	if _, err := Parse([]string{"demo", "--nope", "value"}); err == nil {
		t.Error("an unknown flag with a value was accepted")
	}
	if _, err := Parse([]string{"-x"}); err == nil {
		t.Error("an unknown short flag was accepted")
	}
}

// TestDoubleDashEndsTheOptions proves the words after a double dash are
// positional and are not read as options.
func TestDoubleDashEndsTheOptions(t *testing.T) {
	cmd, err := Parse([]string{"--", "demo", "--plain"})
	if err != nil {
		t.Fatalf("parsing failed: %v", err)
	}
	if cmd.Name != "demo" {
		t.Errorf("the command is %q, want demo", cmd.Name)
	}
	if cmd.Global.Plain {
		t.Error("an option after the double dash was applied")
	}
}

// TestNoCommandShowsTheHelp proves a run without a command word is not an
// error.
func TestNoCommandShowsTheHelp(t *testing.T) {
	cmd, err := Parse([]string{})
	if err != nil {
		t.Fatalf("parsing failed: %v", err)
	}
	if cmd.Name != "" {
		t.Errorf("the command is %q, want the empty string", cmd.Name)
	}
	if !cmd.Global.Help {
		t.Error("a run without a command did not ask for the help")
	}
}

// TestUnknownFlagWithoutACommandIsAnError proves an unknown option without
// a command word is reported.
func TestUnknownFlagWithoutACommandIsAnError(t *testing.T) {
	if _, err := Parse([]string{"--nope"}); err == nil {
		t.Error("an unknown flag without a command was accepted")
	}
}

// TestVersionNeedsNoCommand proves --version works on its own.
func TestVersionNeedsNoCommand(t *testing.T) {
	cmd, err := Parse([]string{"--version"})
	if err != nil {
		t.Fatalf("parsing failed: %v", err)
	}
	if !cmd.Global.Version {
		t.Error("the version flag was not applied")
	}
}

// TestCommandOptionsAreChecked proves the options of a leaf command are
// validated against the ones the command knows.
func TestCommandOptionsAreChecked(t *testing.T) {
	opts, err := ParseCommandOptions("copy", []string{"--from", "oslo", "--to", "bergen"})
	if err != nil {
		t.Fatalf("parsing failed: %v", err)
	}
	if opts["from"] != "oslo" || opts["to"] != "bergen" {
		t.Errorf("the options are %v", opts)
	}
	if _, err := ParseCommandOptions("copy", []string{"--nope", "x"}); err == nil {
		t.Error("an unknown option was accepted")
	}
	if _, err := ParseCommandOptions("copy", []string{"--from"}); err == nil {
		t.Error("an option without a value was accepted")
	}
	if _, err := ParseCommandOptions("copy", []string{"stray"}); err == nil {
		t.Error("a positional word was accepted")
	}
	// The live commands know their own options.
	if _, err := ParseCommandOptions("live copyto", []string{"--remote", "prod", "--src", "/tmp/a"}); err != nil {
		t.Errorf("parsing the live options failed: %v", err)
	}
	if _, err := ParseCommandOptions("live cat", []string{"--src", "/tmp/a"}); err == nil {
		t.Error("an option that live cat does not know was accepted")
	}
}

// TestHelpFlagIsAccepted proves both spellings of the help flag work.
func TestHelpFlagIsAccepted(t *testing.T) {
	for _, flag := range []string{"--help", "-h"} {
		cmd, err := Parse([]string{flag})
		if err != nil {
			t.Fatalf("parsing %s failed: %v", flag, err)
		}
		if !cmd.Global.Help {
			t.Errorf("the flag %s did not ask for the help", flag)
		}
	}
}

// TestAsciiIsAccepted proves the ascii flag is taken, before or after the
// command word.
func TestAsciiIsAccepted(t *testing.T) {
	before, err := Parse([]string{"--ascii", "demo"})
	if err != nil {
		t.Fatalf("parsing before the command failed: %v", err)
	}
	after, err := Parse([]string{"demo", "--ascii"})
	if err != nil {
		t.Fatalf("parsing after the command failed: %v", err)
	}
	if !before.Global.Ascii || !after.Global.Ascii {
		t.Error("the ascii flag was not applied")
	}
	if before.Global != after.Global {
		t.Errorf("the global options differ: %+v and %+v", before.Global, after.Global)
	}
}

// TestAsciiTakesNoValue proves a value given to the flag is an error, the
// same as for --no-color.
func TestAsciiTakesNoValue(t *testing.T) {
	for _, args := range [][]string{
		{"--ascii=true", "demo"},
		{"demo", "--ascii=true"},
		{"--ascii=1", "demo"},
	} {
		_, err := Parse(args)
		if err == nil {
			t.Errorf("the arguments %v were accepted", args)
			continue
		}
		if !strings.Contains(err.Error(), "--ascii") {
			t.Errorf("the error for %v does not name the flag: %q", args, err.Error())
		}
	}
}

// TestAsciiCombinesWithNoColor proves the two flags are independent: the
// glyphs and the colours are chosen separately.
func TestAsciiCombinesWithNoColor(t *testing.T) {
	cmd, err := Parse([]string{"--ascii", "--no-color", "demo"})
	if err != nil {
		t.Fatalf("parsing failed: %v", err)
	}
	if !cmd.Global.Ascii || !cmd.Global.NoColor {
		t.Errorf("the global options are %+v", cmd.Global)
	}
	// Neither flag turns the other on.
	cmd, err = Parse([]string{"--ascii", "demo"})
	if err != nil {
		t.Fatalf("parsing failed: %v", err)
	}
	if cmd.Global.NoColor {
		t.Error("the ascii flag turned the colour off as well")
	}
}

// TestTheGlobalOptionsAreAllAcceptedTogether proves every global option
// can be given at once.
func TestTheGlobalOptionsAreAllAcceptedTogether(t *testing.T) {
	cmd, err := Parse([]string{
		"--ascii", "--no-color", "--plain", "--speed", "8",
		"--capture", "out.txt", "--config", "scenarios.json", "demo",
	})
	if err != nil {
		t.Fatalf("parsing failed: %v", err)
	}
	if !cmd.Global.Ascii || !cmd.Global.NoColor || !cmd.Global.Plain {
		t.Errorf("the global options are %+v", cmd.Global)
	}
	if cmd.Global.Speed != 8 {
		t.Errorf("the speed is %v, want 8", cmd.Global.Speed)
	}
	if cmd.Global.Capture != "out.txt" {
		t.Errorf("the capture file is %q, want out.txt", cmd.Global.Capture)
	}
	if cmd.Global.Config != "scenarios.json" {
		t.Errorf("the config file is %q, want scenarios.json", cmd.Global.Config)
	}
}

// TestTheErrorMessageIsOneLine proves a usage error carries a single line.
func TestTheErrorMessageIsOneLine(t *testing.T) {
	_, err := Parse([]string{"demo", "--speed", "fast"})
	if err == nil {
		t.Fatal("a bad speed was accepted")
	}
	if strings.Contains(err.Error(), "\n") {
		t.Errorf("the error message spans several lines: %q", err.Error())
	}
	if !strings.Contains(err.Error(), "--speed") {
		t.Errorf("the error message does not name the flag: %q", err.Error())
	}
}
