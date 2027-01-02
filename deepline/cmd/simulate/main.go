// Command simulate plays DEEPLINE from a fresh save with a bot that behaves
// like a reasonably skilled human (imperfect timing, reaction delays, the
// odd impatient strike) and prints a progression report. Use it to tune
// economy and pacing:
//
//	go run ./cmd/simulate -days 120 -seed 1 -skill normal
package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"sort"
	"strings"

	"deepline/equipment"
	"deepline/fishing"
	"deepline/game"
	"deepline/quests"
	"deepline/world"
)

type skill struct {
	bandHit    float64 // chance to land the cast in the sonar band
	reactMin   float64 // strike reaction time range, seconds
	reactMax   float64
	impatience float64 // chance to strike at a nibble
	lagTicks   int     // fight decisions are made every N ticks (0.1s each)
	misread    float64 // chance per decision to ignore the telegraph
}

var skills = map[string]skill{
	"casual": {0.30, 0.30, 0.60, 0.12, 5, 0.35},
	"normal": {0.50, 0.25, 0.45, 0.06, 3, 0.20},
	"expert": {0.75, 0.18, 0.30, 0.02, 2, 0.05},
}

func main() {
	days := flag.Int("days", 120, "in-game days to simulate")
	seed := flag.Uint64("seed", 1, "random seed")
	skillName := flag.String("skill", "normal", "casual | normal | expert")
	quiet := flag.Bool("quiet", false, "only print the summary")
	odds := flag.Bool("odds", false, "print epic/legendary spawn odds and exit")
	flag.Parse()
	if *odds {
		content, err := game.LoadContent()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printOdds(content)
		return
	}
	sk, ok := skills[*skillName]
	if !ok {
		fmt.Fprintln(os.Stderr, "unknown skill", *skillName)
		os.Exit(2)
	}
	content, err := game.LoadContent()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	_ = sk
	b := newBot(content, *skillName, *seed, !*quiet)
	b.run(*days)
	b.report()
}

// ------------------------------------------------------------------ bot ----

type spotStat struct {
	value   float64 // credits earned (estimated at catch time)
	minutes float64
	tries   int
}

type bot struct {
	g         *game.Game
	c         *game.Content
	sk        skill
	skillName string
	rng       *rand.Rand
	log       bool
	stats     map[string]*spotStat // per spot ID

	huntDepth float64 // >0 while targeting a rare species

	results    map[game.ResultKind]int
	playSecs   float64
	voyageMins int
	tows       int
	fuelBought float64
	fuelSpent  int
	baitSpent  int
	repairs    int
	timeline   []string
	firsts     map[string]int // rarity -> day
	legendary  []string
	moneyByDay map[int]int
	regionDays map[string]int
	lastDay    int

	contractsTaken int
	contractsDone  int
	contractIncome int
	treasures      int
	fittingSpend   int

	hunts          int
	milestones     map[string]int
	milestoneOrder []string
}

func newBot(c *game.Content, skillName string, seed uint64, log bool) *bot {
	sk := skills[skillName]
	g := game.NewWithRNG(c, "Bot", rand.New(rand.NewPCG(seed, seed*31+7)))
	return &bot{g: g, c: c, sk: sk, skillName: skillName, milestones: map[string]int{}, rng: rand.New(rand.NewPCG(seed^0xABCDEF, seed+99)), log: log,
		stats: map[string]*spotStat{}, results: map[game.ResultKind]int{}, firsts: map[string]int{},
		moneyByDay: map[int]int{}, regionDays: map[string]int{}}
}

func (b *bot) note(format string, args ...any) {
	line := fmt.Sprintf("day %3d %s  ", b.g.World.Day, b.g.World.Clock()) + fmt.Sprintf(format, args...)
	b.timeline = append(b.timeline, line)
	if b.log {
		fmt.Println(line)
	}
}

func (b *bot) run(days int) {
	g := b.g
	for g.World.Day <= days {
		if g.World.Day != b.lastDay {
			b.lastDay = g.World.Day
			b.moneyByDay[g.World.Day] = g.Player.Money
			b.regionDays[g.LocationName()]++
			b.morning()
		}
		if h := g.World.Minute / 60; h >= 1 && h < 5 {
			b.sellIfPossible()
			g.Sleep()
			continue
		}
		if _, here := g.Here(); !here {
			b.goTo(b.pickRegion())
			continue
		}
		if g.Player.HoldFull() {
			if !b.sellIfPossible() {
				b.goTo(b.nearestMarket())
			}
			continue
		}
		if b.tryHunt() {
			continue
		}
		b.ensureBait()
		b.fishOnce()
	}
}

// morning: shop, refuel, repair, maybe relocate.
func (b *bot) morning() {
	b.sellIfPossible()
	b.shop()
	b.servicePort()
	b.buyFittings()
	b.craftStuff()
	b.treasureHunt()
	if home := b.boatShopping(); home != nil {
		b.goTo(home)
		return
	}
	if b.needWorkshop() {
		b.goTo(b.nearestWith(world.ServiceWorkshop))
		b.craftStuff()
		return
	}
	if target := b.pickRegion(); target != nil {
		if r, here := b.g.Here(); !here || r.ID != target.ID {
			b.goTo(target)
		}
	}
}

// ------------------------------------------------------------- fishing ----

// huntSpot looks for an uncaught epic or legendary whose time and weather
// preferences match right now at a spot here — what a player reading the
// bestiary rumours would chase. It returns the spot, the depth to cast to,
// and equips a bait the target likes.
func (b *bot) huntSpot() (*world.Spot, float64) {
	g := b.g
	r, _ := g.Here()
	tod, weather := g.World.TimeOfDay(), g.World.Weather
	for i := range r.Spots {
		sp := &r.Spots[i]
		if _, locked := g.SpotLocked(sp); locked {
			continue
		}
		for j := range b.c.Codex.Species {
			s := &b.c.Codex.Species[j]
			if (s.Rarity != "legendary" && s.Rarity != "epic") || g.Player.Bestiary.Discovered(s.ID) {
				continue
			}
			if !slices.Contains(s.Habitats, sp.Habitat) || len(s.Times)+len(s.Weather) == 0 {
				continue
			}
			if (len(s.Times) > 0 && !slices.Contains(s.Times, tod)) || (len(s.Weather) > 0 && !slices.Contains(s.Weather, weather)) {
				continue
			}
			for k := range b.c.Equipment.Baits {
				bt := &b.c.Equipment.Baits[k]
				if g.Player.Bait[bt.ID] > 0 && fishing.BaitMatches(s, bt) {
					_ = g.Equip(equipment.SlotBait, bt.ID)
					break
				}
			}
			depth := (max(s.Depth[0], sp.Depth[0]) + min(s.Depth[1], sp.Depth[1])) / 2
			return sp, depth
		}
	}
	return nil, 0
}

func (b *bot) pickSpot() *world.Spot {
	g := b.g
	r, _ := g.Here()
	if sp, depth := b.huntSpot(); sp != nil {
		b.huntDepth = depth
		return sp
	}
	b.huntDepth = 0
	if b.wantPearls() {
		if sp, ok := r.Spot("hadal_gate"); ok {
			if _, locked := g.SpotLocked(sp); !locked {
				return sp
			}
		}
	}
	var best *world.Spot
	bestRate := -1.0
	for i := range r.Spots {
		s := &r.Spots[i]
		if _, locked := g.SpotLocked(s); locked {
			continue
		}
		st := b.stats[s.ID]
		if st == nil || st.tries < 8 {
			return s // try every spot a few times
		}
		rate := st.value / st.minutes
		if b.rng.Float64() < 0.1 {
			rate *= 1.5 // a little exploration
		}
		if rate > bestRate {
			best, bestRate = s, rate
		}
	}
	return best
}

func (b *bot) fishOnce() {
	g := b.g
	spot := b.pickSpot()
	if spot == nil {
		g.Sleep()
		return
	}
	s, err := g.StartSession(spot.ID)
	if err != nil {
		b.note("can't fish %s: %v", spot.Name, err)
		g.Sleep()
		return
	}
	// Cast: aim for the sonar band, or somewhere random if we flub it.
	target := (s.Meter.BandStart + s.Meter.BandEnd) / 2
	if b.huntDepth > 0 {
		target = (b.huntDepth - spot.Depth[0]) / (spot.Depth[1] - spot.Depth[0])
	}
	if b.rng.Float64() > b.sk.bandHit {
		target = math.Max(0, math.Min(1, target+(b.rng.Float64()-0.5)*0.4))
	}
	for i := 0; i < 400 && math.Abs(s.Meter.Power-target) > 0.03; i++ {
		g.Tick(s, 0.1)
	}
	g.Cast(s)
	secs := 2.0

	// Wait for the bite.
	react := -1.0
	struckNibble := false
	for i := 0; s.Phase == game.PhaseWaiting && i < 1000; i++ {
		switch s.Bite.State {
		case fishing.BiteNibble:
			if !struckNibble && b.rng.Float64() < b.sk.impatience {
				g.Strike(s)
				continue
			}
			struckNibble = true
		case fishing.BiteBiting:
			if react < 0 {
				react = b.sk.reactMin + b.rng.Float64()*(b.sk.reactMax-b.sk.reactMin)
			}
			react -= 0.1
			if react <= 0 {
				g.Strike(s)
				continue
			}
		default:
			struckNibble = false
		}
		g.Tick(s, 0.1)
	}
	// Fight.
	for i := 0; s.Phase == game.PhaseFighting && i < 30000; i++ {
		if i%b.sk.lagTicks == 0 {
			g.SetReel(s, b.fightPolicy(s.Fight))
		}
		g.Tick(s, 0.1)
	}
	if s.Bite != nil {
		secs += s.Bite.Elapsed
	}
	if s.Fight != nil {
		secs += s.Fight.Elapsed
	}
	b.playSecs += secs + 4 // reading the result, recasting

	r := s.Result
	b.results[r.Kind]++
	st := b.stats[spot.ID]
	if st == nil {
		st = &spotStat{}
		b.stats[spot.ID] = st
	}
	st.tries++
	st.minutes += float64(r.Minutes)
	if r.Kind == game.ResultLanded {
		st.value += float64(r.Value)
		rar := r.Species.Rarity
		if _, seen := b.firsts[rar]; !seen {
			b.firsts[rar] = g.World.Day
			b.note("first %s catch: %s (%s, %d cr)", rar, r.Species.Name, weight(r.Catch.Weight), r.Value)
		}
		if rar == "legendary" {
			b.legendary = append(b.legendary, fmt.Sprintf("day %d %s %s", g.World.Day, r.Species.Name, weight(r.Catch.Weight)))
			b.note("LEGENDARY: %s %s", r.Species.Name, weight(r.Catch.Weight))
		}
		if r.LevelUps > 0 {
			b.note("reached level %d", g.Player.Level)
		}
	}
}

// fightPolicy reads the fish like a decent player, with occasional misreads.
func (b *bot) fightPolicy(f *fishing.Fight) int {
	beh := f.Behaviour
	if next, soon := f.Telegraph(); soon && b.rng.Float64() > b.sk.misread {
		beh = next
	}
	level := map[fishing.Behaviour]int{fishing.Rest: 5, fishing.Swim: 3, fishing.Run: 0, fishing.Dive: 1, fishing.Thrash: 2}[beh]
	if f.Tension > 0.8 {
		level = min(level, f.ReelLevel-1)
		if beh == fishing.Thrash {
			level = max(level, 1)
		}
	} else if f.Tension < 0.35 && beh != fishing.Run {
		level = max(level, f.ReelLevel+1)
	}
	return level
}

// ------------------------------------------------------------- economy ----

var wishlist = []struct {
	slot equipment.Slot // "" means a boat
	id   string
}{
	{equipment.SlotLine, "mono_10"},
	{equipment.SlotHook, "circle_hook"},
	{equipment.SlotRod, "fiberglass_rod"},
	{equipment.SlotReel, "brass_reel"},
	{equipment.SlotLine, "braid_18"},
	{"", "coastal_trawler"},
	{equipment.SlotRod, "carbon_rod"},
	{equipment.SlotReel, "baitcaster"},
	{equipment.SlotHook, "barbed_treble"},
	{equipment.SlotLine, "braid_30"},
	{"", "ice_cutter"},
	{equipment.SlotRod, "deepwater_rod"},
	{equipment.SlotReel, "big_game_reel"},
	{equipment.SlotLine, "titan_45"},
	{"", "expedition_ship"},
}

func (b *bot) reserve() int { return 150 + int(b.g.Boat().FuelCapacity*3) }

func (b *bot) shop() {
	g := b.g
	for _, w := range wishlist {
		if w.slot == "" {
			if g.Player.Boat == w.id || b.boatTier(w.id) <= g.Boat().Tier {
				continue
			}
			if !g.HasService(world.ServiceBoats) {
				return // save up; buy when back home
			}
			if msg, err := g.BuyBoat(w.id); err == nil {
				b.note("BOAT: %s (money left %d)", msg, g.Player.Money)
				b.milestone("boat " + w.id)
				b.stats = map[string]*spotStat{} // re-evaluate places with the new boat
				continue
			}
			return
		}
		if g.Player.Owned[w.id] {
			continue
		}
		price := itemPrice(b.c, w.slot, w.id)
		if g.Player.Money-price < b.reserve() || !g.HasService(world.ServiceTackle) {
			return // buy in order; don't skip ahead
		}
		if _, err := g.Buy(w.slot, w.id); err != nil {
			return
		}
		b.note("bought %s (money left %d)", w.id, g.Player.Money)
		if w.slot == equipment.SlotLine {
			b.stats = map[string]*spotStat{} // a stronger line changes which spots pay
		}
	}
}

// boatShopping returns a port to sail to when the next wishlist item is
// affordable and the bot isn't somewhere that sells it.
func (b *bot) boatShopping() *world.Region {
	g := b.g
	for _, w := range wishlist {
		var service string
		var price, level int
		if w.slot == "" {
			if b.boatTier(w.id) <= g.Boat().Tier {
				continue
			}
			boat, _ := b.c.Equipment.Boat(w.id)
			service, price, level = world.ServiceBoats, boat.Price-g.TradeIn(), boat.MinLevel
		} else {
			if g.Player.Owned[w.id] {
				continue
			}
			service, price, level = world.ServiceTackle, itemPrice(b.c, w.slot, w.id), minLevel(b.c, w.slot, w.id)
		}
		if g.Player.Level < level || g.Player.Money < price+b.reserve() || g.HasService(service) {
			return nil
		}
		return b.nearestWith(service)
	}
	return nil
}

func minLevel(c *game.Content, slot equipment.Slot, id string) int {
	for _, it := range c.Equipment.Items(slot) {
		if it.ID == id {
			return it.MinLevel
		}
	}
	return 99
}

func (b *bot) nearestWith(service string) *world.Region {
	var best *world.Region
	bestD := math.Inf(1)
	for i := range b.c.Atlas.Regions {
		r := &b.c.Atlas.Regions[i]
		if !r.Has(service) {
			continue
		}
		if path, ok := b.c.Atlas.Chart.Path(b.g.World.Pos, r.Point(), b.g.Boat().Tier); ok && float64(len(path)) < bestD {
			best, bestD = r, float64(len(path))
		}
	}
	return best
}

func (b *bot) boatTier(id string) int {
	boat, _ := b.c.Equipment.Boat(id)
	return boat.Tier
}

func itemPrice(c *game.Content, slot equipment.Slot, id string) int {
	for _, it := range c.Equipment.Items(slot) {
		if it.ID == id {
			return it.Price
		}
	}
	return math.MaxInt32
}

// avgCatchValue is the bot's running average value per cast.
func (b *bot) avgCatchValue() float64 {
	casts := 0
	for _, n := range b.results {
		casts += n
	}
	if casts < 20 {
		return 10
	}
	return float64(b.g.Player.Stats.Earned) / float64(casts)
}

// ensureBait keeps a stock of the priciest bait that costs at most ~12% of
// what an average cast earns — a sensible player won't spend more on bait
// than the fish are worth.
func (b *bot) ensureBait() {
	g := b.g
	if id, ok := g.Player.ActiveBait(); ok && g.Player.Bait[id] > 3 {
		return
	}
	var best *equipment.Bait
	budget := b.avgCatchValue() * 0.12
	for i := range b.c.Equipment.Baits {
		bt := &b.c.Equipment.Baits[i]
		perCast := float64(bt.Price) / float64(bt.PackSize)
		if g.Player.Level >= bt.MinLevel && perCast <= budget && bt.Price*3 <= g.Player.Money/4 {
			if best == nil || perCast > float64(best.Price)/float64(best.PackSize) {
				best = bt
			}
		}
	}
	if best == nil {
		best, _ = b.c.Equipment.Bait("earthworm")
	}
	if g.HasService(world.ServiceTackle) && g.Player.Bait[best.ID] < 20 {
		for i := 0; i < 3; i++ {
			if g.Player.Money < best.Price+20 {
				break
			}
			if _, err := g.Buy(equipment.SlotBait, best.ID); err == nil {
				b.baitSpent += best.Price
			}
		}
	}
	// Equip the chosen bait if we have it, else whatever is left.
	if g.Player.Bait[best.ID] > 0 {
		_ = g.Equip(equipment.SlotBait, best.ID)
		return
	}
	for i := len(b.c.Equipment.Baits) - 1; i >= 0; i-- {
		if id := b.c.Equipment.Baits[i].ID; g.Player.Bait[id] > 0 {
			_ = g.Equip(equipment.SlotBait, id)
			return
		}
	}
}

func (b *bot) sellIfPossible() bool {
	if !b.g.HasService(world.ServiceMarket) {
		return false
	}
	b.portChores()
	sold := b.sellUnreserved()
	if b.g.Player.HoldFull() {
		// Hold is clogged with contract fish we can't deliver yet: sell anyway.
		b.g.SellAll()
		sold = true
	}
	return sold
}

func (b *bot) servicePort() {
	g := b.g
	if g.FuelPrice() > 0 && g.Player.Fuel < g.Boat().FuelCapacity-1 {
		got, cost, err := g.BuyFuel(g.Boat().FuelCapacity)
		if err == nil {
			b.fuelBought += got
			b.fuelSpent += cost
		}
	}
	if g.RepairQuote() > 0 {
		if cost, err := g.Repair(); err == nil {
			b.repairs += cost
		}
	}
}

// ---------------------------------------------------------- navigation ----

// pickRegion chooses where to fish: the best-earning reachable region, with
// unvisited reachable regions tried first.
func (b *bot) pickRegion() *world.Region {
	g := b.g
	if l := b.huntTarget(); l != nil {
		r, _ := b.c.Atlas.Region(l.Region)
		return r
	}
	if b.wantPearls() {
		if r, ok := b.c.Atlas.Region("abyssal_trench"); ok && b.reachable(r) {
			return r
		}
	}
	var best *world.Region
	bestRate := -1.0
	for i := range b.c.Atlas.Regions {
		r := &b.c.Atlas.Regions[i]
		if !b.reachable(r) {
			continue
		}
		rate, tried := b.regionRate(r)
		if !tried {
			return r
		}
		if cur, here := g.Here(); here && cur.ID == r.ID {
			rate *= 1.25 // staying put saves a voyage
		}
		if rate > bestRate {
			best, bestRate = r, rate
		}
	}
	return best
}

func (b *bot) regionRate(r *world.Region) (float64, bool) {
	var v, m float64
	tries := 0
	for _, s := range r.Spots {
		if st := b.stats[s.ID]; st != nil {
			v += st.value
			m += st.minutes
			tries += st.tries
		}
	}
	if tries < 25 {
		return 0, false
	}
	return v / m, true
}

// reachable: the boat can get there, and there's fuel to get back to a port.
func (b *bot) reachable(r *world.Region) bool {
	g := b.g
	chart := b.c.Atlas.Chart
	boat := g.Boat()
	path, ok := chart.Path(g.World.Pos, r.Point(), boat.Tier)
	if !ok {
		return false
	}
	need := float64(len(path)) * chart.TileNm * 1.3 * boat.FuelBurn
	if !r.Has(world.ServiceFuel) {
		need *= 2.2 // there and back
	}
	return need < boat.FuelCapacity
}

func (b *bot) nearestMarket() *world.Region {
	var best *world.Region
	bestD := math.Inf(1)
	for i := range b.c.Atlas.Regions {
		r := &b.c.Atlas.Regions[i]
		if !r.Has(world.ServiceMarket) {
			continue
		}
		path, ok := b.c.Atlas.Chart.Path(b.g.World.Pos, r.Point(), b.g.Boat().Tier)
		if ok && float64(len(path)) < bestD {
			best, bestD = r, float64(len(path))
		}
	}
	return best
}

// goTo sails to a region by following a path, as a player steering by
// rumour would (the bot knows region positions even before charting them).
func (b *bot) goTo(r *world.Region) {
	g := b.g
	if r == nil {
		g.Sleep()
		return
	}
	if cur, here := g.Here(); here && cur.ID == r.ID {
		return
	}
	b.servicePort()
	path, ok := b.c.Atlas.Chart.Path(g.World.Pos, r.Point(), g.Boat().Tier)
	if !ok {
		b.note("no route to %s", r.Name)
		g.Sleep()
		return
	}
	start := g.World.Abs()
	for _, p := range path {
		err := g.Sail(p.X-g.World.Pos.X, p.Y-g.World.Pos.Y)
		if errors.Is(err, game.ErrOutOfFuel) {
			fee, _ := g.Tow()
			b.tows++
			b.note("ran out of fuel en route to %s; towed (%d cr)", r.Name, fee)
			return
		}
		if errors.Is(err, game.ErrTowed) {
			b.tows++
			b.note("hull failed en route to %s; towed", r.Name)
			return
		}
		if err != nil {
			b.note("sailing error: %v", err)
			return
		}
		if cur, here := g.Here(); here && cur.ID == r.ID {
			break
		}
	}
	b.voyageMins += g.World.Abs() - start
	b.note("arrived at %s after %s (fuel %.0f L, hull %.0f)", r.Name, hm(g.World.Abs()-start), g.Player.Fuel, g.Player.Hull)
	b.sellIfPossible()
	b.servicePort()
	b.shop()
}

// -------------------------------------------------------------- report ----

func (b *bot) report() {
	g := b.g
	p := g.Player
	fmt.Println()
	fmt.Println("==================== SUMMARY ====================")
	fmt.Printf("Days simulated: %d   Est. real play time: %s\n", g.World.Day, hm(int(b.playSecs/60)))
	fmt.Printf("Level %d   Money %d cr   Earned %d cr   Boat %s\n", p.Level, p.Money, p.Stats.Earned, p.BoatName)
	total := 0
	for _, n := range b.results {
		total += n
	}
	fmt.Printf("Casts %d: landed %d, escaped %d, snapped %d, nothing %d\n", total,
		b.results[game.ResultLanded], b.results[game.ResultEscaped], b.results[game.ResultSnapped], b.results[game.ResultNothing])
	fmt.Printf("Species %d/%d   Legendaries: %d\n", p.Bestiary.Count(), len(b.c.Codex.Species), len(b.legendary))
	for _, l := range b.legendary {
		fmt.Println("   ", l)
	}
	fmt.Printf("Spending: bait %d cr, fuel %d cr (%.0f L), repairs %d cr, tows %d\n", b.baitSpent, b.fuelSpent, b.fuelBought, b.repairs, b.tows)
	fmt.Printf("Time at sea: %s of game time\n", hm(b.voyageMins))
	fmt.Printf("Quests completed %d/%d   Treasures %d   Contracts %d taken, %d fulfilled (%d cr), %d failed\n",
		g.Quests.Completed(), len(b.c.Quests.Quests), b.treasures, b.contractsTaken, b.contractsDone, b.contractIncome, g.Quests.ContractsFailed)
	fmt.Printf("Fittings bought: %d cr  %v\n", b.fittingSpend, p.Fittings)
	fmt.Print("Reputation:")
	for _, r := range b.c.Atlas.Regions {
		if rep := g.Quests.Rep[r.ID]; rep > 0 {
			fmt.Printf("  %s %d (%s)", r.Name, rep, quests.TierFor(rep).Name)
		}
	}
	fmt.Println()

	fmt.Println("\nMilestones:")
	for _, m := range b.milestoneOrder {
		fmt.Printf("   day %3d  %s\n", b.milestones[m], m)
	}
	fmt.Printf("Leviathan hunts: %d", b.hunts)
	for _, l := range b.c.Leviathans.Leviathans {
		if r := p.Leviathans[l.ID]; r != nil {
			fmt.Printf("   %s %d/%d won", l.Name, r.Defeats, r.Attempts)
		}
	}
	fmt.Printf("   materials %v\n", p.Items)
	fmt.Println("\nFirst catch by rarity:")
	for _, r := range b.c.Codex.Rarities {
		if d, ok := b.firsts[r.ID]; ok {
			fmt.Printf("   %-10s day %d\n", r.Name, d)
		} else {
			fmt.Printf("   %-10s never\n", r.Name)
		}
	}
	fmt.Println("\nDays started in each location:")
	places := make([]string, 0, len(b.regionDays))
	for name := range b.regionDays {
		places = append(places, name)
	}
	sort.Strings(places)
	for _, name := range places {
		fmt.Printf("   %-16s %d\n", name, b.regionDays[name])
	}
	fmt.Println("\nSpot earnings (cr per game hour):")
	ids := make([]string, 0, len(b.stats))
	for id := range b.stats {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		return b.stats[ids[i]].value/b.stats[ids[i]].minutes > b.stats[ids[j]].value/b.stats[ids[j]].minutes
	})
	for _, id := range ids {
		st := b.stats[id]
		fmt.Printf("   %-18s %7.1f cr/h  (%d casts)\n", id, st.value/st.minutes*60, st.tries)
	}
	fmt.Println("\nMoney at start of day:")
	var line []string
	for d := 1; d <= g.World.Day; d += max(1, g.World.Day/12) {
		line = append(line, fmt.Sprintf("d%d:%d", d, b.moneyByDay[d]))
	}
	fmt.Println("   " + strings.Join(line, "  "))
	fmt.Println("\nUndiscovered species:")
	var missing []string
	for _, s := range b.c.Codex.Species {
		if !p.Bestiary.Discovered(s.ID) {
			missing = append(missing, s.Name+" ("+s.Rarity+")")
		}
	}
	fmt.Println("   " + strings.Join(missing, ", "))
}

func hm(min int) string { return fmt.Sprintf("%dh%02dm", min/60, min%60) }

func weight(kg float64) string {
	if kg < 1 {
		return fmt.Sprintf("%.0fg", kg*1000)
	}
	return fmt.Sprintf("%.1fkg", kg)
}
