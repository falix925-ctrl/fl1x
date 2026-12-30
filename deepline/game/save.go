package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"deepline/economy"
	"deepline/player"
	"deepline/quests"
	"deepline/world"
)

// SaveVersion is bumped whenever the save format changes; migrate() upgrades
// older files.
//
//	v1: Phase 2 — single region, no world chart or boat stats.
//	v2: Phase 3 — world position, fog of war, discoveries, boat fuel/hull.
//	v3: Phase 4 — quests, contracts, reputation, ship fittings.
//	v4: Phase 5 — crafting materials, special items, leviathan records.
const SaveVersion = 4

var (
	ErrNoSave  = errors.New("no save file")
	ErrCorrupt = errors.New("save file is corrupt")
)

type saveFile struct {
	Version int             `json:"version"`
	SavedAt time.Time       `json:"savedAt"`
	Player  *player.Player  `json:"player"`
	World   world.State     `json:"world"`
	Market  *economy.Market `json:"market"`
	Quests  *quests.Log     `json:"quests"`
	Log     []string        `json:"log"`
}

// DefaultSavePath is %APPDATA%\deepline\save.json on Windows (or the OS
// equivalent elsewhere).
func DefaultSavePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate config dir: %w", err)
	}
	return filepath.Join(dir, "deepline", "save.json"), nil
}

// Save writes the game atomically: it writes a temp file, keeps the previous
// save as a .bak, then renames the temp file into place.
func (g *Game) Save(path string) error {
	sf := saveFile{Version: SaveVersion, SavedAt: time.Now(), Player: g.Player, World: g.World, Market: g.Market, Quests: g.Quests, Log: g.Log}
	raw, err := json.MarshalIndent(sf, "", "  ")
	if err != nil {
		return fmt.Errorf("encode save: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create save dir: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return fmt.Errorf("write save: %w", err)
	}
	if _, err := os.Stat(path); err == nil {
		// Best effort: a missing backup is not fatal.
		_ = copyFile(path, path+".bak")
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("finalise save: %w", err)
	}
	return nil
}

// SaveExists reports whether a save (or its backup) is present.
func SaveExists(path string) bool {
	for _, p := range []string{path, path + ".bak"} {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

// Load reads a save. If the main file is corrupt or missing it falls back to
// the backup, and reports that it did so through the returned warning.
func Load(c *Content, path string) (g *Game, warning string, err error) {
	g, err = loadFile(c, path)
	if err == nil {
		return g, "", nil
	}
	if errors.Is(err, ErrNoSave) && !SaveExists(path) {
		return nil, "", err
	}
	if !errors.Is(err, ErrNoSave) && !errors.Is(err, ErrCorrupt) {
		// The file may be fine (a newer version's save, or one we can't read
		// right now), so don't replace it with an older backup.
		return nil, "", err
	}
	bg, bErr := loadFile(c, path+".bak")
	if bErr != nil {
		return nil, "", err
	}
	// Preserve the broken file for inspection rather than silently losing it.
	_ = os.Rename(path, fmt.Sprintf("%s.corrupt-%d", path, time.Now().Unix()))
	return bg, "Your save was damaged; restored from the backup.", nil
}

func loadFile(c *Content, path string) (*Game, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoSave
	}
	if err != nil {
		return nil, fmt.Errorf("read save: %w", err)
	}
	var sf saveFile
	if err := json.Unmarshal(raw, &sf); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	fromVersion := sf.Version
	if err := migrate(&sf); err != nil {
		return nil, err
	}
	if sf.Player == nil || sf.Player.Name == "" {
		return nil, fmt.Errorf("%w: missing player", ErrCorrupt)
	}
	sf.Player.Normalize()
	if sf.Market == nil || sf.Market.Demand == nil {
		sf.Market = economy.NewMarket()
	}
	if sf.Quests == nil {
		sf.Quests = quests.NewLog()
	}
	sf.Quests.Normalize()
	g := &Game{Content: c, Player: sf.Player, World: sf.World, Market: sf.Market, Quests: sf.Quests, Log: sf.Log, rng: newRNG()}
	home := &c.Atlas.Regions[0]
	if g.World.Day < 1 {
		g.World = world.NewState(c.Atlas, home, g.rng)
	}
	if fromVersion < 2 {
		// Before the world chart: moor at the home port with a fresh boat.
		g.World.ResetPosition(c.Atlas, home)
		g.Logf("Your logbook has been updated for the new sea charts. Explore beyond %s!", home.Name)
	}
	if _, ok := c.Equipment.Boat(g.Player.Boat); !ok {
		g.Player.Boat = player.StarterBoat
		g.Player.SetBoat(g.Boat())
	} else {
		b := g.Boat()
		g.Player.BoatName, g.Player.HoldCapacity = b.Name, b.Hold
		g.Player.Fuel = max(0, min(g.Player.Fuel, b.FuelCapacity))
		g.Player.Hull = max(0, min(g.Player.Hull, b.Hull))
	}
	if g.World.Discovered == nil || !g.World.Fog.Valid(c.Atlas.Chart) || !c.Atlas.Chart.InBounds(g.World.Pos) {
		g.World.ResetPosition(c.Atlas, home)
	}
	if fromVersion < 3 {
		// Before quests: count every charted region as visited.
		for _, r := range c.Atlas.Regions {
			if g.World.Discovered[r.ID] {
				g.World.Discovered[visitKey(r.ID)] = true
			}
		}
		g.Logf("The harbour notice boards now carry quests and contracts. Check your logbook!")
	}
	g.updateRegion()
	g.questTick()
	return g, nil
}

// migrate checks the save version. Older versions are upgraded after
// decoding (see loadFile), since that needs game content.
func migrate(sf *saveFile) error {
	switch {
	case sf.Version >= 1 && sf.Version <= SaveVersion:
		return nil
	case sf.Version > SaveVersion:
		return fmt.Errorf("save was made by a newer version of the game (v%d)", sf.Version)
	default:
		return fmt.Errorf("%w: unknown version %d", ErrCorrupt, sf.Version)
	}
}

func copyFile(src, dst string) error {
	raw, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, raw, 0o644)
}
