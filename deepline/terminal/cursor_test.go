package terminal

import (
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"deepline/equipment"
	"deepline/fishing"
	"deepline/game"
)

func hubModel(t *testing.T) Model {
	t.Helper()
	c, err := game.LoadContent()
	if err != nil {
		t.Fatal(err)
	}
	m := New(c, filepath.Join(t.TempDir(), "save.json"), "")
	m.g = game.New(c, "Ann")
	m.w, m.h = 120, 30
	m.scr = scrHub
	return m
}

func press(m Model, keys ...string) Model {
	var model tea.Model = m
	for _, k := range keys {
		model, _ = model.Update(key(k))
		model.View()
	}
	return model.(Model)
}

// The hold can shrink while another screen is open (contract deliveries), so
// a remembered cursor must not point past its end.
func TestHoldCursorAfterHoldShrinks(t *testing.T) {
	m := hubModel(t)
	id := m.content.Codex.Species[0].ID
	for range 5 {
		if err := m.g.Player.AddCatch(fishing.Catch{SpeciesID: id, Weight: 1, Condition: fishing.ConditionGood}); err != nil {
			t.Fatal(err)
		}
	}
	m = press(m, "h", "down", "down", "down", "down", "esc")
	m.g.Player.Hold = m.g.Player.Hold[:2]
	m = press(m, "h", "enter")
	if n := len(m.g.Player.Hold); n != 1 {
		t.Errorf("selling the selected fish should leave 1 in the hold, got %d", n)
	}
}

// Reopening the shop returns to the first category, which may list fewer
// items than the one the cursor was last used in.
func TestShopCursorAfterReopening(t *testing.T) {
	for tab, slot := range equipment.Slots {
		m := press(hubModel(t), "t")
		for range tab {
			m = press(m, "right")
		}
		for range len(m.shopItems(slot)) - 1 {
			m = press(m, "down")
		}
		m = press(m, "esc", "t", "enter")
		if m.scr != scrShop {
			t.Errorf("%s: expected to be in the shop", slot)
		}
	}
}
