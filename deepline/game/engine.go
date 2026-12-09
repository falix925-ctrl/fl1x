package game

import (
	"errors"
	"fmt"

	"deepline/fishing"
	"deepline/world"
)

// Phase is the stage of a fishing attempt.
type Phase int

const (
	PhaseCasting Phase = iota
	PhaseWaiting
	PhaseFighting
	PhaseResult
)

// ResultKind is how a fishing attempt ended.
type ResultKind int

const (
	ResultLanded ResultKind = iota
	ResultEscaped
	ResultSnapped
	ResultNothing
	ResultReeledIn
)

// Result summarises a finished fishing attempt.
type Result struct {
	Kind     ResultKind
	Message  string
	Catch    fishing.Catch
	Species  *fishing.Species
	Records  fishing.RecordResult
	Value    int
	XP       int
	LevelUps int
	Minutes  int
	Drops    []string // crafting materials recovered
}

// Session is one cast-to-result fishing attempt at a spot.
type Session struct {
	Spot     *world.Spot
	Phase    Phase
	Meter    *fishing.CastMeter
	Depth    float64
	Distance float64
	SonarHit bool
	Bite     *fishing.Bite
	Fight    *fishing.Fight
	Result   Result

	cond     fishing.Conditions
	specimen fishing.Catch
}

var ErrSpotLocked = errors.New("spot locked")

// StartSession begins a cast at a spot.
func (g *Game) StartSession(spotID string) (*Session, error) {
	var spot *world.Spot
	spots := g.Spots()
	for i := range spots {
		if spots[i].ID == spotID {
			spot = &spots[i]
		}
	}
	if spot == nil {
		if len(spots) == 0 {
			return nil, errors.New("you can't fish here — navigate somewhere with open water")
		}
		return nil, fmt.Errorf("you can't fish %q from here", spotID)
	}
	if reason, locked := g.SpotLocked(spot); locked {
		return nil, fmt.Errorf("%w: %s", ErrSpotLocked, reason)
	}
	if g.Player.HoldFull() {
		return nil, fmt.Errorf("%w — sell or release some fish first", errHold)
	}
	sonar := g.Content.Equipment.SonarMult(g.Player.Fittings)
	return &Session{Spot: spot, Phase: PhaseCasting, Meter: fishing.NewCastMeter(g.rng, sonar)}, nil
}

var errHold = errors.New("your hold is full")

// Cast locks the cast meter and starts waiting for a bite.
func (g *Game) Cast(s *Session) {
	if s.Phase != PhaseCasting {
		return
	}
	p := s.Meter.Power
	s.Depth = s.Spot.Depth[0] + p*(s.Spot.Depth[1]-s.Spot.Depth[0])
	s.Distance = s.Spot.CastDistance[0] + p*(s.Spot.CastDistance[1]-s.Spot.CastDistance[0])
	s.SonarHit = s.Meter.InBand()
	tackle := g.Tackle()
	s.cond = fishing.Conditions{
		Habitat: s.Spot.Habitat, Depth: s.Depth, Weather: g.World.Weather,
		TimeOfDay: g.World.TimeOfDay(), Bait: tackle.Bait, SonarHit: s.SonarHit, Level: g.Player.Level,
	}
	g.Player.Stats.Casts++
	g.rollBite(s)
	s.Phase = PhaseWaiting
}

func (g *Game) rollBite(s *Session) {
	species, ok := g.Content.Codex.PickSpecies(s.cond, g.rng)
	if !ok {
		species = nil
	}
	_, tideMult := g.World.Tide()
	wait := fishing.WaitSeconds(species, s.cond, g.Weather().BiteMult, tideMult, g.rng)
	window := 0.0
	if species != nil {
		window = species.HookWindow * g.Tackle().Hook.Hookset
	}
	s.Bite = fishing.NewBite(species, wait, window, g.rng)
}

// Strike tries to set the hook while waiting.
func (g *Game) Strike(s *Session) {
	if s.Phase != PhaseWaiting {
		return
	}
	switch s.Bite.Strike() {
	case fishing.BiteHooked:
		g.hook(s)
	case fishing.BiteSpooked:
		if s.Bite.Species != nil {
			g.Player.UseBait()
		}
		g.finish(s, Result{Kind: ResultEscaped, Message: "You struck too early. Whatever was nosing at the bait bolts."})
	}
}

// ReelIn abandons the cast while waiting.
func (g *Game) ReelIn(s *Session) {
	if s.Phase == PhaseWaiting || s.Phase == PhaseCasting {
		g.finish(s, Result{Kind: ResultReeledIn, Message: "You reel in your line."})
	}
}

func (g *Game) hook(s *Session) {
	sp := s.Bite.Species
	g.Player.UseBait()
	g.Player.Bestiary.NoteHooked(sp.ID)
	s.specimen = g.Content.Codex.RollSpecimen(sp, s.cond.TimeOfDay, g.rng)
	s.specimen.Day, s.specimen.Region, s.specimen.Spot = g.World.Day, g.World.RegionID, s.Spot.ID
	s.Fight = fishing.NewFight(sp, s.specimen.Weight, s.Distance, g.Tackle(), g.Weather().Noise, g.rng)
	s.Phase = PhaseFighting
}

// SetReel changes reel speed during a fight.
func (g *Game) SetReel(s *Session, level int) {
	if s.Phase == PhaseFighting {
		s.Fight.SetReel(level)
	}
}

// CutLine gives up the fight.
func (g *Game) CutLine(s *Session) {
	if s.Phase == PhaseFighting {
		s.Fight.Cut()
		g.resolveFight(s)
	}
}

// Tick advances the session by dt seconds of real time.
func (g *Game) Tick(s *Session, dt float64) {
	switch s.Phase {
	case PhaseCasting:
		s.Meter.Step(dt)
	case PhaseWaiting:
		s.Bite.Step(dt)
		switch s.Bite.State {
		case fishing.BiteMissed:
			g.Player.UseBait()
			g.finish(s, Result{Kind: ResultEscaped, Message: "Too slow! The fish steals your bait and is gone."})
		case fishing.BiteEmpty:
			g.finish(s, Result{Kind: ResultNothing, Message: "Nothing's biting here. Try another depth, bait, time or weather."})
		}
	case PhaseFighting:
		s.Fight.Step(dt)
		if s.Fight.Outcome != fishing.FightOngoing {
			g.resolveFight(s)
		}
	}
}

func (g *Game) resolveFight(s *Session) {
	f := s.Fight
	name := f.Species.Name
	switch f.Outcome {
	case fishing.FightLanded:
		g.land(s)
		return
	case fishing.FightSnapped:
		g.Player.Stats.Snapped++
		g.Player.Stats.Lost++
		g.finish(s, Result{Kind: ResultSnapped, Species: f.Species, Message: fmt.Sprintf("SNAP! The line parts under the strain. The %s is gone.", name)})
	case fishing.FightShookFree:
		g.Player.Stats.Lost++
		g.finish(s, Result{Kind: ResultEscaped, Species: f.Species, Message: fmt.Sprintf("The line went slack while it thrashed. The %s shook the hook.", name)})
	case fishing.FightSpooled:
		g.Player.Stats.Lost++
		g.finish(s, Result{Kind: ResultEscaped, Species: f.Species, Message: fmt.Sprintf("The %s stripped every metre off your reel and broke free.", name)})
	case fishing.FightCut:
		g.Player.Stats.Lost++
		g.finish(s, Result{Kind: ResultEscaped, Species: f.Species, Message: "You cut the line."})
	}
}

func (g *Game) land(s *Session) {
	f := s.Fight
	c := s.specimen
	c.Condition = f.Condition()
	r := Result{Kind: ResultLanded, Catch: c, Species: f.Species}
	r.Records = g.Player.Bestiary.Record(c)
	r.Value = g.Quote(c)
	r.XP = g.Content.Codex.Rarity(f.Species.Rarity).XP
	if r.Records.NewSpecies {
		r.XP *= 2
	}
	r.LevelUps = g.Player.AddXP(r.XP)
	st := &g.Player.Stats
	st.Landed++
	if c.Weight > st.BiggestKg {
		st.BiggestKg, st.BiggestSpecies = c.Weight, f.Species.Name
	}
	if err := g.Player.AddCatch(c); err != nil {
		r.Message = fmt.Sprintf("You land a %s, but the hold is full — you let it go.", f.Species.Name)
	} else {
		r.Message = fmt.Sprintf("You landed a %s!", f.Species.Name)
	}
	g.Quests.OnCatch(g.Content.Quests, g.Content.Codex, c)
	r.Drops = g.rollDrops(c, f.Species)
	g.finish(s, r)
	g.questTick()
	if r.LevelUps > 0 {
		g.Logf("Level up! You are now angler level %d.", g.Player.Level)
	}
}

// finish ends the session, passes game time and logs the outcome.
func (g *Game) finish(s *Session, r Result) {
	elapsed := 0.0
	if s.Bite != nil {
		elapsed += s.Bite.Elapsed
	}
	if s.Fight != nil {
		elapsed += s.Fight.Elapsed
	}
	// Roughly one game minute per real second, plus the time to rig and cast.
	r.Minutes = 5 + int(elapsed)
	s.Result = r
	s.Phase = PhaseResult
	g.Logf("%s", r.Message)
	g.advance(r.Minutes)
}
