package economy

import (
	"encoding/json"
	"fmt"
)

// Material is a rare crafting ingredient.
type Material struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Drop gives a material when a matching fish is landed. Match by species,
// or by rarity when species is empty.
type Drop struct {
	Species  string  `json:"species,omitempty"`
	Rarity   string  `json:"rarity,omitempty"`
	Material string  `json:"material"`
	Chance   float64 `json:"chance"`
}

// Recipe turns materials and money into gear (owned equipment) or items
// (stash counts such as chum).
type Recipe struct {
	ID          string         `json:"id"`
	Kind        string         `json:"kind"` // "gear" or "item"
	Slot        string         `json:"slot,omitempty"`
	Result      string         `json:"result"`
	Count       int            `json:"count"`
	Price       int            `json:"price"`
	Inputs      map[string]int `json:"inputs"`
	Description string         `json:"description"`
}

// Workshop holds all crafting data.
type Workshop struct {
	Materials []Material `json:"materials"`
	Items     []Material `json:"items"`
	Drops     []Drop     `json:"drops"`
	Recipes   []Recipe   `json:"recipes"`
}

// LoadWorkshop parses crafting data and checks internal references.
func LoadWorkshop(raw []byte) (*Workshop, error) {
	var w Workshop
	if err := json.Unmarshal(raw, &w); err != nil {
		return nil, fmt.Errorf("parse crafting: %w", err)
	}
	known := map[string]bool{}
	for _, m := range append(append([]Material{}, w.Materials...), w.Items...) {
		if m.ID == "" || known[m.ID] {
			return nil, fmt.Errorf("crafting: missing or duplicate id %q", m.ID)
		}
		known[m.ID] = true
	}
	for _, d := range w.Drops {
		if !known[d.Material] || d.Chance <= 0 || d.Chance > 1 || (d.Species == "" && d.Rarity == "") {
			return nil, fmt.Errorf("crafting: invalid drop %+v", d)
		}
	}
	for _, r := range w.Recipes {
		if r.Kind != "gear" && r.Kind != "item" {
			return nil, fmt.Errorf("recipe %q: kind must be gear or item", r.ID)
		}
		if r.Kind == "item" && !known[r.Result] {
			return nil, fmt.Errorf("recipe %q: unknown result %q", r.ID, r.Result)
		}
		if r.Count <= 0 || len(r.Inputs) == 0 {
			return nil, fmt.Errorf("recipe %q: needs a count and inputs", r.ID)
		}
		for id := range r.Inputs {
			if !known[id] {
				return nil, fmt.Errorf("recipe %q: unknown input %q", r.ID, id)
			}
		}
	}
	return &w, nil
}

// Name returns the display name of a material or item.
func (w *Workshop) Name(id string) string {
	for _, m := range append(append([]Material{}, w.Materials...), w.Items...) {
		if m.ID == id {
			return m.Name
		}
	}
	return id
}

// Recipe returns a recipe by ID.
func (w *Workshop) Recipe(id string) (*Recipe, bool) {
	for i := range w.Recipes {
		if w.Recipes[i].ID == id {
			return &w.Recipes[i], true
		}
	}
	return nil, false
}
