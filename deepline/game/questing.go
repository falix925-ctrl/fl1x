package game

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"deepline/equipment"
	"deepline/quests"
	"deepline/world"
)

// ---------------------------------------------------------------- quests ---

func visitKey(regionID string) string { return "visit:" + regionID }

// questCtx adapts the game to the quests.Context interface.
type questCtx struct{ g *Game }

func (c questCtx) Day() int                     { return c.g.World.Day }
func (c questCtx) RegionID() string             { return c.g.World.RegionID }
func (c questCtx) Discovered(id string) bool    { return c.g.World.Discovered[id] }
func (c questCtx) Visited(regionID string) bool { return c.g.World.Discovered[visitKey(regionID)] }
func (c questCtx) BestiaryCount() int           { return c.g.Player.Bestiary.Count() }
func (c questCtx) Defeated(id string) bool      { return c.g.Player.Defeated(id) }

// QuestContext exposes quest progress queries to the interface.
func (g *Game) QuestContext() quests.Context { return questCtx{g} }

// questTick starts automatic quests and completes any whose objectives are
// met, paying their rewards.
func (g *Game) questTick() {
	book := g.Content.Quests
	for _, q := range g.Quests.AutoStart(book, g.World.Day) {
		g.Logf("New quest: %s — %s", q.Title, q.Description)
	}
	for range 3 { // completing a quest can unlock and satisfy another
		done := g.Quests.Update(book, questCtx{g})
		if len(done) == 0 {
			return
		}
		for _, q := range done {
			g.grant(q)
		}
		for _, q := range g.Quests.AutoStart(book, g.World.Day) {
			g.Logf("New quest: %s — %s", q.Title, q.Description)
		}
	}
}

func (g *Game) grant(q *quests.Quest) {
	r := q.Reward
	g.Player.Money += r.Money
	levels := g.Player.AddXP(r.XP)
	parts := []string{fmt.Sprintf("+%d cr", r.Money), fmt.Sprintf("+%d XP", r.XP)}
	for _, it := range r.Items {
		slot := equipment.Slot(it.Slot)
		if slot == equipment.SlotBait {
			g.Player.Bait[it.ID] += it.Count
		} else {
			g.Player.Owned[it.ID] = true
		}
		parts = append(parts, fmt.Sprintf("%d × %s", it.Count, g.itemName(slot, it.ID)))
	}
	for region, rep := range r.Rep {
		g.Quests.Rep[region] += rep
		parts = append(parts, fmt.Sprintf("+%d reputation in %s", rep, g.regionName(region)))
	}
	g.Logf("Quest complete: %s! (%s)", q.Title, strings.Join(parts, ", "))
	g.logLevels(levels)
}

// AcceptQuest takes a quest from the local notice board.
func (g *Game) AcceptQuest(id string) error {
	q, ok := g.Content.Quests.Get(id)
	if !ok {
		return errors.New("unknown quest")
	}
	if !slices.ContainsFunc(g.Quests.Offered(g.Content.Quests, g.World.RegionID), func(o *quests.Quest) bool { return o.ID == id }) {
		return errors.New("that quest isn't offered here")
	}
	g.Quests.Start(q, g.World.Day)
	g.Logf("Accepted quest: %s.", q.Title)
	g.questTick()
	return nil
}

// Search scours the seabed at the current position for treasure.
func (g *Game) Search() (bool, error) {
	if r, here := g.Here(); here && len(r.Services) > 0 {
		return false, errors.New("too many boats and anchors in the harbour to search — find a quieter patch of sea")
	}
	g.advance(20)
	q, found := g.Quests.OnSearch(g.Content.Quests, g.World.Pos.X, g.World.Pos.Y)
	if !found {
		g.Logf("You drag a grapnel along the bottom for twenty minutes. Nothing but sand and weed.")
		return false, nil
	}
	g.Logf("Your grapnel snags something heavy… it's the cache from \"%s\"!", q.Title)
	g.questTick()
	return true, nil
}

// ------------------------------------------------------------- contracts ---

// contractPool lists species a port might ask for: anything up to rare that
// lives somewhere the player has charted.
func (g *Game) contractPool() []string {
	habitats := map[string]bool{}
	for _, r := range g.Content.Atlas.Regions {
		if g.World.Discovered[r.ID] {
			for _, sp := range r.Spots {
				habitats[sp.Habitat] = true
			}
		}
	}
	var pool []string
	for _, s := range g.Content.Codex.Species {
		if g.Content.Codex.RarityRank(s.Rarity) > 2 {
			continue
		}
		for _, h := range s.Habitats {
			if habitats[h] {
				pool = append(pool, s.ID)
				break
			}
		}
	}
	return pool
}

// ContractOffers returns today's board at the current port (needs a market).
func (g *Game) ContractOffers() []quests.Contract {
	r, ok := g.Here()
	if !ok || !r.Has(world.ServiceMarket) {
		return nil
	}
	local := map[string]bool{}
	for _, s := range g.Content.Codex.Species {
		for _, sp := range r.Spots {
			if slices.Contains(s.Habitats, sp.Habitat) {
				local[s.ID] = true
			}
		}
	}
	offers := quests.GenerateBoard(g.Content.Codex, quests.BoardInput{
		Region: r.ID, Day: g.World.Day, Pool: g.contractPool(), Local: local, Rep: g.Quests.Rep[r.ID],
	})
	return g.Quests.Board(offers)
}

// AcceptContract takes a contract from the board.
func (g *Game) AcceptContract(c quests.Contract) error {
	if err := g.Quests.Accept(c); err != nil {
		return err
	}
	g.Logf("Contract accepted: deliver %d × %s to %s by day %d for %d cr.", c.Count, g.speciesName(c.Species), g.regionName(c.Region), c.Deadline, c.Reward)
	return nil
}

// DeliverContract hands over matching fish from the hold for contract i. It
// returns how many were delivered and whether the contract is now complete.
func (g *Game) DeliverContract(i int) (int, bool, error) {
	if i < 0 || i >= len(g.Quests.Contracts) {
		return 0, false, errors.New("no such contract")
	}
	c := &g.Quests.Contracts[i]
	if g.World.RegionID != c.Region {
		return 0, false, fmt.Errorf("deliver this at %s", g.regionName(c.Region))
	}
	delivered := 0
	for j := 0; j < len(g.Player.Hold) && c.Remaining() > 0; {
		if c.Accepts(g.Player.Hold[j]) {
			g.Player.RemoveCatch(j)
			c.Delivered++
			delivered++
			continue
		}
		j++
	}
	if delivered == 0 {
		return 0, false, errors.New("you have no qualifying fish in the hold")
	}
	if c.Remaining() > 0 {
		g.Logf("Delivered %d × %s (%d still owed).", delivered, g.speciesName(c.Species), c.Remaining())
		return delivered, false, nil
	}
	done := g.Quests.Complete(i)
	g.Player.Money += done.Reward
	g.Player.Stats.Earned += done.Reward
	levels := g.Player.AddXP(10 * done.Count)
	g.Logf("Contract fulfilled: %d cr, +%d reputation in %s.", done.Reward, done.Rep, g.regionName(done.Region))
	g.logLevels(levels)
	return delivered, true, nil
}

// AbandonContract gives up a contract at a reputation cost.
func (g *Game) AbandonContract(i int) error {
	c, ok := g.Quests.Abandon(i)
	if !ok {
		return errors.New("no such contract")
	}
	g.Logf("Abandoned contract for %s. %s won't forget it.", g.speciesName(c.Species), g.regionName(c.Region))
	return nil
}

// -------------------------------------------------------------- fittings ---

// FittingPrice returns the price of the next level of a fitting here.
func (g *Game) FittingPrice(f *equipment.Fitting) (int, bool) {
	lvl := g.Player.Fittings[f.ID]
	if lvl >= len(f.Levels) {
		return 0, false
	}
	return int(float64(f.Levels[lvl].Price)*(1-g.Discount()) + 0.5), true
}

// BuyFitting installs the next level of a fitting at a shipwright.
func (g *Game) BuyFitting(id string) (string, error) {
	if !g.HasService(world.ServiceShipwright) {
		return "", ErrNoService
	}
	f, ok := g.Content.Equipment.Fitting(id)
	if !ok {
		return "", errors.New("unknown fitting")
	}
	price, ok := g.FittingPrice(f)
	if !ok {
		return "", errors.New("already fully upgraded")
	}
	next := f.Levels[g.Player.Fittings[id]]
	switch {
	case g.Player.Level < next.MinLevel:
		return "", fmt.Errorf("requires angler level %d", next.MinLevel)
	case g.Player.Money < price:
		return "", fmt.Errorf("not enough money (need %d cr)", price)
	}
	g.Player.Money -= price
	g.Player.Fittings[id]++
	b := g.Boat()
	g.Player.HoldCapacity = b.Hold
	msg := fmt.Sprintf("The shipwright installs %s Mk %d (%s) for %d cr.", f.Name, g.Player.Fittings[id], f.Effect(g.Player.Fittings[id]), price)
	g.Logf("%s", msg)
	return msg, nil
}

// --------------------------------------------------------- sea fishing -----

// Spots lists where the player can fish right now: the region's spots, or
// the open-water spot of the tile the boat is on.
func (g *Game) Spots() []world.Spot {
	if r, ok := g.Here(); ok {
		return r.Spots
	}
	if sp := g.Content.Atlas.Chart.TerrainAt(g.World.Pos).Spot; sp != nil {
		return []world.Spot{*sp}
	}
	return nil
}

// seaEvents rolls random finds after sailing a tile.
func (g *Game) seaEvents() {
	for _, e := range g.Content.Atlas.Chart.SeaEvents {
		if g.rng.Float64() >= e.Chance {
			continue
		}
		switch e.ID {
		case "bottle":
			if q, ok := g.Quests.NextFromSource(g.Content.Quests, "bottle"); ok {
				g.Quests.Start(q, g.World.Day)
				g.Logf("%s New quest: %s — %s", e.Text, q.Title, q.Description)
			} else {
				g.Logf("%s Just a faded love letter, sadly.", e.Text)
			}
		default:
			amount := e.Money[0]
			if e.Money[1] > e.Money[0] {
				amount += g.rng.IntN(e.Money[1] - e.Money[0])
			}
			g.Player.Money += amount
			g.Logf("%s (+%d cr)", e.Text, amount)
		}
		return // at most one event per tile
	}
}

// ---------------------------------------------------------------- names ----

func (g *Game) speciesName(id string) string {
	if s, ok := g.Content.Codex.Get(id); ok {
		return s.Name
	}
	return id
}

func (g *Game) regionName(id string) string {
	if r, ok := g.Content.Atlas.Region(id); ok {
		return r.Name
	}
	return id
}

func (g *Game) itemName(slot equipment.Slot, id string) string {
	for _, it := range g.Content.Equipment.Items(slot) {
		if it.ID == id {
			return it.Name
		}
	}
	return id
}
