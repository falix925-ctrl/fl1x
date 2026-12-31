package terminal

import (
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"deepline/game"
)

// TestNameInput checks that a typed space is added once and that a paste
// can't exceed the length limit.
func TestNameInput(t *testing.T) {
	c, err := game.LoadContent()
	if err != nil {
		t.Fatal(err)
	}
	enter := func(keys ...string) string {
		var model tea.Model = New(c, filepath.Join(t.TempDir(), "save.json"), "")
		model, _ = model.Update(key("enter")) // New game
		for _, k := range keys {
			model, _ = model.Update(key(k))
		}
		return model.(Model).nameInput
	}
	if got := enter("Ann", "space", "Lee"); got != "Ann Lee" {
		t.Errorf("typed name = %q, want %q", got, "Ann Lee")
	}
	if got := enter("Captain", "space", "Bartholomew Roberts"); got != "Captain Bartholome" {
		t.Errorf("long name = %q, want it cut to %d characters", got, maxNameLen)
	}
}
