package sim

import (
	"math"
	"testing"

	"github.com/benjaminmikiten/arcanist/internal/data"
)

const eps = 1e-9

func f(v float64) *float64 { return &v }

// testSet: gcd 1.5, hit 1, crit 0, mult 1.5, regen 0.
func testSet() *data.Set {
	return &data.Set{
		Rules: data.Rules{
			GCD:            data.RuleF{Value: 1.5},
			HitChance:      data.RuleF{Value: 1},
			CritChance:     data.RuleF{Value: 0},
			CritMultiplier: data.RuleF{Value: 1.5},
		},
		Spells: map[string]data.Spell{
			"bolt":  {ID: "bolt", Mana: 25, Cast: 1.5, Damage: [2]float64{20, 20}},
			"blast": {ID: "blast", Mana: 40, Cooldown: 8, Damage: [2]float64{30, 30}},
			"free":  {ID: "free", Mana: 0, Cast: 1.5, Damage: [2]float64{20, 20}},
			"am":    {ID: "am", Mana: 85, Channel: &data.Channel{Duration: 3, Ticks: 3, PerTick: 25}},
			"fb":    {ID: "fb", Mana: 30, Cast: 1.5, Damage: [2]float64{15, 15}, Dot: &data.Dot{Total: 2, Duration: 4, Ticks: 2}},
			"fbs":   {ID: "fbs", Mana: 30, Cast: 1.5, Damage: [2]float64{20, 20}},
			"ae":    {ID: "ae", Mana: 75, Damage: [2]float64{34, 34}, AoE: true},
		},
	}
}

func prio(ids ...string) data.Rotation {
	r := data.Rotation{Name: "test", Then: "repeat"}
	for _, id := range ids {
		r.Priority = append(r.Priority, data.Entry{Spell: id})
	}
	return r
}

func scen(hp float64, targets int, mana, maxDur float64) data.Scenario {
	return data.Scenario{Name: "s", TargetHP: hp, Targets: targets, StartMana: mana, MaxDuration: maxDur, Iterations: 1}
}

func near(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > eps {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func castTimes(log []CastEvent, spell string) []float64 {
	var out []float64
	for _, c := range log {
		if c.Spell == spell {
			out = append(out, c.T)
		}
	}
	return out
}

func sameTimes(t *testing.T, name string, got, want []float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s casts at %v, want %v", name, got, want)
	}
	for i := range got {
		if math.Abs(got[i]-want[i]) > eps {
			t.Fatalf("%s casts at %v, want %v", name, got, want)
		}
	}
}

func TestBoltKillsOnLanding(t *testing.T) {
	r := Run(testSet(), prio("bolt"), scen(100, 1, 400, 120), ExpectedRoller{}, Options{})
	if r.End != Killed {
		t.Fatalf("end = %v", r.End)
	}
	near(t, "time", r.Time, 7.5)
	near(t, "damage", r.Damage, 100)
	near(t, "mana", r.ManaSpent, 125)
	if r.PerSpell["bolt"].Casts != 5 {
		t.Errorf("casts = %d", r.PerSpell["bolt"].Casts)
	}
}

func TestOverkillCapped(t *testing.T) {
	r := Run(testSet(), prio("bolt"), scen(90, 1, 400, 120), ExpectedRoller{}, Options{})
	near(t, "damage", r.Damage, 90)
	near(t, "mana", r.ManaSpent, 125)
}

func TestInstantOnCooldownPriority(t *testing.T) {
	r := Run(testSet(), prio("blast", "bolt"), scen(1000, 1, 400, 10), ExpectedRoller{}, Options{Log: true})
	sameTimes(t, "blast", castTimes(r.Log, "blast"), []float64{0, 9})
	sameTimes(t, "bolt", castTimes(r.Log, "bolt"), []float64{1.5, 3, 4.5, 6, 7.5})
}

func TestOOM(t *testing.T) {
	r := Run(testSet(), prio("bolt"), scen(1000, 1, 60, 120), ExpectedRoller{}, Options{})
	if r.End != OOM {
		t.Fatalf("end = %v", r.End)
	}
	near(t, "time", r.Time, 3.0)
	near(t, "damage", r.Damage, 40)
}

func TestCantAffordAnything(t *testing.T) {
	r := Run(testSet(), prio("bolt"), scen(1000, 1, 10, 120), ExpectedRoller{}, Options{})
	if r.End != OOM {
		t.Fatalf("end = %v", r.End)
	}
	near(t, "time", r.Time, 0)
	near(t, "damage", r.Damage, 0)
	near(t, "mana", r.ManaSpent, 0)
}

func TestTimeout(t *testing.T) {
	r := Run(testSet(), prio("free"), scen(math.Inf(1), 1, 0, 10), ExpectedRoller{}, Options{})
	if r.End != Timeout {
		t.Fatalf("end = %v", r.End)
	}
	near(t, "time", r.Time, 10)
	near(t, "damage", r.Damage, 120)
}

func TestSecondTargetAfterFirstDies(t *testing.T) {
	r := Run(testSet(), prio("bolt"), scen(20, 2, 400, 120), ExpectedRoller{}, Options{})
	if r.End != Killed {
		t.Fatalf("end = %v", r.End)
	}
	near(t, "time", r.Time, 3.0)
	near(t, "damage", r.Damage, 40)
}

func TestExpectedRollerDamage(t *testing.T) {
	set := testSet()
	set.Rules.HitChance.Value = 0.96
	set.Rules.CritChance.Value = 0.05
	set.Spells["bolt"] = data.Spell{ID: "bolt", Mana: 25, Cast: 1.5, Damage: [2]float64{18, 22}}
	r := Run(set, prio("bolt"), scen(math.Inf(1), 1, 25, 120), ExpectedRoller{}, Options{})
	near(t, "damage", r.Damage, 19.68)
}

func TestRandRollerReproducible(t *testing.T) {
	set := testSet()
	set.Spells["bolt"] = data.Spell{ID: "bolt", Mana: 25, Cast: 1.5, Damage: [2]float64{15, 23}}
	sc := scen(math.Inf(1), 1, 400, 120)
	a := Run(set, prio("bolt"), sc, NewRandRoller(7), Options{})
	b := Run(set, prio("bolt"), sc, NewRandRoller(7), Options{})
	if a.Damage != b.Damage || a.Time != b.Time {
		t.Fatalf("not reproducible: %+v vs %+v", a, b)
	}
	casts := float64(a.PerSpell["bolt"].Casts)
	if a.Damage < 15*casts-eps || a.Damage > 23*casts+eps {
		t.Errorf("damage %v outside [%v, %v]", a.Damage, 15*casts, 23*casts)
	}
	c := Run(set, prio("bolt"), sc, NewRandRoller(8), Options{})
	if c.Damage == a.Damage {
		t.Errorf("different seeds gave identical damage %v", a.Damage)
	}
}
