package game_test

import (
	"testing"

	"deepline/fishing"
)

// Prices are fractional after discounts, so rounding must never charge more
// than the player has.
func TestFuelAndRepairsNeverOverdraw(t *testing.T) {
	g := newGame(t)
	port := g.World.RegionID
	for _, rep := range []int{0, 100, 300, 700} {
		g.Quests.Rep[port] = rep
		for money := 1; money <= 400; money++ {
			g.Player.Money, g.Player.Fuel = money, 0
			_, _, _ = g.BuyFuel(1e9)
			if g.Player.Money < 0 {
				t.Errorf("rep %d: buying fuel with %d cr leaves %d cr", rep, money, g.Player.Money)
			}
			g.Player.Money, g.Player.Hull = money, 0
			_, _ = g.Repair()
			if g.Player.Money < 0 {
				t.Errorf("rep %d: repairing with %d cr leaves %d cr", rep, money, g.Player.Money)
			}
		}
	}
}

// Fittings move to the new boat, so its hold extension counts when checking
// whether the current catch fits.
func TestBuyBoatCountsHoldExtension(t *testing.T) {
	g := newGame(t)
	g.Player.Level, g.Player.Money = 20, 100000
	b, ok := g.Content.Equipment.Boat("coastal_trawler")
	if !ok {
		t.Fatal("no trawler")
	}
	g.Player.Fittings["hold_extension"] = 1
	g.Player.Hold = nil
	species := g.Content.Codex.Species[0].ID
	for range b.Hold + 1 {
		g.Player.Hold = append(g.Player.Hold, fishing.Catch{SpeciesID: species, Weight: 1})
	}
	if _, err := g.BuyBoat(b.ID); err != nil {
		t.Fatalf("%d fish fit in %d + extension: %v", len(g.Player.Hold), b.Hold, err)
	}
	if len(g.Player.Hold) > g.Player.HoldCapacity {
		t.Errorf("hold overfull: %d/%d", len(g.Player.Hold), g.Player.HoldCapacity)
	}
}
