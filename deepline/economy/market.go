// Package economy implements fish pricing, market demand and shops.
package economy

import (
	"hash/fnv"
	"math"
	"strconv"

	"deepline/fishing"
	"deepline/world"
)

// Market tracks how saturated each species is. Selling a lot of one fish
// drives its price down; demand recovers day by day.
type Market struct {
	Demand map[string]float64 `json:"demand"`
}

// NewMarket creates a market with normal demand for everything.
func NewMarket() *Market { return &Market{Demand: map[string]float64{}} }

const (
	saturationPerSale = 0.06
	minDemand         = 0.45
	recoveryPerDay    = 0.15
	hotMultiplier     = 1.5
	importPremium     = 1.2
)

// DemandFor returns the current saturation multiplier (1 = normal).
func (m *Market) DemandFor(id string) float64 {
	if d, ok := m.Demand[id]; ok {
		return d
	}
	return 1
}

// Fluctuation is the day's deterministic price swing for a species (0.85-1.2).
func Fluctuation(day int, speciesID string) float64 {
	h := fnv.New32a()
	h.Write([]byte(speciesID + "#" + strconv.Itoa(day)))
	return 0.85 + float64(h.Sum32()%1000)/1000*0.35
}

// HotSpecies is the species the market is paying a premium for today.
// Legendaries are excluded; the choice is deterministic per day.
func HotSpecies(codex *fishing.Codex, day int) string {
	var pool []string
	for _, s := range codex.Species {
		if s.Rarity != "legendary" {
			pool = append(pool, s.ID)
		}
	}
	if len(pool) == 0 {
		return ""
	}
	h := fnv.New32a()
	h.Write([]byte("hot#" + strconv.Itoa(day)))
	return pool[h.Sum32()%uint32(len(pool))]
}

// Quote prices a catch for sale today.
func (m *Market) Quote(c fishing.Catch, codex *fishing.Codex, region *world.Region, day int) int {
	s, ok := codex.Get(c.SpeciesID)
	if !ok {
		return 0
	}
	v := s.BaseValue * math.Pow(c.Weight/s.AvgWeight(), 0.7)
	if mut, ok := codex.Mutation(c.Mutation); ok {
		v *= mut.ValueMult
	}
	v *= fishing.ConditionMult(c.Condition)
	v *= region.DemandFor(c.SpeciesID)
	if c.Region != "" && c.Region != region.ID {
		v *= importPremium // fish from far-off waters are a novelty here
	}
	v *= m.DemandFor(c.SpeciesID)
	v *= Fluctuation(day, c.SpeciesID)
	if HotSpecies(codex, day) == c.SpeciesID {
		v *= hotMultiplier
	}
	return max(1, int(math.Round(v)))
}

// RecordSale saturates demand for the sold species.
func (m *Market) RecordSale(speciesID string) {
	m.Demand[speciesID] = math.Max(minDemand, m.DemandFor(speciesID)-saturationPerSale)
}

// NewDays lets demand recover after time passes.
func (m *Market) NewDays(days int) {
	for id, d := range m.Demand {
		d = math.Min(1, d+recoveryPerDay*float64(days))
		if d >= 1 {
			delete(m.Demand, id)
		} else {
			m.Demand[id] = d
		}
	}
}
