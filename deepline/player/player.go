// Package player holds the angler's persistent state: money, progression,
// owned gear, bait, the fish hold and the bestiary.
package player

import (
	"errors"
	"math"

	"deepline/equipment"
	"deepline/fishing"
)

// Stats are lifetime counters shown on the status panel.
type Stats struct {
	Casts          int     `json:"casts"`
	Landed         int     `json:"landed"`
	Lost           int     `json:"lost"`
	Snapped        int     `json:"snapped"`
	Earned         int     `json:"earned"`
	BiggestKg      float64 `json:"biggestKg"`
	BiggestSpecies string  `json:"biggestSpecies"`
}

// Player is the angler.
type Player struct {
	Name         string                    `json:"name"`
	Money        int                       `json:"money"`
	XP           int                       `json:"xp"`
	Level        int                       `json:"level"`
	Equipped     map[equipment.Slot]string `json:"equipped"`
	Owned        map[string]bool           `json:"owned"`
	Bait         map[string]int            `json:"bait"`
	Hold         []fishing.Catch           `json:"hold"`
	Boat         string                    `json:"boat"`
	BoatName     string                    `json:"boatName"`
	HoldCapacity int                       `json:"holdCapacity"`
	Fuel         float64                   `json:"fuel"`
	Hull         float64                   `json:"hull"`
	Fittings     map[string]int            `json:"fittings"` // fitting ID -> installed level
	Items        map[string]int            `json:"items"`    // materials and special items
	Leviathans   map[string]*HuntRecord    `json:"leviathans"`
	Bestiary     fishing.Bestiary          `json:"bestiary"`
	Stats        Stats                     `json:"stats"`
}

// Starting kit. These IDs must exist in equipment data (checked by tests).
var StarterGear = map[equipment.Slot]string{
	equipment.SlotRod:  "willow_rod",
	equipment.SlotReel: "tin_reel",
	equipment.SlotLine: "mono_6",
	equipment.SlotHook: "j_hook",
	equipment.SlotBait: "earthworm",
}

// HuntRecord is the player's history with one leviathan.
type HuntRecord struct {
	Attempts  int `json:"attempts"`
	Defeats   int `json:"defeats"`
	FirstDay  int `json:"firstDay"`  // day first defeated (0 = never)
	BestHull  int `json:"bestHull"`  // most hull left after a victory, %
	Sightings int `json:"sightings"` // times it took the lure
}

// Defeated reports whether the leviathan has been beaten.
func (p *Player) Defeated(id string) bool {
	r, ok := p.Leviathans[id]
	return ok && r.Defeats > 0
}

// Hunt returns (creating if needed) the record for a leviathan.
func (p *Player) Hunt(id string) *HuntRecord {
	r, ok := p.Leviathans[id]
	if !ok {
		r = &HuntRecord{}
		p.Leviathans[id] = r
	}
	return r
}

// StarterBoat is the boat every angler begins with.
const StarterBoat = "starter_skiff"

// SetBoat makes b the player's boat, refuelled and fully repaired.
func (p *Player) SetBoat(b *equipment.Boat) {
	p.Boat, p.BoatName, p.HoldCapacity = b.ID, b.Name, b.Hold
	p.Fuel, p.Hull = b.FuelCapacity, b.Hull
}

// New creates a fresh angler with starter gear. The caller sets the boat.
func New(name string) *Player {
	p := &Player{
		Name: name, Money: 50, Level: 1,
		Equipped: map[equipment.Slot]string{}, Owned: map[string]bool{},
		Bait:     map[string]int{"earthworm": 20, "bread_dough": 10},
		BoatName: "Starter Skiff", HoldCapacity: 12,
		Bestiary: fishing.Bestiary{}, Fittings: map[string]int{},
		Items: map[string]int{}, Leviathans: map[string]*HuntRecord{},
	}
	for slot, id := range StarterGear {
		p.Equipped[slot] = id
		if slot != equipment.SlotBait {
			p.Owned[id] = true
		}
	}
	return p
}

// Normalize repairs nil maps after loading an older or partial save.
func (p *Player) Normalize() {
	if p.Equipped == nil {
		p.Equipped = map[equipment.Slot]string{}
	}
	if p.Owned == nil {
		p.Owned = map[string]bool{}
	}
	if p.Bait == nil {
		p.Bait = map[string]int{}
	}
	if p.Bestiary == nil {
		p.Bestiary = fishing.Bestiary{}
	}
	if p.Fittings == nil {
		p.Fittings = map[string]int{}
	}
	if p.Items == nil {
		p.Items = map[string]int{}
	}
	if p.Leviathans == nil {
		p.Leviathans = map[string]*HuntRecord{}
	}
	for slot, id := range StarterGear {
		if p.Equipped[slot] == "" {
			p.Equipped[slot] = id
		}
		if slot != equipment.SlotBait {
			p.Owned[id] = true
		}
	}
	if p.Level < 1 {
		p.Level = 1
	}
	if p.HoldCapacity <= 0 {
		p.HoldCapacity = 12
	}
	if p.BoatName == "" {
		p.BoatName = "Starter Skiff"
	}
}

// XPForLevel is the total XP needed to go from level-1 to level.
func XPForLevel(level int) int {
	// Tuned with cmd/simulate so level gates arrive roughly when a player
	// can afford the gear behind them (Lv3 ~day 2, Lv5 ~day 7, Lv7 ~day 14).
	return int(250 * math.Pow(float64(level), 2.3))
}

// AddXP grants XP and returns how many levels were gained.
func (p *Player) AddXP(n int) int {
	p.XP += n
	gained := 0
	for p.XP >= XPForLevel(p.Level) {
		p.XP -= XPForLevel(p.Level)
		p.Level++
		gained++
	}
	return gained
}

// ErrHoldFull is returned when there is no room for another fish.
var ErrHoldFull = errors.New("the fish hold is full")

// HoldFull reports whether the hold is at capacity.
func (p *Player) HoldFull() bool { return len(p.Hold) >= p.HoldCapacity }

// AddCatch stores a fish in the hold.
func (p *Player) AddCatch(c fishing.Catch) error {
	if p.HoldFull() {
		return ErrHoldFull
	}
	p.Hold = append(p.Hold, c)
	return nil
}

// RemoveCatch removes and returns the fish at index i.
func (p *Player) RemoveCatch(i int) (fishing.Catch, bool) {
	if i < 0 || i >= len(p.Hold) {
		return fishing.Catch{}, false
	}
	c := p.Hold[i]
	p.Hold = append(p.Hold[:i], p.Hold[i+1:]...)
	return c, true
}

// ActiveBait returns the equipped bait ID if the player has any left.
func (p *Player) ActiveBait() (string, bool) {
	id := p.Equipped[equipment.SlotBait]
	return id, id != "" && p.Bait[id] > 0
}

// UseBait consumes one of the equipped bait, if any.
func (p *Player) UseBait() {
	if id, ok := p.ActiveBait(); ok {
		p.Bait[id]--
	}
}
