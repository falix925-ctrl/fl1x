package world

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
)

// WeatherType is a weather definition from data.
type WeatherType struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	BiteMult    float64 `json:"biteMult"` // multiplies wait time; lower = faster bites
	Noise       float64 `json:"noise"`    // random line tension jitter during fights
	Visibility  string  `json:"visibility"`
	Sight       int     `json:"sight"`      // discovery radius in chart tiles
	SpeedMult   float64 `json:"speedMult"`  // boat speed multiplier
	HullDamage  float64 `json:"hullDamage"` // hull damage per tile sailed
	Description string  `json:"description"`
}

// Time-of-day buckets used by species preferences.
const (
	Dawn  = "dawn"
	Day   = "day"
	Dusk  = "dusk"
	Night = "night"
)

const minutesPerDay = 24 * 60

var compass = []string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}

// State is the persistent, mutable world: time, weather, position and what
// the player has discovered.
type State struct {
	Day            int             `json:"day"`
	Minute         int             `json:"minute"` // minute of the day, 0..1439
	Pos            Point           `json:"pos"`
	RegionID       string          `json:"region"` // "" when at sea
	Weather        string          `json:"weather"`
	WindDir        string          `json:"windDir"`
	WindKnots      int             `json:"windKnots"`
	NextWeatherAbs int             `json:"nextWeatherAt"` // absolute minute of next weather roll
	Discovered     map[string]bool `json:"discovered"`    // region and landmark IDs
	Fog            Fog             `json:"fog"`
}

// NewState creates the opening world state at 06:00 on day 1, moored in the
// starting region with its surroundings revealed.
func NewState(a *Atlas, region *Region, rng *rand.Rand) State {
	s := State{Day: 1, Minute: 6 * 60, Pos: region.Point(), RegionID: region.ID,
		Discovered: map[string]bool{region.ID: true}, Fog: NewFog(a.Chart)}
	s.rollWeather(region, rng, true)
	s.Fog.Reveal(s.Pos, 4)
	return s
}

// ResetPosition moors the player at a region, keeping time and weather.
// Used when upgrading saves from before the world chart existed.
func (s *State) ResetPosition(a *Atlas, region *Region) {
	s.Pos, s.RegionID = region.Point(), region.ID
	if s.Discovered == nil {
		s.Discovered = map[string]bool{}
	}
	s.Discovered[region.ID] = true
	if !s.Fog.Valid(a.Chart) {
		s.Fog = NewFog(a.Chart)
	}
	s.Fog.Reveal(s.Pos, 4)
}

// Abs returns the absolute minute count since the start of day 1.
func (s *State) Abs() int { return (s.Day-1)*minutesPerDay + s.Minute }

// Clock formats the time as HH:MM.
func (s *State) Clock() string { return fmt.Sprintf("%02d:%02d", s.Minute/60, s.Minute%60) }

// TimeOfDay returns the current time bucket.
func (s *State) TimeOfDay() string {
	h := s.Minute / 60
	switch {
	case h >= 5 && h < 8:
		return Dawn
	case h >= 8 && h < 18:
		return Day
	case h >= 18 && h < 21:
		return Dusk
	default:
		return Night
	}
}

// Tide returns a description of the semi-diurnal tide and a bite multiplier
// (rising water brings fish in to feed).
func (s *State) Tide() (string, float64) {
	const period = 12.42 * 60
	phase := math.Mod(float64(s.Abs()), period) / period * 2 * math.Pi
	level := math.Sin(phase)
	rising := math.Cos(phase) > 0
	switch {
	case level > 0.85:
		return "High", 0.95
	case level < -0.85:
		return "Low", 1.1
	case rising:
		return "Rising", 0.85
	default:
		return "Falling", 1.0
	}
}

// Advance moves the clock forward. It returns the number of new days begun.
func (s *State) Advance(minutes int, region *Region, rng *rand.Rand) int {
	if minutes <= 0 {
		return 0
	}
	startDay := s.Day
	total := s.Minute + minutes
	s.Day += total / minutesPerDay
	s.Minute = total % minutesPerDay
	for s.Abs() >= s.NextWeatherAbs {
		s.rollWeather(region, rng, false)
	}
	return s.Day - startDay
}

// SleepUntil advances to the given hour, on the next day if already past it.
func (s *State) SleepUntil(hour int, region *Region, rng *rand.Rand) int {
	target := hour * 60
	delta := target - s.Minute
	if delta <= 0 {
		delta += minutesPerDay
	}
	return s.Advance(delta, region, rng)
}

// rollWeather picks new weather from the region's climate. Weather tends to
// persist: there is a strong chance the current weather simply continues.
func (s *State) rollWeather(region *Region, rng *rand.Rand, initial bool) {
	if initial || s.Weather == "" || rng.Float64() > 0.45 {
		s.Weather = weightedPick(region.Weather, rng)
	}
	s.WindDir = compass[rng.IntN(len(compass))]
	base := map[string]int{"clear": 4, "overcast": 8, "rain": 14, "fog": 2, "storm": 28}[s.Weather]
	s.WindKnots = base + rng.IntN(8)
	next := s.NextWeatherAbs
	if initial || next == 0 {
		next = s.Abs()
	}
	s.NextWeatherAbs = next + 120 + rng.IntN(180)
}

func weightedPick(weights map[string]float64, rng *rand.Rand) string {
	// Iterate in a stable order so results are reproducible for a given seed.
	keys := sortedKeys(weights)
	total := 0.0
	for _, k := range keys {
		total += weights[k]
	}
	r := rng.Float64() * total
	for _, k := range keys {
		r -= weights[k]
		if r <= 0 {
			return k
		}
	}
	return keys[len(keys)-1]
}

func sortedKeys(m map[string]float64) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
