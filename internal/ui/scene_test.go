package ui

import (
	"reflect"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"s3show/internal/config"
	"s3show/internal/scenes"
)

// TestTheModelsHoldNothingThatCannotBeCopied proves a scene model holds no
// value that cannot be copied after it has been written to.
//
// Bubble Tea holds the model in an interface and copies it on every update,
// so a model that carries a strings.Builder falls over: copying a builder
// that has been written to panics with "illegal use of non-zero Builder
// copied by value". The panic only fires when the copy happens to land on a
// different address than the original, so it comes and goes with the speed
// of the scene and the luck of the heap. A copy of the model that is made
// on purpose always lands somewhere else, so this check is sure of it.
//
// The check is made on the type rather than on the behaviour, because the
// behaviour cannot be observed reliably.
func TestTheModelsHoldNothingThatCannotBeCopied(t *testing.T) {
	models := map[string]any{
		"cat":  catModel{},
		"tree": treeModel{},
		"dna":  dnaModel{},
		"copy": copyModel{},
	}
	builderType := reflect.TypeOf(strings.Builder{})
	for name, model := range models {
		typ := reflect.TypeOf(model)
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			if field.Type == builderType {
				t.Errorf("the %s model holds a strings.Builder in %s, and Bubble Tea copies the model on every update",
					name, field.Name)
			}
		}
	}
}

// TestTheModelsSurviveTheirOwnCopies proves a scene can be updated over and
// over without falling over.
//
// The models here are driven the way the program drives them, so a model that
// cannot be copied fails here rather than in the middle of a show.
func TestTheModelsSurviveTheirOwnCopies(t *testing.T) {
	scen := config.BuiltIn()

	cat := catModel{
		scen:  scen,
		file:  config.DefaultCatFile,
		theme: NewTheme(true),
		style: NewStyle(true, true),
		sim:   scenes.NewCat(scen, config.DefaultCatFile),
		speed: 1,
	}
	tree := treeModel{
		scen:  scen,
		theme: NewTheme(true),
		style: NewStyle(true, true),
		sim:   scenes.NewTree(scen, ""),
		speed: 1,
	}
	dna := dnaModel{
		scen:  scen,
		theme: NewTheme(true),
		style: NewStyle(true, true),
		sim:   scenes.NewDNA(scen),
		speed: 1,
	}
	copyModel := copyModel{
		scen:  scen,
		theme: NewTheme(true),
		style: NewStyle(true, true),
		sim:   scenes.NewCopy(scen),
		speed: 1,
	}

	// Each model is driven as an interface, which is what makes the copies.
	var models = []tea.Model{cat, tree, dna, copyModel}
	for _, model := range models {
		for i := 0; i < 60; i++ {
			model, _ = model.Update(tickMsg(time.Time{}))
		}
	}
}

// TestTheScenesWaitForAKey proves a scene that is over keeps its last frame
// on the screen until a key is pressed.
//
// A scene that ends by itself tears the alternate screen down, so the frame
// the presenter wants to talk over is never seen. The scene therefore holds
// the frame and waits, and any key ends it.
func TestTheScenesWaitForAKey(t *testing.T) {
	scen := config.BuiltIn()
	models := map[string]tea.Model{
		"cat": catModel{
			scen: scen, file: config.DefaultCatFile,
			theme: NewTheme(true), style: NewStyle(true, true),
			sim: scenes.NewCat(scen, config.DefaultCatFile), speed: 1,
		}.resizeFor(80, 24),
		"tree": treeModel{
			scen: scen, theme: NewTheme(true), style: NewStyle(true, true),
			sim: scenes.NewTree(scen, ""), speed: 1,
		}.resizeFor(80, 24),
		"dna": dnaModel{
			scen: scen, theme: NewTheme(true), style: NewStyle(true, true),
			sim: scenes.NewDNA(scen), speed: 1,
		}.resizeFor(80, 24),
		"copy": copyModel{
			scen: scen, theme: NewTheme(true), style: NewStyle(true, true),
			sim: scenes.NewCopy(scen), speed: 1,
		}.resizeFor(80, 24),
	}

	for name, model := range models {
		// The scene is driven until it is over. A scene that is over asks
		// for no further tick, which is how it says that it is waiting.
		var cmd tea.Cmd
		for i := 0; i < 5000; i++ {
			m, c := model.Update(tickMsg(time.Time{}))
			model, cmd = m, c
			if cmd == nil {
				break
			}
		}
		if cmd != nil {
			t.Errorf("the %s scene never ends", name)
			continue
		}
		// The frame says what it waits for, so a presenter knows that the
		// scene is over and not stuck.
		if !strings.Contains(model.View(), "press any key") {
			t.Errorf("the %s scene does not say that it waits for a key", name)
		}
		// Any key ends the scene.
		_, cmd = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
		if cmd == nil {
			t.Errorf("the %s scene does not end on a key", name)
			continue
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("the %s scene does not quit on a key", name)
		}
	}
}

// TestTheCatSceneStreamsItsFile proves the cat scene holds the text it has
// streamed, so the telemetry panel shows what the file holds.
func TestTheCatSceneStreamsItsFile(t *testing.T) {
	scen := config.BuiltIn()
	m := catModel{
		scen:  scen,
		file:  config.DefaultCatFile,
		theme: NewTheme(true),
		style: NewStyle(true, true),
		sim:   scenes.NewCat(scen, config.DefaultCatFile),
		speed: 1,
	}
	m = m.resizeFor(120, 30)
	for i := 0; i < 200 && !m.sim.Done(); i++ {
		for _, e := range m.sim.Advance(60) {
			m.lines = append(m.lines, e.Describe())
		}
	}
	view := m.View()
	if !strings.Contains(view, "sample,facility,size_bytes,checksum,etag") {
		t.Error("the cat scene does not show the file it streams")
	}
	// The panel carries the name of the file, so a reader knows what the
	// text is.
	if !strings.Contains(view, "sample-sheet.csv") {
		t.Error("the cat scene does not name the file it streams")
	}
}

// TestTheScenesFitTheirWindow proves a scene draws exactly as many lines as
// the window has, so the show never scrolls its own header off the screen.
func TestTheScenesFitTheirWindow(t *testing.T) {
	scen := config.BuiltIn()
	for _, size := range []struct{ w, h int }{{80, 24}, {120, 40}, {185, 55}} {
		cat := catModel{
			scen: scen, file: config.DefaultCatFile,
			theme: NewTheme(true), style: NewStyle(true, true),
			sim: scenes.NewCat(scen, config.DefaultCatFile), speed: 1,
		}
		cat = cat.resizeFor(size.w, size.h)
		tree := treeModel{
			scen: scen, theme: NewTheme(true), style: NewStyle(true, true),
			sim: scenes.NewTree(scen, ""), speed: 1,
		}
		tree = tree.resizeFor(size.w, size.h)
		dna := dnaModel{
			scen: scen, theme: NewTheme(true), style: NewStyle(true, true),
			sim: scenes.NewDNA(scen), speed: 1,
		}
		dna = dna.resizeFor(size.w, size.h)

		for name, model := range map[string]tea.Model{"cat": cat, "tree": tree, "dna": dna} {
			lines := strings.Count(model.View(), "\n") + 1
			if lines != size.h {
				t.Errorf("the %s scene at %dx%d draws %d lines, want %d",
					name, size.w, size.h, lines, size.h)
			}
		}
	}
}
