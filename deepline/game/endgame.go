package game

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"deepline/combat"
	"deepline/equipment"
	"deepline/fishing"
	"deepline/world"
)

// Special items used by the hunt.
const (
	ItemChum    = "abyssal_chum"
	ItemHarpoon = "leviathan_harpoon"
	huntBolts   = 12
)

// validateEndgame cross-checks leviathan and crafting data.
func (c *Content) validateEndgame() error {
	for _, l := range c.Leviathans.Leviathans {
		if _, ok := c.Atlas.Region(l.Region); !ok {
			return fmt.Errorf("leviathan %q lives in unknown region %q", l.ID, l.Region)
		}
		for id := range l.Rewards.Materials {
			if c.Workshop.Name(id) == id {
				return fmt.Errorf("leviathan %q drops unknown material %q", l.ID, id)
			}
		}
	}
	for _, r := range c.Workshop.Recipes {
		if r.Kind != "gear" {
			continue
		}
		found := false
		for _, it := range c.Equipment.Items(equipment.Slot(r.Slot)) {
			if it.ID == r.Result {
				found = true
				if !it.CraftOnly {
					return fmt.Errorf("recipe %q makes %q, which should be craftOnly", r.ID, r.Result)
				}
			}
		}
		if !found {
			return fmt.Errorf("recipe %q makes unknown %s %q", r.ID, r.Slot, r.Result)
		}
	}
	for _, d := range c.Workshop.Drops {
		if d.Species != "" {
			if _, ok := c.Codex.Get(d.Species); !ok {
				return fmt.Errorf("drop references unknown species %q", d.Species)
			}
		}
	}
	return nil
}

// ------------------------------------------------------------- materials ---

// rollDrops awards crafting materials for a landed fish.
func (g *Game) rollDrops(c fishing.Catch, s *fishing.Species) []string {
	var got []string
	for _, d := range g.Content.Workshop.Drops {
		if (d.Species != "" && d.Species != s.ID) || (d.Species == "" && d.Rarity != s.Rarity) {
			continue
		}
		if g.rng.Float64() < d.Chance {
			g.Player.Items[d.Material]++
			got = append(got, g.Content.Workshop.Name(d.Material))
		}
	}
	if len(got) > 0 {
		g.Logf("While cleaning the %s you recover: %s.", s.Name, strings.Join(got, ", "))
	}
	return got
}

// ---------------------------------------------------------------- crafting -

// CraftStatus explains whether a recipe can be crafted right now.
func (g *Game) CraftStatus(id string) (bool, string) {
	r, ok := g.Content.Workshop.Recipe(id)
	if !ok {
		return false, "unknown recipe"
	}
	if !g.HasService(world.ServiceWorkshop) {
		return false, "needs a workshop"
	}
	if r.Kind == "gear" && g.Player.Owned[r.Result] {
		return false, "already made"
	}
	if r.Kind == "item" && r.Result == ItemHarpoon && g.Player.Items[ItemHarpoon] > 0 {
		return false, "already made"
	}
	if r.Kind == "gear" {
		for _, it := range g.Content.Equipment.Items(equipment.Slot(r.Slot)) {
			if it.ID == r.Result && g.Player.Level < it.MinLevel {
				return false, fmt.Sprintf("needs angler level %d", it.MinLevel)
			}
		}
	}
	var missing []string
	for mat, n := range r.Inputs {
		if have := g.Player.Items[mat]; have < n {
			missing = append(missing, fmt.Sprintf("%d more %s", n-have, g.Content.Workshop.Name(mat)))
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return false, "needs " + strings.Join(missing, ", ")
	}
	if g.Player.Money < r.Price {
		return false, fmt.Sprintf("needs %d cr", r.Price)
	}
	return true, ""
}

// Craft makes a recipe at the workshop.
func (g *Game) Craft(id string) (string, error) {
	if ok, why := g.CraftStatus(id); !ok {
		return "", errors.New(why)
	}
	r, _ := g.Content.Workshop.Recipe(id)
	for mat, n := range r.Inputs {
		g.Player.Items[mat] -= n
	}
	g.Player.Money -= r.Price
	var name string
	if r.Kind == "gear" {
		slot := equipment.Slot(r.Slot)
		g.Player.Owned[r.Result] = true
		g.Player.Equipped[slot] = r.Result
		name = g.itemName(slot, r.Result)
	} else {
		g.Player.Items[r.Result] += r.Count
		name = g.Content.Workshop.Name(r.Result)
	}
	msg := fmt.Sprintf("The workshop crafts your %s.", name)
	g.Logf("%s", msg)
	return msg, nil
}

// ----------------------------------------------------------------- hunts ---

// Requirement is one line of a hunt's preparation checklist.
type Requirement struct {
	Text string
	Met  bool
}

// HuntsHere lists leviathans that live where the player is.
func (g *Game) HuntsHere() []*combat.Leviathan {
	return g.Content.Leviathans.InRegion(g.World.RegionID)
}

// HuntRequirements is the checklist for hunting a leviathan now.
func (g *Game) HuntRequirements(l *combat.Leviathan) []Requirement {
	var reqs []Requirement
	tod, weather := g.World.TimeOfDay(), g.World.Weather
	if len(l.Times) > 0 {
		reqs = append(reqs, Requirement{"Time: " + strings.Join(l.Times, " or ") + " (now " + tod + ")", slices.Contains(l.Times, tod)})
	}
	if len(l.Weather) > 0 {
		reqs = append(reqs, Requirement{"Weather: " + strings.Join(l.Weather, " or ") + " (now " + g.Weather().Name + ")", slices.Contains(l.Weather, weather)})
	}
	for _, d := range l.Requires.Defeated {
		name := d
		if other, ok := g.Content.Leviathans.Get(d); ok {
			name = other.FullName()
		}
		reqs = append(reqs, Requirement{"Defeat " + name + " first", g.Player.Defeated(d)})
	}
	line := g.Tackle().Line
	reqs = append(reqs,
		Requirement{fmt.Sprintf("Line rated %.0f kg or more (yours: %.0f kg)", l.Requires.LineStrength, line.Strength), line.Strength >= l.Requires.LineStrength},
		Requirement{"A Leviathan Harpoon (crafted at a workshop)", g.Player.Items[ItemHarpoon] > 0},
		Requirement{fmt.Sprintf("Abyssal Chum (you have %d)", g.Player.Items[ItemChum]), g.Player.Items[ItemChum] > 0},
		Requirement{fmt.Sprintf("Hull at least half intact (%.0f%%)", g.Player.Hull/g.Boat().Hull*100), g.Player.Hull >= g.Boat().Hull/2},
	)
	return reqs
}

// Hunt is a leviathan encounter in progress.
type Hunt struct {
	Def    *combat.Leviathan
	Enc    *combat.Encounter
	Done   bool
	Won    bool
	Report string
}

// StartHunt spends a bucket of chum and begins the encounter.
func (g *Game) StartHunt(id string) (*Hunt, error) {
	l, ok := g.Content.Leviathans.Get(id)
	if !ok || l.Region != g.World.RegionID {
		return nil, errors.New("that leviathan doesn't live here")
	}
	for _, r := range g.HuntRequirements(l) {
		if !r.Met {
			return nil, errors.New("not ready: " + r.Text)
		}
	}
	g.Player.Items[ItemChum]--
	t := g.Tackle()
	gear := combat.Gear{
		LineStrength: t.Line.Strength, LineLength: t.Line.Length,
		ReelPower: t.Reel.Power, ReelSpeed: t.Reel.Speed, Drag: t.Reel.Drag, DragQuality: t.Reel.DragQuality,
		RodPower: t.Rod.Power, RodControl: t.Rod.Control, Bolts: huntBolts, Hull: g.Player.Hull,
	}
	g.Player.Hunt(id).Attempts++
	g.Logf("You pour abyssal chum over the side. The water darkens…")
	return &Hunt{Def: l, Enc: combat.New(l, gear, g.rng)}, nil
}

// TickHunt advances a hunt and resolves it when it ends.
func (g *Game) TickHunt(h *Hunt, dt float64) {
	if h.Done {
		return
	}
	wasTracking := h.Enc.Phase == combat.PhaseTrack
	h.Enc.Step(dt)
	if wasTracking && h.Enc.Phase == combat.PhaseStruggle {
		g.Player.Hunt(h.Def.ID).Sightings++
	}
	if h.Enc.Over() {
		g.resolveHunt(h)
	}
}

// AbandonHunt gives up the hunt.
func (g *Game) AbandonHunt(h *Hunt) {
	if !h.Done {
		h.Enc.GiveUp()
		g.resolveHunt(h)
	}
}

func (g *Game) resolveHunt(h *Hunt) {
	h.Done = true
	e := h.Enc
	g.Player.Hull = math.Max(0, g.Player.Hull-e.HullDamage)
	g.advance(10 + int(e.Elapsed))
	rec := g.Player.Hunt(h.Def.ID)
	if e.Phase == combat.PhaseVictory {
		h.Won = true
		first := rec.Defeats == 0
		rec.Defeats++
		if first {
			rec.FirstDay = g.World.Day
		}
		rec.BestHull = max(rec.BestHull, int(g.Player.Hull/g.Boat().Hull*100))
		r := h.Def.Rewards
		money, xp := r.Money, r.XP
		if !first {
			money, xp = money/3, xp/3 // the museum only pays full bounty once
		}
		g.Player.Money += money
		g.Player.Stats.Earned += money
		levels := g.Player.AddXP(xp)
		var mats []string
		for id, n := range r.Materials {
			g.Player.Items[id] += n
			mats = append(mats, fmt.Sprintf("%d × %s", n, g.Content.Workshop.Name(id)))
		}
		slices.Sort(mats)
		h.Report = fmt.Sprintf("%s is defeated! Bounty %d cr, +%d XP, %s.", h.Def.FullName(), money, xp, strings.Join(mats, ", "))
		g.Logf("%s", h.Report)
		g.logLevels(levels)
	} else {
		h.Report = e.Reason
		g.Logf("The hunt for %s failed: %s", h.Def.Name, e.Reason)
	}
	if g.Player.Hull <= 0 {
		g.Logf("Your expedition ship is crippled. You radio for a salvage tug.")
		_, _ = g.Tow()
	}
	g.questTick()
}
