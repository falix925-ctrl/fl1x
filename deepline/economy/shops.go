package economy

import (
	"errors"
	"fmt"
	"math"

	"deepline/equipment"
	"deepline/player"
)

var (
	ErrFunds    = errors.New("not enough money")
	ErrLevel    = errors.New("angler level too low")
	ErrOwned    = errors.New("already owned")
	ErrNotOwned = errors.New("not owned")
	ErrUnknown  = errors.New("unknown item")
)

func findItem(cat *equipment.Catalog, slot equipment.Slot, id string) (equipment.Base, bool) {
	for _, it := range cat.Items(slot) {
		if it.ID == id {
			return it, true
		}
	}
	return equipment.Base{}, false
}

// Price applies a discount (0..1) to a list price.
func Price(list int, discount float64) int {
	return int(math.Round(float64(list) * (1 - discount)))
}

// Buy purchases an item at a discount (0..1). Gear is equipped immediately;
// bait adds a pack.
func Buy(p *player.Player, cat *equipment.Catalog, slot equipment.Slot, id string, discount float64) (string, error) {
	it, ok := findItem(cat, slot, id)
	if !ok {
		return "", ErrUnknown
	}
	if it.CraftOnly {
		return "", fmt.Errorf("%s can only be crafted at a workshop", it.Name)
	}
	it.Price = Price(it.Price, discount)
	if p.Level < it.MinLevel {
		return "", fmt.Errorf("%w (requires level %d)", ErrLevel, it.MinLevel)
	}
	if slot != equipment.SlotBait && p.Owned[id] {
		return "", ErrOwned
	}
	if p.Money < it.Price {
		return "", fmt.Errorf("%w (need %d cr)", ErrFunds, it.Price)
	}
	p.Money -= it.Price
	if slot == equipment.SlotBait {
		b, _ := cat.Bait(id)
		p.Bait[id] += b.PackSize
		return fmt.Sprintf("Bought %d x %s.", b.PackSize, it.Name), nil
	}
	p.Owned[id] = true
	p.Equipped[slot] = id
	return fmt.Sprintf("Bought and equipped %s.", it.Name), nil
}

// Equip switches the equipped item in a slot to one the player owns.
func Equip(p *player.Player, cat *equipment.Catalog, slot equipment.Slot, id string) error {
	if _, ok := findItem(cat, slot, id); !ok {
		return ErrUnknown
	}
	if slot == equipment.SlotBait {
		if p.Bait[id] <= 0 {
			return ErrNotOwned
		}
	} else if !p.Owned[id] {
		return ErrNotOwned
	}
	p.Equipped[slot] = id
	return nil
}
