package terminal

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"deepline/game"
)

func key(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "space":
		return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "right":
		return tea.KeyMsg{Type: tea.KeyRight}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

// TestScreensRender walks every screen at several terminal sizes and makes
// sure nothing panics and output fits the terminal height.
func TestScreensRender(t *testing.T) {
	c, err := game.LoadContent()
	if err != nil {
		t.Fatal(err)
	}
	var model tea.Model = New(c, filepath.Join(t.TempDir(), "save.json"), "")
	send := func(msgs ...tea.Msg) {
		for _, msg := range msgs {
			model, _ = model.Update(msg)
		}
	}
	send(tea.WindowSizeMsg{Width: 120, Height: 30})
	send(key("enter")) // New game
	for _, r := range "Ann" {
		send(key(string(r)))
	}
	send(key("enter"))
	if model.(Model).scr != scrHub {
		t.Fatalf("expected hub, got %v", model.(Model).scr)
	}

	sizes := [][2]int{{80, 24}, {100, 30}, {160, 45}, {60, 20}}
	check := func(name string) {
		for _, sz := range sizes {
			send(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
			out := model.View()
			if lines := strings.Count(out, "\n") + 1; lines > sz[1] {
				t.Errorf("%s at %dx%d renders %d lines", name, sz[0], sz[1], lines)
			}
		}
		send(tea.WindowSizeMsg{Width: 120, Height: 30})
	}
	check("hub")
	send(key("f"))
	check("spot")
	send(key("right"), key("enter"))
	check("cast")
	send(key("space"))
	for i := 0; i < 400 && model.(Model).session.Phase == game.PhaseWaiting; i++ {
		send(tickMsg{id: model.(Model).tickID})
	}
	check("after wait")
	send(key("esc"), key("esc"))
	for _, k := range []string{"h", "esc", "t", "right", "down", "esc", "e", "down", "esc", "b", "down", "esc",
		"p", "down", "esc", "n", "down", "tab", "d", "d", "d", "esc"} {
		send(key(k))
		check("screen " + k)
	}
}
