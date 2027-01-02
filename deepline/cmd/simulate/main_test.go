package main

import (
	"slices"
	"testing"

	"deepline/game"
)

// TestSeedIsReproducible: the same seed must play out the same game, or the
// pacing tests below would pass or fail by luck.
func TestSeedIsReproducible(t *testing.T) {
	c, err := game.LoadContent()
	if err != nil {
		t.Fatal(err)
	}
	play := func() []string {
		b := newBot(c, "normal", 1, false)
		b.run(20)
		return b.timeline
	}
	first := play()
	for range 3 {
		if !slices.Equal(first, play()) {
			t.Fatal("the same seed gave a different game")
		}
	}
}

// TestEndgamePacing checks the whole game can be finished — expedition ship,
// crafting chain and all three leviathans — in a sensible window.
func TestEndgamePacing(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	c, err := game.LoadContent()
	if err != nil {
		t.Fatal(err)
	}
	b := newBot(c, "normal", 1, false)
	b.run(50)
	if b.g.Player.Boat == "expedition_ship" || b.g.Player.Defeated("trench_wyrm") {
		t.Error("the endgame should not open before day 50")
	}
	b.run(120)
	for _, id := range []string{"trench_wyrm", "stormcaller", "pale_matriarch"} {
		if !b.g.Player.Defeated(id) {
			t.Errorf("a normal player should have defeated %s by day 120 (milestones %v)", id, b.milestones)
		}
	}
	t.Logf("milestones: %v", b.milestones)
}

// TestPacing guards the progression curve tuned with this simulator: a
// normal-skill player should hit these milestones in roughly these windows.
func TestPacing(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	c, err := game.LoadContent()
	if err != nil {
		t.Fatal(err)
	}
	for _, seed := range []uint64{1, 2} {
		b := newBot(c, "normal", seed, false)
		b.run(22)
		p := b.g.Player
		if p.Owned["titan_45"] || p.Level >= 7 {
			t.Errorf("seed %d: level %d / top-tier line by day 22 — progression too fast", seed, p.Level)
		}
		b.run(30)
		if p.Level < 5 || p.Level > 8 {
			t.Errorf("seed %d: level %d after 30 days, want 5-8", seed, p.Level)
		}
		if p.Boat != "ice_cutter" {
			t.Errorf("seed %d: expected the Ice-class Cutter by day 30, have %s", seed, p.Boat)
		}
		if b.g.Quests.Completed() < 8 {
			t.Errorf("seed %d: only %d quests done by day 30", seed, b.g.Quests.Completed())
		}
		if n := p.Bestiary.Count(); n < 20 {
			t.Errorf("seed %d: only %d species by day 30", seed, n)
		}
		total := 0
		for _, n := range b.results {
			total += n
		}
		t.Logf("seed %d: day %d, level %d, boat %s, %d species, %d casts, %d cr earned",
			seed, b.g.World.Day, p.Level, p.Boat, p.Bestiary.Count(), total, p.Stats.Earned)
		if total < 500 {
			t.Fatalf("seed %d: only %d casts — the bot didn't really play", seed, total)
		}
		if nothing := float64(b.results[game.ResultNothing]) / float64(total); nothing > 0.3 {
			t.Errorf("seed %d: %.0f%% of casts got nothing — too punishing", seed, nothing*100)
		}
	}
}
