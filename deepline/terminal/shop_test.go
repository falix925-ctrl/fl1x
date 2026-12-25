package terminal

import (
	"strings"
	"testing"

	"deepline/equipment"
)

// The shop must list what buying actually costs, including the port's
// reputation discount.
func TestShopShowsDiscountedPrice(t *testing.T) {
	m := press(hubModel(t), "t")
	m.g.Quests.Rep[m.g.World.RegionID] = 700 // Honoured: 15% off
	m.g.Player.Level, m.g.Player.Money = 20, 100000

	items := m.shopItems(equipment.SlotRod)
	i := len(items) - 1
	for range i {
		m = press(m, "down")
	}
	view := m.View()
	before := m.g.Player.Money
	m = press(m, "enter")
	paid := before - m.g.Player.Money
	if paid <= 0 || paid >= items[i].Price {
		t.Fatalf("expected a discounted purchase, list %d paid %d", items[i].Price, paid)
	}
	if !strings.Contains(view, commas(paid)+" cr") {
		t.Errorf("shop doesn't show the %s cr charged for %s", commas(paid), items[i].Name)
	}
}
