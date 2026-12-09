package main

import (
	"fmt"
	"slices"

	"deepline/equipment"
	"deepline/fishing"
	"deepline/game"
	"deepline/world"
)

// printOdds reports, for every epic and legendary species, the chance per
// cast at its best spot when every preference is met (the best case for a
// player hunting it), and when the time and weather are wrong.
func printOdds(c *game.Content) {
	fmt.Println("Per-cast odds at the species' own spot (best matching bait, sonar hit, level 7):")
	fmt.Printf("   %-22s %-10s %9s %9s\n", "species", "rarity", "ideal", "off-hours")
	for i := range c.Codex.Species {
		s := &c.Codex.Species[i]
		if s.Rarity != "legendary" && s.Rarity != "epic" {
			continue
		}
		ideal, off := 0.0, 0.0
		var spots []world.Spot
		for _, r := range c.Atlas.Regions {
			spots = append(spots, r.Spots...)
		}
		for _, t := range c.Atlas.Chart.Terrain {
			if t.Spot != nil {
				spots = append(spots, *t.Spot)
			}
		}
		{
			for _, sp := range spots {
				if !slices.Contains(s.Habitats, sp.Habitat) {
					continue
				}
				depth := (max(s.Depth[0], sp.Depth[0]) + min(s.Depth[1], sp.Depth[1])) / 2
				for _, bait := range c.Equipment.Baits {
					bt := bait
					if !fishing.BaitMatches(s, &bt) {
						continue
					}
					p := chance(c, s, sp.Habitat, depth, pick(s.Weather, "clear"), pick(s.Times, "day"), &bt)
					ideal = max(ideal, p)
					o := chance(c, s, sp.Habitat, depth, other(s.Weather), other(s.Times), &bt)
					off = max(off, o)
				}
			}
		}
		fmt.Printf("   %-22s %-10s %8.2f%% %8.3f%%\n", s.Name, s.Rarity, ideal*100, off*100)
	}
}

func chance(c *game.Content, s *fishing.Species, habitat string, depth float64, weather, tod string, bait *equipment.Bait) float64 {
	cands := c.Codex.SpawnWeights(fishing.Conditions{Habitat: habitat, Depth: depth, Weather: weather, TimeOfDay: tod, Bait: bait, SonarHit: true, Level: 7})
	total, mine := fishing.EmptyWater, 0.0
	for _, cd := range cands {
		total += cd.Weight
		if cd.Species.ID == s.ID {
			mine = cd.Weight
		}
	}
	if total == 0 {
		return 0
	}
	return mine / total
}

func pick(prefs []string, def string) string {
	if len(prefs) > 0 {
		return prefs[0]
	}
	return def
}

func other(prefs []string) string {
	for _, v := range []string{"day", "clear", "overcast", "night", "rain"} {
		if !slices.Contains(prefs, v) && len(prefs) > 0 {
			return v
		}
	}
	return "day"
}
