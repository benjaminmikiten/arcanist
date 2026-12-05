package data

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
)

// Load reads spells.toml, rules.toml, rotations.toml and scenarios.toml from dir.
func Load(dir string) (*Set, error) { return LoadFS(os.DirFS(dir)) }

type spellFile struct {
	Spell []struct {
		ID          string     `toml:"id"`
		Name        string     `toml:"name"`
		Rank        int        `toml:"rank"`
		School      string     `toml:"school"`
		Mana        float64    `toml:"mana"`
		Cast        float64    `toml:"cast"`
		Cooldown    float64    `toml:"cooldown"`
		Damage      [2]float64 `toml:"damage"`
		Coefficient float64    `toml:"coefficient"`
		AoE         bool       `toml:"aoe"`
		Source      string     `toml:"source"`
		Dot         *struct {
			Total    float64 `toml:"total"`
			Duration float64 `toml:"duration"`
			Ticks    int     `toml:"ticks"`
		} `toml:"dot"`
		Channel *struct {
			Duration float64 `toml:"duration"`
			Ticks    int     `toml:"ticks"`
			PerTick  float64 `toml:"per_tick"`
		} `toml:"channel"`
	} `toml:"spell"`
}

type ruleF struct {
	Value   *float64 `toml:"value"`
	Assumed bool     `toml:"assumed"`
}

type ruleB struct {
	Value   bool `toml:"value"`
	Assumed bool `toml:"assumed"`
}

type rulesFile struct {
	GCD                 ruleF `toml:"gcd"`
	HitChance           ruleF `toml:"hit_chance"`
	CritChance          ruleF `toml:"crit_chance"`
	CritMultiplier      ruleF `toml:"crit_multiplier"`
	InCombatRegen       ruleF `toml:"in_combat_regen"`
	DotsCanCrit         ruleB `toml:"dots_can_crit"`
	ChannelTicksCanMiss ruleB `toml:"channel_ticks_can_miss"`
}

type rotationFile struct {
	Rotation []struct {
		Name     string `toml:"name"`
		Priority []struct {
			Spell           string   `toml:"spell"`
			IfTargetHPBelow *float64 `toml:"if_target_hp_below"`
			IfDotMissing    bool     `toml:"if_dot_missing"`
			IfManaAbove     *float64 `toml:"if_mana_above"`
		} `toml:"priority"`
		Sequence []string `toml:"sequence"`
		Then     string   `toml:"then"`
	} `toml:"rotation"`
}

// hp accepts a number or the string "inf".
type hp float64

func (h *hp) UnmarshalTOML(v any) error {
	switch x := v.(type) {
	case int64:
		*h = hp(x)
	case float64:
		*h = hp(x)
	case string:
		if strings.EqualFold(x, "inf") {
			*h = hp(math.Inf(1))
			return nil
		}
		return fmt.Errorf("target_hp %q: want a number or \"inf\"", x)
	default:
		return fmt.Errorf("target_hp: want a number or \"inf\", got %T", v)
	}
	return nil
}

type scenarioFile struct {
	Scenario []struct {
		Name        string   `toml:"name"`
		TargetHP    hp       `toml:"target_hp"`
		Targets     *int     `toml:"targets"`
		StartMana   float64  `toml:"start_mana"`
		MaxDuration *float64 `toml:"max_duration"`
		Iterations  *int     `toml:"iterations"`
		Seed        int64    `toml:"seed"`
	} `toml:"scenario"`
}

func decode(fsys fs.FS, name string, v any) error {
	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	md, err := toml.Decode(string(b), v)
	if err != nil {
		var pe toml.ParseError
		if errors.As(err, &pe) {
			return fmt.Errorf("%s: %s", name, pe.ErrorWithPosition())
		}
		return fmt.Errorf("%s: %w", name, err)
	}
	if und := md.Undecoded(); len(und) > 0 {
		return fmt.Errorf("%s: unknown key %q (typo?)", name, und[0].String())
	}
	return nil
}

// finite reports whether every value is a real number (not NaN or ±Inf).
func finite(vs ...float64) bool {
	for _, v := range vs {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// LoadFS reads and validates the four data files from fsys.
func LoadFS(fsys fs.FS) (*Set, error) {
	var (
		sf  spellFile
		rf  rulesFile
		rof rotationFile
		scf scenarioFile
	)
	for name, v := range map[string]any{
		"spells.toml": &sf, "rules.toml": &rf, "rotations.toml": &rof, "scenarios.toml": &scf,
	} {
		if err := decode(fsys, name, v); err != nil {
			return nil, err
		}
	}
	set := &Set{Spells: map[string]Spell{}}
	if err := buildSpells(set, sf); err != nil {
		return nil, fmt.Errorf("spells.toml: %w", err)
	}
	if err := buildRules(set, rf); err != nil {
		return nil, fmt.Errorf("rules.toml: %w", err)
	}
	if err := buildRotations(set, rof); err != nil {
		return nil, fmt.Errorf("rotations.toml: %w", err)
	}
	if err := buildScenarios(set, scf); err != nil {
		return nil, fmt.Errorf("scenarios.toml: %w", err)
	}
	return set, nil
}

func buildSpells(set *Set, f spellFile) error {
	for i, s := range f.Spell {
		if s.ID == "" {
			return fmt.Errorf("spell #%d has no id", i+1)
		}
		if _, dup := set.Spells[s.ID]; dup {
			return fmt.Errorf("spell %q: duplicate id", s.ID)
		}
		bad := func(msg string) error { return fmt.Errorf("spell %q: %s", s.ID, msg) }
		nums := []float64{s.Mana, s.Cast, s.Cooldown, s.Coefficient, s.Damage[0], s.Damage[1]}
		if s.Dot != nil {
			nums = append(nums, s.Dot.Total, s.Dot.Duration)
		}
		if s.Channel != nil {
			nums = append(nums, s.Channel.Duration, s.Channel.PerTick)
		}
		if !finite(nums...) {
			return bad("every number must be finite (no nan or inf)")
		}
		if s.Mana < 0 || s.Cast < 0 || s.Cooldown < 0 {
			return bad("mana, cast and cooldown must not be negative")
		}
		if s.Damage[0] < 0 || s.Damage[0] > s.Damage[1] {
			return bad(fmt.Sprintf("damage %v: want [min, max] with 0 <= min <= max", s.Damage))
		}
		sp := Spell{
			ID: s.ID, Name: s.Name, Rank: s.Rank, School: s.School, Source: s.Source,
			Mana: s.Mana, Cast: s.Cast, Cooldown: s.Cooldown, Coefficient: s.Coefficient,
			Damage: s.Damage, AoE: s.AoE,
		}
		if sp.Name == "" {
			sp.Name = s.ID
		}
		if s.Channel != nil {
			if s.Cast > 0 || s.Damage != [2]float64{} || s.Dot != nil {
				return bad("a channel replaces cast, damage and dot; set only one")
			}
			if s.Channel.Duration <= 0 || s.Channel.Ticks < 1 || s.Channel.PerTick < 0 {
				return bad("channel needs duration > 0, ticks >= 1, per_tick >= 0")
			}
			sp.Channel = &Channel{Duration: s.Channel.Duration, Ticks: s.Channel.Ticks, PerTick: s.Channel.PerTick}
		}
		if s.Dot != nil {
			if s.Dot.Duration <= 0 || s.Dot.Ticks < 1 || s.Dot.Total < 0 {
				return bad("dot needs duration > 0, ticks >= 1, total >= 0")
			}
			sp.Dot = &Dot{Total: s.Dot.Total, Duration: s.Dot.Duration, Ticks: s.Dot.Ticks}
		}
		set.Spells[s.ID] = sp
	}
	return nil
}

func buildRules(set *Set, f rulesFile) error {
	req := func(name string, r ruleF, ok func(float64) bool, want string) (RuleF, error) {
		if r.Value == nil {
			return RuleF{}, fmt.Errorf("%s is missing", name)
		}
		if !finite(*r.Value) || !ok(*r.Value) {
			return RuleF{}, fmt.Errorf("%s = %v: want %s", name, *r.Value, want)
		}
		return RuleF{Value: *r.Value, Assumed: r.Assumed}, nil
	}
	var err error
	rs := &set.Rules
	if rs.GCD, err = req("gcd", f.GCD, func(v float64) bool { return v > 0 }, "> 0"); err != nil {
		return err
	}
	if rs.HitChance, err = req("hit_chance", f.HitChance, func(v float64) bool { return v > 0 && v <= 1 }, "0 < x <= 1"); err != nil {
		return err
	}
	if rs.CritChance, err = req("crit_chance", f.CritChance, func(v float64) bool { return v >= 0 && v <= 1 }, "0 <= x <= 1"); err != nil {
		return err
	}
	if rs.CritMultiplier, err = req("crit_multiplier", f.CritMultiplier, func(v float64) bool { return v >= 1 }, ">= 1"); err != nil {
		return err
	}
	if f.InCombatRegen.Value != nil {
		if !finite(*f.InCombatRegen.Value) || *f.InCombatRegen.Value < 0 {
			return fmt.Errorf("in_combat_regen must not be negative")
		}
		rs.InCombatRegen = RuleF{Value: *f.InCombatRegen.Value, Assumed: f.InCombatRegen.Assumed}
	}
	rs.DotsCanCrit = RuleB(f.DotsCanCrit)
	rs.ChannelTicksCanMiss = RuleB(f.ChannelTicksCanMiss)
	return nil
}

func buildRotations(set *Set, f rotationFile) error {
	names := map[string]bool{}
	for i, r := range f.Rotation {
		if r.Name == "" {
			return fmt.Errorf("rotation #%d has no name", i+1)
		}
		if names[r.Name] {
			return fmt.Errorf("rotation %q: duplicate name", r.Name)
		}
		names[r.Name] = true
		bad := func(msg string) error { return fmt.Errorf("rotation %q: %s", r.Name, msg) }
		if (len(r.Priority) > 0) == (len(r.Sequence) > 0) {
			return bad("set exactly one of priority or sequence")
		}
		rot := Rotation{Name: r.Name, Sequence: r.Sequence, Then: r.Then}
		if rot.Then == "" {
			rot.Then = "repeat"
		}
		for _, e := range r.Priority {
			for _, c := range []*float64{e.IfTargetHPBelow, e.IfManaAbove} {
				if c != nil && !finite(*c) {
					return bad(fmt.Sprintf("condition on %q must be a finite number", e.Spell))
				}
			}
			rot.Priority = append(rot.Priority, Entry{
				Spell: e.Spell, IfTargetHPBelow: e.IfTargetHPBelow,
				IfDotMissing: e.IfDotMissing, IfManaAbove: e.IfManaAbove,
			})
		}
		for _, id := range append(r.Sequence, spellIDs(rot.Priority)...) {
			if _, ok := set.Spells[id]; !ok {
				return bad(fmt.Sprintf("unknown spell %q", id))
			}
		}
		set.Rotations = append(set.Rotations, rot)
	}
	for _, r := range set.Rotations {
		if r.Then == "repeat" {
			continue
		}
		target, ok := strings.CutPrefix(r.Then, "priority:")
		if !ok {
			return fmt.Errorf("rotation %q: then = %q: want \"repeat\" or \"priority:<rotation name>\"", r.Name, r.Then)
		}
		fb, found := set.Rotation(target)
		if !found {
			return fmt.Errorf("rotation %q: then names unknown rotation %q", r.Name, target)
		}
		if len(fb.Priority) == 0 {
			return fmt.Errorf("rotation %q: then rotation %q has no priority list", r.Name, target)
		}
	}
	return nil
}

func spellIDs(es []Entry) []string {
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.Spell
	}
	return out
}

func buildScenarios(set *Set, f scenarioFile) error {
	names := map[string]bool{}
	for i, s := range f.Scenario {
		if s.Name == "" {
			return fmt.Errorf("scenario #%d has no name", i+1)
		}
		if names[s.Name] {
			return fmt.Errorf("scenario %q: duplicate name", s.Name)
		}
		names[s.Name] = true
		bad := func(msg string) error { return fmt.Errorf("scenario %q: %s", s.Name, msg) }
		sc := Scenario{
			Name: s.Name, TargetHP: float64(s.TargetHP), StartMana: s.StartMana, Seed: s.Seed,
			Targets: 1, MaxDuration: 120, Iterations: 10000,
		}
		if s.Targets != nil {
			sc.Targets = *s.Targets
		}
		if s.MaxDuration != nil {
			sc.MaxDuration = *s.MaxDuration
		}
		if s.Iterations != nil {
			sc.Iterations = *s.Iterations
		}
		switch {
		case !(sc.TargetHP > 0):
			return bad("target_hp must be > 0 or \"inf\"")
		case sc.Targets < 1:
			return bad("targets must be at least 1")
		case !finite(sc.StartMana) || sc.StartMana < 0:
			return bad("start_mana must not be negative")
		case !(sc.MaxDuration > 0) || math.IsInf(sc.MaxDuration, 0):
			return bad("max_duration must be a positive number")
		case sc.Iterations < 1:
			return bad("iterations must be at least 1")
		}
		set.Scenarios = append(set.Scenarios, sc)
	}
	if len(set.Scenarios) == 0 {
		return fmt.Errorf("no scenarios defined")
	}
	return nil
}
