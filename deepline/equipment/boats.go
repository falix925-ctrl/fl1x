package equipment

import "fmt"

// Boat determines where the player can sail and how far.
//   - Tier gates terrain (coastal / open ocean / pack ice).
//   - Speed is in knots; FuelCapacity in litres; FuelBurn in litres per nm.
//   - Hold is fish capacity; Hull is maximum hull integrity.
//   - Armor multiplies storm damage (lower is tougher); Sight adds to
//     discovery range in tiles.
type Boat struct {
	Base
	Tier         int     `json:"tier"`
	Speed        float64 `json:"speed"`
	FuelCapacity float64 `json:"fuelCapacity"`
	FuelBurn     float64 `json:"fuelBurn"`
	Hold         int     `json:"hold"`
	Hull         float64 `json:"hull"`
	Armor        float64 `json:"armor"`
	Sight        int     `json:"sight"`
}

// Range is how far a full tank goes, in nautical miles.
func (b *Boat) Range() float64 { return b.FuelCapacity / b.FuelBurn }

// StatLine summarises a boat.
func (b *Boat) StatLine() string {
	return fmt.Sprintf("Tier %d  %.0fkn  Tank %.0fL (%.0fnm)  Hold %d  Hull %.0f", b.Tier, b.Speed, b.FuelCapacity, b.Range(), b.Hold, b.Hull)
}

func (c *Catalog) indexBoats(seen map[string]bool) error {
	c.boats = map[string]*Boat{}
	for i := range c.Boats {
		b := &c.Boats[i]
		if b.ID == "" || seen[b.ID] {
			return fmt.Errorf("boat: missing or duplicate id %q", b.ID)
		}
		seen[b.ID] = true
		if b.Tier < 1 || b.Speed <= 0 || b.FuelCapacity <= 0 || b.FuelBurn <= 0 || b.Hold <= 0 || b.Hull <= 0 {
			return fmt.Errorf("boat %q: tier, speed, fuel, hold and hull must be positive", b.ID)
		}
		c.boats[b.ID] = b
	}
	if len(c.Boats) == 0 {
		return fmt.Errorf("equipment: at least one boat is required")
	}
	return nil
}

// Boat returns a boat by ID.
func (c *Catalog) Boat(id string) (*Boat, bool) { b, ok := c.boats[id]; return b, ok }
