package terminal

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"deepline/combat"
	"deepline/equipment"
	"deepline/game"
)

// TestHuntScreens plays a leviathan hunt through the UI, rendering every
// phase at several sizes. With DUMP_OUT set it also writes the renders.
func TestHuntScreens(t *testing.T) {
	c, err := game.LoadContent()
	if err != nil {
		t.Fatal(err)
	}
	var model tea.Model = New(c, filepath.Join(t.TempDir(), "s.json"), "")
	send := func(msgs ...tea.Msg) {
		for _, msg := range msgs {
			model, _ = model.Update(msg)
		}
	}
	send(tea.WindowSizeMsg{Width: 120, Height: 30}, key("enter"), key("Z"), key("enter"))
	g := model.(Model).g
	p := g.Player
	p.Level, p.Money = 12, 200000
	p.Boat = "expedition_ship"
	p.SetBoat(g.Boat())
	for slot, id := range map[equipment.Slot]string{"rod": "deepwater_rod", "reel": "big_game_reel", "line": "pressure_line"} {
		p.Owned[id], p.Equipped[slot] = true, id
	}
	p.Items[game.ItemHarpoon], p.Items[game.ItemChum] = 1, 2
	p.Items["deep_scale"] = 2

	var dump *os.File
	if out := os.Getenv("DUMP_OUT"); out != "" {
		if dump, err = os.Create(out); err != nil {
			t.Fatal(err)
		}
		defer dump.Close()
	}
	check := func(name string) {
		for _, sz := range [][2]int{{80, 24}, {120, 30}, {160, 45}} {
			send(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
			out := model.View()
			if lines := strings.Count(out, "\n") + 1; lines > sz[1] {
				t.Errorf("%s at %dx%d renders %d lines", name, sz[0], sz[1], lines)
			}
		}
		send(tea.WindowSizeMsg{Width: 120, Height: 30})
		if dump != nil {
			fmt.Fprintf(dump, "===== %s =====\n%s\n", name, ansi.Strip(model.View()))
		}
	}

	// Workshop at Pelican Bay.
	send(key("esc"))
	items := model.(Model).hubItems()
	for i, it := range items {
		if it.act == actWorkshop {
			model.(Model).cursors[scrHub] = i
		}
	}
	send(key("enter"))
	if model.(Model).scr != scrWorkshop {
		t.Fatalf("expected the workshop, got screen %v", model.(Model).scr)
	}
	check("workshop")
	send(key("esc"))

	// Moor at the trench at night and open the hunt.
	r, _ := c.Atlas.Region("abyssal_trench")
	g.World.Pos = r.Point()
	g.World.RegionID = "abyssal_trench"
	g.World.Minute = 23 * 60
	send(key("esc"))
	check("hub at trench")
	m := model.(Model)
	m.go_(scrHunt)
	model = m
	check("hunt prep")
	send(key("enter"))
	if model.(Model).hunt == nil {
		t.Fatalf("hunt didn't start: %s", model.(Model).flash)
	}
	pilot := combat.NewPilot("expert", rand.New(rand.NewPCG(1, 1)))
	seen := map[combat.Phase]bool{}
	for i := 0; i < 20000; i++ {
		h := model.(Model).hunt
		if h == nil || h.Done {
			break
		}
		if !seen[h.Enc.Phase] {
			seen[h.Enc.Phase] = true
			check(fmt.Sprintf("phase %d", h.Enc.Phase))
		}
		if h.Enc.Phase == combat.PhaseStruggle && h.Enc.RamIn > 0 && h.Enc.RamIn < 0.8 && !seen[99] {
			seen[99] = true
			check("ram incoming")
		}
		pilot.Act(h.Enc, 0.1)
		send(tickMsg{id: model.(Model).tickID})
	}
	check("hunt result")
	send(key("enter"))
	if model.(Model).hunt != nil {
		t.Error("Enter should leave the result screen")
	}
	m = model.(Model)
	m.go_(scrBestiary)
	m.tab = 1
	model = m
	check("leviathan bestiary")
}
