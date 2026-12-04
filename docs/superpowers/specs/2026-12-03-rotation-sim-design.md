# arcanist: WoW Forever rotation simulator, design

Date: 2026-12-03
Status: approved 2026-12-04

## Intent

Ben is levelling a mage in **World of Warcraft: Forever** (Blizzard's "Classic+" branch, launched
2026-11-04: vanilla-based, rebalanced, level cap 60). He's level 14. In an earlier chat he worked
out candidate rotations by hand ("Frostbolt, Frostbolt, Fire Blast"; "Fireball, Arcane Missiles,
Fire Blast"; "Frost Nova into Arcane Explosion") with back-of-envelope damage-per-mana numbers.
He wants a terminal app that takes the guesswork out: define spells and rotations, run them
against each other many times, and see **which is statistically best on damage per mana and on
damage per second**, as numbers and graphs.

It's pure math. A spell has a cast time, does damage, costs mana, may leave a damage-over-time
effect, may have a cooldown. No positioning, movement or getting hit.

## Goals

- Compare any number of rotations on two headline metrics:
  - **DPM**: damage per mana spent.
  - **DPS**: damage per second of fight time.
- Statistical, not a single number: run each rotation many times (Monte Carlo, damage rolls,
  crits, misses) and show mean and spread, plus the exact expected value alongside.
- Spell data and combat rules live in editable files, because Forever's data is incomplete and
  changes as Ben levels (higher ranks, new spells).
- Number of targets is a scenario setting, so Arcane Explosion's break-even (2+ targets) shows up.
- A good-looking TUI (Bubble Tea) with tables and terminal charts.

## Non-goals (for now)

- Physical modelling: range, mob movement, melee, spell pushback, interrupts, kiting.
- Talents, gear and spell power. (The data format should leave room for a spell-power
  coefficient later; see below.)
- Other classes, threat, healing, buffs on the player.
- Fetching spell data from the web.

## Anti-goals

- Numbers hard-coded in Go. If Ben can't change a value by editing a file, it's wrong.
- Presenting guessed mechanics as fact. Anything not confirmed for Forever is labelled as an
  assumption in the data file and visible in the UI.
- A sim whose results can't be checked by hand: the expected-value column exists so a simple
  rotation can be verified with a calculator.

## Constraints

- Forever spell data found so far is **rank 1 only** (warcraft.wiki.gg "Forever" sections, edited
  as recently as 2026-12-01). Ben has higher ranks at 14; he will type tooltip values in.
- Forever's combat rules (hit chance, crit chance/multiplier, GCD, regen) are **unconfirmed**.
  Defaults come from Classic Era and are flagged `assumed`.
- Go 1.25 is installed. Bubble Tea / Lip Gloss / Bubbles for the UI.

## Approaches considered

| | Approach | Trade-off |
|---|---|---|
| A | Python + Textual + plotext | Fastest to change; matches Ben's other projects. |
| **B** | **Go + Bubble Tea** (picked) | Single fast binary, slicker TUI; terminal charting libs are thinner. |
| C | Analytic only (expected values) | Simplest, instant; loses the spread, so can't say "reliably better". |

**Picked: B**, Ben's call ("B is cooler"). C survives as the expected-value column inside B.

## Design

### Data files (TOML, in a `data/` dir next to the binary or passed with `--data`)

**`spells.toml`**: one entry per spell rank Ben has.

```toml
[[spell]]
id = "fireball"         # what rotations refer to
name = "Fireball"
rank = 1
school = "fire"
mana = 30
cast = 1.5              # seconds; 0 = instant
cooldown = 0            # seconds
damage = [15, 23]       # min, max direct damage
dot = { total = 2, duration = 4, ticks = 2 }   # optional
source = "warcraft.wiki.gg/wiki/Fireball#Forever (rank 1)"

[[spell]]
id = "arcane_missiles"
mana = 85
channel = { duration = 3, ticks = 3, per_tick = 25 }  # replaces cast/damage
# ...

[[spell]]
id = "arcane_explosion"
mana = 75
cast = 0
damage = [32, 36]
aoe = true              # hits every target in the scenario
```

Rank-1 Forever values to seed it with (from the earlier chat / wiki):

| Spell | Mana | Cast | CD | Damage |
|---|---|---|---|---|
| Fireball | 30 | 1.5 | 0 | 15–23 + 2 over 4s |
| Frostbolt | 25 | 1.5 | 0 | 18.8–20.8 (slow: no effect in sim) |
| Fire Blast | 40 | 0 | 8 | 27–35 |
| Arcane Missiles | 85 | 3s channel | 0 | 25/s × 3 |
| Frost Nova | 55 | 0 | 25 | 21.5–23.5, AoE |
| Arcane Explosion | 75 | 0 | 0 | 32–36, AoE |

Optional per-spell `coefficient` field is accepted and ignored until spell power exists.

**`rules.toml`**: combat rules, each with an `assumed = true/false` flag shown in the UI.

```toml
gcd = { value = 1.5, assumed = true }
hit_chance = { value = 0.96, assumed = true }      # same-level target, Classic
crit_chance = { value = 0.05, assumed = true }
crit_multiplier = { value = 1.5, assumed = true }
dots_can_crit = { value = false, assumed = true }
channel_ticks_can_miss = { value = false, assumed = true }   # Classic rolls hit once per cast
in_combat_regen = { value = 0, assumed = true }    # mana/s while casting (5-second rule)
```

**`rotations.toml`**: rotations as priority lists.

```toml
[[rotation]]
name = "Frostbolt spam + Fire Blast"
priority = [
  { spell = "fire_blast" },              # cast if off cooldown and affordable
  { spell = "frostbolt" },
]

[[rotation]]
name = "Fireball opener, Missiles, Blast finish"
sequence = ["fireball", "arcane_missiles", "fire_blast"]   # castsequence-style, then loops
then = "repeat"          # or "priority:<rotation name>" to fall back

[[rotation]]
name = "Nova + Explosion"
priority = [
  { spell = "frost_nova" },
  { spell = "arcane_explosion" },
]
```

**Sequences behave like the real `/castsequence` macro** (Ben's call): if the next step is on
cooldown, the sequence is stuck on it and the sim waits until it's ready, then casts it and moves
on. If the next step is unaffordable and in-combat regen can't cover it before `max_duration`, the
fight ends OOM. Each fight starts at step 1 (like `reset=target`). The point is an honest score for
the macro as pressed; the equivalent priority-list rotation shows the "smart" version, and the gap
between them is what the macro costs.

Priority entry conditions (all optional, ANDed): `ready` (implicit), `if_target_hp_below = 0.2`,
`if_dot_missing = true`, `if_mana_above = 100`. Keep the condition set small; add more only when
a real rotation needs one.

**`scenarios.toml`**:

```toml
[[scenario]]
name = "Single mob"
target_hp = 300          # per target
targets = 1
start_mana = 400         # Ben's level-14 mana pool, edited by him
max_duration = 120       # seconds, safety cap
iterations = 10000
seed = 0                 # 0 = random each run; fixed = reproducible

[[scenario]]
name = "Full mana bar"   # how much damage one bar of mana buys
target_hp = "inf"
targets = 1
```

### Simulation engine (pure Go package, no UI imports)

Event-driven, one iteration at a time:

1. At each decision point, pick the first priority entry whose spell is off cooldown, affordable
   and whose conditions hold. If none is castable and nothing can become castable (out of mana),
   the fight ends **OOM**. If something will come off cooldown, advance time to it.
2. Casting: pay mana at cast start; advance by `max(cast, gcd)` for casts, by the GCD for
   instants. Roll hit, then damage uniformly in `[min, max]`, then crit.
3. Channels: one hit roll per cast; ticks land at even intervals; the next decision happens at
   channel end.
4. DoTs: ticks scheduled as events; reapplying refreshes (Classic behaviour, assumed).
5. AoE spells apply the roll to each living target independently.
6. Fight ends when all targets are dead, OOM, or `max_duration` is reached.

**Timing (my call):** cast-time spells land at cast end; instants land at cast start; channel
ticks land at their tick times; DoT ticks at their tick times. Fight time stops at the moment the
killing damage lands, not at the end of the cast or GCD. Ticks after a target dies are dropped.
For OOM / timeout endings, time is the moment the fight ends.

**Expected-value column (my call):** a deterministic replay of the same rotation where every
roll is replaced by its expectation (damage = mean × hit chance × (1 + crit chance × (mult − 1))).
It's exact for unconditional rotations and an approximation for ones with HP/DoT conditions;
the UI marks it "≈" for those.

Per iteration it records: total damage (capped at target HP, so overkill doesn't inflate DPM),
time, mana spent, end reason, and per-spell casts/damage.

**Metrics** per rotation × scenario:
- DPS = damage / time; DPM = damage / mana spent.
- Time to kill, mana per kill, OOM rate.
- Mean, p10/p50/p90, histogram.
- Expected value computed analytically for the same rotation (no randomness) shown next to the
  Monte Carlo mean as a sanity check.
- Head-to-head: with a shared seed per iteration, "A beats B in X% of fights" plus the mean
  difference with a 95% interval, so Ben can tell "reliably better" from noise.

Performance target: 10k iterations × a handful of rotations in well under a second.

### TUI (Bubble Tea + Lip Gloss + Bubbles; charts via ntcharts or hand-drawn bars)

```
┌ arcanist ─ Scenario: Single mob (300 HP, 1 target, 400 mana) ──────── [s] scenario ┐
│ Rotations                │  Rotation               DPS (p50)   DPM (p50)   OOM%   │
│ [x] Frostbolt + Blast    │  Fireball/AM/Blast       24.1 ±2.3   0.86 ±.04    0%    │
│ [x] Fireball/AM/Blast    │  Frostbolt + Blast       17.9 ±1.1   0.83 ±.03    0%    │
│ [ ] Nova + Explosion     │  sort: [d]ps  [m]dpm                                   │
├──────────────────────────┴──────────────────────────────────────────────────────────┤
│ DPS distribution                                                                    │
│  ▁▃▆█▆▃▁            Frostbolt + Blast                                               │
│          ▁▂▅█▇▄▂▁   Fireball/AM/Blast                                               │
├─────────────────────────────────────────────────────────────────────────────────────┤
│ ⚠ assumed: gcd, hit, crit, regen   [r] rerun  [e] reload files  [b] breakdown  [q] │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

Views: comparison table (sortable by DPS/DPM), distribution chart (toggle DPS/DPM), per-spell
breakdown for the selected rotation (casts, damage share, mana share), head-to-head for two
selected rotations. `e` reloads the TOML files so Ben can edit in another pane and re-run.

A headless mode (`arcanist run --scenario X --json`) prints the same results, for tests and
quick checks.

## Left to the builder

- Package layout, module name, TOML library, chart library vs. hand-drawn.
- Exact keybindings and colours, within the sketch above.
- Histogram bucket count, how the ± spread is displayed.
- Whether data files are embedded as defaults and copied out on first run.
