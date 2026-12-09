package equipment

import "fmt"

// Fitting stats.
const (
	StatFuel  = "fuel"  // multiplies fuel capacity by (1+value)
	StatHold  = "hold"  // adds value fish to the hold
	StatHull  = "hull"  // multiplies hull by (1+value)
	StatSpeed = "speed" // adds value knots
	StatSight = "sight" // adds value tiles of sight
	StatSonar = "sonar" // widens the casting sonar band by (1+value)
)

// FittingLevel is one purchasable upgrade step.
type FittingLevel struct {
	Price    int     `json:"price"`
	MinLevel int     `json:"minLevel"`
	Value    float64 `json:"value"`
}

// Fitting is a ship upgrade installed by a shipwright. Fittings stay with
// the captain and are moved to any new boat.
type Fitting struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Stat        string         `json:"stat"`
	Description string         `json:"description"`
	Levels      []FittingLevel `json:"levels"`
}

// Effect describes a fitting's effect at a level (1-based).
func (f *Fitting) Effect(level int) string {
	if level < 1 || level > len(f.Levels) {
		return "not fitted"
	}
	v := f.Levels[level-1].Value
	switch f.Stat {
	case StatFuel:
		return fmt.Sprintf("+%.0f%% fuel capacity", v*100)
	case StatHold:
		return fmt.Sprintf("+%.0f hold", v)
	case StatHull:
		return fmt.Sprintf("+%.0f%% hull", v*100)
	case StatSpeed:
		return fmt.Sprintf("+%.0f kn", v)
	case StatSight:
		return fmt.Sprintf("+%.0f sight", v)
	case StatSonar:
		return fmt.Sprintf("+%.0f%% sonar band", v*100)
	}
	return ""
}

func (c *Catalog) indexFittings() error {
	seen := map[string]bool{}
	valid := map[string]bool{StatFuel: true, StatHold: true, StatHull: true, StatSpeed: true, StatSight: true, StatSonar: true}
	for _, f := range c.Fittings {
		if f.ID == "" || seen[f.ID] {
			return fmt.Errorf("fitting: missing or duplicate id %q", f.ID)
		}
		seen[f.ID] = true
		if !valid[f.Stat] || len(f.Levels) == 0 {
			return fmt.Errorf("fitting %q: unknown stat %q or no levels", f.ID, f.Stat)
		}
	}
	return nil
}

// Fitting returns a fitting by ID.
func (c *Catalog) Fitting(id string) (*Fitting, bool) {
	for i := range c.Fittings {
		if c.Fittings[i].ID == id {
			return &c.Fittings[i], true
		}
	}
	return nil, false
}

// Fitted returns a copy of boat b with the installed fittings applied
// (levels maps fitting ID to installed level).
func (c *Catalog) Fitted(b *Boat, levels map[string]int) Boat {
	out := *b
	for _, f := range c.Fittings {
		lvl := levels[f.ID]
		if lvl < 1 || lvl > len(f.Levels) {
			continue
		}
		v := f.Levels[lvl-1].Value
		switch f.Stat {
		case StatFuel:
			out.FuelCapacity *= 1 + v
		case StatHold:
			out.Hold += int(v)
		case StatHull:
			out.Hull *= 1 + v
		case StatSpeed:
			out.Speed += v
		case StatSight:
			out.Sight += int(v)
		}
	}
	return out
}

// SonarMult returns the sonar band multiplier from installed fittings.
func (c *Catalog) SonarMult(levels map[string]int) float64 {
	m := 1.0
	for _, f := range c.Fittings {
		if lvl := levels[f.ID]; f.Stat == StatSonar && lvl >= 1 && lvl <= len(f.Levels) {
			m += f.Levels[lvl-1].Value
		}
	}
	return m
}
