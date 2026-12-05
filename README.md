# arcanist

**A terminal rotation simulator for World of Warcraft: Forever.** It shows which spell rotation
gets the most out of your mana bar and which one kills fastest. The answers are statistical, so a
lucky crit doesn't decide the winner.

```
arcanist · Single mob — 300 HP × 1, 400 mana, 10000 runs   [s] next scenario
╭────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╮
│   Rotation                                  DPS p50 (p10–p90)  DPM p50 (p10–p90)  OOM   EV DPS  EV DPM             │
│ › [x] Fireball, Missiles, Blast (priority)  22.2 (14.2–28.6)   0.82 (0.68–0.90)   15%   22.2    0.82               │
│   [x] Nova + Explosion                      21.1 (16.8–23.3)   0.45 (0.36–0.49)   100%  20.8    0.44               │
│   [x] Frostbolt + Blast (priority)          14.3 (13.3–16.7)   0.76 (0.71–0.81)   32%   14.3    0.76               │
│   [x] Fireball, Missiles, Blast (macro)     14.2 (12.5–15.2)   0.81 (0.72–0.87)   95%   13.9    0.80               │
│   [x] Frostbolt spam                        12.5 (12.0–13.3)   0.75 (0.72–0.80)   27%   12.5    0.75               │
│   [x] Fireball spam                         10.5 (9.6–11.3)    0.63 (0.57–0.68)   100%  10.4    0.63               │
│ sorted by DPS · [d] DPS  [m] DPM · space select · ≈ approximate EV                                                 │
╰────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
╭────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╮
│ DPS distribution  [tab] DPS/DPM                                                                                    │
│ Fireball, Missiles, Blast (priority)  ▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▂▁▁▁▁▁▁█▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▄ │
│ Nova + Explosion                      ▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▂▂▂▁▁▁▁▁▁▁▁▁▁▂▄██▄▂▁▁▂▂▃▂▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁ │
│ Frostbolt + Blast (priority)          ▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▂▂▂█▁▁▁▁▁▁▁▄▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁ │
│ Fireball, Missiles, Blast (macro)     ▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▂▂▁▁▁▁▁▁▂▂▂▂▆█▆▅▃▂▁▁▁▁▁▁▁▁▁▁▁▁▂▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁ │
│ Frostbolt spam                        ▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▂▂▂▄█▁▆▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁ │
│ Fireball spam                         ▁▁▁▁▁▁▁▁▁▁▁▁▂▂▃▅▆██▆▄▂▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁ │
│                                       5.1                                                                     28.6 │
╰────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
⚠ assumed: channel_ticks_can_miss, crit_chance, crit_multiplier, dots_can_crit, gcd, hit_chance, in_combat_regen
space select · [r]erun · [e] reload · [b]reakdown · [h]ead-to-head · [q]uit
```

You describe your spells and rotations in plain text files. arcanist plays every rotation through
the same fight thousands of times, rolling damage, misses and crits each time, and compares them on:

- **Damage per mana (DPM):** how far your mana bar goes. This matters most when levelling, because
  drinking is downtime.
- **Damage per second (DPS):** how fast the mob dies.

It's pure spell math: cast times, cooldowns, the global cooldown, mana costs, damage over time,
channels and AoE. Range, movement, getting hit, threat, gear and talents aren't modelled (yet).

> arcanist is a fan-made tool. It isn't affiliated with or endorsed by Blizzard Entertainment.
> World of Warcraft is a trademark of Blizzard Entertainment, Inc.

## Contents

- [Install](#install)
- [Quick start](#quick-start)
- [How to interpret the results](#how-to-interpret-the-results)
- [Describing your character](#describing-your-character)
- [What's modelled, and what's assumed](#whats-modelled-and-whats-assumed)
- [Development](#development)

## Install

You need [Go](https://go.dev/dl/) 1.25 or newer.

```sh
go install github.com/benjaminmikiten/arcanist/cmd/arcanist@latest
```

Or from a clone:

```sh
git clone https://github.com/benjaminmikiten/arcanist
cd arcanist
go build -o arcanist ./cmd/arcanist
```

The binary has starter data sets built in, so it runs straight away:

| `--class` | What's in it |
|---|---|
| `mage` (default) | Level 14: Fireball, Frostbolt, Fire Blast, Arcane Missiles, Frost Nova, Arcane Explosion |
| `warlock` | Level 16: Shadow Bolt, Immolate, Corruption, Bane of Agony, Drain Soul, Drain Life |

All spell values are Forever **rank 1**, from the "Forever" sections of
[warcraft.wiki.gg](https://warcraft.wiki.gg/wiki/World_of_Warcraft:_Forever). The wiki doesn't list
higher ranks by level yet, so swap in your own tooltip numbers.

## Quick start

```sh
arcanist                                   # interactive view, built-in mage data
arcanist --class warlock                   # built-in warlock data
arcanist --data ~/wow/my-mage              # your own data directory (enables live reload)
arcanist run --scenario "Single mob"       # print a table and exit
arcanist run --scenario "3-mob pack" --json
arcanist run --scenario "Single mob" --rotations "Frostbolt spam,Fireball spam" --seed 1
```

To make your own data set, copy a class folder from this repo (`data/mage/` or `data/warlock/`),
edit the numbers, and point `--data` at it. In the interactive view, press `e` after saving a file
to reload it.

### Keys

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` | move the cursor |
| `space` | include or exclude the rotation under the cursor |
| `d` / `m` | sort by DPS / by DPM |
| `tab` | switch the chart between DPS and DPM |
| `s` | next scenario |
| `r` | run again with fresh dice |
| `e` | reload the data files |
| `b` | per-spell breakdown of the rotation under the cursor |
| `h` | head-to-head (exactly two rotations selected) |
| `q` | quit |

The interactive view needs a terminal about 120 columns wide.

## How to interpret the results

Each **run** is one fight: the rotation casts against the scenario's target(s) until they die, you
run out of mana, or the time cap is reached. A scenario runs 10,000 fights per rotation by default.

### The table

| Column | What it means |
|---|---|
| **DPS p50 (p10–p90)** | Damage per second. The first number is the **median** fight. The range in brackets covers the middle 80% of fights: 1 in 10 did worse than the low end and 1 in 10 did better than the high end. |
| **DPM p50 (p10–p90)** | Damage per point of mana spent, shown the same way. |
| **OOM** | Share of fights that ended because you couldn't afford the next spell. |
| **EV DPS / EV DPM** | The **expected value**: the same rotation played once with every roll replaced by its average (average damage × hit chance × average crit bonus). Use it as a sanity check you could do with a calculator. `≈` marks rotations with conditions, where it's only an approximation. |
| **TTK p50** (`run` output only) | Median time to kill, counted **only over fights that ended in a kill**. |

Some details that matter when you read these numbers:

- **Damage is capped at the target's remaining HP.** Overkill doesn't count, so a 300-damage nuke
  that finishes a 10-HP mob scores 10.
- **The fight clock stops at the killing blow,** not at the end of the cast or global cooldown.
- **Mana spent is mana paid,** including the last cast of a fight that ran out of mana while its
  damage-over-time ticked.

### Which number should I care about?

It depends on what's limiting you.

- **Levelling solo:** usually **DPM**. Every point of mana you save is time you don't spend
  drinking. A rotation with 10% more DPS but 15% worse DPM is often slower overall.
- **Groups and dungeons, where a healer and a fixed fight length set the pace:** **DPS**, as long
  as you don't run out of mana before the fight ends. Check the **OOM** column.
- **Packs of mobs:** switch to a multi-target scenario. AoE spells look terrible on one target and
  dominate on three. In the default data, Nova + Explosion has the worst DPM against one mob (0.45)
  and the best against three (1.27).

The **"Full mana bar"** scenario (a target with infinite HP) answers "how much total damage does
one bar of mana buy with this rotation?" For that scenario DPM is the headline number. Every
fight ends OOM, so ignore the OOM column there.

### Spread: the p10–p90 range

A wide range means the outcome depends on luck. In the screenshot above, "Fireball, Missiles,
Blast" shows **22.2 (14.1–28.6)**: usually great, occasionally poor, because Arcane Missiles
crits are swingy and a miss on a 3-second channel is expensive. "Frostbolt spam" shows
**12.5 (12.0–13.3)**: slower, but very predictable.

When two rotations' medians are close and their ranges overlap heavily, the table alone can't tell
you which is better. That's what head-to-head is for.

### Reading the chart

Each row is a histogram of all 10,000 fights for that rotation on a **shared axis** (low value
left, high value right), so rows can be compared directly. Taller blocks mean more fights landed
there.

Spiky, comb-like shapes are normal at low level. Fights last only a handful of casts, so results
bunch into a few distinct outcomes, such as "killed in 9 casts" or "needed a 10th".

### Head-to-head (`h`)

Select exactly two rotations and press `h`. Both rotations play each fight with **the same dice**,
meaning the same random seed for fight #1, #2, and so on. Luck that would help one rotation helps
the other the same way, so the comparison isolates the rotation itself. A typical line:

```
DPS: Fireball, Missiles, Blast (priority) wins 96% of 10000 fights · better by +8.0 (95% CI +7.9 to +8.1)
```

- **"wins 96% of fights"**: in 96% of identical fights, A did better than B. Ties count as half a
  win. Around 50% means there's no real difference. 60% is a slight edge. 90% or more is
  decisive.
- **"better by +8.0"**: the average gap per fight, in the metric's units (DPS here, damage per mana
  for DPM, seconds for TTK). Positive always means A is better; for TTK, positive means A kills
  faster.
- **"95% CI +7.9 to +8.1"**: the confidence interval for that average gap. If it **doesn't
  include zero**, the difference is real and not simulation noise. If it straddles zero (for
  example −0.3 to +0.4), treat the two rotations as equal.

A win rate and a gap can tell different stories. The macro and priority versions of
"Fireball, Missiles, Blast" differ on DPM by only **+0.01 per mana** (CI +0.01 to +0.02): real,
but tiny. Yet the priority version wins **64%** of fights. "Usually slightly better" is not the
same as "much better."

### Per-spell breakdown (`b`)

For the rotation under the cursor, this shows each spell's average casts per fight, its share of
your damage, its share of your mana, and its own damage per mana. If a spell takes a bigger share
of your mana than of your damage, it's dragging your efficiency down.

### Common traps

- **TTK only counts kills.** A rotation that usually runs out of mana can show a fast TTK, because
  only its few lucky kills are counted. Always read TTK together with OOM. Head-to-head TTK uses
  only fights where *both* rotations killed, and it reports how many that was ("of N fights").
- **OOM is rounded.** "100%" can mean 99.6%.
- **Results are only as good as the data.** The starter spells are rank 1. If you're level 14,
  your real ranks hit harder and some cost more or cast slower. Enter your own numbers.
- **Assumed rules move every number.** Hit chance, crit chance and the rest are listed at the
  bottom of the screen until you confirm them (see below).
- **Re-running changes the last digit.** With a seed of `0`, each run uses fresh dice. Medians
  move a little between runs, so differences smaller than that wobble aren't real. Set a `seed` in
  the scenario (or pass `--seed` to `run`) for repeatable output.

## Describing your character

Four TOML files, all in one directory. Nothing is hard-coded, and every file is checked on load:
typos, unknown keys and impossible values are reported with the file and entry name.

### `spells.toml`

One entry per spell rank you have. Copy the numbers from your in-game tooltips:

```toml
[[spell]]
id = "fireball"          # what rotations refer to
name = "Fireball"
rank = 2
school = "fire"
mana = 45
cast = 2.0               # seconds; 0 = instant
cooldown = 0
damage = [31, 45]        # min, max
dot = { total = 8, duration = 6, ticks = 3 }   # optional damage over time
source = "my spellbook"

[[spell]]
id = "arcane_missiles"
mana = 85
channel = { duration = 3, ticks = 3, per_tick = 25 }   # replaces cast + damage

[[spell]]
id = "arcane_explosion"
mana = 75
cast = 0
damage = [32, 36]
aoe = true               # hits every target
```

### `rotations.toml`

Two kinds:

```toml
# Priority: at each moment, cast the first spell that's ready, affordable,
# and whose conditions hold. This is how a skilled player thinks.
[[rotation]]
name = "Frostbolt + Blast (priority)"
priority = [
  { spell = "fire_blast", if_target_hp_below = 0.2 },  # execute below 20% HP
  { spell = "frostbolt" },
]

# Sequence: works exactly like a /castsequence macro. If the next spell is on
# cooldown, the sequence WAITS for it, just as the macro gets stuck in game.
[[rotation]]
name = "Fireball, Missiles, Blast (macro)"
sequence = ["fireball", "arcane_missiles", "fire_blast"]
then = "repeat"            # or "priority:<rotation name>" to switch after one pass
```

Conditions on priority entries (all optional, combined with AND):

| Condition | Casts only when… |
|---|---|
| `if_target_hp_below = 0.2` | the current target is below 20% of its max HP |
| `if_dot_missing = true` | this spell's damage over time isn't already ticking on the target |
| `if_mana_above = 100` | you have more than 100 mana |

Comparing a `sequence` with the equivalent `priority` rotation shows what your macro costs you.
In the default data, the macro gives up about 8 DPS by waiting on Fire Blast's cooldown.

### `scenarios.toml`

```toml
[[scenario]]
name = "Single mob"
target_hp = 300          # per target; "inf" = never dies (measures a full mana bar)
targets = 1
start_mana = 400         # your mana pool
max_duration = 120       # seconds; safety cap
iterations = 10000
seed = 0                 # 0 = fresh dice each run; any other number = repeatable
```

### `rules.toml`

Global combat rules. Each one has an `assumed` flag:

```toml
gcd = { value = 1.5, assumed = true }
hit_chance = { value = 0.96, assumed = true }       # vs. a same-level target
crit_chance = { value = 0.05, assumed = true }
crit_multiplier = { value = 1.5, assumed = true }
dots_can_crit = { value = false, assumed = true }
channel_ticks_can_miss = { value = false, assumed = true }
in_combat_regen = { value = 0, assumed = true }     # mana per second while fighting
```

## What's modelled, and what's assumed

WoW: Forever launched in November 2026, and its combat formulas aren't fully documented yet. The
starter values are Classic Era behaviour, flagged `assumed = true`, and every screen lists them.
Once you've confirmed a value in game, change it and set `assumed = false`.

The mechanics arcanist currently implements:

- A cast lands when it finishes; an instant lands immediately. Both trigger the global cooldown.
- A channel ticks evenly over its duration. Hit is rolled once per cast (unless
  `channel_ticks_can_miss`), and crit is rolled per tick.
- A DoT starts when its direct hit lands, and only if that hit landed. Recasting restarts it and
  drops the remaining ticks, which is why Fireball spam loses most of its burn.
- An AoE spell rolls separately for each living target. A single-target spell hits the first
  living target.
- Running out of mana: if regen can't cover the next spell before the time cap, the fight ends OOM
  once any damage already in flight has landed.

Not modelled: spell power and gear, talents, buffs, resistances, partial resists, spell pushback,
movement, and anything to do with the mob fighting back.

Warlock-specific gaps to keep in mind:

- **Life Tap isn't modelled yet.** Real warlocks turn health into mana, so treat warlock DPM and
  OOM numbers as "before Life Tap."
- **Pets aren't modelled.** Your Imp's Firebolt or Voidwalker adds damage on top of these numbers.
- **Drain Life's healing isn't counted,** only its damage. That understates it if you value the
  health.
- **Bane of Agony's tick count is assumed** (12 ticks over 24 sec, like Classic's Curse of Agony).
  The total, 72, is from the wiki.

## Development

```sh
go test ./...           # unit tests, including hand-checked fight timings
go test -race ./...
go run ./cmd/arcanist run --scenario "Single mob" --seed 1
```

Layout:

| Path | What |
|---|---|
| `internal/data` | Loading and validating the TOML files |
| `internal/sim` | The fight engine: one fight, event-driven, with a pluggable `Roller` (random, or expected values) |
| `internal/stats` | Percentiles, histograms, paired head-to-head comparison |
| `internal/runner` | Runs batches in parallel with paired seeds |
| `internal/report` | Number formatting shared by the CLI and TUI |
| `internal/tui` | The Bubble Tea interface |
| `cmd/arcanist` | Entry point: the interactive view and the `run` subcommand |
| `data/<class>/` | Starter data sets (`mage`, `warlock`), also embedded in the binary |

Design notes are in `docs/superpowers/specs/` and the implementation plan is in
`docs/superpowers/plans/`.

Contributions are welcome, especially confirmed Forever combat numbers. Please include a source
(a tooltip screenshot, a combat log, or a reputable database) with any change to `data/`. New
classes go in a new `data/<class>/` folder and are picked up by `--class` automatically.

## License

[MIT](LICENSE)
