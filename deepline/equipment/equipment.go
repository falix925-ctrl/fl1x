// Package equipment defines fishing gear and loads it from data.
package equipment

import (
	"encoding/json"
	"fmt"
)

// Slot identifies an equipment slot.
type Slot string

const (
	SlotRod  Slot = "rod"
	SlotReel Slot = "reel"
	SlotLine Slot = "line"
	SlotHook Slot = "hook"
	SlotBait Slot = "bait"
)

// Slots lists the shop/equipment categories in display order.
var Slots = []Slot{SlotRod, SlotReel, SlotLine, SlotHook, SlotBait}

// Title returns a human-readable slot name.
func (s Slot) Title() string {
	switch s {
	case SlotRod:
		return "Rods"
	case SlotReel:
		return "Reels"
	case SlotLine:
		return "Lines"
	case SlotHook:
		return "Hooks"
	case SlotBait:
		return "Bait"
	}
	return string(s)
}

// Base holds fields every purchasable item shares.
type Base struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Price       int    `json:"price"`
	MinLevel    int    `json:"minLevel"`
	CraftOnly   bool   `json:"craftOnly,omitempty"` // made at a workshop, never sold
	Description string `json:"description"`
}

// Rod: Power speeds up fish fatigue; Control dampens tension spikes.
type Rod struct {
	Base
	Power   float64 `json:"power"`
	Control float64 `json:"control"`
}

// Reel: Speed is metres retrieved per second per reel level; Power is force
// applied per reel level; Drag is the tension fraction at which line slips;
// DragQuality (0..1) is how smoothly the drag absorbs surges.
type Reel struct {
	Base
	Speed       float64 `json:"speed"`
	Power       float64 `json:"power"`
	Drag        float64 `json:"drag"`
	DragQuality float64 `json:"dragQuality"`
}

// Line: Strength in kg of force, Length in metres.
type Line struct {
	Base
	Strength float64 `json:"strength"`
	Length   float64 `json:"length"`
}

// Hook: Hookset widens the bite reaction window; Retention reduces the chance
// of a slack line letting the fish shake free.
type Hook struct {
	Base
	Hookset   float64 `json:"hookset"`
	Retention float64 `json:"retention"`
}

// Bait is a consumable sold in packs.
type Bait struct {
	Base
	PackSize    int      `json:"packSize"`
	Attracts    []string `json:"attracts"`
	RarityBonus float64  `json:"rarityBonus"`
}

// Catalog holds every gear definition, indexed by ID.
type Catalog struct {
	Rods     []Rod     `json:"rods"`
	Reels    []Reel    `json:"reels"`
	Lines    []Line    `json:"lines"`
	Hooks    []Hook    `json:"hooks"`
	Baits    []Bait    `json:"baits"`
	Boats    []Boat    `json:"boats"`
	Fittings []Fitting `json:"fittings"`

	boats map[string]*Boat
	rods  map[string]*Rod
	reels map[string]*Reel
	lines map[string]*Line
	hooks map[string]*Hook
	baits map[string]*Bait
}

// Load parses equipment JSON and validates it.
func Load(raw []byte) (*Catalog, error) {
	var c Catalog
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("parse equipment: %w", err)
	}
	c.rods = map[string]*Rod{}
	c.reels = map[string]*Reel{}
	c.lines = map[string]*Line{}
	c.hooks = map[string]*Hook{}
	c.baits = map[string]*Bait{}
	seen := map[string]bool{}
	check := func(b Base) error {
		if b.ID == "" || seen[b.ID] {
			return fmt.Errorf("equipment: missing or duplicate id %q", b.ID)
		}
		seen[b.ID] = true
		return nil
	}
	for i := range c.Rods {
		if err := check(c.Rods[i].Base); err != nil {
			return nil, err
		}
		c.rods[c.Rods[i].ID] = &c.Rods[i]
	}
	for i := range c.Reels {
		if err := check(c.Reels[i].Base); err != nil {
			return nil, err
		}
		c.reels[c.Reels[i].ID] = &c.Reels[i]
	}
	for i := range c.Lines {
		if err := check(c.Lines[i].Base); err != nil {
			return nil, err
		}
		c.lines[c.Lines[i].ID] = &c.Lines[i]
	}
	for i := range c.Hooks {
		if err := check(c.Hooks[i].Base); err != nil {
			return nil, err
		}
		c.hooks[c.Hooks[i].ID] = &c.Hooks[i]
	}
	for i := range c.Baits {
		if err := check(c.Baits[i].Base); err != nil {
			return nil, err
		}
		if c.Baits[i].PackSize <= 0 {
			return nil, fmt.Errorf("bait %q: packSize must be positive", c.Baits[i].ID)
		}
		c.baits[c.Baits[i].ID] = &c.Baits[i]
	}
	if err := c.indexBoats(seen); err != nil {
		return nil, err
	}
	if err := c.indexFittings(); err != nil {
		return nil, err
	}
	if len(c.Rods) == 0 || len(c.Reels) == 0 || len(c.Lines) == 0 || len(c.Hooks) == 0 {
		return nil, fmt.Errorf("equipment: every gear slot needs at least one item")
	}
	return &c, nil
}

func (c *Catalog) Rod(id string) (*Rod, bool)   { r, ok := c.rods[id]; return r, ok }
func (c *Catalog) Reel(id string) (*Reel, bool) { r, ok := c.reels[id]; return r, ok }
func (c *Catalog) Line(id string) (*Line, bool) { r, ok := c.lines[id]; return r, ok }
func (c *Catalog) Hook(id string) (*Hook, bool) { r, ok := c.hooks[id]; return r, ok }
func (c *Catalog) Bait(id string) (*Bait, bool) { r, ok := c.baits[id]; return r, ok }

// Items returns the shared base info for every item in a slot, in data order.
func (c *Catalog) Items(s Slot) []Base {
	var out []Base
	switch s {
	case SlotRod:
		for _, x := range c.Rods {
			out = append(out, x.Base)
		}
	case SlotReel:
		for _, x := range c.Reels {
			out = append(out, x.Base)
		}
	case SlotLine:
		for _, x := range c.Lines {
			out = append(out, x.Base)
		}
	case SlotHook:
		for _, x := range c.Hooks {
			out = append(out, x.Base)
		}
	case SlotBait:
		for _, x := range c.Baits {
			out = append(out, x.Base)
		}
	}
	return out
}

// StatLine summarises an item's stats for display.
func (c *Catalog) StatLine(s Slot, id string) string {
	switch s {
	case SlotRod:
		if r, ok := c.Rod(id); ok {
			return fmt.Sprintf("Power %.2f  Control %.2f", r.Power, r.Control)
		}
	case SlotReel:
		if r, ok := c.Reel(id); ok {
			return fmt.Sprintf("Speed %.1f  Winch %.1f  Drag %.0f%%", r.Speed, r.Power, r.DragQuality*100)
		}
	case SlotLine:
		if l, ok := c.Line(id); ok {
			return fmt.Sprintf("Strength %.0fkg  Length %.0fm", l.Strength, l.Length)
		}
	case SlotHook:
		if h, ok := c.Hook(id); ok {
			return fmt.Sprintf("Hookset x%.2f  Retention x%.2f", h.Hookset, h.Retention)
		}
	case SlotBait:
		if b, ok := c.Bait(id); ok {
			return fmt.Sprintf("x%d  Attracts: %v  Rarity +%.0f%%", b.PackSize, b.Attracts, b.RarityBonus*100)
		}
	}
	return ""
}

// Tackle is the equipped gear used for one fishing attempt.
type Tackle struct {
	Rod  *Rod
	Reel *Reel
	Line *Line
	Hook *Hook
	Bait *Bait // nil means a bare hook
}
