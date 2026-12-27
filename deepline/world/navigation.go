package world

import "math"

// Vessel holds the boat figures that matter for one leg of a voyage.
type Vessel struct {
	Tier     int
	Speed    float64 // knots in calm water
	FuelBurn float64 // litres per nautical mile
	Armor    float64 // storm damage multiplier
	HullFrac float64 // current hull integrity, 0..1
}

// Burn is the fuel use in litres per nautical mile in the given weather:
// heavy seas burn more.
func (v Vessel) Burn(w *WeatherType) float64 {
	if w.HullDamage > 0 {
		return v.FuelBurn * 1.3
	}
	return v.FuelBurn
}

// Leg is the cost of moving one tile.
type Leg struct {
	Nm         float64
	Knots      float64 // speed over ground
	Minutes    int
	Fuel       float64
	HullDamage float64
	Current    *Current
}

// minKnots stops a strong head current from pinning a boat in place.
const minKnots = 2

// Leg computes the cost of moving from a to the adjacent tile b. Currents
// help or hinder depending on heading; weather slows the boat, burns more
// fuel in heavy seas and storms damage the hull. A badly damaged hull is
// slower.
func (c *Chart) Leg(a, b Point, v Vessel, w *WeatherType) Leg {
	nm := c.StepNm(a, b)
	dx, dy := float64(b.X-a.X), float64(b.Y-a.Y)
	l := math.Hypot(dx, dy)
	ux, uy := dx/l, dy/l

	speed := v.Speed * w.SpeedMult
	if v.HullFrac < 0.3 {
		speed *= 0.7
	}
	leg := Leg{Nm: nm}
	if cur, ok := c.CurrentAt(a); ok {
		leg.Current = cur
		speed += cur.Vector[0]*ux + cur.Vector[1]*uy
	}
	leg.Knots = math.Max(minKnots, speed)
	leg.Minutes = max(1, int(math.Round(nm/leg.Knots*60)))
	leg.Fuel = nm * v.Burn(w)
	leg.HullDamage = w.HullDamage * v.Armor
	return leg
}

// RouteCost sums the legs of a path starting at from, assuming the given
// weather holds the whole way.
func (c *Chart) RouteCost(from Point, path []Point, v Vessel, w *WeatherType) (nm float64, minutes int, fuel float64) {
	cur := from
	for _, p := range path {
		leg := c.Leg(cur, p, v, w)
		nm += leg.Nm
		minutes += leg.Minutes
		fuel += leg.Fuel
		cur = p
	}
	return nm, minutes, fuel
}
