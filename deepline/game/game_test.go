package game_test

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	"deepline/equipment"
	"deepline/fishing"
	"deepline/game"
)

func newGame(t *testing.T) *game.Game {
	t.Helper()
	c, err := game.LoadContent()
	if err != nil {
		t.Fatal(err)
	}
	g := game.New(c, "Tester")
	g.SetRNG(rand.New(rand.NewPCG(42, 42)))
	return g
}

// playSession drives one attempt with a simple competent player.
func playSession(t *testing.T, g *game.Game, spot string) game.Result {
	t.Helper()
	s, err := g.StartSession(spot)
	if err != nil {
		t.Fatal(err)
	}
	g.Cast(s)
	for i := 0; s.Phase != game.PhaseResult && i < 100000; i++ {
		switch s.Phase {
		case game.PhaseWaiting:
			if s.Bite.State == fishing.BiteBiting {
				g.Strike(s)
				continue
			}
		case game.PhaseFighting:
			f := s.Fight
			lvl := map[fishing.Behaviour]int{fishing.Rest: 5, fishing.Swim: 3, fishing.Run: 0, fishing.Dive: 1, fishing.Thrash: 2}[f.Behaviour]
			if f.Tension > 0.8 {
				lvl = max(1, min(lvl, f.ReelLevel-1))
			}
			g.SetReel(s, lvl)
		}
		g.Tick(s, 0.1)
	}
	if s.Phase != game.PhaseResult {
		t.Fatal("session never finished")
	}
	return s.Result
}

func TestContentLoads(t *testing.T) {
	newGame(t)
}

func TestCoreLoop(t *testing.T) {
	g := newGame(t)
	landed := 0
	for i := 0; i < 30 && !g.Player.HoldFull(); i++ {
		if _, ok := g.Player.ActiveBait(); !ok {
			if _, err := g.Buy(equipment.SlotBait, "earthworm"); err != nil {
				break
			}
		}
		if r := playSession(t, g, "old_pier"); r.Kind == game.ResultLanded {
			landed++
		}
	}
	if landed == 0 {
		t.Fatal("expected to land at least one fish at the old pier")
	}
	if g.Player.Bestiary.Count() == 0 || g.Player.XP == 0 && g.Player.Level == 1 {
		t.Error("landing fish should fill the bestiary and grant XP")
	}
	if g.World.Minute == 6*60 && g.World.Day == 1 {
		t.Error("fishing should pass game time")
	}
	before := g.Player.Money
	n, total := g.SellAll()
	if n != landed && !g.Player.HoldFull() && n == 0 {
		t.Errorf("sold %d fish, landed %d", n, landed)
	}
	if g.Player.Money != before+total || total <= 0 {
		t.Errorf("money %d -> %d, total %d", before, g.Player.Money, total)
	}
}

func TestLockedSpot(t *testing.T) {
	g := newGame(t)
	if _, err := g.StartSession("outer_shelf"); err == nil {
		t.Fatal("outer shelf should need a longer line")
	}
	g.Player.Owned["braid_18"] = true
	if err := g.Equip(equipment.SlotLine, "braid_18"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.StartSession("outer_shelf"); err != nil {
		t.Fatalf("outer shelf should open with 150m line: %v", err)
	}
}

func TestShopRules(t *testing.T) {
	g := newGame(t)
	if _, err := g.Buy(equipment.SlotRod, "fiberglass_rod"); err == nil {
		t.Error("level 1 should not buy a level 2 rod")
	}
	g.Player.Level = 2
	if _, err := g.Buy(equipment.SlotRod, "fiberglass_rod"); err == nil {
		t.Error("should not afford 350 cr with 50 cr")
	}
	g.Player.Money = 1000
	if _, err := g.Buy(equipment.SlotRod, "fiberglass_rod"); err != nil {
		t.Fatal(err)
	}
	if g.Player.Money != 650 || g.Player.Equipped[equipment.SlotRod] != "fiberglass_rod" {
		t.Errorf("purchase not applied: money %d rod %s", g.Player.Money, g.Player.Equipped[equipment.SlotRod])
	}
	if _, err := g.Buy(equipment.SlotRod, "fiberglass_rod"); err == nil {
		t.Error("should not buy an owned rod twice")
	}
	worms := g.Player.Bait["earthworm"]
	if _, err := g.Buy(equipment.SlotBait, "earthworm"); err != nil || g.Player.Bait["earthworm"] != worms+10 {
		t.Errorf("bait purchase failed: %v", err)
	}
}

func TestMarketSaturation(t *testing.T) {
	g := newGame(t)
	c := fishing.Catch{SpeciesID: "bay_perch", Weight: 0.5, Length: 20, Condition: fishing.ConditionGood}
	first := g.Quote(c)
	for i := 0; i < 5; i++ {
		g.Market.RecordSale("bay_perch")
	}
	if after := g.Quote(c); after >= first {
		t.Errorf("price should drop after selling many: %d -> %d", first, after)
	}
	g.Market.NewDays(10)
	if recovered := g.Quote(c); recovered != first {
		t.Errorf("demand should recover: want %d got %d", first, recovered)
	}
}

func TestSaveRoundTripAndCorruption(t *testing.T) {
	g := newGame(t)
	g.Player.Money = 1234
	g.Player.Hold = append(g.Player.Hold, fishing.Catch{SpeciesID: "bay_perch", Weight: 0.4, Condition: "Good"})
	g.Player.Bestiary.Record(g.Player.Hold[0])
	path := filepath.Join(t.TempDir(), "save.json")
	if err := g.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, warn, err := game.Load(g.Content, path)
	if err != nil || warn != "" {
		t.Fatalf("load: %v %q", err, warn)
	}
	if loaded.Player.Money != 1234 || len(loaded.Player.Hold) != 1 || !loaded.Player.Bestiary.Discovered("bay_perch") {
		t.Errorf("round trip lost data: %+v", loaded.Player)
	}

	// Second save creates a backup; then corrupt the main file.
	g.Player.Money = 999
	if err := g.Save(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	restored, warn, err := game.Load(g.Content, path)
	if err != nil {
		t.Fatalf("expected backup recovery, got %v", err)
	}
	if warn == "" || restored.Player.Money != 1234 {
		t.Errorf("expected restore from backup with warning, money %d warn %q", restored.Player.Money, warn)
	}

	if _, _, err := game.Load(g.Content, filepath.Join(t.TempDir(), "none.json")); err != game.ErrNoSave {
		t.Errorf("missing save should be ErrNoSave, got %v", err)
	}
}

func TestFutureSaveVersionRejected(t *testing.T) {
	g := newGame(t)
	path := filepath.Join(t.TempDir(), "save.json")
	if err := os.WriteFile(path, []byte(`{"version": 99, "player": {"name": "x"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := game.Load(g.Content, path); err == nil {
		t.Error("a save from a newer version should not load")
	}
}

// A newer save must be refused even when an older backup exists: falling back
// would silently roll the player back and move the good save aside.
func TestFutureSaveVersionIgnoresBackup(t *testing.T) {
	g := newGame(t)
	path := filepath.Join(t.TempDir(), "save.json")
	if err := g.Save(path + ".bak"); err != nil {
		t.Fatal(err)
	}
	future := []byte(`{"version": 99, "player": {"name": "x"}}`)
	if err := os.WriteFile(path, future, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := game.Load(g.Content, path); err == nil {
		t.Error("a save from a newer version should not fall back to the backup")
	}
	if raw, err := os.ReadFile(path); err != nil || string(raw) != string(future) {
		t.Errorf("the newer save should be left in place, got %q, %v", raw, err)
	}
}

func TestSleepAdvancesDay(t *testing.T) {
	g := newGame(t)
	g.Sleep()
	if g.World.Day != 2 || g.World.Minute != 6*60 {
		t.Errorf("sleep from 06:00 day 1 should wake 06:00 day 2, got day %d %s", g.World.Day, g.World.Clock())
	}
}
