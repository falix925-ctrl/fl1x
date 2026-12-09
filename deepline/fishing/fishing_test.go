package fishing_test

import (
	"math/rand/v2"
	"testing"

	"deepline/data"
	"deepline/equipment"
	"deepline/fishing"
)

func load(t *testing.T) (*fishing.Codex, *equipment.Catalog) {
	t.Helper()
	codex, err := fishing.LoadCodex(data.Species)
	if err != nil {
		t.Fatal(err)
	}
	cat, err := equipment.Load(data.Equipment)
	if err != nil {
		t.Fatal(err)
	}
	return codex, cat
}

func tackle(cat *equipment.Catalog, rod, reel, line, hook string) equipment.Tackle {
	t := equipment.Tackle{}
	t.Rod, _ = cat.Rod(rod)
	t.Reel, _ = cat.Reel(reel)
	t.Line, _ = cat.Line(line)
	t.Hook, _ = cat.Hook(hook)
	return t
}

// skilledPolicy reads the fish's behaviour (and the telegraph) the way an
// attentive player would.
func skilledPolicy(f *fishing.Fight) int {
	b := f.Behaviour
	if next, soon := f.Telegraph(); soon {
		b = next
	}
	level := map[fishing.Behaviour]int{fishing.Rest: 5, fishing.Swim: 3, fishing.Run: 0, fishing.Dive: 1, fishing.Thrash: 2}[b]
	if f.Tension > 0.8 {
		level = min(level, f.ReelLevel-1)
		if b == fishing.Thrash {
			level = max(level, 1)
		}
	} else if f.Tension < 0.35 && b != fishing.Run {
		level = max(level, f.ReelLevel+1)
	}
	return level
}

func landRate(codex *fishing.Codex, tk equipment.Tackle, speciesID string, weightT float64, trials int) (float64, map[fishing.FightOutcome]int) {
	s, _ := codex.Get(speciesID)
	landed := 0
	outcomes := map[fishing.FightOutcome]int{}
	for i := 0; i < trials; i++ {
		rng := rand.New(rand.NewPCG(uint64(i), 7))
		w := s.Weight[0] + (s.Weight[1]-s.Weight[0])*weightT
		f := fishing.NewFight(s, w, 25, tk, 0.02, rng)
		for steps := 0; f.Outcome == fishing.FightOngoing && steps < 20000; steps++ {
			f.SetReel(skilledPolicy(f))
			f.Step(0.1)
		}
		outcomes[f.Outcome]++
		if f.Outcome == fishing.FightLanded {
			landed++
		}
	}
	return float64(landed) / float64(trials), outcomes
}

func TestFightBalance(t *testing.T) {
	codex, cat := load(t)
	starter := tackle(cat, "willow_rod", "tin_reel", "mono_6", "j_hook")
	mid := tackle(cat, "carbon_rod", "baitcaster", "braid_18", "barbed_treble")
	best := tackle(cat, "deepwater_rod", "big_game_reel", "titan_45", "barbed_treble")
	pressure := tackle(cat, "deepwater_rod", "big_game_reel", "pressure_line", "barbed_treble")
	crafted := tackle(cat, "wyrmscale_rod", "storm_reel", "leviathan_line", "barbed_treble")

	cases := []struct {
		name     string
		tk       equipment.Tackle
		species  string
		weightT  float64
		min, max float64
	}{
		{"starter perch", starter, "bay_perch", 0.5, 0.9, 1},
		{"starter goby", starter, "sand_goby", 0.5, 0.9, 1},
		{"starter small bass", starter, "striped_bass", 0.15, 0.35, 1},
		{"starter thresher", starter, "bay_thresher", 0.3, 0, 0.05},
		{"mid halibut", mid, "pelican_halibut", 0.3, 0.4, 1},
		{"mid marlin", mid, "crowned_marlin", 0.3, 0, 0.3},
		{"best perch", best, "bay_perch", 0.5, 0.9, 1},
		{"best thresher", best, "bay_thresher", 0.4, 0.4, 1},
		{"best sleeper shark", best, "sleeper_shark", 0.3, 0.3, 1},
		{"best swordfish", best, "broadbill_swordfish", 0.3, 0.3, 1},
		{"best admiral", best, "the_admiral", 0.3, 0.1, 1},
		{"best sailfish", best, "azure_sailfish", 0.3, 0.3, 1},
		{"mid sailfish", mid, "azure_sailfish", 0.3, 0, 0.5},
		{"pressure grave shark", pressure, "grave_shark", 0.3, 0.3, 1},
		{"crafted grave shark", crafted, "grave_shark", 0.6, 0.6, 1},
		{"pressure coelacanth", pressure, "trench_coelacanth", 0.5, 0.5, 1},
		{"best bluefin", best, "bluefin_tuna", 0.3, 0.3, 1},
		{"best oarfish", best, "king_oarfish", 0.3, 0.3, 1},
		{"best sunfish", best, "ocean_sunfish", 0.3, 0.5, 1},
		{"mid blue shark", mid, "blue_shark", 0.3, 0.3, 1},
		{"starter garfish", starter, "garfish", 0.5, 0.9, 1},
		{"best marlin", best, "crowned_marlin", 0.3, 0.2, 1},
	}
	for _, c := range cases {
		r, outcomes := landRate(codex, c.tk, c.species, c.weightT, 60)
		t.Logf("%-20s land rate %.0f%%  outcomes %v", c.name, r*100, outcomes)
		if outcomes[fishing.FightOngoing] > 0 {
			t.Errorf("%s: %d fights stalemated for over 30 minutes", c.name, outcomes[fishing.FightOngoing])
		}
		if r < c.min || r > c.max {
			t.Errorf("%s: land rate %.2f outside [%.2f, %.2f]", c.name, r, c.min, c.max)
		}
	}
}

func TestPassivePlayerLosesStrongFish(t *testing.T) {
	codex, cat := load(t)
	s, _ := codex.Get("black_bream")
	tk := tackle(cat, "willow_rod", "tin_reel", "mono_6", "j_hook")
	lost := 0
	for i := 0; i < 40; i++ {
		f := fishing.NewFight(s, s.Weight[1], 25, tk, 0, rand.New(rand.NewPCG(uint64(i), 3)))
		for steps := 0; f.Outcome == fishing.FightOngoing && steps < 20000; steps++ {
			f.SetReel(fishing.MaxReel) // reel flat out, ignoring the fish
			f.Step(0.1)
		}
		if f.Outcome != fishing.FightLanded {
			lost++
		}
	}
	if lost < 20 {
		t.Errorf("reeling flat out lost only %d/40 big bream; fights should require reading the fish", lost)
	}
}

func TestSpawnRespectsHabitatAndDepth(t *testing.T) {
	codex, cat := load(t)
	worm, _ := cat.Bait("earthworm")
	cands := codex.SpawnWeights(fishing.Conditions{Habitat: "pier", Depth: 3, Weather: "clear", TimeOfDay: "day", Bait: worm, Level: 1})
	if len(cands) == 0 {
		t.Fatal("expected pier species at 3m")
	}
	for _, c := range cands {
		if c.Species.ID == "pelican_halibut" || c.Species.ID == "crowned_marlin" {
			t.Errorf("%s should not spawn at the pier", c.Species.ID)
		}
	}
	none := codex.SpawnWeights(fishing.Conditions{Habitat: "pier", Depth: 200, Weather: "clear", TimeOfDay: "day", Bait: worm})
	if len(none) != 0 {
		t.Errorf("expected nothing at 200m, got %d", len(none))
	}
}

func TestPreferencesShiftOdds(t *testing.T) {
	codex, cat := load(t)
	minnow, _ := cat.Bait("live_minnow")
	weightOf := func(time string) float64 {
		for _, c := range codex.SpawnWeights(fishing.Conditions{Habitat: "channel", Depth: 10, Weather: "clear", TimeOfDay: time, Bait: minnow, Level: 1}) {
			if c.Species.ID == "striped_bass" {
				return c.Weight
			}
		}
		return 0
	}
	if dawn, noon := weightOf("dawn"), weightOf("day"); dawn <= noon*5 {
		t.Errorf("striped bass should be far likelier at dawn (dawn %.2f, day %.2f)", dawn, noon)
	}
}

func TestBiteTiming(t *testing.T) {
	codex, _ := load(t)
	s, _ := codex.Get("bay_perch")
	rng := rand.New(rand.NewPCG(1, 1))

	early := fishing.NewBite(s, 5, 1, rng)
	early.Step(1)
	if early.Strike() != fishing.BiteSpooked {
		t.Error("striking before the bite should spook the fish")
	}

	ok := fishing.NewBite(s, 5, 1, rng)
	for i := 0; i < 52; i++ {
		ok.Step(0.1)
	}
	if ok.Strike() != fishing.BiteHooked {
		t.Errorf("striking during the window should hook, state %v", ok.State)
	}

	late := fishing.NewBite(s, 5, 1, rng)
	for i := 0; i < 65; i++ {
		late.Step(0.1)
	}
	if late.State != fishing.BiteMissed {
		t.Errorf("waiting past the window should miss, state %v", late.State)
	}
}

func TestBestiaryRecords(t *testing.T) {
	b := fishing.Bestiary{}
	r := b.Record(fishing.Catch{SpeciesID: "bay_perch", Weight: 0.5, Length: 20, Day: 1, Spot: "old_pier"})
	if !r.NewSpecies || b.Count() != 1 {
		t.Fatal("first catch should be a new species")
	}
	r = b.Record(fishing.Catch{SpeciesID: "bay_perch", Weight: 0.7, Length: 19, Mutation: "albino"})
	if r.NewSpecies || !r.NewHeaviest || r.NewLongest || !r.NewVariant {
		t.Errorf("unexpected record flags %+v", r)
	}
	if e := b["bay_perch"]; e.Caught != 2 || e.Heaviest != 0.7 || e.Longest != 20 || e.FirstSpot != "old_pier" {
		t.Errorf("unexpected entry %+v", e)
	}
}
