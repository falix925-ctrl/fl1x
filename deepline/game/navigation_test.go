package game_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"deepline/fishing"
	"deepline/game"
	"deepline/world"
)

func dest(t *testing.T, g *game.Game, id string) game.Destination {
	t.Helper()
	g.World.Discovered[id] = true
	for _, d := range g.Destinations() {
		if d.ID == id {
			return d
		}
	}
	t.Fatalf("destination %q not found", id)
	return game.Destination{}
}

func useBoat(t *testing.T, g *game.Game, id string) {
	t.Helper()
	b, ok := g.Content.Equipment.Boat(id)
	if !ok {
		t.Fatalf("no boat %q", id)
	}
	g.Player.SetBoat(b)
}

func TestTierGating(t *testing.T) {
	g := newGame(t)
	g.World.Weather = "clear"

	if p := g.PlanCourse(dest(t, g, "sunken_frontier")); p.OK() || !strings.Contains(p.Problem, "tier 2") {
		t.Errorf("skiff should be refused the open ocean, got %q", p.Problem)
	}
	useBoat(t, g, "coastal_trawler")
	if p := g.PlanCourse(dest(t, g, "sunken_frontier")); !p.OK() {
		t.Errorf("trawler should reach the Sunken Frontier: %q", p.Problem)
	}
	if p := g.PlanCourse(dest(t, g, "frozen_expanse")); p.OK() || !strings.Contains(p.Problem, "tier 3") {
		t.Errorf("trawler should be refused the pack ice, got %q", p.Problem)
	}
	useBoat(t, g, "ice_cutter")
	if p := g.PlanCourse(dest(t, g, "frozen_expanse")); !p.OK() {
		t.Errorf("ice cutter should reach the Frozen Expanse: %q", p.Problem)
	}
}

func TestVoyageToCoralCoast(t *testing.T) {
	g := newGame(t)
	g.World.Weather = "clear"
	plan := g.PlanCourse(dest(t, g, "coral_coast"))
	if !plan.OK() {
		t.Fatalf("the starter skiff should reach Coral Coast along the coast: %s", plan.Problem)
	}
	startFuel, startMoney := g.Player.Fuel, g.Player.Money
	startAbs := g.World.Abs()
	v, err := g.StartVoyage(plan)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; !v.Done && i < 1000; i++ {
		if err := g.StepVoyage(v); err != nil {
			t.Fatalf("voyage failed at step %d: %v (fuel %.1f)", v.Step, err, g.Player.Fuel)
		}
	}
	r, here := g.Here()
	if !here || r.ID != "coral_coast" {
		t.Fatalf("expected to arrive at Coral Coast, at %+v region %q", g.World.Pos, g.World.RegionID)
	}
	if g.Player.Fuel >= startFuel {
		t.Error("voyage should burn fuel")
	}
	if g.World.Abs()-startAbs < 5*60 {
		t.Errorf("a ~90 nm voyage should take hours, took %d min", g.World.Abs()-startAbs)
	}
	if g.Player.Money <= startMoney {
		t.Error("expected to discover a paying landmark on the way")
	}
	if !g.HasService(world.ServiceMarket) {
		t.Error("Coral Coast should have a market")
	}
	if _, err := g.StartSession("turquoise_lagoon"); err != nil {
		t.Errorf("should be able to fish at Coral Coast: %v", err)
	}
}

func TestCurrentsAffectSpeed(t *testing.T) {
	g := newGame(t)
	chart := g.Content.Atlas.Chart
	a, east, west := world.Point{X: 30, Y: 16}, world.Point{X: 31, Y: 16}, world.Point{X: 29, Y: 16}
	v := world.Vessel{Tier: 1, Speed: 8, FuelBurn: 0.5, Armor: 1, HullFrac: 1}
	clear := g.Content.Atlas.WeatherType("clear")
	with, against := chart.Leg(a, east, v, clear), chart.Leg(a, west, v, clear)
	if with.Current == nil || with.Minutes >= against.Minutes {
		t.Errorf("the eastward drift should speed eastbound legs: with %d min, against %d min", with.Minutes, against.Minutes)
	}
	storm := chart.Leg(a, east, v, g.Content.Atlas.WeatherType("storm"))
	if storm.HullDamage <= 0 || storm.Fuel <= with.Fuel || storm.Minutes <= with.Minutes {
		t.Errorf("storms should damage the hull, burn more fuel and slow the boat: %+v vs %+v", storm, with)
	}
}

func TestPathAvoidsLand(t *testing.T) {
	g := newGame(t)
	chart := g.Content.Atlas.Chart
	path, ok := chart.Path(world.Point{X: 5, Y: 9}, world.Point{X: 44, Y: 16}, 1)
	if !ok {
		t.Fatal("expected a coastal route")
	}
	prev := world.Point{X: 5, Y: 9}
	for _, p := range path {
		if !chart.CanStep(prev, p, 1) {
			t.Fatalf("illegal step %v -> %v (%s)", prev, p, chart.TerrainAt(p).Name)
		}
		prev = p
	}
}

func TestOutOfFuelAndTow(t *testing.T) {
	g := newGame(t)
	g.World.Weather = "clear"
	// Sail a few tiles out of the bay, then run dry.
	for i := 0; i < 4; i++ {
		if err := g.Sail(1, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, here := g.Here(); here {
		t.Fatal("expected to be at sea")
	}
	g.Player.Fuel = 0
	if err := g.Sail(-1, 0); !errors.Is(err, game.ErrOutOfFuel) {
		t.Fatalf("expected ErrOutOfFuel, got %v", err)
	}
	if !g.Stranded() {
		t.Fatal("should be stranded")
	}
	g.Player.Money = 500
	fee, err := g.Tow()
	if err != nil {
		t.Fatal(err)
	}
	if r, here := g.Here(); !here || r.ID != "pelican_bay" || fee <= 0 || g.Player.Money != 500-fee || g.Player.Fuel <= 0 {
		t.Errorf("tow should bring you home for a fee: here=%v fee=%d money=%d fuel=%.1f", here, fee, g.Player.Money, g.Player.Fuel)
	}
}

func TestHarbourServices(t *testing.T) {
	g := newGame(t)
	g.Player.Money = 20000
	g.Player.Fuel = 10
	got, cost, err := g.BuyFuel(1000)
	if err != nil || got != 50 || cost != 100 {
		t.Errorf("fill-up: got %.0f L for %d cr, err %v", got, cost, err)
	}
	g.Player.Hull = 40
	if _, err := g.Repair(); err != nil || g.Player.Hull != 100 {
		t.Errorf("repair failed: hull %.0f err %v", g.Player.Hull, err)
	}
	if _, err := g.BuyBoat("coastal_trawler"); err == nil {
		t.Error("level 1 should not buy a trawler")
	}
	g.Player.Level = 3
	before := g.Player.Money
	if _, err := g.BuyBoat("coastal_trawler"); err != nil {
		t.Fatal(err)
	}
	if g.Player.Money != before-2500 || g.Player.HoldCapacity != 30 || g.Player.Fuel != 160 {
		t.Errorf("boat purchase not applied: money %d hold %d fuel %.0f", g.Player.Money, g.Player.HoldCapacity, g.Player.Fuel)
	}
}

func TestNoServicesAtSea(t *testing.T) {
	g := newGame(t)
	g.Player.Hold = append(g.Player.Hold, fishing.Catch{SpeciesID: "bay_perch", Weight: 0.5, Condition: "Good"})
	for i := 0; i < 4; i++ {
		if err := g.Sail(1, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := g.Sell(0); !errors.Is(err, game.ErrNoService) {
		t.Errorf("selling at sea should fail, got %v", err)
	}
	if _, err := g.StartSession("old_pier"); err == nil {
		t.Error("fishing the old pier from open water should fail")
	}
}

func TestImportPremium(t *testing.T) {
	g := newGame(t)
	local := fishing.Catch{SpeciesID: "bay_perch", Weight: 0.5, Condition: "Good", Region: "pelican_bay"}
	imported := local
	imported.Region = "coral_coast"
	if g.Quote(imported) <= g.Quote(local) {
		t.Error("fish from other regions should sell for more")
	}
}

func TestMigrateV1Save(t *testing.T) {
	g := newGame(t)
	path := filepath.Join(t.TempDir(), "save.json")
	v1 := `{
  "version": 1,
  "player": {"name": "Old Salt", "money": 777, "level": 2, "boatName": "Starter Skiff", "holdCapacity": 12,
             "equipped": {"rod": "willow_rod"}, "bestiary": {"bay_perch": {"caught": 3}}},
  "world": {"day": 4, "minute": 600, "region": "pelican_bay", "weather": "rain"},
  "market": {"demand": {}}
}`
	if err := os.WriteFile(path, []byte(v1), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, _, err := game.Load(g.Content, path)
	if err != nil {
		t.Fatal(err)
	}
	p := loaded.Player
	if p.Money != 777 || p.Boat != "starter_skiff" || p.Fuel != 60 || p.Hull != 100 || !p.Bestiary.Discovered("bay_perch") {
		t.Errorf("player not migrated: %+v", p)
	}
	if r, here := loaded.Here(); !here || r.ID != "pelican_bay" || loaded.World.Day != 4 || !loaded.World.Fog.Valid(g.Content.Atlas.Chart) {
		t.Errorf("world not migrated: %+v", loaded.World)
	}
	if err := loaded.Save(path); err != nil {
		t.Fatal(err)
	}
	if again, _, err := game.Load(g.Content, path); err != nil || again.Player.Boat != "starter_skiff" {
		t.Errorf("re-saving migrated game failed: %v", err)
	}
}
