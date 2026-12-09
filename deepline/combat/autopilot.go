package combat

import (
	"math"
	"math/rand/v2"
)

// Pilot plays an encounter the way a human of a given skill would: it reads
// sonar with lag, braces with imperfect timing and aims the harpoon with
// some error. Used by tests and the balance simulator.
type Pilot struct {
	SonarLag   int     // ticks between lure adjustments
	SonarError float64 // metres of misjudged depth
	BraceError float64 // timing error (seconds, std dev) when bracing
	AimError   float64 // harpoon aim error (fraction of sweep, std dev)
	LagTicks   int     // ticks between reel decisions
	Misread    float64 // chance to ignore a move telegraph

	rng       *rand.Rand
	tick      int
	braceAt   float64 // RamIn value at which to brace for the current ram
	ramSeen   bool
	aimOffset float64
	aimSet    bool
}

// Pilots by skill.
func NewPilot(skill string, rng *rand.Rand) *Pilot {
	p := map[string]Pilot{
		"casual": {SonarLag: 8, SonarError: 45, BraceError: 0.28, AimError: 0.09, LagTicks: 5, Misread: 0.35},
		"normal": {SonarLag: 5, SonarError: 30, BraceError: 0.17, AimError: 0.055, LagTicks: 3, Misread: 0.2},
		"expert": {SonarLag: 3, SonarError: 15, BraceError: 0.09, AimError: 0.03, LagTicks: 2, Misread: 0.05},
	}[skill]
	if p.LagTicks == 0 {
		p = Pilot{SonarLag: 5, SonarError: 30, BraceError: 0.17, AimError: 0.055, LagTicks: 3, Misread: 0.2}
	}
	p.rng = rng
	return &p
}

// Act applies one tick's worth of inputs (call before Step).
func (p *Pilot) Act(e *Encounter, dt float64) {
	p.tick++
	switch e.Phase {
	case PhaseTrack:
		if p.tick%p.SonarLag == 0 {
			e.SetLure(e.Depth + (p.rng.Float64()*2-1)*p.SonarError)
		}
	case PhaseStruggle:
		if e.RamIn > 0 {
			if !p.ramSeen {
				p.ramSeen = true
				p.braceAt = BraceWindow/2 + p.rng.NormFloat64()*p.BraceError
			}
			if e.RamIn <= p.braceAt {
				e.Brace()
			}
		} else {
			p.ramSeen = false
		}
		if p.tick%p.LagTicks == 0 {
			e.SetReel(p.reelFor(e))
		}
		p.aimSet = false
	case PhaseHarpoon:
		h := e.Def.Harpoon
		if !p.aimSet {
			p.aimOffset = p.rng.NormFloat64() * p.AimError
			p.aimSet = true
		}
		target := e.WeakStart + h.WeakWidth/2 + p.aimOffset
		if e.ReloadLeft() == 0 && math.Abs(e.Reticle-target) <= h.Speed*dt {
			e.Fire()
			p.aimSet = false
		}
	}
}

func (p *Pilot) reelFor(e *Encounter) int {
	m := e.Move
	if next, soon := e.Telegraph(); soon && p.rng.Float64() > p.Misread {
		m = next
	}
	level := map[Move]int{Rest: 5, Swim: 3, Run: 0, Dive: 0, Thrash: 1, Ram: 1}[m]
	if e.Tension > 0.8 {
		level = min(level, e.ReelLevel-1)
		if m == Thrash {
			level = max(level, 1)
		}
	} else if e.Tension < 0.35 && m != Run && m != Dive {
		level = max(level, e.ReelLevel+1)
	}
	return level
}

// Play runs an encounter to completion with this pilot (capped at maxSecs).
func (p *Pilot) Play(e *Encounter, maxSecs float64) {
	const dt = 0.1
	for i := 0; !e.Over() && float64(i)*dt < maxSecs; i++ {
		p.Act(e, dt)
		e.Step(dt)
	}
	if !e.Over() {
		e.GiveUp()
	}
}
