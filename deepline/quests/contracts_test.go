package quests_test

import (
	"testing"

	"deepline/data"
	"deepline/fishing"
	"deepline/quests"
)

// A minimum weight must be one the species can actually reach, or the
// contract can only fail and cost reputation.
func TestContractMinWeightIsReachable(t *testing.T) {
	codex, err := fishing.LoadCodex(data.Species)
	if err != nil {
		t.Fatal(err)
	}
	for i := range codex.Species {
		s := &codex.Species[i]
		weighted := false
		for day := 1; day <= 60; day++ {
			for _, c := range quests.GenerateBoard(codex, quests.BoardInput{Region: "pelican_bay", Day: day, Pool: []string{s.ID}}) {
				if c.MinWeight == 0 {
					continue
				}
				weighted = true
				if c.MinWeight <= s.Weight[0] || c.MinWeight >= s.Weight[1] {
					t.Fatalf("%s: contract asks for at least %g kg, but it weighs %v", s.ID, c.MinWeight, s.Weight)
				}
			}
		}
		if !weighted {
			t.Errorf("%s: no contract with a minimum weight in 60 days", s.ID)
		}
	}
}
