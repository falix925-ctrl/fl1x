package terminal

import (
	"math"
	"strings"
	"testing"

	"deepline/world"
)

// Whenever the helm says to press R for a tow, R must actually tow. Storms
// burn extra fuel, so a tank that would do in calm water can fall short.
func TestTowOfferedAtSeaWorks(t *testing.T) {
	for _, weather := range []string{"clear", "storm"} {
		m := press(hubModel(t), "n", "tab")
		g := m.g
		for range 4 { // out of the bay
			if err := g.Sail(1, 0); err != nil {
				t.Fatal(err)
			}
		}
		if _, here := g.Here(); here {
			t.Fatal("expected to be at sea")
		}
		g.World.Weather = weather
		pos := g.World.Pos
		chart := g.Content.Atlas.Chart
		boat := g.Boat()
		leg := chart.Leg(pos, pos.Add(-1, -1), world.Vessel{Tier: boat.Tier, Speed: boat.Speed, FuelBurn: boat.FuelBurn, HullFrac: 1}, g.Weather())
		g.Player.Fuel = leg.Fuel - 0.01

		m = press(m, "q") // north-west
		if !strings.Contains(m.flash, "Press R") {
			t.Fatalf("%s: expected a tow offer, got %q", weather, m.flash)
		}
		m = press(m, "r")
		if m.flashBad || m.g.World.RegionID != "pelican_bay" {
			t.Errorf("%s: the offered tow was refused: %q", weather, m.flash)
		}
	}
}

// In a port that sells fuel there is no tow, so don't offer one.
func TestOutOfFuelInPortPointsToDock(t *testing.T) {
	m := press(hubModel(t), "n", "tab")
	m.g.Player.Fuel = 0
	m.handleNavErr(m.g.Sail(1, 0))
	if m.flash == "" || strings.Contains(m.flash, "tow") {
		t.Errorf("in port, want a hint to refuel, got %q", m.flash)
	}
	if !strings.Contains(m.flash, "Harbour services") {
		t.Errorf("hint should name the fuel dock's menu, got %q", m.flash)
	}
}

// The same rule in the game layer: any refused leg at sea means stranded.
func TestStrandedCoversStormBurn(t *testing.T) {
	m := hubModel(t)
	g := m.g
	for range 4 {
		if err := g.Sail(1, 0); err != nil {
			t.Fatal(err)
		}
	}
	diagonal := g.Boat().FuelBurn * g.Content.Atlas.Chart.TileNm * math.Sqrt2
	g.Player.Fuel = diagonal * 1.1
	for weather, want := range map[string]bool{"clear": false, "storm": true} {
		g.World.Weather = weather
		if got := g.Stranded(); got != want {
			t.Errorf("%s: stranded = %v, want %v", weather, got, want)
		}
	}
}
