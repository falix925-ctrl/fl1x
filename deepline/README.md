# DEEPLINE — Terminal Fishing RPG

A fishing RPG that runs entirely in the Windows terminal (CMD or Windows Terminal), written in Go with Bubble Tea and Lip Gloss.

## Run

```
go run .
```

or build a standalone executable:

```
go build -o fish.exe .
fish.exe
```

The save file goes to `%APPDATA%\deepline\save.json`. Pass `-save <path>` to use a different file. Windows Terminal at 120×30 or larger gives the best layout. The minimum size is 80×24, and below 100 columns the sidebar folds into a single status line.

## How to play

1. **Go fishing** → pick a spot and choose your bait with ←/→.
2. **Cast:** press Space while the power bar is inside the green sonar band. Power sets how deep and how far the cast goes. Landing in the band gives faster bites and better odds of rare fish.
3. **Wait:** the float twitches on a *nibble*. Strike then and you spook the fish. Strike (Space) only on **BITE!**, before the window bar runs out.
4. **Fight:** set the reel speed with ↑/↓ or 0–5, and read what the fish is doing:
   * **Running:** ease off, or the tension goes past the drag mark and the line snaps.
   * **Resting:** reel hard to win line back.
   * **Thrashing:** keep at least some pressure on, or it throws the hook.
   * The ⚠ warning tells you what the fish will do next.
   * You lose the fish if it takes all your line.
   * Fish landed without much strain come out *Pristine* and sell for more.
5. **Sell** in the hold and market screen. Prices depend on weight, rarity, variant, condition, regional demand and a daily swing. Each day one species is the "hot catch". Selling lots of one species pushes its price down, and it recovers day by day.
6. **Upgrade** at the tackle shop. Items unlock by angler level:
   * Stronger lines and smoother drags let you land bigger fish.
   * Longer lines open the Outer Shelf.
   * Better hooks widen the strike window.
   * Pricier baits draw in rarer species.

Each species has its own preferences for depth, habitat, diet (which bait), time of day and weather. The bestiary keeps a rumour for every undiscovered species to point you toward it.

### Exploring the sea

**Navigate** opens the sea chart. Unexplored water stays blank until you come within sight of it. How far you can see depends on the weather (fog hides almost everything) and on your boat's mast.

* **Course plotter:** pick any charted region or landmark. The plotter shows the route, distance, ETA and fuel needed, or explains why you can't go: not enough fuel, or a boat that can't handle the water on the way. Press Enter to sail it tile by tile.
* **Helm (Tab):** steer one tile (2 nm) at a time to explore. Use WASD or the arrows, and Q/E/Z/C for diagonals.
* **Currents** speed you up or slow you down depending on your heading. **Storms** slow you, burn extra fuel and damage the hull. A badly damaged hull is slower, and a hull at 0 means a tow back to port.
* **Out of fuel at sea?** Press R to radio for a salvage tow to the nearest port. The fee depends on the distance.
* **Discoveries** pay out. Charting a new fishing ground gives XP, and each landmark gives credits and XP.

| Region | Reach | Port services |
|---|---|---|
| Pelican Bay | home | market, tackle, fuel, shipwright, boat dealer |
| Coral Coast | along the coast with any boat (~85 nm) | market, tackle, fuel, shipwright |
| Sunken Frontier | open ocean, so it needs a tier 2 boat | none: bring fuel and hold space |
| Frozen Expanse | through pack ice, so it needs a tier 3 boat | market, fuel |

**Boats** (sold at Pelican Bay's dealer, with 40% trade-in) set your speed, fuel range, hold size, hull strength and sight. Most importantly, they set which water you can enter:

* Starter Skiff (tier 1): coastal water only.
* Coastal Trawler (tier 2): adds open ocean.
* Ice-class Cutter (tier 3): adds pack ice.

Fish sell for 20% more in a region other than the one they came from, so it pays to carry your catch to another port.

**Open-water fishing:** away from port you can still fish the water you're floating on.

* **Coastal Waters** (any boat) hold garfish, mullet and roving tope sharks.
* **Blue Water** in the open ocean (needs a 150 m line) holds tuna, sunfish, blue sharks and a storm-night legend.

### Quests, contracts and reputation

**Logbook (L)** has three tabs: Quests, Contracts and Reputation. At ports with a fish market it's also the notice board.

* **Quests** come in four kinds:
  * **Automatic:** start on their own, like your first catches, visiting new regions, finding landmarks, bestiary milestones, a heavyweight catch and a legend hunt.
  * **Notice-board:** accept them at a specific port and usually hand them in there. Examples are the Pelican Pride bass, the Coral Coast reef survey, wreck salvage and Aurora Outpost research.
  * **Treasure hunts:** start when you find a message in a bottle while sailing. Follow the clue relative to a landmark, then press X in Navigate to search the seabed.
  * **Chains:** some quests unlock others, for example Collector I → II → III, or the three bottles.
* **Contracts:** each port posts four delivery orders a day, each asking for N of a species (sometimes above a minimum weight) by a deadline. They pay well above market price, and more again if the fish has to be shipped in from another region. You can hold 3 at once, and missing a deadline costs reputation.
* **Reputation** with each port rises with contracts and quests. The tiers are Known, Trusted and Honoured. Each tier gives 5/10/15% off tackle, fuel, repairs and fittings at that port, plus 10/20/30% more contract pay.

### Ship fittings

The shipwright installs upgrades that move with you to any new boat:

| Fitting | Effect | Levels |
|---|---|---|
| Long-range Tanks | more fuel capacity | 3 |
| Hold Extension | more fish storage | 3 |
| Hull Plating | stronger hull | 3 |
| Engine Tune | more speed | 3 |
| Radar Mast | further sight | 2 |
| Fish Finder | a wider sonar band when casting | 2 |

Each level costs more and needs a higher angler level, for about 48,000 cr in total.

### The endgame: the deep and the Leviathans

* **The deep regions:** the **Abyssal Trench** (mid-ocean) and **Leviathan's Grave** (inside the north-eastern ice) are ringed by Abyssal Swell. Crossing it takes the tier-4 **Abyssal Expedition Ship**: 30,000 cr at angler level 9. Out there you can fish 12 new deep-sea species. The hadal and hollow spots need a 600 m line, longer than anything you can buy.
* **Rare materials:**

  | Material | Source |
  |---|---|
  | Deep Scale | epic fish |
  | Legend Bone | legendary fish, Trench Coelacanth, Grave Shark |
  | Abyssal Pearl | hadal fish |
  | Wyrm Scale, Storm Heart, Matriarch's Tear | the three Leviathans |

* **Workshop** (Pelican Bay) crafts:
  * **Pressure Line 60 kg / 650 m**
  * **Leviathan Harpoon**
  * **Abyssal Chum** (used up on every hunt)
  * Gear made from Leviathan drops: **Wyrmscale Rod**, **Storm Reel**, **Leviathan Line 85 kg**
* **Three Leviathans**, each with its own conditions and a three-phase boss fight:
  1. **Track:** keep your lure on its sonar return with ↑/↓ until it takes it.
  2. **Struggle:** reel to wear it down while it runs, sounds and thrashes. When it charges the hull, press **B** in the last moment before impact. Brace too early and the crew flinch. Miss and you take heavy hull damage.
  3. **Harpoon:** it surfaces exhausted. Fire (Space) when the sight crosses its weak point. Each wound sends it diving back into a harder struggle, until it falls.

  | Leviathan | Where and when | Needs | Drops |
  |---|---|---|---|
  | Thalassor, the Trench Wyrm | Abyssal Trench, night | 60 kg line | 3 Wyrm Scales |
  | Ixtaris, the Stormcaller | Sunken Frontier, storm (rams constantly) | 60 kg line | 3 Storm Hearts |
  | The Pale Matriarch | Leviathan's Grave, clear or foggy night, after the other two | 85 kg Leviathan Line | Matriarch's Tear |

  Bounties are 12k, 15k and 50k cr, with a third for repeat kills. Endgame quests chain from *The Deep Charts* to *End of an Age*. The bestiary has a Leviathans tab (← →).

## Architecture

```
main.go            entry point, flags
data/              embedded JSON content: species, regions, world chart, equipment, boats, fittings, quests, leviathans, crafting
equipment/         gear, boat and fitting types + catalog loader
quests/            quest book & progress, procedural contracts, reputation tiers
combat/            leviathan definitions, 3-phase encounter engine, skill-based autopilot
fishing/           species codex, spawn rules, cast/bite/fight simulation, bestiary
world/             world chart, pathfinding, currents, fog of war, regions, clock, tide, weather
economy/           market pricing & demand, shop rules, crafting recipes & material drops
player/            player state, XP/levels, hold, bait
game/              Game state, fishing session engine, save/load
terminal/          Bubble Tea UI (screens only call game actions)
```

* **Data-driven:** all fish, regions, spots, weather and gear live in `data/*.json`. To add a species or a piece of gear, edit the JSON. Loaders validate it at startup: ranges, duplicate IDs, cross-references and map row widths.
* **Gameplay has no UI dependency:** the fight is a pure, deterministic simulation (`fishing.Fight.Step`) on a fixed 100 ms tick. The tests drive it with a scripted "skilled player" to check balance.
* **Saves** are versioned JSON:
  * Writes are atomic (temp file + rename).
  * The previous save is kept as `.bak`.
  * If the main file is corrupt, the game loads the backup, keeps the bad file for inspection and tells you.
  * Saves from a newer version are refused rather than misread.
  * Older saves are upgraded on load. A Phase 2 (v1) save keeps your money, gear, hold and bestiary, and is moored at Pelican Bay with a fully fuelled skiff. A Phase 3 (v2) save gains a quest log, and its charted regions count as visited. A v3 save gains empty material stores and Leviathan records.

## Tests

```
go test ./...
```

The tests cover fight balance across gear tiers, spawn rules, bite timing, bestiary records, the full cast-to-sell loop, shop rules, market saturation, save round-trip and corruption recovery, and rendering every screen at several terminal sizes. For Phase 3 they also cover boat-tier gating, a full skiff voyage to Coral Coast, currents and storm effects, running out of fuel and being towed, harbour services, the import premium and the v1→v2 save migration. For Phase 4 they cover automatic, notice-board and turn-in quests, treasure searches (every treasure must actually be findable), bottle events, contract delivery and expiry, reputation discounts, fittings carrying over to a new boat, open-water fishing and the v2→v3 migration. For Phase 5 they cover Leviathan balance by skill and gear (with a human-like autopilot), brace timing, the phase sequence, crafting, material drops, tier-4 gating, hunt requirements and order, a full hunt to victory with rewards and quest completion, towing a crippled ship, the v4 save, and a UI run through every hunt phase.

To eyeball layouts without a terminal, `$env:DUMP_OUT="$PWD\screens.txt"; go test ./terminal -run Dump -count=1` (PowerShell) writes plain-text renders of the main screens.

## Balance simulator

`cmd/simulate` plays from a fresh save with a bot that behaves like a human player:
* It misses the sonar band, reacts slowly, strikes too early at nibbles, misreads the fish and lags in fights.
* It manages fuel, repairs, bait and upgrades, and chooses where to fish by what has paid best.
* It hunts epic and legendary fish when the bestiary conditions line up.
* It takes quests and local contracts, follows treasure clues, and buys fittings with spare money.
* In the endgame it buys the expedition ship, farms materials, crafts, and hunts Leviathans with the same autopilot the combat tests use.

It prints a timeline and a progression report.

```
go run ./cmd/simulate -days 90 -skill normal -seed 1     # casual | normal | expert
go run ./cmd/simulate -odds                              # epic/legendary spawn odds
```

`go test ./cmd/simulate` checks the pacing so that a content change can't quietly break progression.

Current pacing (normal skill, about 20 minutes of real play per in-game day):

| Milestone | Day |
|---|---|
| Level 3, braid line, Coral Coast | 2–4 |
| Coastal Trawler | 6–8 |
| Level 5 | ~10 |
| Ice-class Cutter | 14–18 |
| Level 7 and top-tier gear | 26–34 |
| First legendary | 22–84 (about one per 90 days, more if you hunt) |
| Quests completed by day 90 | 23–24 of 24 |
| Contracts by day 90 | 31–36 taken, 30–65% fulfilled |
| Expedition Ship | 64–69 |
| Trench Wyrm / Stormcaller / Pale Matriarch defeated | ~70 / 73–82 / 85–93 |
| Full completion (normal) | ~90 days, about 30 h of play (casual about 45 h) |

Skill matters: an expert earns about 25% more than a casual player and loses far fewer fish.

Leviathan win rates (first attempt, minimum gear): Trench Wyrm 31% casual (57% with hull plating), 76% normal, 89% expert. Stormcaller 76% normal, 92% expert. Pale Matriarch with crafted gear 61% normal, 80% expert, and about 1% without the Leviathan Line.

**Known gap:** after the last Leviathan (around day 90) there is nothing left to spend money on, and players pass 300–500k cr by day 180. The game is complete, but a post-game money sink (trophies, a museum, prestige gear) would be the natural next addition.

## Roadmap status

| Phase | Status |
|---|---|
| 1 Foundation: UI, player, save/load, first location | ✅ done |
| 2 Core gameplay: fishing, 18 species, inventory, buy/sell, bestiary | ✅ done |
| 3 Exploration: world chart, navigation, currents, 4 regions, 41 species, boats, fuel, hull, harbour services | ✅ done |
| 4 Progression: 19 quests incl. treasure hunts, contracts, reputation, ship fittings, open-water fishing, 52 species | ✅ done |
| 5 Endgame: 2 deep regions, tier-4 ship, 12 deep species (64 total), crafting, 3 Leviathan boss fights, 5 endgame quests | ✅ done |
