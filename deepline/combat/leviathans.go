// Package combat implements leviathan boss encounters: multi-phase fights
// that are deliberately unlike ordinary fishing. Each encounter tracks the
// leviathan on sonar, survives a struggle full of telegraphed attacks on the
// boat, then harpoons its weak point — repeating for tougher leviathans.
package combat

import (
	"encoding/json"
	"fmt"
)

// TrackDef tunes the sonar-tracking phase.
type TrackDef struct {
	Duration  float64 `json:"duration"` // seconds before it loses interest
	DepthMin  float64 `json:"depthMin"` // range it swims through, metres
	DepthMax  float64 `json:"depthMax"`
	Speed     float64 `json:"speed"`     // how fast its depth sweeps (rad/s)
	Erratic   float64 `json:"erratic"`   // random drift, metres/s
	Tolerance float64 `json:"tolerance"` // how close the lure must be, metres
}

// StruggleDef tunes the line-and-hull phase.
type StruggleDef struct {
	Stamina   float64            `json:"stamina"`
	Force     float64            `json:"force"`     // pull in kg of force at a steady swim
	Telegraph float64            `json:"telegraph"` // warning before a ram lands, seconds
	RamDamage float64            `json:"ramDamage"`
	Attacks   map[string]float64 `json:"attacks"` // weights: rest swim run dive thrash ram
}

// HarpoonDef tunes the harpoon phase.
type HarpoonDef struct {
	Hits      int     `json:"hits"`      // hits needed per cycle
	WeakWidth float64 `json:"weakWidth"` // weak point size, 0..1 of the sweep
	Speed     float64 `json:"speed"`     // reticle sweeps per second
	Surface   float64 `json:"surface"`   // seconds it stays surfaced
}

// Requirements must be met to start a hunt.
type Requirements struct {
	LineStrength float64  `json:"lineStrength"`
	Defeated     []string `json:"defeated,omitempty"`
}

// Rewards are paid on victory.
type Rewards struct {
	Money     int            `json:"money"`
	XP        int            `json:"xp"`
	Materials map[string]int `json:"materials"`
}

// Leviathan is a boss definition.
type Leviathan struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Title       string       `json:"title"`
	Region      string       `json:"region"`
	Times       []string     `json:"times,omitempty"`
	Weather     []string     `json:"weather,omitempty"`
	Requires    Requirements `json:"requires"`
	Description string       `json:"description"`
	Lore        string       `json:"lore"`
	Track       TrackDef     `json:"track"`
	Struggle    StruggleDef  `json:"struggle"`
	Harpoon     HarpoonDef   `json:"harpoon"`
	Cycles      int          `json:"cycles"`
	Rewards     Rewards      `json:"rewards"`
}

// FullName is "Name, Title".
func (l *Leviathan) FullName() string { return l.Name + ", " + l.Title }

// Roster is the loaded leviathan database.
type Roster struct {
	Leviathans []Leviathan `json:"leviathans"`
}

var moveNames = map[string]Move{"rest": Rest, "swim": Swim, "run": Run, "dive": Dive, "thrash": Thrash, "ram": Ram}

// LoadRoster parses and validates leviathan data.
func LoadRoster(raw []byte) (*Roster, error) {
	var r Roster
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("parse leviathans: %w", err)
	}
	seen := map[string]bool{}
	for _, l := range r.Leviathans {
		if l.ID == "" || seen[l.ID] {
			return nil, fmt.Errorf("leviathans: missing or duplicate id %q", l.ID)
		}
		seen[l.ID] = true
		t, s, h := l.Track, l.Struggle, l.Harpoon
		switch {
		case t.Duration <= 0 || t.DepthMax <= t.DepthMin || t.Tolerance <= 0:
			return nil, fmt.Errorf("leviathan %q: invalid track settings", l.ID)
		case s.Stamina <= 0 || s.Force <= 0 || s.Telegraph <= BraceWindow:
			return nil, fmt.Errorf("leviathan %q: invalid struggle settings (telegraph must exceed the brace window)", l.ID)
		case h.Hits <= 0 || h.WeakWidth <= 0 || h.WeakWidth >= 1 || h.Surface <= 0 || h.Speed <= 0:
			return nil, fmt.Errorf("leviathan %q: invalid harpoon settings", l.ID)
		case l.Cycles <= 0:
			return nil, fmt.Errorf("leviathan %q: needs at least one cycle", l.ID)
		}
		total := 0.0
		for name, w := range s.Attacks {
			if _, ok := moveNames[name]; !ok {
				return nil, fmt.Errorf("leviathan %q: unknown attack %q", l.ID, name)
			}
			total += w
		}
		if total <= 0 {
			return nil, fmt.Errorf("leviathan %q: attack weights are all zero", l.ID)
		}
	}
	for _, l := range r.Leviathans {
		for _, d := range l.Requires.Defeated {
			if !seen[d] {
				return nil, fmt.Errorf("leviathan %q requires unknown leviathan %q", l.ID, d)
			}
		}
	}
	return &r, nil
}

// Get returns a leviathan by ID.
func (r *Roster) Get(id string) (*Leviathan, bool) {
	for i := range r.Leviathans {
		if r.Leviathans[i].ID == id {
			return &r.Leviathans[i], true
		}
	}
	return nil, false
}

// InRegion lists leviathans that can be hunted in a region.
func (r *Roster) InRegion(regionID string) []*Leviathan {
	var out []*Leviathan
	for i := range r.Leviathans {
		if r.Leviathans[i].Region == regionID {
			out = append(out, &r.Leviathans[i])
		}
	}
	return out
}
