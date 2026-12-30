package game

import (
	"errors"
	"fmt"
	"math"

	"deepline/world"
)

var (
	ErrOutOfFuel = errors.New("out of fuel")
	ErrTowed     = errors.New("your boat was towed to port")
	ErrNoRoute   = errors.New("no route")
)

// DestKind distinguishes plotted destinations.
type DestKind int

const (
	DestRegion DestKind = iota
	DestLandmark
)

// Destination is somewhere the course plotter can steer to.
type Destination struct {
	Kind DestKind
	ID   string
	Name string
	Pos  world.Point
}

// Destinations lists every discovered region and landmark.
func (g *Game) Destinations() []Destination {
	var out []Destination
	for _, r := range g.Content.Atlas.Regions {
		if g.World.Discovered[r.ID] {
			out = append(out, Destination{DestRegion, r.ID, r.Name, r.Point()})
		}
	}
	for _, l := range g.Content.Atlas.Chart.Landmarks {
		if g.World.Discovered[l.ID] {
			out = append(out, Destination{DestLandmark, l.ID, l.Name, l.Point()})
		}
	}
	return out
}

// CoursePlan is a plotted route and its estimated cost.
type CoursePlan struct {
	Dest    Destination
	Path    []world.Point
	Nm      float64
	Minutes int
	Fuel    float64
	Problem string // non-empty when the course can't be sailed
}

// OK reports whether the course can be sailed.
func (c CoursePlan) OK() bool { return c.Problem == "" }

func (g *Game) vessel() world.Vessel {
	b := g.Boat()
	return world.Vessel{Tier: b.Tier, Speed: b.Speed, FuelBurn: b.FuelBurn, Armor: b.Armor, HullFrac: g.Player.Hull / b.Hull}
}

// PlanCourse plots a route to a destination, assuming the current weather
// holds. It explains why a course is impossible when it is.
func (g *Game) PlanCourse(d Destination) CoursePlan {
	plan := CoursePlan{Dest: d}
	chart := g.Content.Atlas.Chart
	from := g.World.Pos
	if d.Kind == DestRegion {
		if r, ok := g.Here(); ok && r.ID == d.ID {
			plan.Problem = "You are here."
			return plan
		}
	} else if from == d.Pos {
		plan.Problem = "You are here."
		return plan
	}
	tier := g.Boat().Tier
	path, ok := chart.Path(from, d.Pos, tier)
	if !ok {
		plan.Problem = g.explainNoRoute(from, d.Pos, tier)
		return plan
	}
	plan.Path = path
	plan.Nm, plan.Minutes, plan.Fuel = chart.RouteCost(from, path, g.vessel(), g.Weather())
	if plan.Fuel > g.Player.Fuel {
		plan.Problem = fmt.Sprintf("Needs ~%.0f L of fuel; you have %.0f L.", math.Ceil(plan.Fuel), g.Player.Fuel)
	}
	return plan
}

func (g *Game) explainNoRoute(from, to world.Point, tier int) string {
	chart := g.Content.Atlas.Chart
	for t := tier + 1; t <= tier+3; t++ {
		if path, ok := chart.Path(from, to, t); ok {
			for _, p := range path {
				if ter := chart.TerrainAt(p); ter.MinTier > tier {
					return fmt.Sprintf("Route crosses %s — needs a tier %d boat.", ter.Name, ter.MinTier)
				}
			}
		}
	}
	return "No sea route there."
}

// Voyage is a plotted course being sailed one tile at a time.
type Voyage struct {
	Plan CoursePlan
	Step int
	Done bool
}

// StartVoyage begins sailing a plotted course.
func (g *Game) StartVoyage(plan CoursePlan) (*Voyage, error) {
	if !plan.OK() {
		return nil, errors.New(plan.Problem)
	}
	g.Logf("Course set for %s: %.0f nm.", plan.Dest.Name, plan.Nm)
	return &Voyage{Plan: plan}, nil
}

// StepVoyage advances a voyage by one tile.
func (g *Game) StepVoyage(v *Voyage) error {
	if v.Done {
		return nil
	}
	if err := g.moveTo(v.Plan.Path[v.Step]); err != nil {
		v.Done = true
		return err
	}
	v.Step++
	if v.Step >= len(v.Plan.Path) {
		v.Done = true
		if v.Plan.Dest.Kind == DestLandmark {
			g.Logf("You reach %s.", v.Plan.Dest.Name)
		}
	}
	return nil
}

// Sail moves one tile at the helm.
func (g *Game) Sail(dx, dy int) error { return g.moveTo(g.World.Pos.Add(dx, dy)) }

// moveTo sails to an adjacent tile, paying fuel, time and hull damage, and
// handles arriving in regions and discovering new places.
func (g *Game) moveTo(to world.Point) error {
	chart := g.Content.Atlas.Chart
	boat := g.Boat()
	from := g.World.Pos
	if !chart.CanStep(from, to, boat.Tier) {
		if chart.InBounds(to) && chart.TerrainAt(to).MinTier < 50 {
			return fmt.Errorf("the %s can't handle %s (needs tier %d)", boat.Name, chart.TerrainAt(to).Name, chart.TerrainAt(to).MinTier)
		}
		return errors.New("you can't sail there")
	}
	leg := chart.Leg(from, to, g.vessel(), g.Weather())
	if g.Player.Fuel+1e-9 < leg.Fuel {
		return ErrOutOfFuel
	}
	g.Player.Fuel = math.Max(0, g.Player.Fuel-leg.Fuel)
	if leg.HullDamage > 0 {
		g.Player.Hull -= leg.HullDamage * (0.6 + 0.8*g.rng.Float64())
	}
	g.World.Pos = to
	g.advance(leg.Minutes)
	g.updateRegion()
	g.discover()
	if g.World.RegionID == "" {
		g.seaEvents()
	}
	g.questTick()
	if g.Player.Hull <= 0 {
		g.Player.Hull = 0
		g.Logf("Your battered hull starts taking on water! You radio for help.")
		if _, err := g.Tow(); err != nil {
			return err
		}
		return ErrTowed
	}
	return nil
}

func (g *Game) updateRegion() {
	r, ok := g.Content.Atlas.RegionAt(g.World.Pos)
	switch {
	case ok && r.ID != g.World.RegionID:
		g.World.RegionID = r.ID
		g.World.Discovered[visitKey(r.ID)] = true
		g.Logf("You arrive in %s.", r.Name)
		if r.Rumour != "" && !g.World.Discovered["rumour:"+r.ID] {
			g.World.Discovered["rumour:"+r.ID] = true
			g.Logf("%s", r.Rumour)
		}
	case !ok && g.World.RegionID != "":
		if old, found := g.Content.Atlas.Region(g.World.RegionID); found {
			g.Logf("You leave %s for open water.", old.Name)
		}
		g.World.RegionID = ""
	}
}

// SightRange is how many tiles around the boat are revealed.
func (g *Game) SightRange() int { return max(1, g.Weather().Sight+g.Boat().Sight) }

// discover reveals the chart around the boat and charts any regions or
// landmarks that come into view.
func (g *Game) discover() {
	pos := g.World.Pos
	radius := g.SightRange()
	g.World.Fog.Reveal(pos, radius)
	inSight := func(p world.Point) bool {
		dx, dy := p.X-pos.X, p.Y-pos.Y
		return dx*dx+dy*dy <= radius*radius+radius
	}
	for _, r := range g.Content.Atlas.Regions {
		if !g.World.Discovered[r.ID] && inSight(r.Point()) {
			g.World.Discovered[r.ID] = true
			xp := 100
			levels := g.Player.AddXP(xp)
			g.Logf("Land ho! New fishing ground charted: %s (+%d XP).", r.Name, xp)
			g.logLevels(levels)
		}
	}
	for _, l := range g.Content.Atlas.Chart.Landmarks {
		if !g.World.Discovered[l.ID] && inSight(l.Point()) {
			g.World.Discovered[l.ID] = true
			g.Player.Money += l.Reward
			levels := g.Player.AddXP(l.XP)
			g.Logf("Discovered %s! (+%d cr, +%d XP) %s", l.Name, l.Reward, l.XP, l.Description)
			g.logLevels(levels)
		}
	}
}

func (g *Game) logLevels(levels int) {
	if levels > 0 {
		g.Logf("Level up! You are now angler level %d.", g.Player.Level)
	}
}

// Stranded reports whether the boat is at sea without fuel for another tile
// in any direction, in the current weather.
func (g *Game) Stranded() bool {
	if _, here := g.Here(); here && g.HasService(world.ServiceFuel) {
		return false
	}
	return g.Player.Fuel < g.vessel().Burn(g.Weather())*g.Content.Atlas.Chart.TileNm*math.Sqrt2
}

// TowQuote returns the nearest port with fuel and the fee to be towed there.
func (g *Game) TowQuote() (*world.Region, int, bool) {
	var best *world.Region
	bestD := math.Inf(1)
	for i := range g.Content.Atlas.Regions {
		r := &g.Content.Atlas.Regions[i]
		if !g.World.Discovered[r.ID] || !r.Has(world.ServiceFuel) {
			continue
		}
		if d := g.Content.Atlas.Chart.DistanceNm(g.World.Pos, r.Point()); d < bestD {
			best, bestD = r, d
		}
	}
	if best == nil {
		return nil, 0, false
	}
	return best, 80 + int(math.Round(bestD*3)), true
}

// Tow radios a salvage tug to drag the boat to the nearest port. The fee is
// taken from what money the player has.
func (g *Game) Tow() (int, error) {
	port, fee, ok := g.TowQuote()
	if !ok {
		return 0, errors.New("no port to tow you to")
	}
	paid := min(fee, max(0, g.Player.Money))
	g.Player.Money -= paid
	dist := g.Content.Atlas.Chart.DistanceNm(g.World.Pos, port.Point())
	g.World.Pos = port.Point()
	b := g.Boat()
	g.Player.Fuel = math.Max(g.Player.Fuel, b.FuelCapacity*0.25)
	g.Player.Hull = math.Max(g.Player.Hull, b.Hull*0.2)
	g.advance(int(dist / 6 * 60))
	g.updateRegion()
	g.discover()
	g.questTick()
	g.Logf("A salvage tug tows you to %s. Fee: %d cr.", port.Name, paid)
	return paid, nil
}

// ------------------------------------------------------------- harbour ----

// FuelPrice is the price per litre here (0 if no fuel dock).
func (g *Game) FuelPrice() float64 {
	if r, ok := g.Here(); ok && r.Has(world.ServiceFuel) {
		return r.FuelPrice * (1 - g.Discount())
	}
	return 0
}

// BuyFuel buys up to the given litres, limited by tank space and money.
func (g *Game) BuyFuel(litres float64) (float64, int, error) {
	price := g.FuelPrice()
	if price == 0 {
		return 0, 0, ErrNoService
	}
	space := g.Boat().FuelCapacity - g.Player.Fuel
	litres = math.Min(litres, space)
	litres = math.Min(litres, math.Floor(float64(g.Player.Money)/price))
	if litres <= 0 {
		if space <= 0.01 {
			return 0, 0, errors.New("the tank is already full")
		}
		return 0, 0, errors.New("you can't afford any fuel")
	}
	// Rounding must not push the price past what the player has.
	cost := min(g.Player.Money, int(math.Ceil(litres*price)))
	g.Player.Money -= cost
	g.Player.Fuel += litres
	return litres, cost, nil
}

func (g *Game) repairPrice(r *world.Region) float64 { return r.RepairPrice * (1 - g.Discount()) }

// RepairQuote is the cost to fully repair the hull here (0 if not possible).
func (g *Game) RepairQuote() int {
	r, ok := g.Here()
	if !ok || !r.Has(world.ServiceShipwright) {
		return 0
	}
	return int(math.Ceil((g.Boat().Hull - g.Player.Hull) * g.repairPrice(r)))
}

// Repair fixes the hull as far as the player can afford.
func (g *Game) Repair() (int, error) {
	r, ok := g.Here()
	if !ok || !r.Has(world.ServiceShipwright) {
		return 0, ErrNoService
	}
	missing := g.Boat().Hull - g.Player.Hull
	if missing < 0.5 {
		return 0, errors.New("the hull is in perfect shape")
	}
	points := math.Min(missing, math.Floor(float64(g.Player.Money)/g.repairPrice(r)))
	if points <= 0 {
		return 0, errors.New("you can't afford any repairs")
	}
	cost := min(g.Player.Money, int(math.Ceil(points*g.repairPrice(r))))
	g.Player.Money -= cost
	g.Player.Hull += points
	g.Logf("The shipwright patches %.0f points of hull for %d cr.", points, cost)
	return cost, nil
}

// TradeIn is what the dealer pays for the current boat.
func (g *Game) TradeIn() int { return g.Boat().Price * 2 / 5 }

// BuyBoat replaces the current boat, trading the old one in.
func (g *Game) BuyBoat(id string) (string, error) {
	if !g.HasService(world.ServiceBoats) {
		return "", ErrNoService
	}
	b, ok := g.Content.Equipment.Boat(id)
	if !ok {
		return "", errors.New("unknown boat")
	}
	hold := g.Content.Equipment.Fitted(b, g.Player.Fittings).Hold
	switch {
	case b.ID == g.Player.Boat:
		return "", errors.New("that's the boat you already have")
	case g.Player.Level < b.MinLevel:
		return "", fmt.Errorf("requires angler level %d", b.MinLevel)
	case len(g.Player.Hold) > hold:
		return "", fmt.Errorf("its hold only takes %d fish; sell some first", hold)
	}
	cost := b.Price - g.TradeIn()
	if g.Player.Money < cost {
		return "", fmt.Errorf("not enough money (need %d cr after trade-in)", cost)
	}
	g.Player.Money -= cost
	g.Player.Boat = b.ID
	g.Player.SetBoat(g.Boat()) // carries the installed fittings over
	msg := fmt.Sprintf("You take the helm of your new %s (paid %d cr after trade-in).", b.Name, max(0, cost))
	g.Logf("%s", msg)
	return msg, nil
}
