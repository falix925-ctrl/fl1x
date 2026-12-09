package game

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"deepline/fishing"
	"deepline/quests"
	"deepline/world"
)

func fresh(t *testing.T) *Game {
	t.Helper()
	c, err := LoadContent()
	if err != nil {
		t.Fatal(err)
	}
	g := New(c, "Quester")
	g.SetRNG(rand.New(rand.NewPCG(7, 7)))
	g.World.Weather = "clear"
	return g
}

// landFish simulates landing a fish through the same hooks as a real catch.
func landFish(g *Game, c fishing.Catch) {
	if c.Region == "" {
		c.Region = g.World.RegionID
	}
	g.Player.Bestiary.Record(c)
	_ = g.Player.AddCatch(c)
	g.Quests.OnCatch(g.Content.Quests, g.Content.Codex, c)
	g.questTick()
}

func TestAutoQuestsAndRewards(t *testing.T) {
	g := fresh(t)
	if g.Quests.Status("wet_your_line") != quests.StatusActive {
		t.Fatal("Wet Your Line should start automatically")
	}
	if g.Quests.Status("pelican_pride") != "" {
		t.Fatal("notice-board quests must be accepted, not auto-started")
	}
	money, shrimp := g.Player.Money, g.Player.Bait["shrimp"]
	for i := 0; i < 5; i++ {
		landFish(g, fishing.Catch{SpeciesID: "bay_perch", Weight: 0.4})
	}
	if g.Quests.Status("wet_your_line") != quests.StatusDone {
		t.Fatal("landing 5 fish should complete Wet Your Line")
	}
	if g.Player.Money != money+60 || g.Player.Bait["shrimp"] != shrimp+10 {
		t.Errorf("reward not paid: money %d->%d shrimp %d->%d", money, g.Player.Money, shrimp, g.Player.Bait["shrimp"])
	}
	if g.Quests.Status("a_proper_fish") != quests.StatusActive {
		t.Error("completing a quest should unlock its follow-up")
	}
	landFish(g, fishing.Catch{SpeciesID: "bay_perch", Weight: 0.4})
	if g.Quests.Status("a_proper_fish") != quests.StatusActive {
		t.Error("a common fish must not satisfy an uncommon-or-rarer objective")
	}
	landFish(g, fishing.Catch{SpeciesID: "black_bream", Weight: 1})
	if g.Quests.Status("a_proper_fish") != quests.StatusDone {
		t.Error("an uncommon fish should complete A Proper Fish")
	}
}

func TestTurnInQuest(t *testing.T) {
	g := fresh(t)
	if err := g.AcceptQuest("pelican_pride"); err != nil {
		t.Fatal(err)
	}
	if err := g.AcceptQuest("reef_survey"); err == nil {
		t.Error("Coral Coast quests shouldn't be accepted from Pelican Bay")
	}
	landFish(g, fishing.Catch{SpeciesID: "striped_bass", Weight: 3})
	if g.Quests.Status("pelican_pride") != quests.StatusActive {
		t.Fatal("a 3 kg bass is under the 5 kg requirement")
	}
	// Catch the big one away from port: ready, but not handed in.
	g.World.RegionID = ""
	landFish(g, fishing.Catch{SpeciesID: "striped_bass", Weight: 6, Region: "pelican_bay"})
	if g.Quests.Status("pelican_pride") != quests.StatusReady {
		t.Fatalf("expected ready-to-hand-in, got %q", g.Quests.Status("pelican_pride"))
	}
	g.World.RegionID = "pelican_bay"
	g.questTick()
	if g.Quests.Status("pelican_pride") != quests.StatusDone || g.Quests.Rep["pelican_bay"] != 60 {
		t.Errorf("should hand in at Pelican Bay for reputation, status %q rep %d", g.Quests.Status("pelican_pride"), g.Quests.Rep["pelican_bay"])
	}
}

func TestTreasureSearch(t *testing.T) {
	g := fresh(t)
	q, ok := g.Quests.NextFromSource(g.Content.Quests, "bottle")
	if !ok || q.ID != "smugglers_cache" {
		t.Fatalf("first bottle should be the Smuggler's Cache, got %v", q)
	}
	g.Quests.Start(q, 1)
	if _, err := g.Search(); err == nil {
		t.Error("searching inside a harbour should be refused")
	}
	g.World.RegionID, g.World.Pos = "", world.Point{X: 22, Y: 14}
	if found, _ := g.Search(); found {
		t.Error("wrong tile should find nothing")
	}
	money := g.Player.Money
	g.World.Pos = world.Point{X: 23, Y: 14}
	if found, err := g.Search(); err != nil || !found {
		t.Fatalf("expected to find the cache: %v", err)
	}
	if g.Quests.Status("smugglers_cache") != quests.StatusDone || g.Player.Money != money+600 {
		t.Errorf("treasure reward not paid: status %q money %d", g.Quests.Status("smugglers_cache"), g.Player.Money)
	}
	next, ok := g.Quests.NextFromSource(g.Content.Quests, "bottle")
	if !ok || next.ID != "galleon_map" {
		t.Fatal("the next bottle should carry the galleon chart")
	}
	// Every treasure must actually be findable (regression: the galleon
	// cache lies within the Sunken Frontier's waters).
	for _, q := range g.Content.Quests.Quests {
		for _, o := range q.Objectives {
			if o.Type != quests.ObjTreasure {
				continue
			}
			g.Quests.Start(&q, g.World.Day)
			g.World.Pos = world.Point{X: o.Pos[0], Y: o.Pos[1]}
			g.updateRegion()
			if found, err := g.Search(); err != nil || !found {
				t.Errorf("treasure for %q at %v can't be found: %v", q.ID, o.Pos, err)
			}
		}
	}
}

func TestBottleEventStartsTreasureHunt(t *testing.T) {
	g := fresh(t)
	for i := range g.Content.Atlas.Chart.SeaEvents {
		e := &g.Content.Atlas.Chart.SeaEvents[i]
		if e.ID == "bottle" {
			e.Chance = 1
		} else {
			e.Chance = 0
		}
	}
	g.World.RegionID = ""
	g.seaEvents()
	if g.Quests.Status("smugglers_cache") != quests.StatusActive {
		t.Error("finding a bottle should start the treasure quest")
	}
}

func TestContracts(t *testing.T) {
	g := fresh(t)
	offers := g.ContractOffers()
	if len(offers) == 0 {
		t.Fatal("Pelican Bay should post contracts")
	}
	again := g.ContractOffers()
	if again[0].ID != offers[0].ID || again[0].Species != offers[0].Species {
		t.Error("the board should be stable within a day")
	}
	c := offers[0]
	if err := g.AcceptContract(c); err != nil {
		t.Fatal(err)
	}
	if len(g.ContractOffers()) != len(offers)-1 {
		t.Error("an accepted contract should leave the board")
	}
	sp, _ := g.Content.Codex.Get(c.Species)
	w := max(c.MinWeight, sp.Weight[0])
	for i := 0; i < c.Count; i++ {
		g.Player.Hold = append(g.Player.Hold, fishing.Catch{SpeciesID: c.Species, Weight: w})
	}
	g.Player.Hold = append(g.Player.Hold, fishing.Catch{SpeciesID: "sand_goby", Weight: 0.05})
	money := g.Player.Money
	n, done, err := g.DeliverContract(0)
	if err != nil || !done || n != c.Count {
		t.Fatalf("deliver: n=%d done=%v err=%v", n, done, err)
	}
	if g.Player.Money != money+c.Reward || g.Quests.Rep["pelican_bay"] != c.Rep || len(g.Player.Hold) != 1 {
		t.Errorf("contract payout wrong: money %d->%d rep %d hold %d", money, g.Player.Money, g.Quests.Rep["pelican_bay"], len(g.Player.Hold))
	}

	// An expired contract costs reputation.
	g.Quests.Rep["pelican_bay"] = 50
	if err := g.AcceptContract(offers[1]); err != nil {
		t.Fatal(err)
	}
	for g.World.Day <= offers[1].Deadline {
		g.Sleep()
	}
	if len(g.Quests.Contracts) != 0 || g.Quests.Rep["pelican_bay"] >= 50 {
		t.Errorf("expired contract should be removed with a reputation hit: %d held, rep %d", len(g.Quests.Contracts), g.Quests.Rep["pelican_bay"])
	}
}

func TestReputationDiscount(t *testing.T) {
	g := fresh(t)
	base := g.FuelPrice()
	g.Quests.Rep["pelican_bay"] = 300
	if g.Discount() != 0.10 || g.FuelPrice() >= base {
		t.Errorf("Trusted standing should discount fuel: discount %.2f price %.2f vs %.2f", g.Discount(), g.FuelPrice(), base)
	}
	g.Player.Money = 1000
	if _, err := g.Buy("line", "mono_10"); err != nil {
		t.Fatal(err)
	}
	if g.Player.Money != 1000-108 {
		t.Errorf("10%% off a 120 cr line should cost 108, paid %d", 1000-g.Player.Money)
	}
}

func TestFittingsCarryOver(t *testing.T) {
	g := fresh(t)
	g.Player.Money, g.Player.Level = 50000, 6
	if _, err := g.BuyFitting("hold_extension"); err != nil {
		t.Fatal(err)
	}
	if g.Player.HoldCapacity != 17 {
		t.Errorf("hold extension Mk1 should make 12+5=17, got %d", g.Player.HoldCapacity)
	}
	if _, err := g.BuyFitting("long_range_tanks"); err != nil {
		t.Fatal(err)
	}
	if got := g.Boat().FuelCapacity; got != 75 {
		t.Errorf("long-range tanks should take 60 L to 75 L, got %.0f", got)
	}
	if _, err := g.BuyBoat("coastal_trawler"); err != nil {
		t.Fatal(err)
	}
	if g.Player.HoldCapacity != 35 || g.Player.Fuel != 200 {
		t.Errorf("fittings should carry to the new boat: hold %d fuel %.0f", g.Player.HoldCapacity, g.Player.Fuel)
	}
	if _, err := g.BuyFitting("fish_finder"); err != nil {
		t.Fatal(err)
	}
	if m := g.Content.Equipment.SonarMult(g.Player.Fittings); m <= 1 {
		t.Error("fish finder should widen the sonar band")
	}
}

func TestOpenWaterFishing(t *testing.T) {
	g := fresh(t)
	for i := 0; i < 4; i++ {
		if err := g.Sail(1, 0); err != nil {
			t.Fatal(err)
		}
	}
	spots := g.Spots()
	if len(spots) != 1 || spots[0].Habitat != "coastal" {
		t.Fatalf("expected the coastal open-water spot, got %+v", spots)
	}
	s, err := g.StartSession(spots[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if s.Spot.ID != "sea_coastal" {
		t.Errorf("wrong spot %q", s.Spot.ID)
	}
}

func TestMigrateV2Save(t *testing.T) {
	g := fresh(t)
	g.World.Discovered["coral_coast"] = true
	path := filepath.Join(t.TempDir(), "save.json")
	if err := g.Save(path); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	m["version"] = 2
	delete(m, "quests")
	world := m["world"].(map[string]any)
	disc := world["discovered"].(map[string]any)
	for k := range disc {
		if strings.HasPrefix(k, "visit:") {
			delete(disc, k)
		}
	}
	raw, _ = json.Marshal(m)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, _, err := Load(g.Content, path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Quests == nil || loaded.Quests.Status("wet_your_line") != quests.StatusActive {
		t.Error("v2 save should gain a quest log with starter quests")
	}
	if !loaded.World.Discovered[visitKey("coral_coast")] {
		t.Error("charted regions should count as visited after migration")
	}
}
