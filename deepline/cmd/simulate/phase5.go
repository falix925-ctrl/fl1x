package main

import (
	"math/rand/v2"

	"deepline/combat"
	"deepline/equipment"
	"deepline/game"
	"deepline/world"
)

// craftOrder is the bot's crafting priority.
var craftOrder = []string{"pressure_line", "leviathan_harpoon", "wyrmscale_rod", "storm_reel", "leviathan_line"}

// craftStuff makes endgame gear and keeps a couple of buckets of chum.
func (b *bot) craftStuff() {
	g := b.g
	if !g.HasService(world.ServiceWorkshop) {
		return
	}
	for _, id := range craftOrder {
		if ok, _ := g.CraftStatus(id); ok {
			if _, err := g.Craft(id); err == nil {
				b.note("crafted %s", id)
				b.milestone("crafted " + id)
			}
		}
	}
	for g.Player.Items[game.ItemChum] < 2 {
		if ok, _ := g.CraftStatus("abyssal_chum"); !ok {
			break
		}
		if _, err := g.Craft("abyssal_chum"); err != nil {
			break
		}
	}
}

// needWorkshop reports whether a trip to the workshop would let the bot
// craft something it wants (materials, money and level all in hand).
func (b *bot) needWorkshop() bool {
	g := b.g
	if g.HasService(world.ServiceWorkshop) {
		return false
	}
	ws := b.c.Workshop
	want := append([]string{}, craftOrder...)
	if g.Player.Items[game.ItemChum] < 1 && g.Player.Items[game.ItemHarpoon] > 0 {
		want = append(want, "abyssal_chum")
	}
	for _, id := range want {
		r, ok := ws.Recipe(id)
		if !ok || g.Player.Money < r.Price+b.reserve() {
			continue
		}
		if r.Kind == "gear" && g.Player.Owned[r.Result] {
			continue
		}
		if r.Result == game.ItemHarpoon && g.Player.Items[game.ItemHarpoon] > 0 {
			continue
		}
		enough := true
		for mat, n := range r.Inputs {
			enough = enough && g.Player.Items[mat] >= n
		}
		if enough && g.Player.Level >= b.recipeLevel(r.Slot, r.Result) {
			return true
		}
	}
	return false
}

func (b *bot) recipeLevel(slot, id string) int {
	if slot == "" {
		return 0
	}
	for _, it := range b.c.Equipment.Items(equipmentSlot(slot)) {
		if it.ID == id {
			return it.MinLevel
		}
	}
	return 0
}

// huntTarget is the next undefeated leviathan the bot is equipped for,
// ignoring time and weather (it will wait at the spot for those).
func (b *bot) huntTarget() *combat.Leviathan {
	g := b.g
	for i := range b.c.Leviathans.Leviathans {
		l := &b.c.Leviathans.Leviathans[i]
		if g.Player.Defeated(l.ID) {
			continue
		}
		ready := g.Player.Items[game.ItemHarpoon] > 0 && g.Player.Items[game.ItemChum] > 0 &&
			g.Tackle().Line.Strength >= l.Requires.LineStrength
		for _, d := range l.Requires.Defeated {
			ready = ready && g.Player.Defeated(d)
		}
		if r, ok := b.c.Atlas.Region(l.Region); ready && ok && b.reachable(r) {
			return l
		}
	}
	return nil
}

// wantPearls: the bot needs chum and can reach the hadal fish that carry pearls.
func (b *bot) wantPearls() bool {
	g := b.g
	return g.Player.Items["abyssal_pearl"] == 0 && g.Player.Items[game.ItemChum] < 2 &&
		g.Player.Owned["pressure_line"] && !g.Player.Defeated("pale_matriarch")
}

// tryHunt starts and plays a hunt if every requirement is met right here.
func (b *bot) tryHunt() bool {
	g := b.g
	for _, l := range g.HuntsHere() {
		if g.Player.Defeated(l.ID) {
			continue
		}
		ok := true
		for _, r := range g.HuntRequirements(l) {
			ok = ok && r.Met
		}
		if !ok {
			continue
		}
		h, err := g.StartHunt(l.ID)
		if err != nil {
			continue
		}
		pilot := combat.NewPilot(b.skillName, rand.New(rand.NewPCG(uint64(g.World.Abs()), 17)))
		for i := 0; i < 20000 && !h.Done; i++ {
			pilot.Act(h.Enc, 0.1)
			g.TickHunt(h, 0.1)
		}
		b.playSecs += h.Enc.Elapsed + 30
		b.hunts++
		if h.Won {
			b.note("DEFEATED %s (hunt #%d, hull left %.0f)", l.FullName(), g.Player.Leviathans[l.ID].Attempts, g.Player.Hull)
			b.milestone("defeated " + l.ID)
		} else {
			b.note("hunt for %s failed: %s", l.Name, h.Enc.Reason)
		}
		return true
	}
	return false
}

func (b *bot) milestone(name string) {
	if _, ok := b.milestones[name]; !ok {
		b.milestones[name] = b.g.World.Day
		b.milestoneOrder = append(b.milestoneOrder, name)
	}
}

func equipmentSlot(s string) equipment.Slot { return equipment.Slot(s) }
