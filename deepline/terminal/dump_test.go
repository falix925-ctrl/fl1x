package terminal

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"deepline/game"
)

// TestDumpScreens writes plain-text renders of the main screens to the file
// named by DUMP_OUT, for eyeballing layouts. Skipped unless DUMP_OUT is set.
func TestDumpScreens(t *testing.T) {
	out := os.Getenv("DUMP_OUT")
	if out == "" {
		t.Skip("set DUMP_OUT to a file path to dump screens")
	}
	c, _ := game.LoadContent()
	var model tea.Model = New(c, filepath.Join(t.TempDir(), "s.json"), "")
	send := func(msgs ...tea.Msg) {
		for _, m := range msgs {
			model, _ = model.Update(m)
		}
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dump := func(name string) { fmt.Fprintf(f, "===== %s =====\n%s\n", name, ansi.Strip(model.View())) }
	send(tea.WindowSizeMsg{Width: 120, Height: 30})
	send(key("enter"), key("A"), key("n"), key("n"), key("enter"))
	dump("hub")
	send(key("l"))
	dump("logbook quests")
	send(key("right"))
	dump("logbook contracts")
	send(key("enter"), key("right"))
	dump("logbook reputation")
	send(key("esc"), key("p"))
	model.(Model).g.Player.Level = 4
	dump("harbour with fittings")
	send(key("esc"))
	send(key("n"))
	dump("nav plotter")
	send(key("tab"), key("d"), key("d"), key("d"), key("d"))
	dump("nav helm at sea")
	send(key("esc"))
	dump("hub at sea")
	send(key("n"), key("tab"), key("a"), key("a"), key("a"), key("a"))
	model.(Model).g.World.Discovered["coral_coast"] = true
	model.(Model).g.World.Weather = "clear"
	send(key("down"), key("enter"))
	for i := 0; i < 20; i++ {
		send(tickMsg{id: model.(Model).tickID})
	}
	dump("voyage")
	for i := 0; i < 200 && model.(Model).voyage != nil; i++ {
		send(tickMsg{id: model.(Model).tickID})
	}
	dump("arrived")
	send(key("esc"))
	dump("hub coral")
	send(key("p"))
	dump("port")
	send(tea.WindowSizeMsg{Width: 80, Height: 24}, key("esc"), key("n"))
	dump("nav 80x24")
}
