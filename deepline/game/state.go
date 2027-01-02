// Package game ties content, player, world and economy together and exposes
// the actions the interface can perform. It has no terminal dependencies.
package game

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"

	"deepline/combat"
	"deepline/data"
	"deepline/economy"
	"deepline/equipment"
	"deepline/fishing"
	"deepline/player"
	"deepline/quests"
	"deepline/world"
)

// Content is all static, data-driven game content.
type Content struct {
	Codex      *fishing.Codex
	Atlas      *world.Atlas
	Equipment  *equipment.Catalog
	Quests     *quests.Book
	Leviathans *combat.Roster
	Workshop   *economy.Workshop
}

// LoadContent parses the embedded data files.
func LoadContent() (*Content, error) {
	codex, err := fishing.LoadCodex(data.Species)
	if err != nil {
		return nil, err
	}
	atlas, err := world.LoadAtlas(data.Locations, data.World)
	if err != nil {
		return nil, err
	}
	cat, err := equipment.Load(data.Equipment)
	if err != nil {
		return nil, err
	}
	book, err := quests.LoadBook(data.Quests)
	if err != nil {
		return nil, err
	}
	roster, err := combat.LoadRoster(data.Leviathans)
	if err != nil {
		return nil, err
	}
	shop, err := economy.LoadWorkshop(data.Crafting)
	if err != nil {
		return nil, err
	}
	c := &Content{Codex: codex, Atlas: atlas, Equipment: cat, Quests: book, Leviathans: roster, Workshop: shop}
	if err := c.validate(); err != nil {
		return nil, err
	}
	return c, nil
}

// validate cross-checks references between data files.
func (c *Content) validate() error {
	for slot, id := range player.StarterGear {
		found := false
		for _, it := range c.Equipment.Items(slot) {
			found = found || it.ID == id
		}
		if !found {
			return fmt.Errorf("starter %s %q missing from equipment data", slot, id)
		}
	}
	if _, ok := c.Equipment.Boat(player.StarterBoat); !ok {
		return fmt.Errorf("starter boat %q missing from equipment data", player.StarterBoat)
	}
	for _, r := range c.Atlas.Regions {
		for _, sp := range r.Spots {
			found := false
			for _, s := range c.Codex.Species {
				found = found || slices.Contains(s.Habitats, sp.Habitat)
			}
			if !found {
				return fmt.Errorf("spot %q: no species live in habitat %q", sp.ID, sp.Habitat)
			}
		}
		for id := range r.Demand {
			if _, ok := c.Codex.Get(id); !ok {
				return fmt.Errorf("region %q demand references unknown species %q", r.ID, id)
			}
		}
	}
	if err := c.validateEndgame(); err != nil {
		return err
	}
	return c.validateQuests()
}

func (c *Content) validateQuests() error {
	places := map[string]bool{}
	for _, r := range c.Atlas.Regions {
		places[r.ID] = true
	}
	landmarks := map[string]bool{}
	for _, l := range c.Atlas.Chart.Landmarks {
		landmarks[l.ID] = true
	}
	for _, q := range c.Quests.Quests {
		for _, region := range []string{q.Giver, q.TurnIn} {
			if region != "" && !places[region] {
				return fmt.Errorf("quest %q references unknown region %q", q.ID, region)
			}
		}
		for region := range q.Reward.Rep {
			if !places[region] {
				return fmt.Errorf("quest %q gives reputation with unknown region %q", q.ID, region)
			}
		}
		for _, it := range q.Reward.Items {
			found := false
			for _, x := range c.Equipment.Items(equipment.Slot(it.Slot)) {
				found = found || x.ID == it.ID
			}
			if !found || it.Count <= 0 {
				return fmt.Errorf("quest %q rewards unknown item %s/%s", q.ID, it.Slot, it.ID)
			}
		}
		for _, o := range q.Objectives {
			switch {
			case o.Species != "":
				if _, ok := c.Codex.Get(o.Species); !ok {
					return fmt.Errorf("quest %q targets unknown species %q", q.ID, o.Species)
				}
			case o.Type == quests.ObjVisit && !places[o.Target]:
				return fmt.Errorf("quest %q: unknown region %q", q.ID, o.Target)
			case o.Type == quests.ObjLeviathan:
				if _, ok := c.Leviathans.Get(o.Target); !ok {
					return fmt.Errorf("quest %q: unknown leviathan %q", q.ID, o.Target)
				}
			case o.Type == quests.ObjDiscover && !places[o.Target] && !landmarks[o.Target]:
				return fmt.Errorf("quest %q: unknown discovery %q", q.ID, o.Target)
			case o.Type == quests.ObjTreasure:
				p := world.Point{X: o.Pos[0], Y: o.Pos[1]}
				if !c.Atlas.Chart.InBounds(p) || c.Atlas.Chart.TerrainAt(p).MinTier > 10 {
					return fmt.Errorf("quest %q: treasure must be on navigable water", q.ID)
				}
				if r, ok := c.Atlas.RegionAt(p); ok && len(r.Services) > 0 {
					return fmt.Errorf("quest %q: treasure can't be searched for inside %s's harbour", q.ID, r.Name)
				}
			}
			if o.Region != "" && !places[o.Region] {
				return fmt.Errorf("quest %q: unknown region %q", q.ID, o.Region)
			}
		}
	}
	return nil
}

const logLimit = 40

// ErrNoService is returned when the current location lacks a port service.
var ErrNoService = errors.New("that service isn't available here")

// Game is the full mutable game state.
type Game struct {
	Content *Content
	Player  *player.Player
	World   world.State
	Market  *economy.Market
	Quests  *quests.Log
	Log     []string

	rng *rand.Rand
}

// New starts a new game for the named angler.
func New(c *Content, name string) *Game { return NewWithRNG(c, name, newRNG()) }

// NewWithRNG starts a new game with a given random source. Unlike calling
// SetRNG afterwards, this also covers the opening weather, so the same seed
// always gives the same game.
func NewWithRNG(c *Content, name string, rng *rand.Rand) *Game {
	g := &Game{Content: c, Player: player.New(name), Market: economy.NewMarket(), Quests: quests.NewLog(), rng: rng}
	home := &c.Atlas.Regions[0]
	g.World = world.NewState(c.Atlas, home, g.rng)
	g.World.Discovered[visitKey(home.ID)] = true
	g.Player.SetBoat(g.Boat())
	g.Logf("Welcome to %s, %s. The old pier is a good place to start.", home.Name, name)
	if home.Rumour != "" {
		g.Logf("%s", home.Rumour)
	}
	if s, ok := c.Codex.Get(economy.HotSpecies(c.Codex, 1)); ok {
		g.Logf("The fish market is paying extra for %s today.", s.Name)
	}
	g.questTick()
	return g
}

// Boat returns the player's boat with installed fittings applied.
func (g *Game) Boat() *equipment.Boat {
	base, ok := g.Content.Equipment.Boat(g.Player.Boat)
	if !ok {
		base = &g.Content.Equipment.Boats[0]
	}
	fitted := g.Content.Equipment.Fitted(base, g.Player.Fittings)
	return &fitted
}

// Discount is the reputation discount at the current port (0..1).
func (g *Game) Discount() float64 {
	if r, ok := g.Here(); ok {
		return quests.TierFor(g.Quests.Rep[r.ID]).Discount
	}
	return 0
}

// Here returns the region the player is currently in, if any.
func (g *Game) Here() (*world.Region, bool) {
	return g.Content.Atlas.Region(g.World.RegionID)
}

// HasService reports whether the current location offers a port service.
func (g *Game) HasService(service string) bool {
	r, ok := g.Here()
	return ok && r.Has(service)
}

// LocationName describes where the player is.
func (g *Game) LocationName() string {
	if r, ok := g.Here(); ok {
		return r.Name
	}
	return "Open water"
}

func newRNG() *rand.Rand {
	now := uint64(time.Now().UnixNano())
	return rand.New(rand.NewPCG(now, now^0x9E3779B97F4A7C15))
}

// SetRNG replaces the random source (used by tests for determinism).
func (g *Game) SetRNG(r *rand.Rand) { g.rng = r }

// Logf appends a message to the event log.
func (g *Game) Logf(format string, args ...any) {
	g.Log = append(g.Log, fmt.Sprintf(format, args...))
	if len(g.Log) > logLimit {
		g.Log = g.Log[len(g.Log)-logLimit:]
	}
}

// Region returns the current region, or the nearest one when at sea. It
// drives the local climate and market prices.
func (g *Game) Region() *world.Region {
	if r, ok := g.Here(); ok {
		return r
	}
	return g.Content.Atlas.Nearest(g.World.Pos)
}

// Weather returns the current weather definition.
func (g *Game) Weather() *world.WeatherType { return g.Content.Atlas.WeatherType(g.World.Weather) }

// Tackle resolves the player's equipped gear.
func (g *Game) Tackle() equipment.Tackle {
	cat := g.Content.Equipment
	t := equipment.Tackle{}
	t.Rod, _ = cat.Rod(g.Player.Equipped[equipment.SlotRod])
	t.Reel, _ = cat.Reel(g.Player.Equipped[equipment.SlotReel])
	t.Line, _ = cat.Line(g.Player.Equipped[equipment.SlotLine])
	t.Hook, _ = cat.Hook(g.Player.Equipped[equipment.SlotHook])
	if t.Rod == nil {
		t.Rod = &cat.Rods[0]
	}
	if t.Reel == nil {
		t.Reel = &cat.Reels[0]
	}
	if t.Line == nil {
		t.Line = &cat.Lines[0]
	}
	if t.Hook == nil {
		t.Hook = &cat.Hooks[0]
	}
	if id, ok := g.Player.ActiveBait(); ok {
		t.Bait, _ = cat.Bait(id)
	}
	return t
}

// advance passes game time and handles day rollover.
func (g *Game) advance(minutes int) {
	before := g.World.Weather
	days := g.World.Advance(minutes, g.Region(), g.rng)
	g.afterTime(days, before)
}

func (g *Game) afterTime(days int, prevWeather string) {
	if days > 0 {
		g.Market.NewDays(days)
		for _, c := range g.Quests.Expire(g.World.Day) {
			g.Logf("Contract expired: %d × %s for %s. Your reputation there suffers.", c.Count, g.speciesName(c.Species), g.regionName(c.Region))
		}
		hot := economy.HotSpecies(g.Content.Codex, g.World.Day)
		if s, ok := g.Content.Codex.Get(hot); ok {
			g.Logf("Day %d begins. The market is paying extra for %s today.", g.World.Day, s.Name)
		}
	}
	if g.World.Weather != prevWeather {
		g.Logf("The weather turns: %s.", g.Weather().Name)
	}
}

// Sleep rests aboard until 06:00.
func (g *Game) Sleep() {
	before := g.World.Weather
	days := g.World.SleepUntil(6, g.Region(), g.rng)
	g.Logf("You sleep aboard the %s and wake at dawn.", g.Player.BoatName)
	g.afterTime(days, before)
}

// SpotLocked reports why a spot cannot be fished, if it can't.
func (g *Game) SpotLocked(s *world.Spot) (string, bool) {
	if need := s.Requires.LineLength; need > 0 && g.Tackle().Line.Length < need {
		return fmt.Sprintf("Needs at least %.0fm of line", need), true
	}
	return "", false
}

// Quote prices a fish in the hold today.
func (g *Game) Quote(c fishing.Catch) int {
	return g.Market.Quote(c, g.Content.Codex, g.Region(), g.World.Day)
}

// Sell sells the fish at index i from the hold.
func (g *Game) Sell(i int) (int, error) {
	if !g.HasService(world.ServiceMarket) {
		return 0, ErrNoService
	}
	c, ok := g.Player.RemoveCatch(i)
	if !ok {
		return 0, fmt.Errorf("no fish at slot %d", i+1)
	}
	price := g.Quote(c)
	g.Market.RecordSale(c.SpeciesID)
	g.Player.Money += price
	g.Player.Stats.Earned += price
	return price, nil
}

// SellAll sells the whole hold. Each sale saturates demand, so selling many
// of one species gets progressively less.
func (g *Game) SellAll() (count, total int) {
	for len(g.Player.Hold) > 0 {
		p, err := g.Sell(0)
		if err != nil {
			break
		}
		count++
		total += p
	}
	if count > 0 {
		g.Logf("Sold %d fish for %d cr.", count, total)
	}
	return count, total
}

// Release throws a fish back.
func (g *Game) Release(i int) error {
	c, ok := g.Player.RemoveCatch(i)
	if !ok {
		return fmt.Errorf("no fish at slot %d", i+1)
	}
	if s, ok := g.Content.Codex.Get(c.SpeciesID); ok {
		g.Logf("You release the %s.", s.Name)
	}
	return nil
}

// Buy purchases from the tackle shop.
func (g *Game) Buy(slot equipment.Slot, id string) (string, error) {
	if !g.HasService(world.ServiceTackle) {
		return "", ErrNoService
	}
	msg, err := economy.Buy(g.Player, g.Content.Equipment, slot, id, g.Discount())
	if err == nil {
		g.Logf("%s", msg)
	}
	return msg, err
}

// Equip changes equipped gear.
func (g *Game) Equip(slot equipment.Slot, id string) error {
	return economy.Equip(g.Player, g.Content.Equipment, slot, id)
}
