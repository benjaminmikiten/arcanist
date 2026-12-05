// Package data loads spells, combat rules, rotations and scenarios from TOML.
package data

import "sort"

type Spell struct {
	ID, Name, School, Source          string
	Rank                              int
	Mana, Cast, Cooldown, Coefficient float64
	Damage                            [2]float64 // min, max; zero for channels
	Dot                               *Dot
	Channel                           *Channel
	AoE                               bool
}

type Dot struct {
	Total, Duration float64
	Ticks           int
}

type Channel struct {
	Duration float64
	Ticks    int
	PerTick  float64
}

type RuleF struct {
	Value   float64
	Assumed bool
}

type RuleB struct {
	Value   bool
	Assumed bool
}

type Rules struct {
	GCD, HitChance, CritChance, CritMultiplier, InCombatRegen RuleF
	DotsCanCrit, ChannelTicksCanMiss                          RuleB
}

// AssumedNames returns the TOML keys of rules flagged assumed, sorted.
func (r Rules) AssumedNames() []string {
	var out []string
	add := func(name string, assumed bool) {
		if assumed {
			out = append(out, name)
		}
	}
	add("gcd", r.GCD.Assumed)
	add("hit_chance", r.HitChance.Assumed)
	add("crit_chance", r.CritChance.Assumed)
	add("crit_multiplier", r.CritMultiplier.Assumed)
	add("in_combat_regen", r.InCombatRegen.Assumed)
	add("dots_can_crit", r.DotsCanCrit.Assumed)
	add("channel_ticks_can_miss", r.ChannelTicksCanMiss.Assumed)
	sort.Strings(out)
	return out
}

type Entry struct {
	Spell           string
	IfTargetHPBelow *float64 // fraction of the primary target's max HP
	IfDotMissing    bool
	IfManaAbove     *float64
}

type Rotation struct {
	Name     string
	Priority []Entry
	Sequence []string
	Then     string // "repeat" or "priority:<rotation name>"
}

// Conditional reports whether any priority entry (its own, not a fallback's)
// carries a condition.
func (r Rotation) Conditional() bool {
	for _, e := range r.Priority {
		if e.IfTargetHPBelow != nil || e.IfDotMissing || e.IfManaAbove != nil {
			return true
		}
	}
	return false
}

type Scenario struct {
	Name                   string
	TargetHP               float64 // math.Inf(1) for "inf"
	Targets, Iterations    int
	StartMana, MaxDuration float64
	Seed                   int64
}

type Set struct {
	Spells    map[string]Spell
	Rules     Rules
	Rotations []Rotation
	Scenarios []Scenario
}

// Rotation finds a rotation by name.
func (s *Set) Rotation(name string) (Rotation, bool) {
	for _, r := range s.Rotations {
		if r.Name == name {
			return r, true
		}
	}
	return Rotation{}, false
}
