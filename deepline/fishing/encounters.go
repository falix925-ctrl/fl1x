package fishing

import (
	"math"
	"math/rand/v2"

	"deepline/equipment"
)

// ---------------------------------------------------------------- Cast ----

// CastMeter is the oscillating power bar used to choose cast depth. The
// sonar band marks where fish are active this cast; landing in it improves
// bite speed and rare-fish odds.
type CastMeter struct {
	Power     float64 // 0..1
	dir       float64
	speed     float64
	BandStart float64 // sonar band, 0..1 of the spot's depth range
	BandEnd   float64
}

// NewCastMeter creates a cast meter with a random sonar band. bandMult
// widens the band (better fish finders).
func NewCastMeter(rng *rand.Rand, bandMult float64) *CastMeter {
	width := math.Min(0.6, (0.12+rng.Float64()*0.08)*math.Max(1, bandMult))
	start := rng.Float64() * (1 - width)
	return &CastMeter{dir: 1, speed: 0.75 + rng.Float64()*0.3, BandStart: start, BandEnd: start + width}
}

// Step advances the oscillation.
func (c *CastMeter) Step(dt float64) {
	c.Power += c.dir * c.speed * dt
	if c.Power >= 1 {
		c.Power, c.dir = 1, -1
	} else if c.Power <= 0 {
		c.Power, c.dir = 0, 1
	}
}

// InBand reports whether the current power is inside the sonar band.
func (c *CastMeter) InBand() bool { return c.Power >= c.BandStart && c.Power <= c.BandEnd }

// ---------------------------------------------------------------- Bite ----

// BiteState is the phase of waiting for a bite.
type BiteState int

const (
	BiteWaiting BiteState = iota
	BiteNibble            // a fish is investigating; striking now spooks it
	BiteBiting            // the fish has taken the bait; strike now!
	BiteHooked
	BiteSpooked // struck too early
	BiteMissed  // struck too late
	BiteEmpty   // nothing in this water is interested
)

// emptyTimeout is how long to wait when nothing can bite before giving up.
const emptyTimeout = 10.0

// Bite runs the waiting-for-a-bite phase.
type Bite struct {
	Species  *Species // nil if nothing will bite
	State    BiteState
	Elapsed  float64
	biteAt   float64
	window   float64
	nibbles  []float64
	nibUntil float64
}

// NewBite schedules a bite after wait seconds with a strike window, plus a
// few false nibbles beforehand that punish an impatient angler.
func NewBite(s *Species, wait, window float64, rng *rand.Rand) *Bite {
	b := &Bite{Species: s, biteAt: wait, window: window}
	if s != nil {
		n := rng.IntN(4)
		for i := 0; i < n; i++ {
			at := 0.8 + rng.Float64()*(wait-1.4)
			if at > 0.5 && at < wait-0.7 {
				b.nibbles = append(b.nibbles, at)
			}
		}
	}
	return b
}

// Step advances the bite phase.
func (b *Bite) Step(dt float64) {
	if b.State != BiteWaiting && b.State != BiteNibble && b.State != BiteBiting {
		return
	}
	b.Elapsed += dt
	if b.Species == nil {
		if b.Elapsed >= emptyTimeout {
			b.State = BiteEmpty
		}
		return
	}
	switch {
	case b.Elapsed >= b.biteAt+b.window:
		b.State = BiteMissed
	case b.Elapsed >= b.biteAt:
		b.State = BiteBiting
	case b.Elapsed < b.nibUntil:
		b.State = BiteNibble
	default:
		b.State = BiteWaiting
		for i, at := range b.nibbles {
			if b.Elapsed >= at {
				b.nibUntil = at + 0.45
				b.nibbles = append(b.nibbles[:i], b.nibbles[i+1:]...)
				b.State = BiteNibble
				break
			}
		}
	}
}

// Strike is the player's attempt to set the hook.
func (b *Bite) Strike() BiteState {
	switch b.State {
	case BiteBiting:
		b.State = BiteHooked
	case BiteWaiting, BiteNibble:
		b.State = BiteSpooked
	}
	return b.State
}

// WindowLeft is the fraction of the strike window remaining while biting.
func (b *Bite) WindowLeft() float64 {
	if b.State != BiteBiting {
		return 0
	}
	return math.Max(0, 1-(b.Elapsed-b.biteAt)/b.window)
}

// --------------------------------------------------------------- Fight ----

// Behaviour is what a hooked fish is doing.
type Behaviour int

const (
	Rest Behaviour = iota
	Swim
	Run
	Dive
	Thrash
)

func (b Behaviour) String() string {
	return [...]string{"RESTING", "SWIMMING", "RUNNING", "DIVING", "THRASHING"}[b]
}

// Verb is the bare verb form, e.g. "run".
func (b Behaviour) Verb() string {
	return [...]string{"rest", "swim", "run", "dive", "thrash"}[b]
}

// Per-behaviour force multiplier and line pay-out factor.
var (
	behaviourForce = [...]float64{0.25, 1.0, 1.5, 1.3, 1.3}
	behaviourPull  = [...]float64{0.0, 0.25, 1.2, 0.7, 0.15}
)

// FightOutcome is how the fight ended.
type FightOutcome int

const (
	FightOngoing FightOutcome = iota
	FightLanded
	FightSnapped   // line broke under tension
	FightShookFree // fish threw the hook on a slack line
	FightSpooled   // fish took all the line
	FightCut       // player cut the line
)

// MaxReel is the highest reel speed setting.
const MaxReel = 5

const (
	snapGrace     = 0.35 // seconds over max tension before the line parts
	warningWindow = 0.9  // seconds of warning before a behaviour change
)

// Fight simulates a hooked fish. It is deterministic for a given RNG and
// independent of any UI: call SetReel from input and Step on a fixed tick.
type Fight struct {
	Species *Species
	Weight  float64
	Tackle  equipment.Tackle
	Noise   float64 // weather-driven tension jitter

	Distance   float64
	Tension    float64 // fraction of line strength; >=1 risks a snap
	Stamina    float64
	MaxStamina float64
	ReelLevel  int
	Behaviour  Behaviour
	Next       Behaviour
	Outcome    FightOutcome
	Elapsed    float64
	Overload   float64 // seconds spent at or above max tension
	Slack      float64 // seconds of slack line during a thrash
	Strain     float64 // total seconds above 90% tension (damages the fish)

	behaviourLeft float64
	rng           *rand.Rand
}

// NewFight starts a fight with a freshly hooked fish.
func NewFight(s *Species, weight, distance float64, t equipment.Tackle, noise float64, rng *rand.Rand) *Fight {
	stamina := s.Stamina * (0.7 + 0.6*(weight-s.Weight[0])/math.Max(s.Weight[1]-s.Weight[0], 0.001))
	f := &Fight{
		Species: s, Weight: weight, Tackle: t, Noise: noise,
		Distance: distance, Stamina: stamina, MaxStamina: stamina,
		ReelLevel: 2, Behaviour: Run, behaviourLeft: 1.5, rng: rng,
	}
	f.Next = f.pickBehaviour()
	return f
}

// SetReel sets the reel speed, clamped to 0..MaxReel.
func (f *Fight) SetReel(level int) { f.ReelLevel = max(0, min(MaxReel, level)) }

// Telegraph returns the upcoming behaviour when a change is imminent.
func (f *Fight) Telegraph() (Behaviour, bool) {
	return f.Next, f.behaviourLeft <= warningWindow && f.Next != f.Behaviour
}

// FishForce is the fish's current pull in kg of force.
func (f *Fight) FishForce() float64 {
	fatigue := 0.25 + 0.75*f.Stamina/f.MaxStamina
	return f.Species.Strength * math.Sqrt(f.Weight) * behaviourForce[f.Behaviour] * fatigue
}

// Step advances the fight by dt seconds.
func (f *Fight) Step(dt float64) {
	if f.Outcome != FightOngoing {
		return
	}
	f.Elapsed += dt
	f.behaviourLeft -= dt
	if f.behaviourLeft <= 0 {
		f.Behaviour = f.Next
		f.behaviourLeft = 1.2 + f.rng.Float64()*2.8
		f.Next = f.pickBehaviour()
	}

	rod, reel, line := f.Tackle.Rod, f.Tackle.Reel, f.Tackle.Line
	fishF := f.FishForce()
	reelF := float64(f.ReelLevel) * reel.Power

	// Tension: the fish's pull plus the load the reel puts on the line.
	raw := (fishF + reelF*0.5) / line.Strength
	if f.Behaviour == Thrash {
		raw += (f.rng.Float64() - 0.3) * 0.5 / rod.Control
	}
	raw += (f.rng.Float64() - 0.5) * 2 * f.Noise / rod.Control
	f.Tension += (raw - f.Tension) * math.Min(1, 5*dt)

	// Drag: above the drag setting the spool slips, paying out line and
	// absorbing part of the surge. Better drags absorb more.
	if f.Tension > reel.Drag {
		excess := f.Tension - reel.Drag
		f.Distance += excess * 4 * reel.DragQuality * dt
		f.Tension = reel.Drag + excess*(1-reel.DragQuality)
	}
	f.Tension = math.Max(0, f.Tension)

	// Line movement: the fish pulls line out, the reel winds it in. A fish
	// pulling hard relative to the reel's winch makes winding slower.
	pullOut := behaviourPull[f.Behaviour] * math.Sqrt(fishF) * 0.45
	reelIn := 0.0
	if reelF > 0 {
		leverage := reelF * rod.Power
		reelIn = float64(f.ReelLevel) * reel.Speed * leverage / (leverage + fishF*0.5)
	}
	f.Distance = math.Max(0, f.Distance+(pullOut-reelIn)*dt)

	// Fatigue: tension tires the fish; a stronger rod tires it faster.
	f.Stamina = math.Max(0, f.Stamina-(0.25+1.3*f.Tension)*rod.Power*dt)

	if f.Tension > 0.9 {
		f.Strain += dt
	}
	if f.Tension >= 1 {
		f.Overload += dt
	} else {
		f.Overload = math.Max(0, f.Overload-dt*0.5)
	}
	// A thrashing fish with no pressure on the line can throw the hook.
	if f.Behaviour == Thrash && f.ReelLevel == 0 {
		f.Slack += dt
	} else {
		f.Slack = math.Max(0, f.Slack-dt)
	}

	switch {
	case f.Overload > snapGrace:
		f.Outcome = FightSnapped
	case f.Slack > 1.5*f.Tackle.Hook.Retention:
		f.Outcome = FightShookFree
	case f.Distance >= line.Length:
		f.Outcome = FightSpooled
	case f.Distance <= 0.5:
		f.Outcome = FightLanded
	}
}

// Cut ends the fight by cutting the line.
func (f *Fight) Cut() {
	if f.Outcome == FightOngoing {
		f.Outcome = FightCut
	}
}

// Condition rates how cleanly the fish was landed.
func (f *Fight) Condition() string {
	switch {
	case f.Strain < 1.5:
		return ConditionPristine
	case f.Strain > 6:
		return ConditionWorn
	}
	return ConditionGood
}

func (f *Fight) pickBehaviour() Behaviour {
	t := f.Species.Temperament
	w := [...]float64{t.Rest, t.Swim, t.Run, t.Dive, t.Thrash}
	if f.Stamina < f.MaxStamina*0.25 {
		w[Rest] = w[Rest]*3 + 1
		w[Run] *= 0.4
		w[Dive] *= 0.6
	}
	if f.Stamina == 0 {
		// Exhausted: no more runs, only feeble swimming and resting.
		w[Run], w[Dive], w[Thrash] = 0, w[Dive]*0.2, w[Thrash]*0.3
	}
	total := 0.0
	for _, x := range w {
		total += x
	}
	r := f.rng.Float64() * total
	for i, x := range w {
		r -= x
		if r <= 0 {
			return Behaviour(i)
		}
	}
	return Swim
}
