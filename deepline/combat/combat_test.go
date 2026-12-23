package combat_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"deepline/combat"
	"deepline/data"
)

// Gear sets: what the player can have when they first may attempt each hunt.
var (
	// Pressure line, deepwater rod, big game reel, plated expedition ship.
	requiredGear = combat.Gear{LineStrength: 60, LineLength: 650, ReelPower: 1.6, ReelSpeed: 1.1, Drag: 0.88, DragQuality: 0.9,
		RodPower: 1.8, RodControl: 1.5, Bolts: 12, Hull: 450}
	// Leviathan line, wyrmscale rod, storm reel.
	craftedGear = combat.Gear{LineStrength: 85, LineLength: 900, ReelPower: 2.1, ReelSpeed: 1.4, Drag: 0.9, DragQuality: 0.95,
		RodPower: 2.2, RodControl: 1.85, Bolts: 12, Hull: 540}
	platedGear = withHull(requiredGear, 810)
	weakGear   = combat.Gear{LineStrength: 45, LineLength: 300, ReelPower: 1.6, ReelSpeed: 1.1, Drag: 0.88, DragQuality: 0.9,
		RodPower: 1.8, RodControl: 1.5, Bolts: 12, Hull: 280}
)

func roster(t *testing.T) *combat.Roster {
	t.Helper()
	r, err := combat.LoadRoster(data.Leviathans)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

type result struct {
	wins    int
	reasons map[string]int
	secs    float64
}

func runHunts(def *combat.Leviathan, gear combat.Gear, skill string, n int) result {
	res := result{reasons: map[string]int{}}
	for i := 0; i < n; i++ {
		rng := rand.New(rand.NewPCG(uint64(i), 99))
		e := combat.New(def, gear, rng)
		combat.NewPilot(skill, rand.New(rand.NewPCG(uint64(i), 5))).Play(e, 900)
		res.secs += e.Elapsed
		if e.Phase == combat.PhaseVictory {
			res.wins++
		} else {
			res.reasons[e.Reason[:min(28, len(e.Reason))]]++
		}
	}
	res.secs /= float64(n)
	return res
}

func TestLeviathanBalance(t *testing.T) {
	r := roster(t)
	cases := []struct {
		id       string
		gear     combat.Gear
		skill    string
		min, max float64
	}{
		{"trench_wyrm", requiredGear, "casual", 0.05, 0.5},
		{"trench_wyrm", platedGear, "casual", 0.2, 0.7},    // hull plating Mk3 forgives missed braces
		{"trench_wyrm", requiredGear, "normal", 0.5, 0.92}, // the first leviathan: tough but fair
		{"trench_wyrm", requiredGear, "expert", 0.7, 1},
		{"trench_wyrm", weakGear, "expert", 0, 0.6}, // the game won't even let you try with this line
		{"stormcaller", platedGear, "casual", 0.15, 0.7},
		{"stormcaller", requiredGear, "normal", 0.35, 0.85},
		{"stormcaller", requiredGear, "expert", 0.65, 1},
		{"pale_matriarch", requiredGear, "expert", 0, 0.3},
		{"pale_matriarch", craftedGear, "normal", 0.3, 0.8},
		{"pale_matriarch", craftedGear, "expert", 0.6, 1},
	}
	for _, c := range cases {
		def, _ := r.Get(c.id)
		res := runHunts(def, c.gear, c.skill, 80)
		rate := float64(res.wins) / 80
		t.Logf("%-15s %-8s line %3.0f: win %3.0f%%  avg %3.0fs  losses %v", c.id, c.skill, c.gear.LineStrength, rate*100, res.secs, res.reasons)
		if rate < c.min || rate > c.max {
			t.Errorf("%s/%s/%v: win rate %.2f outside [%.2f, %.2f]", c.id, c.skill, c.gear.LineStrength, rate, c.min, c.max)
		}
	}
}

func TestEncounterPhases(t *testing.T) {
	r := roster(t)
	def, _ := r.Get("trench_wyrm")
	var e *combat.Encounter
	var seen map[combat.Phase]bool
	for seed := uint64(1); seed < 20; seed++ {
		e = combat.New(def, craftedGear, rand.New(rand.NewPCG(seed, 1)))
		seen = map[combat.Phase]bool{}
		p := combat.NewPilot("expert", rand.New(rand.NewPCG(seed, 2)))
		for i := 0; i < 9000 && !e.Over(); i++ {
			seen[e.Phase] = true
			p.Act(e, 0.1)
			e.Step(0.1)
		}
		seen[e.Phase] = true
		if e.Phase == combat.PhaseVictory {
			break
		}
	}
	for _, ph := range []combat.Phase{combat.PhaseTrack, combat.PhaseStruggle, combat.PhaseHarpoon, combat.PhaseVictory} {
		if !seen[ph] {
			t.Errorf("expected to pass through phase %d (reason %q)", ph, e.Reason)
		}
	}
	if e.Cycle != def.Cycles {
		t.Errorf("victory should need %d cycles, got %d", def.Cycles, e.Cycle)
	}
}

func TestBraceTiming(t *testing.T) {
	r := roster(t)
	def, _ := r.Get("stormcaller")
	for _, tc := range []struct {
		name string
		at   float64 // RamIn when bracing (0 = never)
		dmg  bool
	}{
		{"in window", combat.BraceWindow / 2, false},
		{"too early", def.Struggle.Telegraph - 0.1, true},
		{"never", 0, true},
	} {
		e := combat.New(def, craftedGear, rand.New(rand.NewPCG(3, 3)))
		for i := 0; i < 2000 && e.Phase == combat.PhaseTrack; i++ {
			e.SetLure(e.Depth)
			e.Step(0.1)
		}
		// Force a ram.
		for i := 0; i < 2000 && e.RamIn <= 0 && !e.Over(); i++ {
			e.SetReel(1)
			e.Step(0.1)
		}
		if e.RamIn <= 0 {
			t.Fatalf("%s: no ram happened (phase %d, reason %q)", tc.name, e.Phase, e.Reason)
		}
		before := e.HullDamage
		for e.RamIn > 0 && !e.Over() {
			if tc.at > 0 && e.RamIn <= tc.at {
				e.Brace()
			}
			e.Step(0.05)
		}
		hurt := e.HullDamage-before > def.Struggle.RamDamage*0.5
		if hurt != tc.dmg {
			t.Errorf("%s: heavy damage=%v, want %v (%.0f)", tc.name, hurt, tc.dmg, e.HullDamage-before)
		}
	}
}

func TestRosterValidation(t *testing.T) {
	bad := []string{
		`{"leviathans":[{"id":"x","track":{"duration":10,"depthMin":5,"depthMax":1,"tolerance":5}}]}`,
		`{"leviathans":[{"id":"x","track":{"duration":10,"depthMin":1,"depthMax":5,"tolerance":5},"struggle":{"stamina":1,"force":1,"telegraph":1,"attacks":{"bite":1}},"harpoon":{"hits":1,"weakWidth":0.1,"speed":1,"surface":1},"cycles":1}]}`,
	}
	for i, raw := range bad {
		if _, err := combat.LoadRoster([]byte(raw)); err == nil {
			t.Errorf("case %d should fail validation", i)
		}
	}
	_ = fmt.Sprint()
}

func withHull(g combat.Gear, hull float64) combat.Gear { g.Hull = hull; return g }

// A hit with the last bolt that doesn't finish the leviathan must end the
// hunt, just like a miss does: there is no way left to win it.
func TestLastBoltHitEndsHunt(t *testing.T) {
	def, ok := roster(t).Get("trench_wyrm")
	if !ok {
		t.Fatal("no trench wyrm")
	}
	for _, hits := range []int{0, def.Harpoon.Hits - 1} { // mid-wound, and wounding but not killing
		e := combat.New(def, combat.Gear{Bolts: 1, Hull: 100}, rand.New(rand.NewPCG(1, 2)))
		e.Phase, e.Hits = combat.PhaseHarpoon, hits
		e.WeakStart, e.Reticle = 0, 0
		if !e.Fire() {
			t.Fatal("shot should hit")
		}
		if e.Phase != combat.PhaseEscaped {
			t.Errorf("starting from %d hits: out of bolts but the hunt goes on (phase %v)", hits, e.Phase)
		}
	}
}
