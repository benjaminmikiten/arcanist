# arcanist

A terminal app for comparing **WoW Forever** mage rotations. It plays each rotation thousands of
times, with random damage rolls, misses and crits, and shows which one gets the most **damage per
mana** (DPM) and **damage per second** (DPS), with the spread and the exact average beside them.

It's pure spell math. Distance, movement and getting hit aren't modelled.

## Run it

```sh
go install ./cmd/arcanist      # or: go build -o arcanist ./cmd/arcanist
arcanist                       # the interactive view (reads ./data, or built-in defaults)
arcanist --data ~/my-mage      # use your own data directory
arcanist run --scenario "Single mob"            # plain table
arcanist run --scenario "3-mob pack" --json     # JSON
arcanist run --scenario "Single mob" --rotations "Frostbolt spam,Fireball spam" --seed 1
```

### Keys

| Key | Does |
|---|---|
| `↑`/`↓` (`k`/`j`) | move |
| `space` | include/exclude the rotation under the cursor |
| `d` / `m` | sort by DPS / DPM |
| `tab` | chart DPS ↔ DPM |
| `s` | next scenario |
| `r` | rerun |
| `e` | reload the data files (edit them in another pane first) |
| `b` | per-spell breakdown for the rotation under the cursor |
| `h` | head-to-head (select exactly two rotations) |
| `q` | quit |

## The data files

Everything lives in four TOML files in `data/`. Nothing is hard-coded.

- **`spells.toml`**: your spells. The defaults are Forever **rank 1** values from warcraft.wiki.gg.
  You probably have higher ranks, so copy the numbers from your spellbook tooltips. For example,
  if Fireball rank 2 says "Hurls a fiery ball that causes 31 to 45 Fire damage and an additional
  8 Fire damage over 6 sec", costs 45 mana and takes 2 sec to cast:

  ```toml
  [[spell]]
  id = "fireball"
  name = "Fireball"
  rank = 2
  mana = 45
  cast = 2.0
  damage = [31, 45]
  dot = { total = 8, duration = 6, ticks = 3 }
  ```

  `cast = 0` is an instant. Channels such as Arcane Missiles use
  `channel = { duration, ticks, per_tick }` instead of `cast` and `damage`. `aoe = true` hits every
  target.
- **`rules.toml`**: global cooldown, hit chance, crit chance and multiplier, whether DoTs can crit,
  and mana regen during a fight. Forever hasn't confirmed these, so they're Classic Era values
  marked `assumed = true`. Assumed rules are listed at the bottom of every screen. Set
  `assumed = false` once you've confirmed one.
- **`rotations.toml`**: two kinds of rotation:
  - `priority = [...]`: each moment, cast the first spell that's ready and affordable (and whose
    conditions hold: `if_target_hp_below = 0.2`, `if_dot_missing = true`, `if_mana_above = 100`).
    This is "smart" play.
  - `sequence = [...]`: works like a `/castsequence` macro. If the next spell is on cooldown, it
    **waits** for it, just like the macro gets stuck. Comparing a macro to the matching priority
    rotation shows what the macro costs you. `then = "priority:<name>"` switches to a priority
    rotation after one pass.
- **`scenarios.toml`**: the fight: target HP (or `"inf"` for "how much damage does one mana bar
  buy"), number of targets, your mana pool, a time cap, iterations and seed. **Set `start_mana` to
  your real mana**, because 400 is a placeholder.

## Reading the results

- **DPS / DPM p50 (p10–p90)**: the middle result, and the range 80% of fights fall in.
- **EV**: the same rotation with every roll replaced by its average. It's exact for plain
  rotations. `≈` marks rotations with conditions, where it's only close.
- **OOM**: how often the fight ended because you ran out of mana.
- **Head-to-head**: both rotations get the same dice in each fight, so "A wins 70% of fights" is a
  fair comparison and not luck.

Some mechanics follow Classic and are assumptions for Forever. Fight time stops at the killing
blow. Damage beyond the target's HP doesn't count. Recasting a DoT restarts it, so Fireball spam
loses most of its burn.
