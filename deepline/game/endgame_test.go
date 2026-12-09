package game

import (
	"math/rand/v2"
	"path/filepath"
	"strings"
	"testing"

	"deepline/combat"
	"deepline/equipment"
	"deepline/fishing"
	"deepline/quests"
	"deepline/world"
)

// expedition kits the player out for leviathan hunting and moors them at a
// region at night.
func expedition(t *testing.T, regionID string) *Game {
	t.Helper()
	g := fresh(t)
	p := g.Player
	p.Level, p.Money = 12, 200000
	p.Boat = "expedition_ship"
	p.Fittings["hull_plating"] = 3
	p.SetBoat(g.Boat())
	for slot, id := range map[equipment.Slot]string{"rod": "deepwater_rod", "reel": "big_game_reel", "line": "pressure_line"} {
		p.Owned[id] = true
		p.Equipped[slot] = id
	}
	p.Items[ItemHarpoon] = 1
	p.Items[ItemChum] = 3
	r, _ := g.Content.Atlas.Region(regionID)
	g.World.Pos = r.Point()
	g.updateRegion()
	g.World.Minute = 23 * 60
	return g
}

func TestCraftingChain(t *testing.T) {
	g := fresh(t)
	g.Player.Money, g.Player.Level = 100000, 12
	if _, err := g.Buy("line", "pressure_line"); err == nil || !strings.Contains(err.Error(), "crafted") {
		t.Errorf("craft-only gear must not be sold, got %v", err)
	}
	if ok, why := g.CraftStatus("pressure_line"); ok || !strings.Contains(why, "Deep Scale") {
		t.Errorf("crafting without materials should explain what's missing: %q", why)
	}
	g.Player.Items["deep_scale"] = 3
	money := g.Player.Money
	if _, err := g.Craft("pressure_line"); err != nil {
		t.Fatal(err)
	}
	if !g.Player.Owned["pressure_line"] || g.Player.Equipped["line"] != "pressure_line" || g.Player.Items["deep_scale"] != 0 || g.Player.Money != money-8000 {
		t.Error("crafting should consume materials and money and equip the result")
	}
	if ok, _ := g.CraftStatus("pressure_line"); ok {
		t.Error("can't craft the same gear twice")
	}
	// Away from the workshop, nothing can be crafted.
	g.World.RegionID = "coral_coast"
	g.Player.Items["abyssal_pearl"] = 1
	if ok, why := g.CraftStatus("abyssal_chum"); ok || why != "needs a workshop" {
		t.Errorf("Coral Coast has no workshop: %v %q", ok, why)
	}
}

func TestMaterialDrops(t *testing.T) {
	g := fresh(t)
	s, _ := g.Content.Codex.Get("aurora_pike")
	got := g.rollDrops(fishing.Catch{SpeciesID: s.ID, Weight: 30}, s)
	if g.Player.Items["legend_bone"] != 1 || g.Player.Items["deep_scale"] != 1 || len(got) != 2 {
		t.Errorf("a legendary should always yield a Legend Bone and a Deep Scale, got %v", g.Player.Items)
	}
	perch, _ := g.Content.Codex.Get("bay_perch")
	if got := g.rollDrops(fishing.Catch{SpeciesID: perch.ID}, perch); len(got) != 0 {
		t.Error("common fish drop nothing")
	}
}

func TestDeepRegionsNeedExpeditionShip(t *testing.T) {
	g := fresh(t)
	useBoat := func(id string) {
		b, _ := g.Content.Equipment.Boat(id)
		g.Player.Boat = b.ID
		g.Player.SetBoat(g.Boat())
	}
	g.World.Discovered["abyssal_trench"] = true
	g.World.Discovered["leviathans_grave"] = true
	var trench, grave Destination
	for _, d := range g.Destinations() {
		switch d.ID {
		case "abyssal_trench":
			trench = d
		case "leviathans_grave":
			grave = d
		}
	}
	useBoat("ice_cutter")
	for _, d := range []Destination{trench, grave} {
		if p := g.PlanCourse(d); p.OK() || !strings.Contains(p.Problem, "tier 4") {
			t.Errorf("ice cutter should be refused %s: %q", d.Name, p.Problem)
		}
	}
	useBoat("expedition_ship")
	for _, d := range []Destination{trench, grave} {
		if p := g.PlanCourse(d); !p.OK() {
			t.Errorf("expedition ship should reach %s: %q", d.Name, p.Problem)
		}
	}
}

func TestHuntRequirementsAndOrder(t *testing.T) {
	g := expedition(t, "abyssal_trench")
	levs := g.HuntsHere()
	if len(levs) != 1 || levs[0].ID != "trench_wyrm" {
		t.Fatalf("expected the Trench Wyrm here, got %v", levs)
	}
	for _, r := range g.HuntRequirements(levs[0]) {
		if !r.Met {
			t.Errorf("requirement unmet: %s", r.Text)
		}
	}
	g.World.Minute = 12 * 60
	if _, err := g.StartHunt("trench_wyrm"); err == nil {
		t.Error("the Wyrm only rises at night")
	}

	// The Matriarch is locked until both other leviathans are beaten.
	m := expedition(t, "leviathans_grave")
	m.World.Weather = "clear"
	m.Player.Owned["leviathan_line"] = true
	m.Player.Equipped["line"] = "leviathan_line"
	if _, err := m.StartHunt("pale_matriarch"); err == nil || !strings.Contains(err.Error(), "Defeat") {
		t.Errorf("Matriarch should require the other two first, got %v", err)
	}
	m.Player.Hunt("trench_wyrm").Defeats = 1
	m.Player.Hunt("stormcaller").Defeats = 1
	if _, err := m.StartHunt("pale_matriarch"); err != nil {
		t.Errorf("Matriarch should be huntable now: %v", err)
	}
}

func TestHuntToVictory(t *testing.T) {
	won := false
	for seed := uint64(1); seed <= 12 && !won; seed++ {
		g := expedition(t, "abyssal_trench")
		g.SetRNG(rand.New(rand.NewPCG(seed, 3)))
		g.Quests.Start(mustQuest(t, g, "wyrmslayer"), 1)
		chum, money := g.Player.Items[ItemChum], g.Player.Money
		h, err := g.StartHunt("trench_wyrm")
		if err != nil {
			t.Fatal(err)
		}
		if g.Player.Items[ItemChum] != chum-1 {
			t.Fatal("a hunt should use one bucket of chum")
		}
		pilot := combat.NewPilot("expert", rand.New(rand.NewPCG(seed, 4)))
		for i := 0; i < 20000 && !h.Done; i++ {
			pilot.Act(h.Enc, 0.1)
			g.TickHunt(h, 0.1)
		}
		if !h.Done {
			t.Fatal("hunt never ended")
		}
		if !h.Won {
			continue
		}
		won = true
		if !g.Player.Defeated("trench_wyrm") || g.Player.Items["wyrm_scale"] != 3 || g.Player.Money < money+12000 {
			t.Errorf("victory rewards missing: items %v money %d", g.Player.Items, g.Player.Money)
		}
		if g.Quests.Status("wyrmslayer") != "done" {
			t.Errorf("Wyrmslayer should complete, status %q", g.Quests.Status("wyrmslayer"))
		}
		if g.Player.Hull >= g.Boat().Hull && h.Enc.HullDamage > 0 {
			t.Error("hull damage from rams should carry over to the boat")
		}
	}
	if !won {
		t.Error("an expert should beat the Wyrm within a dozen tries")
	}
}

func TestCrippledShipIsTowed(t *testing.T) {
	g := expedition(t, "abyssal_trench")
	g.World.Discovered["pelican_bay"] = true
	h, err := g.StartHunt("trench_wyrm")
	if err != nil {
		t.Fatal(err)
	}
	h.Enc.HullDamage = g.Player.Hull + 10
	h.Enc.GiveUp()
	g.resolveHunt(h)
	if r, here := g.Here(); !here || !r.Has(world.ServiceFuel) || g.Player.Hull <= 0 {
		t.Errorf("a crippled ship should be towed to port with a patched hull, at %q hull %.0f", g.World.RegionID, g.Player.Hull)
	}
}

func TestSaveV4RoundTrip(t *testing.T) {
	g := expedition(t, "abyssal_trench")
	g.Player.Items["storm_heart"] = 2
	g.Player.Hunt("trench_wyrm").Defeats = 1
	path := filepath.Join(t.TempDir(), "save.json")
	if err := g.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, _, err := Load(g.Content, path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Player.Items["storm_heart"] != 2 || !loaded.Player.Defeated("trench_wyrm") || loaded.Player.Boat != "expedition_ship" {
		t.Errorf("endgame state lost on reload: %+v", loaded.Player.Items)
	}
}

func mustQuest(t *testing.T, g *Game, id string) *questDef {
	t.Helper()
	q, ok := g.Content.Quests.Get(id)
	if !ok {
		t.Fatalf("no quest %q", id)
	}
	return q
}

type questDef = quests.Quest
