// Package quests implements data-driven quests, procedurally generated
// fishing contracts and per-port reputation. It has no UI dependency and
// reaches into the rest of the game only through the Context interface.
package quests

import (
	"encoding/json"
	"fmt"
	"slices"

	"deepline/fishing"
)

// Objective types.
const (
	ObjCatch     = "catch"     // land fish matching filters
	ObjBestiary  = "bestiary"  // total species discovered
	ObjDiscover  = "discover"  // chart a region or landmark
	ObjVisit     = "visit"     // sail into a region
	ObjTreasure  = "treasure"  // search the seabed at a position
	ObjLeviathan = "leviathan" // defeat a leviathan
)

// Objective is one requirement of a quest.
type Objective struct {
	Type      string  `json:"type"`
	Count     int     `json:"count,omitempty"`
	Species   string  `json:"species,omitempty"`
	Rarity    string  `json:"rarity,omitempty"` // minimum rarity
	Region    string  `json:"region,omitempty"` // where the fish was caught
	MinWeight float64 `json:"minWeight,omitempty"`
	Target    string  `json:"target,omitempty"`
	Pos       [2]int  `json:"pos,omitempty"`
	Text      string  `json:"text"`
}

// ItemReward grants equipment or bait.
type ItemReward struct {
	Slot  string `json:"slot"`
	ID    string `json:"id"`
	Count int    `json:"count"`
}

// Reward is paid on completion.
type Reward struct {
	Money int            `json:"money"`
	XP    int            `json:"xp"`
	Items []ItemReward   `json:"items,omitempty"`
	Rep   map[string]int `json:"rep,omitempty"`
}

// Quest is a quest definition.
//   - Giver: region whose notice board offers it ("" = starts automatically).
//   - Source: "bottle" quests start from a message in a bottle found at sea.
//   - TurnIn: region where it must be handed in ("" = completes instantly).
type Quest struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Giver       string      `json:"giver,omitempty"`
	Source      string      `json:"source,omitempty"`
	TurnIn      string      `json:"turnIn,omitempty"`
	Requires    []string    `json:"requires,omitempty"`
	Objectives  []Objective `json:"objectives"`
	Reward      Reward      `json:"reward"`
}

// Book is the loaded quest database.
type Book struct {
	Quests []Quest `json:"quests"`
	byID   map[string]*Quest
}

// LoadBook parses and validates quest data.
func LoadBook(raw []byte) (*Book, error) {
	var b Book
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("parse quests: %w", err)
	}
	b.byID = map[string]*Quest{}
	for i := range b.Quests {
		q := &b.Quests[i]
		if q.ID == "" || b.byID[q.ID] != nil {
			return nil, fmt.Errorf("quests: missing or duplicate id %q", q.ID)
		}
		if len(q.Objectives) == 0 {
			return nil, fmt.Errorf("quest %q has no objectives", q.ID)
		}
		for _, o := range q.Objectives {
			switch o.Type {
			case ObjCatch, ObjBestiary:
				if o.Count <= 0 {
					return nil, fmt.Errorf("quest %q: %s objective needs a count", q.ID, o.Type)
				}
			case ObjDiscover, ObjVisit, ObjLeviathan:
				if o.Target == "" {
					return nil, fmt.Errorf("quest %q: %s objective needs a target", q.ID, o.Type)
				}
			case ObjTreasure:
			default:
				return nil, fmt.Errorf("quest %q: unknown objective type %q", q.ID, o.Type)
			}
		}
		b.byID[q.ID] = q
	}
	for _, q := range b.Quests {
		for _, r := range q.Requires {
			if b.byID[r] == nil {
				return nil, fmt.Errorf("quest %q requires unknown quest %q", q.ID, r)
			}
		}
	}
	return &b, nil
}

// Get returns a quest by ID.
func (b *Book) Get(id string) (*Quest, bool) { q, ok := b.byID[id]; return q, ok }

// Quest statuses.
const (
	StatusActive = "active"
	StatusReady  = "ready" // objectives met, waiting to be handed in
	StatusDone   = "done"
)

// State is the player's progress on one quest.
type State struct {
	Status   string `json:"status"`
	Progress []int  `json:"progress"`
	Started  int    `json:"started"`
}

// Context is what quests need to know about the wider game.
type Context interface {
	Day() int
	RegionID() string // "" at sea
	Discovered(id string) bool
	Visited(regionID string) bool
	BestiaryCount() int
	Defeated(leviathanID string) bool
}

// Log is all persistent quest, contract and reputation state.
type Log struct {
	States          map[string]*State `json:"states"`
	Rep             map[string]int    `json:"rep"`
	Contracts       []Contract        `json:"contracts"`
	Taken           map[string]bool   `json:"taken"` // board offers already accepted
	ContractsDone   int               `json:"contractsDone"`
	ContractsFailed int               `json:"contractsFailed"`
}

// NewLog creates an empty log.
func NewLog() *Log {
	return &Log{States: map[string]*State{}, Rep: map[string]int{}, Taken: map[string]bool{}}
}

// Normalize repairs nil maps after loading.
func (l *Log) Normalize() {
	if l.States == nil {
		l.States = map[string]*State{}
	}
	if l.Rep == nil {
		l.Rep = map[string]int{}
	}
	if l.Taken == nil {
		l.Taken = map[string]bool{}
	}
}

// Status returns a quest's status ("" if never started).
func (l *Log) Status(id string) string {
	if s, ok := l.States[id]; ok {
		return s.Status
	}
	return ""
}

func (l *Log) prerequisitesMet(q *Quest) bool {
	for _, r := range q.Requires {
		if l.Status(r) != StatusDone {
			return false
		}
	}
	return true
}

// Start begins a quest.
func (l *Log) Start(q *Quest, day int) {
	l.States[q.ID] = &State{Status: StatusActive, Progress: make([]int, len(q.Objectives)), Started: day}
}

// AutoStart begins every automatic quest whose prerequisites are met and
// returns the ones started.
func (l *Log) AutoStart(b *Book, day int) []*Quest {
	var started []*Quest
	for i := range b.Quests {
		q := &b.Quests[i]
		if q.Giver == "" && q.Source == "" && l.Status(q.ID) == "" && l.prerequisitesMet(q) {
			l.Start(q, day)
			started = append(started, q)
		}
	}
	return started
}

// Offered lists quests on a region's notice board that can be accepted.
func (l *Log) Offered(b *Book, regionID string) []*Quest {
	var out []*Quest
	for i := range b.Quests {
		q := &b.Quests[i]
		if q.Giver == regionID && regionID != "" && l.Status(q.ID) == "" && l.prerequisitesMet(q) {
			out = append(out, q)
		}
	}
	return out
}

// NextFromSource returns the next unstarted quest of a source (e.g. the next
// treasure map found in a bottle), if any.
func (l *Log) NextFromSource(b *Book, source string) (*Quest, bool) {
	for i := range b.Quests {
		q := &b.Quests[i]
		if q.Source == source && l.Status(q.ID) == "" && l.prerequisitesMet(q) {
			return q, true
		}
	}
	return nil, false
}

// OnCatch advances catch objectives of active quests.
func (l *Log) OnCatch(b *Book, codex *fishing.Codex, c fishing.Catch) {
	for id, st := range l.States {
		if st.Status != StatusActive {
			continue
		}
		q, ok := b.Get(id)
		if !ok {
			continue
		}
		for i, o := range q.Objectives {
			if o.Type == ObjCatch && st.Progress[i] < o.Count && CatchMatches(o, codex, c) {
				st.Progress[i]++
			}
		}
	}
}

// CatchMatches reports whether a catch satisfies a catch objective's filters.
func CatchMatches(o Objective, codex *fishing.Codex, c fishing.Catch) bool {
	if o.Species != "" && o.Species != c.SpeciesID {
		return false
	}
	if o.Region != "" && o.Region != c.Region {
		return false
	}
	if o.MinWeight > 0 && c.Weight < o.MinWeight {
		return false
	}
	if o.Rarity != "" {
		s, ok := codex.Get(c.SpeciesID)
		if !ok || codex.RarityRank(s.Rarity) < codex.RarityRank(o.Rarity) {
			return false
		}
	}
	return true
}

// OnSearch checks treasure objectives at a position and reports a find.
func (l *Log) OnSearch(b *Book, x, y int) (*Quest, bool) {
	for id, st := range l.States {
		if st.Status != StatusActive {
			continue
		}
		q, ok := b.Get(id)
		if !ok {
			continue
		}
		for i, o := range q.Objectives {
			if o.Type == ObjTreasure && st.Progress[i] == 0 && o.Pos == [2]int{x, y} {
				st.Progress[i] = 1
				return q, true
			}
		}
	}
	return nil, false
}

// ObjectiveDone reports whether objective i of q is complete.
func ObjectiveDone(q *Quest, st *State, i int, ctx Context) bool {
	o := q.Objectives[i]
	switch o.Type {
	case ObjCatch:
		return st.Progress[i] >= o.Count
	case ObjBestiary:
		return ctx.BestiaryCount() >= o.Count
	case ObjDiscover:
		return ctx.Discovered(o.Target)
	case ObjVisit:
		return ctx.Visited(o.Target)
	case ObjTreasure:
		return st.Progress[i] > 0
	case ObjLeviathan:
		return ctx.Defeated(o.Target)
	}
	return false
}

// ProgressText describes progress on objective i, e.g. "3/5".
func ProgressText(q *Quest, st *State, i int, ctx Context) string {
	o := q.Objectives[i]
	switch o.Type {
	case ObjCatch:
		return fmt.Sprintf("%d/%d", min(st.Progress[i], o.Count), o.Count)
	case ObjBestiary:
		return fmt.Sprintf("%d/%d", min(ctx.BestiaryCount(), o.Count), o.Count)
	}
	if ObjectiveDone(q, st, i, ctx) {
		return "done"
	}
	return "—"
}

// Update moves quests whose objectives are met to ready, and hands in ready
// quests when the player is where they must be turned in. It returns the
// quests completed now; the caller pays their rewards.
func (l *Log) Update(b *Book, ctx Context) []*Quest {
	var done []*Quest
	ids := make([]string, 0, len(l.States))
	for id := range l.States {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		st := l.States[id]
		q, ok := b.Get(id)
		if !ok || st.Status == StatusDone {
			continue
		}
		if st.Status == StatusActive {
			all := true
			for i := range q.Objectives {
				all = all && ObjectiveDone(q, st, i, ctx)
			}
			if all {
				st.Status = StatusReady
			}
		}
		if st.Status == StatusReady && (q.TurnIn == "" || q.TurnIn == ctx.RegionID()) {
			st.Status = StatusDone
			done = append(done, q)
		}
	}
	return done
}

// Active lists quests in progress or awaiting turn-in, in book order.
func (l *Log) Active(b *Book) []*Quest {
	var out []*Quest
	for i := range b.Quests {
		if s := l.Status(b.Quests[i].ID); s == StatusActive || s == StatusReady {
			out = append(out, &b.Quests[i])
		}
	}
	return out
}

// Completed counts finished quests.
func (l *Log) Completed() int {
	n := 0
	for _, s := range l.States {
		if s.Status == StatusDone {
			n++
		}
	}
	return n
}
