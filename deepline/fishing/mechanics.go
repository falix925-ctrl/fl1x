package fishing

import (
	"math"
	"math/rand/v2"
	"slices"

	"deepline/equipment"
)

// Conditions describe everything about a cast that influences what bites.
type Conditions struct {
	Habitat   string
	Depth     float64
	Weather   string
	TimeOfDay string
	Bait      *equipment.Bait // nil = bare hook
	SonarHit  bool            // cast landed inside the sonar's fish-activity band
	Level     int
}

// Candidate is a species and its relative chance of biting.
type Candidate struct {
	Species *Species
	Weight  float64
}

// SpawnWeights returns every species that could bite under the conditions,
// with relative weights. Species outside their habitat or depth never appear.
func (c *Codex) SpawnWeights(cond Conditions) []Candidate {
	var out []Candidate
	for i := range c.Species {
		s := &c.Species[i]
		if !slices.Contains(s.Habitats, cond.Habitat) {
			continue
		}
		w := c.Rarity(s.Rarity).Weight
		w *= depthFactor(s, cond.Depth)
		w *= preferenceFactor(s.Weather, cond.Weather, 2.0, 0.12)
		w *= preferenceFactor(s.Times, cond.TimeOfDay, 2.0, 0.10)
		w *= baitFactor(s, cond.Bait)
		// Bait, sonar and experience improve the odds of rare and epic fish,
		// but legendaries stay a matter of being in the right place at the
		// right time, so they can't be farmed.
		if rank := c.RarityRank(s.Rarity); rank > 0 && rank < len(c.Rarities)-1 {
			bonus := float64(cond.Level-1) * 0.03
			if cond.Bait != nil {
				bonus += cond.Bait.RarityBonus
			}
			if cond.SonarHit {
				bonus += 0.4
			}
			w *= 1 + bonus
		}
		if w > 0 {
			out = append(out, Candidate{Species: s, Weight: w})
		}
	}
	return out
}

// EmptyWater is the weight of "nothing interested" competing with every
// species. Where conditions suit the local fish their weights swamp it; in
// the wrong place, time or weather it wins, so bad conditions mean fewer
// bites rather than the same fish at the same rate.
const EmptyWater = 4.0

// PickSpecies chooses which fish takes the bait, if any.
func (c *Codex) PickSpecies(cond Conditions, rng *rand.Rand) (*Species, bool) {
	cands := c.SpawnWeights(cond)
	total := 0.0
	for _, cd := range cands {
		total += cd.Weight
	}
	if total <= 0 || rng.Float64()*(total+EmptyWater) >= total {
		return nil, false
	}
	r := rng.Float64() * total
	for _, cd := range cands {
		r -= cd.Weight
		if r <= 0 {
			return cd.Species, true
		}
	}
	return cands[len(cands)-1].Species, true
}

// BaitMatches reports whether the bait appeals to the species' diet.
func BaitMatches(s *Species, b *equipment.Bait) bool {
	if b == nil {
		return false
	}
	for _, a := range b.Attracts {
		if slices.Contains(s.Diet, a) {
			return true
		}
	}
	return false
}

// depthFactor is 1 inside the preferred range and falls off quickly outside.
func depthFactor(s *Species, depth float64) float64 {
	lo, hi := s.Depth[0], s.Depth[1]
	if depth >= lo && depth <= hi {
		return 1
	}
	span := math.Max(hi-lo, 2)
	var miss float64
	if depth < lo {
		miss = (lo - depth) / span
	} else {
		miss = (depth - hi) / span
	}
	if miss > 0.5 {
		return 0
	}
	return 0.25 * (1 - miss*2)
}

// preferenceFactor rewards matching a preference list and penalises missing
// it. An empty list means the species has no preference.
func preferenceFactor(prefs []string, current string, match, miss float64) float64 {
	if len(prefs) == 0 {
		return 1
	}
	if slices.Contains(prefs, current) {
		return match
	}
	return miss
}

func baitFactor(s *Species, b *equipment.Bait) float64 {
	if b == nil {
		return 0.35
	}
	if BaitMatches(s, b) {
		return 2.5
	}
	return 0.3
}

// WaitSeconds is how long until a fish bites. Good bait, a sonar hit and
// favourable weather and tide shorten the wait.
func WaitSeconds(s *Species, cond Conditions, weatherMult, tideMult float64, rng *rand.Rand) float64 {
	t := 3.0 + rng.Float64()*7.0
	t *= weatherMult * tideMult
	if cond.SonarHit {
		t *= 0.6
	}
	if s != nil && BaitMatches(s, cond.Bait) {
		t *= 0.8
	}
	if cond.Bait == nil {
		t *= 1.4
	}
	return math.Max(t, 1.5)
}

// Catch is a landed fish.
type Catch struct {
	SpeciesID string  `json:"species"`
	Weight    float64 `json:"weight"`
	Length    float64 `json:"length"`
	Mutation  string  `json:"mutation,omitempty"`
	Condition string  `json:"condition"`
	Day       int     `json:"day"`
	Region    string  `json:"region"`
	Spot      string  `json:"spot"`
}

// Fish conditions, set by how cleanly the fight went.
const (
	ConditionPristine = "Pristine"
	ConditionGood     = "Good"
	ConditionWorn     = "Worn"
)

// ConditionMult is the price multiplier for a fish condition.
func ConditionMult(cond string) float64 {
	switch cond {
	case ConditionPristine:
		return 1.15
	case ConditionWorn:
		return 0.75
	}
	return 1
}

// RollSpecimen generates the size and mutation of a hooked fish. Big fish
// are rarer: weights are skewed toward the low end of the range.
func (c *Codex) RollSpecimen(s *Species, timeOfDay string, rng *rand.Rand) Catch {
	t := math.Pow(rng.Float64(), 2.2)
	w := s.Weight[0] + (s.Weight[1]-s.Weight[0])*t
	lenT := math.Cbrt(t)*0.85 + rng.Float64()*0.15
	l := s.Length[0] + (s.Length[1]-s.Length[0])*lenT
	catch := Catch{SpeciesID: s.ID}
	for _, m := range c.Mutations {
		if len(m.Times) > 0 && !slices.Contains(m.Times, timeOfDay) {
			continue
		}
		if rng.Float64() < m.Chance {
			catch.Mutation = m.ID
			w *= m.WeightMult
			if m.WeightMult > 1 {
				l *= math.Cbrt(m.WeightMult)
			}
			break
		}
	}
	catch.Weight = math.Round(w*1000) / 1000
	catch.Length = math.Round(l*10) / 10
	return catch
}
