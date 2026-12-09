// Package fishing contains species definitions, spawn rules, the interactive
// fishing encounter and the bestiary.
package fishing

import (
	"encoding/json"
	"fmt"
	"slices"
)

// Rarity is a tier with a base spawn weight and XP reward.
type Rarity struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Weight float64 `json:"weight"`
	XP     int     `json:"xp"`
}

// Mutation is a rare variant that can apply to any catch.
type Mutation struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Chance     float64  `json:"chance"`
	ValueMult  float64  `json:"valueMult"`
	WeightMult float64  `json:"weightMult"`
	Times      []string `json:"times,omitempty"` // empty = any time
}

// Temperament weights how often a fish picks each fight behaviour.
type Temperament struct {
	Rest   float64 `json:"rest"`
	Swim   float64 `json:"swim"`
	Run    float64 `json:"run"`
	Dive   float64 `json:"dive"`
	Thrash float64 `json:"thrash"`
}

// Species is a fish definition.
type Species struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Scientific  string      `json:"scientific"`
	Rarity      string      `json:"rarity"`
	Weight      [2]float64  `json:"weight"` // kg
	Length      [2]float64  `json:"length"` // cm
	Depth       [2]float64  `json:"depth"`  // m
	Habitats    []string    `json:"habitats"`
	Diet        []string    `json:"diet"`
	Weather     []string    `json:"weather,omitempty"` // preferred weather; empty = any
	Times       []string    `json:"times,omitempty"`   // preferred times; empty = any
	BaseValue   float64     `json:"baseValue"`
	Strength    float64     `json:"strength"`
	Stamina     float64     `json:"stamina"`
	HookWindow  float64     `json:"hookWindow"` // seconds to strike after a bite
	Temperament Temperament `json:"temperament"`
	Description string      `json:"description"`
	Hint        string      `json:"hint"`
}

// AvgWeight is the midpoint of the species' weight range.
func (s *Species) AvgWeight() float64 { return (s.Weight[0] + s.Weight[1]) / 2 }

// Codex is the loaded species database.
type Codex struct {
	Rarities  []Rarity   `json:"rarities"`
	Mutations []Mutation `json:"mutations"`
	Species   []Species  `json:"species"`

	byID     map[string]*Species
	rarities map[string]*Rarity
}

// LoadCodex parses and validates species data.
func LoadCodex(raw []byte) (*Codex, error) {
	var c Codex
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("parse species: %w", err)
	}
	c.byID = map[string]*Species{}
	c.rarities = map[string]*Rarity{}
	for i := range c.Rarities {
		c.rarities[c.Rarities[i].ID] = &c.Rarities[i]
	}
	for i := range c.Species {
		s := &c.Species[i]
		if s.ID == "" || c.byID[s.ID] != nil {
			return nil, fmt.Errorf("species: missing or duplicate id %q", s.ID)
		}
		if _, ok := c.rarities[s.Rarity]; !ok {
			return nil, fmt.Errorf("species %q: unknown rarity %q", s.ID, s.Rarity)
		}
		if s.Weight[0] <= 0 || s.Weight[1] < s.Weight[0] || s.Length[1] < s.Length[0] || s.Depth[1] < s.Depth[0] {
			return nil, fmt.Errorf("species %q: invalid ranges", s.ID)
		}
		if s.Strength <= 0 || s.Stamina <= 0 || s.HookWindow <= 0 {
			return nil, fmt.Errorf("species %q: strength, stamina and hookWindow must be positive", s.ID)
		}
		t := s.Temperament
		if t.Rest+t.Swim+t.Run+t.Dive+t.Thrash <= 0 {
			return nil, fmt.Errorf("species %q: temperament weights are all zero", s.ID)
		}
		c.byID[s.ID] = s
	}
	return &c, nil
}

// Get returns a species by ID.
func (c *Codex) Get(id string) (*Species, bool) { s, ok := c.byID[id]; return s, ok }

// Rarity returns a rarity tier by ID.
func (c *Codex) Rarity(id string) *Rarity {
	if r, ok := c.rarities[id]; ok {
		return r
	}
	return &Rarity{ID: id, Name: id, Weight: 1}
}

// RarityRank orders rarities from most common (0) upward.
func (c *Codex) RarityRank(id string) int {
	return slices.IndexFunc(c.Rarities, func(r Rarity) bool { return r.ID == id })
}

// Mutation returns a mutation by ID.
func (c *Codex) Mutation(id string) (*Mutation, bool) {
	for i := range c.Mutations {
		if c.Mutations[i].ID == id {
			return &c.Mutations[i], true
		}
	}
	return nil, false
}
