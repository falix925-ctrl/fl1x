package main

import (
	"errors"
	"slices"

	"deepline/fishing"
	"deepline/game"
	"deepline/quests"
	"deepline/world"
)

// portChores handles the notice board at a market: accept local quests,
// deliver contracts, then take new contracts for fish caught here.
func (b *bot) portChores() {
	g := b.g
	r, ok := g.Here()
	if !ok || !r.Has(world.ServiceMarket) {
		return
	}
	for _, q := range g.Quests.Offered(g.Content.Quests, r.ID) {
		if g.AcceptQuest(q.ID) == nil {
			b.note("accepted quest %q", q.Title)
		}
	}
	for i := 0; i < len(g.Quests.Contracts); i++ {
		c := g.Quests.Contracts[i]
		if c.Region != r.ID {
			continue
		}
		if _, done, err := g.DeliverContract(i); err == nil && done {
			b.contractIncome += c.Reward
			b.contractsDone++
			i--
		}
	}
	if pick := b.pickRegion(); pick == nil || pick.ID != r.ID {
		return // not staying here, so don't take orders we can't fill
	}
	local := b.localSpecies(r)
	for _, c := range g.ContractOffers() {
		if len(g.Quests.Contracts) >= quests.MaxContracts {
			break
		}
		// A sensible player only takes orders for fish they know they can
		// catch right here, with enough days to do it.
		if local[c.Species] && g.Player.Bestiary.Discovered(c.Species) && c.Deadline-g.World.Day >= 3 {
			if g.AcceptContract(c) == nil {
				b.contractsTaken++
			}
		}
	}
}

func (b *bot) localSpecies(r *world.Region) map[string]bool {
	out := map[string]bool{}
	for _, s := range b.c.Codex.Species {
		for _, sp := range r.Spots {
			if _, locked := b.g.SpotLocked(&sp); !locked && slices.Contains(s.Habitats, sp.Habitat) {
				out[s.ID] = true
			}
		}
	}
	return out
}

// reserved reports whether a fish is needed for a held contract.
func (b *bot) reserved(f fishing.Catch, used map[int]int) bool {
	for i, c := range b.g.Quests.Contracts {
		if c.Accepts(f) && used[i] < c.Remaining() {
			used[i]++
			return true
		}
	}
	return false
}

// sellUnreserved sells every fish not earmarked for a contract.
func (b *bot) sellUnreserved() bool {
	g := b.g
	if !g.HasService(world.ServiceMarket) || len(g.Player.Hold) == 0 {
		return false
	}
	used := map[int]int{}
	sold := false
	for i := 0; i < len(g.Player.Hold); {
		if b.reserved(g.Player.Hold[i], used) {
			i++
			continue
		}
		if _, err := g.Sell(i); err != nil {
			break
		}
		sold = true
	}
	return sold
}

// treasureHunt sails to an active treasure objective and searches for it.
func (b *bot) treasureHunt() {
	g := b.g
	for _, q := range g.Quests.Active(g.Content.Quests) {
		for _, o := range q.Objectives {
			if o.Type != quests.ObjTreasure {
				continue
			}
			target := world.Point{X: o.Pos[0], Y: o.Pos[1]}
			path, ok := b.c.Atlas.Chart.Path(g.World.Pos, target, g.Boat().Tier)
			if !ok || float64(len(path))*2.2*b.c.Atlas.Chart.TileNm*g.Boat().FuelBurn > g.Player.Fuel {
				continue
			}
			for _, p := range path {
				if err := g.Sail(p.X-g.World.Pos.X, p.Y-g.World.Pos.Y); err != nil {
					if errors.Is(err, game.ErrOutOfFuel) {
						g.Tow()
						b.tows++
					}
					return
				}
			}
			if found, _ := g.Search(); found {
				b.treasures++
				b.note("found the treasure for %q", q.Title)
			}
			return
		}
	}
}

// buyFittings spends surplus money on ship upgrades, cheapest first, once
// the gear wishlist is done or while rich.
func (b *bot) buyFittings() {
	g := b.g
	if !g.HasService(world.ServiceShipwright) {
		return
	}
	for {
		bestID, bestPrice := "", 0
		for i := range b.c.Equipment.Fittings {
			f := &b.c.Equipment.Fittings[i]
			price, ok := g.FittingPrice(f)
			if !ok || g.Player.Level < f.Levels[g.Player.Fittings[f.ID]].MinLevel {
				continue
			}
			if bestID == "" || price < bestPrice {
				bestID, bestPrice = f.ID, price
			}
		}
		if bestID == "" || g.Player.Money-bestPrice < b.reserve()+b.nextWishPrice() {
			return
		}
		if _, err := g.BuyFitting(bestID); err != nil {
			return
		}
		b.fittingSpend += bestPrice
		b.note("fitted %s Mk %d (%d cr)", bestID, g.Player.Fittings[bestID], bestPrice)
	}
}

// nextWishPrice is what the bot is saving for on its gear wishlist.
func (b *bot) nextWishPrice() int {
	g := b.g
	for _, w := range wishlist {
		if w.slot == "" {
			if b.boatTier(w.id) > g.Boat().Tier {
				boat, _ := b.c.Equipment.Boat(w.id)
				return boat.Price - g.TradeIn()
			}
			continue
		}
		if !g.Player.Owned[w.id] {
			return itemPrice(b.c, w.slot, w.id)
		}
	}
	return 0
}
