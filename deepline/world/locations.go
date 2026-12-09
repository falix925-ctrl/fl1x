// Package world models geography, navigation, time and weather.
package world

import (
	"encoding/json"
	"fmt"
	"slices"
	"unicode/utf8"
)

// Port services a region can offer.
const (
	ServiceMarket     = "market"
	ServiceTackle     = "tackle"
	ServiceFuel       = "fuel"
	ServiceShipwright = "shipwright"
	ServiceBoats      = "boats"
	ServiceWorkshop   = "workshop"
)

// Requirements gate access to a fishing spot.
type Requirements struct {
	LineLength float64 `json:"lineLength,omitempty"`
}

// Spot is a fishing location inside a region.
type Spot struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Marker       string       `json:"marker"`
	Habitat      string       `json:"habitat"`
	Depth        [2]float64   `json:"depth"`
	CastDistance [2]float64   `json:"castDistance"`
	Requires     Requirements `json:"requires"`
	Description  string       `json:"description"`
}

// Region is a fishing ground on the world chart with its own local map,
// spots, climate and (optionally) port services.
type Region struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Marker      string             `json:"marker"`
	Pos         [2]int             `json:"pos"`
	Radius      int                `json:"radius"`
	Description string             `json:"description"`
	Rumour      string             `json:"rumour"`
	Services    []string           `json:"services"`
	FuelPrice   float64            `json:"fuelPrice"`
	RepairPrice float64            `json:"repairPrice"`
	Weather     map[string]float64 `json:"weather"`
	Demand      map[string]float64 `json:"demand"`
	Map         []string           `json:"map"`
	Spots       []Spot             `json:"spots"`
}

// Point returns the region's centre on the world chart.
func (r *Region) Point() Point { return Point{r.Pos[0], r.Pos[1]} }

// Contains reports whether p lies within the region's waters.
func (r *Region) Contains(p Point) bool {
	dx, dy := p.X-r.Pos[0], p.Y-r.Pos[1]
	return dx*dx+dy*dy <= r.Radius*r.Radius
}

// Has reports whether the region offers a port service.
func (r *Region) Has(service string) bool { return slices.Contains(r.Services, service) }

// Spot returns the spot with the given ID.
func (r *Region) Spot(id string) (*Spot, bool) {
	for i := range r.Spots {
		if r.Spots[i].ID == id {
			return &r.Spots[i], true
		}
	}
	return nil, false
}

// DemandFor returns the regional price multiplier for a species (default 1).
func (r *Region) DemandFor(speciesID string) float64 {
	if d, ok := r.Demand[speciesID]; ok && d > 0 {
		return d
	}
	return 1
}

// Atlas holds all world content.
type Atlas struct {
	Weather []WeatherType `json:"weather"`
	Regions []Region      `json:"regions"`
	Chart   *Chart        `json:"-"`
}

// LoadAtlas parses and validates location and world-chart data.
func LoadAtlas(locations, chart []byte) (*Atlas, error) {
	var a Atlas
	if err := json.Unmarshal(locations, &a); err != nil {
		return nil, fmt.Errorf("parse locations: %w", err)
	}
	c, err := LoadChart(chart)
	if err != nil {
		return nil, err
	}
	a.Chart = c
	if len(a.Weather) == 0 || len(a.Regions) == 0 {
		return nil, fmt.Errorf("locations: need at least one weather type and region")
	}
	weather := map[string]bool{}
	for _, w := range a.Weather {
		weather[w.ID] = true
	}
	ids := map[string]bool{}
	for _, r := range a.Regions {
		if ids[r.ID] {
			return nil, fmt.Errorf("duplicate region %q", r.ID)
		}
		ids[r.ID] = true
		if len(r.Spots) == 0 {
			return nil, fmt.Errorf("region %q has no spots", r.ID)
		}
		if p := r.Point(); !c.InBounds(p) || c.TerrainAt(p).MinTier > 10 {
			return nil, fmt.Errorf("region %q must sit on navigable water", r.ID)
		}
		if r.Radius < 1 {
			return nil, fmt.Errorf("region %q needs a radius of at least 1", r.ID)
		}
		if len(r.Weather) == 0 {
			return nil, fmt.Errorf("region %q has no climate", r.ID)
		}
		for id := range r.Weather {
			if !weather[id] {
				return nil, fmt.Errorf("region %q references unknown weather %q", r.ID, id)
			}
		}
		if r.Has(ServiceFuel) && r.FuelPrice <= 0 {
			return nil, fmt.Errorf("region %q sells fuel but has no fuelPrice", r.ID)
		}
		if r.Has(ServiceShipwright) && r.RepairPrice <= 0 {
			return nil, fmt.Errorf("region %q has a shipwright but no repairPrice", r.ID)
		}
		if len(r.Map) > 0 {
			width := utf8.RuneCountInString(r.Map[0])
			for i, row := range r.Map {
				if utf8.RuneCountInString(row) != width {
					return nil, fmt.Errorf("region %q map row %d has width %d, want %d", r.ID, i, utf8.RuneCountInString(row), width)
				}
			}
		}
		for _, s := range r.Spots {
			if s.Depth[0] <= 0 || s.Depth[1] <= s.Depth[0] {
				return nil, fmt.Errorf("spot %q has invalid depth range", s.ID)
			}
			if s.CastDistance[1] <= s.CastDistance[0] {
				return nil, fmt.Errorf("spot %q has invalid cast distance", s.ID)
			}
		}
	}
	return &a, nil
}

// Region returns a region by ID.
func (a *Atlas) Region(id string) (*Region, bool) {
	for i := range a.Regions {
		if a.Regions[i].ID == id {
			return &a.Regions[i], true
		}
	}
	return nil, false
}

// RegionAt returns the region whose waters contain p.
func (a *Atlas) RegionAt(p Point) (*Region, bool) {
	for i := range a.Regions {
		if a.Regions[i].Contains(p) {
			return &a.Regions[i], true
		}
	}
	return nil, false
}

// Nearest returns the region closest to p (used for climate at sea).
func (a *Atlas) Nearest(p Point) *Region {
	best, bestD := &a.Regions[0], -1.0
	for i := range a.Regions {
		d := a.Chart.DistanceNm(p, a.Regions[i].Point())
		if bestD < 0 || d < bestD {
			best, bestD = &a.Regions[i], d
		}
	}
	return best
}

// WeatherType returns a weather definition by ID, falling back to the first.
func (a *Atlas) WeatherType(id string) *WeatherType {
	for i := range a.Weather {
		if a.Weather[i].ID == id {
			return &a.Weather[i]
		}
	}
	return &a.Weather[0]
}
