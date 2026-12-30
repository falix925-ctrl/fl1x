package quests

import (
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"

	"deepline/fishing"
)

// Contract is a delivery order from a port's notice board: bring Count fish
// of a species (optionally above a weight) to Region before Deadline.
type Contract struct {
	ID        string  `json:"id"`
	Region    string  `json:"region"`
	Species   string  `json:"species"`
	Count     int     `json:"count"`
	MinWeight float64 `json:"minWeight,omitempty"`
	Reward    int     `json:"reward"`
	Rep       int     `json:"rep"`
	Deadline  int     `json:"deadline"` // last day it can be delivered
	Delivered int     `json:"delivered"`
}

// Remaining is how many fish are still owed.
func (c Contract) Remaining() int { return c.Count - c.Delivered }

// Accepts reports whether a fish counts toward the contract.
func (c Contract) Accepts(f fishing.Catch) bool {
	return f.SpeciesID == c.Species && f.Weight >= c.MinWeight
}

const (
	// MaxContracts is how many contracts can be held at once.
	MaxContracts   = 3
	boardSize      = 4
	failRepCost    = 15
	repPerContract = 16
)

// Tier is a reputation level with a port.
type Tier struct {
	Name     string
	Min      int
	Discount float64 // off tackle, fuel and fittings at that port
	Bonus    float64 // extra contract pay at that port
}

// Tiers are ordered from lowest to highest.
var Tiers = []Tier{
	{"Stranger", 0, 0, 0},
	{"Known", 100, 0.05, 0.10},
	{"Trusted", 300, 0.10, 0.20},
	{"Honoured", 700, 0.15, 0.30},
}

// TierFor returns the tier for a reputation score.
func TierFor(rep int) Tier {
	t := Tiers[0]
	for _, x := range Tiers {
		if rep >= x.Min {
			t = x
		}
	}
	return t
}

// NextTier returns the next tier above rep, if any.
func NextTier(rep int) (Tier, bool) {
	for _, x := range Tiers {
		if rep < x.Min {
			return x, true
		}
	}
	return Tier{}, false
}

// BoardInput describes what a port's board can ask for.
type BoardInput struct {
	Region string
	Day    int
	Pool   []string        // species the player could plausibly catch
	Local  map[string]bool // species living in this region (imports pay more)
	Rep    int
}

// GenerateBoard creates a port's contract offers for a day. It is
// deterministic, so the board is stable for the whole day.
func GenerateBoard(codex *fishing.Codex, in BoardInput) []Contract {
	if len(in.Pool) == 0 {
		return nil
	}
	h := fnv.New64a()
	h.Write([]byte(in.Region))
	rng := rand.New(rand.NewPCG(h.Sum64(), uint64(in.Day)))
	bonus := 1 + TierFor(in.Rep).Bonus
	var out []Contract
	used := map[string]bool{}
	for i := 0; i < boardSize*4 && len(out) < boardSize; i++ {
		id := in.Pool[rng.IntN(len(in.Pool))]
		s, ok := codex.Get(id)
		if !ok || used[id] {
			continue
		}
		used[id] = true
		var count, rep int
		switch codex.RarityRank(s.Rarity) {
		case 0:
			count, rep = 3+rng.IntN(4), repPerContract
		case 1:
			count, rep = 2+rng.IntN(3), repPerContract+6
		default:
			count, rep = 1+rng.IntN(2), repPerContract*3
		}
		c := Contract{
			ID: fmt.Sprintf("%s:%d:%d", in.Region, in.Day, len(out)), Region: in.Region,
			Species: id, Count: count, Rep: rep, Deadline: in.Day + 4 + rng.IntN(6),
		}
		mult := 2.4
		if rng.Float64() < 0.35 {
			c.MinWeight = roundWeight(s.AvgWeight())
			mult += 1.0 // big fish only — harder
		}
		if !in.Local[id] {
			mult += 0.8 // has to be shipped in from elsewhere
		}
		c.Reward = int(math.Round(s.BaseValue * float64(count) * mult * bonus))
		out = append(out, c)
	}
	return out
}

// roundWeight tidies a weight in kg: to 100 g, or to 10 g below 1 kg, where
// coarser rounding could ask for more than a small species ever weighs.
func roundWeight(kg float64) float64 {
	if kg < 1 {
		return math.Round(kg*100) / 100
	}
	return math.Round(kg*10) / 10
}

// Board returns today's offers at a region, minus those already accepted.
func (l *Log) Board(offers []Contract) []Contract {
	var out []Contract
	for _, c := range offers {
		if !l.Taken[c.ID] {
			out = append(out, c)
		}
	}
	return out
}

var ErrTooManyContracts = errors.New("you already hold the maximum number of contracts")

// Accept takes a contract from a board.
func (l *Log) Accept(c Contract) error {
	if len(l.Contracts) >= MaxContracts {
		return ErrTooManyContracts
	}
	if l.Taken[c.ID] {
		return errors.New("that contract has already been taken")
	}
	l.Taken[c.ID] = true
	l.Contracts = append(l.Contracts, c)
	return nil
}

// Abandon drops a contract, costing reputation.
func (l *Log) Abandon(i int) (Contract, bool) {
	if i < 0 || i >= len(l.Contracts) {
		return Contract{}, false
	}
	c := l.Contracts[i]
	l.Contracts = append(l.Contracts[:i], l.Contracts[i+1:]...)
	l.Rep[c.Region] = max(0, l.Rep[c.Region]-failRepCost)
	l.ContractsFailed++
	return c, true
}

// Expire fails contracts past their deadline and returns them.
func (l *Log) Expire(day int) []Contract {
	var failed, kept []Contract
	for _, c := range l.Contracts {
		if day > c.Deadline {
			failed = append(failed, c)
			l.Rep[c.Region] = max(0, l.Rep[c.Region]-failRepCost)
			l.ContractsFailed++
		} else {
			kept = append(kept, c)
		}
	}
	l.Contracts = kept
	// Forget old board offers so the map doesn't grow forever.
	for id := range l.Taken {
		var region string
		var d, n int
		if _, err := fmt.Sscanf(replaceColons(id), "%s %d %d", &region, &d, &n); err == nil && d < day-1 {
			delete(l.Taken, id)
		}
	}
	return failed
}

func replaceColons(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] == ':' {
			b[i] = ' '
		}
	}
	return string(b)
}

// Complete removes a fulfilled contract at index i and credits reputation.
func (l *Log) Complete(i int) Contract {
	c := l.Contracts[i]
	l.Contracts = append(l.Contracts[:i], l.Contracts[i+1:]...)
	l.Rep[c.Region] += c.Rep
	l.ContractsDone++
	return c
}
