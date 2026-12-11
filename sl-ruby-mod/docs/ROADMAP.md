# Ruby Mod — Future Features Roadmap
## Bloodstone Ecology & Ruby Charging

> Future design reference. **Not to be implemented until the Resonance
> system is complete and stable.** Nothing here is final.

## Status (December 2026)

- **Ruby Charging — foundations and first applications are implemented:**
  per-tool charge stored as a data component (`item/charge/`), gain from
  movement using the sensor's movement rules, decay, a charge bar on the
  item icon, charge-spending tool abilities, and the **Ruby Cell** block
  (charged by adjacent Resonance Sensors, released by redstone into
  springs, cart boosts or tool recharging). See the README for the rules.
- **Still open:** Ruby Cell textures (`ruby_cell_*` are referenced by the
  models but not drawn yet), charge-consuming machinery, and everything
  under Bloodstone Ecology and Integration below.

## Design philosophy

| System | Main purpose |
|---|---|
| Resonance | Detecting and transmitting physical movement |
| Charging | Accumulating and consuming energy |
| Bloodstone Ecology | Interacting with the natural environment |

The systems should complement each other without being mandatory
dependencies. Ruby should add new interactions with the world, not
stronger versions of existing things.

## 1. Ruby Charging (comes first)

Ruby components accumulate charge and spend it.

- **Sources (candidates):** movement/resonance events, resonance
  emitters, dedicated charging blocks, other mod mechanisms.
- **Properties:** charge level (visual stages, effect strength), capacity
  (per component), discharge (gradual or instant), decay (gradual loss vs
  retained indefinitely — an open balance decision).
- **Applications:** charge-consuming machinery (speed, efficiency, special
  processing, activation); Ruby tools with charge-dependent *utility*
  (secondary abilities, resonance interaction — not more damage or speed);
  Ruby blocks that act at thresholds, release stored resonance, or sustain
  an effect while charged.

## 2. Bloodstone Ecology

Ruby deposits influence their surroundings.

- **Environment:** subtle vegetation changes, blocks that react to
  resonance, mineral interactions under specific conditions.
- **Entities:** some mobs attracted to deposits or reacting to resonance;
  different mobs react differently, each with a clear gameplay purpose.
- **Resonance links:** changes after repeated resonance, deposits reacting
  to movement, plants responding to intensity, natural resonance sources
  in ruby-rich areas.
- **Constraints:** not a generic corruption mechanic; predictable and
  understandable; no excessive particles or constant block updates; mind
  world-gen and performance; configurable where practical.

## 3. Integration ideas

1. Deposits slowly gain charge under certain conditions.
2. Resonance events influence nearby deposits.
3. Ecological elements interact with stored charge.
4. Fully charged components produce stronger environmental effects.
5. Ruby-rich areas become natural resonance sources.

## 4. Development order

1. **Charging foundations:** representation, storage/capacity,
   charge/discharge, visual feedback.
2. **Charging applications:** charge-dependent blocks, resonance
   integration, machinery/utility uses.
3. **Bloodstone Ecology:** environmental rules, ecological behaviour,
   entity interactions, world-gen.
4. **Integration:** connect all three, test, balance performance and
   clarity.

## 5. Rules for implementation

- Inspect the existing implementation before proposing integrations.
- Keep compatibility with the current architecture; no unnecessary
  dependencies.
- Prioritise performance and vanilla-like behaviour.
- Present trade-offs before implementing ambiguous mechanics.

## Notes on the current code (written at the first Resonance Sensor, before charging)

- `ResonanceSensorBlockEntity` already computes a per-entity movement
  strength each scan. That value is the natural input for charging from
  movement, without a second detection system.
- A charge-holding block can follow the same pattern: a `BlockEntity` with
  a server ticker, charge saved to NBT, and a block-state property for
  visual stages (like `POWER` on the sensor).
- Ruby ores are plain `DropExperienceBlock`s with no ticking. Ecology on
  deposits would need random ticks, which already run at a bounded rate
  and are the cheapest option, rather than block entities on every ore.
