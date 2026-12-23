package combat

import (
	"math"
	"math/rand/v2"
)

// Phase is the stage of an encounter.
type Phase int

const (
	PhaseTrack    Phase = iota // follow it on sonar until it takes the lure
	PhaseStruggle              // hold the line and brace against rams
	PhaseHarpoon               // it's surfaced: shoot the weak point
	PhaseVictory
	PhaseEscaped
)

// Move is what the leviathan is doing during the struggle.
type Move int

const (
	Rest Move = iota
	Swim
	Run
	Dive
	Thrash
	Ram
)

func (m Move) String() string {
	return [...]string{"LURKING", "CIRCLING", "RUNNING", "SOUNDING", "THRASHING", "CHARGING"}[m]
}

var (
	moveForce = [...]float64{0.3, 1.0, 1.5, 1.4, 1.3, 0.6}
	movePull  = [...]float64{0.0, 0.25, 1.1, 1.0, 0.2, 0.0}
)

// Gear is the player's equipment for the hunt.
type Gear struct {
	LineStrength float64
	LineLength   float64
	ReelPower    float64
	ReelSpeed    float64
	Drag         float64
	DragQuality  float64
	RodPower     float64
	RodControl   float64
	Bolts        int
	Hull         float64 // hull integrity at the start
}

const (
	// MaxReel is the highest reel speed setting.
	MaxReel = 5
	// BraceWindow is how long before a ram lands that bracing works.
	BraceWindow  = 0.45
	snapGrace    = 0.4
	reloadTime   = 0.7
	harpoonAt    = 0.25 // stamina fraction at which it surfaces
	lureSpeed    = 90.0 // metres per second the lure sinks or rises
	lureStep     = 25.0 // metres per key press
	moveWarning  = 0.9
	missPenalty  = 0.08
	diveRecovery = 0.35
	cycleRefill  = 0.6
)

// Encounter is one leviathan fight. It is a deterministic simulation for a
// given RNG: feed it player inputs and call Step on a fixed tick.
type Encounter struct {
	Def     *Leviathan
	Gear    Gear
	Phase   Phase
	Cycle   int // completed struggle/harpoon cycles
	Elapsed float64
	Message string // latest event, for the interface
	Reason  string // why it ended

	// Track phase.
	Depth      float64 // leviathan depth
	LureDepth  float64
	LureTarget float64
	Interest   float64 // 0..1; full means it takes the lure
	TrackLeft  float64
	trackT     float64
	drift      float64

	// Struggle phase.
	Tension    float64 // line load as a fraction of breaking strain
	base       float64
	Stamina    float64
	MaxStamina float64
	Distance   float64
	ReelLevel  int
	Move       Move
	Next       Move
	moveLeft   float64
	RamIn      float64 // >0 while a ram is incoming
	Braced     bool
	Flinched   bool // braced too early for this ram
	Overload   float64
	HullDamage float64
	RamsBraced int
	RamsTaken  int

	// Harpoon phase.
	Reticle     float64
	retDir      float64
	WeakStart   float64
	Hits        int
	Bolts       int
	BoltsFired  int
	SurfaceLeft float64
	reload      float64

	rng *rand.Rand
}

// New starts an encounter in the tracking phase.
func New(def *Leviathan, gear Gear, rng *rand.Rand) *Encounter {
	e := &Encounter{Def: def, Gear: gear, Phase: PhaseTrack, rng: rng, Bolts: gear.Bolts}
	t := def.Track
	e.LureDepth = t.DepthMin
	e.LureTarget = t.DepthMin
	e.TrackLeft = t.Duration
	e.trackT = rng.Float64() * 6
	e.Depth = e.trackDepth()
	e.MaxStamina = def.Struggle.Stamina
	e.Stamina = e.MaxStamina
	e.Message = "Chum spreads through the water. Something vast stirs far below…"
	return e
}

// Over reports whether the encounter has ended.
func (e *Encounter) Over() bool { return e.Phase == PhaseVictory || e.Phase == PhaseEscaped }

// HullLeft is the boat's remaining hull.
func (e *Encounter) HullLeft() float64 { return e.Gear.Hull - e.HullDamage }

// ---------------------------------------------------------------- input ----

// MoveLure raises (negative) or lowers (positive) the lure by one step.
func (e *Encounter) MoveLure(dir int) {
	if e.Phase != PhaseTrack {
		return
	}
	t := e.Def.Track
	e.LureTarget = math.Max(0, math.Min(t.DepthMax+100, e.LureTarget+float64(dir)*lureStep))
}

// SetLure sets the lure's target depth directly (used by bots and tests).
func (e *Encounter) SetLure(depth float64) {
	if e.Phase == PhaseTrack {
		e.LureTarget = math.Max(0, depth)
	}
}

// SetReel sets the reel speed during the struggle.
func (e *Encounter) SetReel(level int) {
	e.ReelLevel = max(0, min(MaxReel, level))
}

// Brace braces the crew for an incoming ram. It only works in the last
// BraceWindow seconds before impact; bracing earlier wastes the brace.
func (e *Encounter) Brace() bool {
	if e.Phase != PhaseStruggle || e.RamIn <= 0 || e.Braced || e.Flinched {
		return false
	}
	if e.RamIn <= BraceWindow {
		e.Braced = true
		e.Message = "You brace hard against the gunwale!"
		return true
	}
	e.Flinched = true
	e.Message = "Too early! The crew flinch and lose their footing."
	return false
}

// Fire shoots a harpoon bolt during the harpoon phase.
func (e *Encounter) Fire() bool {
	if e.Phase != PhaseHarpoon || e.reload > 0 || e.Bolts <= 0 {
		return false
	}
	e.Bolts--
	e.BoltsFired++
	e.reload = reloadTime
	h := e.Def.Harpoon
	if e.Reticle >= e.WeakStart && e.Reticle <= e.WeakStart+h.WeakWidth {
		e.Hits++
		e.WeakStart = e.rng.Float64() * (1 - h.WeakWidth)
		if e.Hits >= h.Hits {
			e.Cycle++
			e.Hits = 0
			if e.Cycle >= e.Def.Cycles {
				e.end(PhaseVictory, "The great body shudders and goes still. You've done it!")
				return true
			}
			if e.Bolts == 0 {
				e.outOfBolts()
				return true
			}
			e.Phase = PhaseStruggle
			e.Stamina = e.MaxStamina * cycleRefill
			e.Message = "Bolts strike home! It tears free and sounds — wounded, and furious."
			e.pickMove()
			return true
		}
		e.Message = "A direct hit! The bolt sinks deep."
		if e.Bolts == 0 {
			e.outOfBolts()
		}
		return true
	}
	e.Stamina = math.Min(e.MaxStamina, e.Stamina+e.MaxStamina*missPenalty)
	e.Message = "Miss! The bolt glances off armoured hide."
	if e.Bolts == 0 {
		e.outOfBolts()
	}
	return false
}

// outOfBolts ends the hunt: without bolts it can't be won.
func (e *Encounter) outOfBolts() {
	e.end(PhaseEscaped, "Out of harpoon bolts. It slips beneath the waves and is gone.")
}

// GiveUp cuts the line and ends the hunt.
func (e *Encounter) GiveUp() {
	if !e.Over() {
		e.end(PhaseEscaped, "You cut the line. It vanishes into the deep.")
	}
}

// ----------------------------------------------------------------- step ----

// Step advances the encounter by dt seconds.
func (e *Encounter) Step(dt float64) {
	if e.Over() {
		return
	}
	e.Elapsed += dt
	switch e.Phase {
	case PhaseTrack:
		e.stepTrack(dt)
	case PhaseStruggle:
		e.stepStruggle(dt)
	case PhaseHarpoon:
		e.stepHarpoon(dt)
	}
}

func (e *Encounter) trackDepth() float64 {
	t := e.Def.Track
	mid, amp := (t.DepthMin+t.DepthMax)/2, (t.DepthMax-t.DepthMin)/2*0.75
	d := mid + amp*math.Sin(e.trackT*t.Speed) + e.drift
	return math.Max(t.DepthMin, math.Min(t.DepthMax, d))
}

func (e *Encounter) stepTrack(dt float64) {
	t := e.Def.Track
	e.trackT += dt
	e.drift += (e.rng.Float64() - 0.5) * 2 * t.Erratic * dt
	e.drift = math.Max(-t.Tolerance*2, math.Min(t.Tolerance*2, e.drift*0.995))
	e.Depth = e.trackDepth()
	// The lure sinks or rises toward the chosen depth.
	diff := e.LureTarget - e.LureDepth
	step := lureSpeed * dt
	if math.Abs(diff) <= step {
		e.LureDepth = e.LureTarget
	} else {
		e.LureDepth += math.Copysign(step, diff)
	}
	dist := math.Abs(e.LureDepth - e.Depth)
	if dist < t.Tolerance {
		e.Interest += dt * 0.14 * (1 - dist/t.Tolerance*0.7)
	} else {
		e.Interest -= dt * 0.05
	}
	e.Interest = math.Max(0, math.Min(1, e.Interest))
	e.TrackLeft -= dt
	switch {
	case e.Interest >= 1:
		e.Phase = PhaseStruggle
		e.Distance = math.Min(80, e.Gear.LineLength*0.3)
		e.ReelLevel = 1
		e.Message = "IT TAKES THE LURE! The line screams off the reel!"
		e.Move = Run
		e.moveLeft = 2
		e.Next = e.randomMove()
	case e.TrackLeft <= 0:
		e.end(PhaseEscaped, "It loses interest and sinks back into the abyss. The chum is spent.")
	}
}

func (e *Encounter) randomMove() Move {
	w := e.Def.Struggle.Attacks
	weights := [...]float64{w["rest"], w["swim"], w["run"], w["dive"], w["thrash"], w["ram"]}
	if e.Stamina < e.MaxStamina*0.45 {
		weights[Rest] = weights[Rest]*2 + 1
	}
	total := 0.0
	for _, x := range weights {
		total += x
	}
	r := e.rng.Float64() * total
	for i, x := range weights {
		r -= x
		if r <= 0 {
			return Move(i)
		}
	}
	return Swim
}

func (e *Encounter) pickMove() {
	e.Move = e.Next
	e.moveLeft = 1.4 + e.rng.Float64()*2.6
	if e.Move == Ram {
		e.RamIn = e.Def.Struggle.Telegraph
		e.moveLeft = e.RamIn + 0.3
		e.Braced, e.Flinched = false, false
		e.Message = "It turns toward the boat — IT'S CHARGING! Brace!"
	}
	e.Next = e.randomMove()
}

// Telegraph returns the upcoming move when a change is imminent.
func (e *Encounter) Telegraph() (Move, bool) {
	return e.Next, e.Phase == PhaseStruggle && e.moveLeft <= moveWarning && e.Next != e.Move && e.RamIn <= 0
}

// Force is the leviathan's current pull in kg of force.
func (e *Encounter) Force() float64 {
	fatigue := 0.3 + 0.7*e.Stamina/e.MaxStamina
	enrage := 1 + 0.12*float64(e.Cycle)
	return e.Def.Struggle.Force * moveForce[e.Move] * fatigue * enrage
}

func (e *Encounter) stepStruggle(dt float64) {
	g := e.Gear
	s := e.Def.Struggle
	e.moveLeft -= dt
	if e.RamIn > 0 {
		e.RamIn -= dt
		if e.RamIn <= 0 {
			e.RamIn = 0
			if e.Braced {
				e.RamsBraced++
				e.Message = "WHAM! It slams the hull — but you held firm."
				e.HullDamage += s.RamDamage * 0.1
				e.base += 0.08
			} else {
				e.RamsTaken++
				dmg := s.RamDamage * (0.8 + 0.4*e.rng.Float64())
				e.HullDamage += dmg
				e.base += 0.4
				e.Message = "CRASH! It rams the hull — timbers split and the deck heaves!"
			}
		}
	}
	if e.moveLeft <= 0 {
		e.pickMove()
	}

	fishF := e.Force()
	reelF := float64(e.ReelLevel) * g.ReelPower
	raw := (fishF + reelF*0.5) / g.LineStrength
	e.base += (raw - e.base) * math.Min(1, 5*dt)
	if e.base > g.Drag {
		// A leviathan's weight strips line off a slipping drag far faster
		// than any fish does.
		excess := e.base - g.Drag
		e.Distance += excess * 16 * g.DragQuality * dt
		e.base = g.Drag + excess*(1-g.DragQuality)
	}
	e.base = math.Max(0, e.base)
	// Head-shakes jolt the line faster than the drag can respond: a
	// momentary spike on top of the steady load, so easing off the reel
	// during a thrash is what keeps the line intact.
	spike := 0.0
	if e.Move == Thrash {
		spike = math.Max(0, e.rng.Float64()-0.5) * 0.5 / g.RodControl
		if e.base >= g.Drag {
			spike *= 0.3 // a slipping drag soaks up most of the jolt
		}
	}
	e.Tension = e.base + spike

	pullOut := movePull[e.Move] * math.Sqrt(fishF) * 0.45
	reelIn := 0.0
	if reelF > 0 {
		lev := reelF * g.RodPower
		reelIn = float64(e.ReelLevel) * g.ReelSpeed * lev / (lev + fishF*0.5)
	}
	e.Distance = math.Max(15, e.Distance+(pullOut-reelIn)*dt)
	e.Stamina = math.Max(0, e.Stamina-(0.25+1.3*e.Tension)*g.RodPower*dt)

	if e.Tension >= 1 {
		e.Overload += dt
	} else {
		e.Overload = math.Max(0, e.Overload-dt*0.5)
	}
	switch {
	case e.Overload > snapGrace:
		e.end(PhaseEscaped, "The line parts with a crack like a gunshot. It's gone.")
	case e.Distance >= g.LineLength:
		e.end(PhaseEscaped, "It strips every metre off the reel and tears free.")
	case e.HullLeft() <= 0:
		e.end(PhaseEscaped, "The hull is breached! You cut the line and limp away, taking on water.")
	case e.Stamina <= e.MaxStamina*harpoonAt && e.RamIn <= 0:
		e.Phase = PhaseHarpoon
		e.SurfaceLeft = e.Def.Harpoon.Surface
		e.WeakStart = e.rng.Float64() * (1 - e.Def.Harpoon.WeakWidth)
		e.Reticle, e.retDir, e.reload = 0, 1, 0.3
		e.Message = "It breaches beside the boat, exhausted! MAN THE HARPOON!"
	}
}

func (e *Encounter) stepHarpoon(dt float64) {
	h := e.Def.Harpoon
	e.Reticle += e.retDir * h.Speed * dt
	if e.Reticle >= 1 {
		e.Reticle, e.retDir = 1, -1
	} else if e.Reticle <= 0 {
		e.Reticle, e.retDir = 0, 1
	}
	e.reload = math.Max(0, e.reload-dt)
	e.SurfaceLeft -= dt
	if e.SurfaceLeft <= 0 {
		e.Phase = PhaseStruggle
		// Hits already landed this cycle still count.
		e.Stamina = math.Min(e.MaxStamina, e.Stamina+e.MaxStamina*diveRecovery)
		e.Message = "It recovers its breath and dives again!"
		e.pickMove()
	}
}

// ReloadLeft is the time until the harpoon can fire again.
func (e *Encounter) ReloadLeft() float64 { return e.reload }

func (e *Encounter) end(p Phase, reason string) {
	e.Phase = p
	e.Reason = reason
	e.Message = reason
	e.RamIn = 0
}
