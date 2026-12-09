package fishing

import "slices"

// Entry records everything the player knows about one species.
type Entry struct {
	Caught      int      `json:"caught"`
	Heaviest    float64  `json:"heaviest"`
	Longest     float64  `json:"longest"`
	FirstDay    int      `json:"firstDay"`
	FirstSpot   string   `json:"firstSpot"`
	FirstRegion string   `json:"firstRegion"`
	Variants    []string `json:"variants,omitempty"`
	Hooked      int      `json:"hooked"` // includes fish that got away
}

// Bestiary maps species ID to the player's records.
type Bestiary map[string]*Entry

// RecordResult says what was new about a catch.
type RecordResult struct {
	NewSpecies  bool
	NewHeaviest bool
	NewLongest  bool
	NewVariant  bool
}

// NoteHooked registers a hooked fish even if it escapes, so the player
// learns that the species exists.
func (b Bestiary) NoteHooked(speciesID string) {
	e := b.entry(speciesID)
	e.Hooked++
}

// Record logs a landed fish.
func (b Bestiary) Record(c Catch) RecordResult {
	e := b.entry(c.SpeciesID)
	var r RecordResult
	if e.Caught == 0 {
		r.NewSpecies = true
		e.FirstDay, e.FirstSpot, e.FirstRegion = c.Day, c.Spot, c.Region
	}
	e.Caught++
	if c.Weight > e.Heaviest {
		r.NewHeaviest = e.Caught > 1
		e.Heaviest = c.Weight
	}
	if c.Length > e.Longest {
		r.NewLongest = e.Caught > 1
		e.Longest = c.Length
	}
	if c.Mutation != "" && !slices.Contains(e.Variants, c.Mutation) {
		e.Variants = append(e.Variants, c.Mutation)
		r.NewVariant = true
	}
	return r
}

// Discovered reports whether at least one specimen has been landed.
func (b Bestiary) Discovered(id string) bool {
	e, ok := b[id]
	return ok && e.Caught > 0
}

// Seen reports whether the species has at least been hooked.
func (b Bestiary) Seen(id string) bool {
	e, ok := b[id]
	return ok && (e.Caught > 0 || e.Hooked > 0)
}

// Count returns how many species have been landed.
func (b Bestiary) Count() int {
	n := 0
	for _, e := range b {
		if e.Caught > 0 {
			n++
		}
	}
	return n
}

func (b Bestiary) entry(id string) *Entry {
	e, ok := b[id]
	if !ok {
		e = &Entry{}
		b[id] = e
	}
	return e
}
