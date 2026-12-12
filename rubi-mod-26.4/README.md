# Rubi Mod

A Fabric mod for Minecraft 26.4 that adds ruby and **resonance**, a
redstone-adjacent system driven by the physical movement of entities.

## Content

- Ruby ore (stone and deepslate), ruby, ruby shards, ruby block
- Beacons: ruby blocks work as pyramid base blocks, and ruby works as payment
- Ruby Heart (consumable: Regeneration II, Strength I, Absorption I)
- Ruby tools and armour
- **Resonance Sensor** — see below

## Resonance Sensor

Detects entities physically moving on top of it and outputs a redstone
signal (0–15) proportional to the strongest movement it senses.

| Rule | Behaviour |
| --- | --- |
| Detection area | Only entities standing on the top face (feet within 0.1 blocks of it, so carpets and rails on top still work). Entities beside or below it are ignored |
| Standing still | Gives no signal: it reacts to movement, not presence (unlike a pressure plate) |
| Scan rate | Every 2 game ticks |
| What counts | Walking or running across it, swimming on it (×1.5), and landing on it (stronger the further the fall, tracked up to 4 blocks above it). Flying over it does not resonate |
| Sneaking | Reduces the entity's resonance to 30% |
| Mass | Bigger entities resonate more (square root of hitbox volume relative to a player, clamped to 0.1×–3×) |
| Hold / decay | The output jumps up instantly and then falls by 1 level per scan, so it takes 1.5 s to fall from 15 to 0 |
| Conduction | Touching sensors (any side) pass the signal along, losing 1 level per sensor like redstone dust. Each sensor outputs the stronger of its own detection and what it receives |
| Comparator | Reads the same 0–15 value |

Tuning constants live at the top of
`src/main/java/me/falix/rubimod/block/resonance/ResonanceSensorBlockEntity.java`.

## Ruby tool charging

Ruby tools charge from your own movement while held in your main hand,
using the same movement rules as the Resonance Sensor (walking, running,
swimming and landings; not flying or standing still; sneaking ×0.3).

| Rule | Behaviour |
| --- | --- |
| Gain | About 98 charge/s walking, 125/s sprinting (full in ~10 s walking, ~8 s sprinting) |
| Capacity | 1000 per tool. A chime plays when a tool becomes full |
| Decay | 2 charge/s, also while the tool is in a chest (a full tool fades in about 8 min) |
| Display | A thin ruby bar along the top of the tool's icon (hotbar and inventories; it pulses when full), plus the tooltip "Charge: X / 1000". The durability bar stays at the bottom |
| Textures | Optional: item models can switch texture with the `rubi-mod:charge` predicate (0.0 empty → 1.0 full) |
| Normal use | Sneak to use any Ruby tool normally without spending charge |

| Tool | Ability | Cost |
| --- | --- | --- |
| Pickaxe | Breaking an ore also mines connected ores of the same type (up to 32) | 15 per extra ore |
| Pickaxe | Right-click: ores within 16 blocks are outlined through walls for 10 s, coloured by ore type (only you see them) | 100, 2 s cooldown |
| Axe | Breaking a log of a natural tree (touching non-placed leaves) fells the whole tree, top first (up to 96 logs) | 5 per extra log |
| Shovel | Digs a 3×3 area facing your look direction (shovel blocks only) | 5 per extra block |
| Hoe | Tilling also tills the 8 blocks around it | 5 per extra block |
| Sword | Right-click: creatures moving within 48 blocks glow through walls for 5 s | 150, 3 s cooldown |

Block-breaking abilities (pickaxe vein, axe, shovel) trigger when you
**break** a block, in survival and creative. Right-click keeps its vanilla
use (stripping logs, making paths, tilling).

Extra blocks are broken as if you mined them: Fortune, Silk Touch, drops
and durability all apply, and the ability stops if charge runs out or the
tool breaks.

Tuning constants: `item/charge/RubyCharge.java` (capacity, decay),
`item/charge/RubyToolCharging.java` (gain), `item/tools/RubyAbilities.java`
and each `Ruby*Item.java` (costs, ranges).

## Ruby Cell

Stores movement as charge and spends it when released. It is directional:
placed like an observer, its **front** faces you.

| Rule | Behaviour |
| --- | --- |
| Charging | A Resonance Sensor touching the cell (any side) adds its measured signal level as charge on every scan (every 2 ticks). One sensor's charge is split between all cells touching it |
| Capacity | 1000 charge. Walking across a sensor once gives about 30 |
| Decay | 0.5 charge per second (a full cell fades in about 33 min). Decay follows world time, so it keeps fading while the chunk is unloaded |
| Front face | A redstone pulse (rising edge) releases the cell |
| Side faces (4) | Timer: a signal of strength N releases the cell automatically every N seconds |
| Back face | Emits a 2-redstone-tick pulse on every release, strength = how full the cell was (0–15) |
| Comparator | 0–15, proportional to stored charge (a comparator into the front face gives "release at a threshold") |
| Visuals | 5 stages (empty, low, medium, high, full) with light level 0, 3, 6, 9, 12 |
| Breaking | Drops the cell; stored charge is lost |

Releasing empties the cell and spends the charge on what is around it:

| Situation | Effect |
| --- | --- |
| Something standing on top | **Spring**: launched upward, up to 16 blocks. A player needs 60 charge per block; bigger entities need more, small ones less. Several entities share the charge. Launched creatures take no fall damage from it |
| Otherwise, minecarts on the blocks beside it | **Cart boost**: pushed along their direction of travel (or away from the cell if stopped). 25 charge per 0.1 blocks/tick, up to 0.8 blocks/tick |
| Otherwise | The charge is simply spent (the back pulse still fires) |
| Right-click with a Ruby tool | **Recharge**: moves charge into the tool; half of what leaves the cell is lost |

Every conversion loses charge, so movement loops always run down.

Tuning constants live at the top of
`src/main/java/me/falix/rubimod/block/charge/RubyCellBlockEntity.java`.

Textures: `ruby_cell_empty/low/medium/high/full` (sides; a ruby window
that fills up with each charge stage), `ruby_cell_front` (release input)
and `ruby_cell_back` (pulse output), in `assets/rubi-mod/textures/block/`.

## Building

Requires JDK 25 (Minecraft 26.4, Fabric Loader 0.20.1, Fabric API 0.169.3+26.4).

Worn armour textures live in `textures/entity/equipment/humanoid/ruby.png` and `humanoid_leggings/ruby.png` (described by `equipment/ruby.json`).
Item models are picked through `assets/rubi-mod/items/*.json`; the `rubi-mod:charge` property works with `minecraft:range_dispatch` item models.

```
./gradlew build
```

The installable mod JAR is `build/libs/rubi-mod-<version>.jar` (not the
`-sources.jar`, and not anything in `build/devlibs/`).

## License

See `LICENSE`.
