package sim

import (
	"math"
	"testing"

	"github.com/benjaminmikiten/arcanist/internal/data"
)

// countRoller wraps ExpectedRoller, counts calls, and can force misses.
type countRoller struct {
	hits, crits int
	miss        bool
}

func (c *countRoller) Hit(p float64) float64 {
	c.hits++
	if c.miss {
		return 0
	}
	return p
}
func (c *countRoller) Uniform(lo, hi float64) float64 { return (lo + hi) / 2 }
func (c *countRoller) Crit(p, m float64) float64 {
	c.crits++
	return 1 + p*(m-1)
}

func TestChannelTicks(t *testing.T) {
	r := Run(testSet(), prio("am"), scen(1000, 1, 85, 120), ExpectedRoller{}, Options{})
	near(t, "damage", r.Damage, 75)
	if r.End != OOM {
		t.Fatalf("end = %v", r.End)
	}
	near(t, "time", r.Time, 3)
}

func TestChannelKillsMidway(t *testing.T) {
	r := Run(testSet(), prio("am"), scen(40, 1, 85, 120), ExpectedRoller{}, Options{})
	if r.End != Killed {
		t.Fatalf("end = %v", r.End)
	}
	near(t, "time", r.Time, 2)
	near(t, "damage", r.Damage, 40)
}

func TestChannelOneHitRollUnlessTicksCanMiss(t *testing.T) {
	c := &countRoller{}
	Run(testSet(), prio("am"), scen(1000, 1, 85, 120), c, Options{})
	if c.hits != 1 || c.crits != 3 {
		t.Errorf("hits=%d crits=%d, want 1 and 3", c.hits, c.crits)
	}
	set := testSet()
	set.Rules.ChannelTicksCanMiss.Value = true
	c = &countRoller{}
	Run(set, prio("am"), scen(1000, 1, 85, 120), c, Options{})
	if c.hits != 3 {
		t.Errorf("hits=%d, want 3 with channel_ticks_can_miss", c.hits)
	}
}

func TestDotTicksAfterOOM(t *testing.T) {
	r := Run(testSet(), prio("fb"), scen(1000, 1, 30, 120), ExpectedRoller{}, Options{})
	near(t, "damage", r.Damage, 17)
	near(t, "time", r.Time, 5.5)
	if r.End != OOM {
		t.Fatalf("end = %v", r.End)
	}
}

func TestDotRefreshReplacesTicks(t *testing.T) {
	r := Run(testSet(), prio("fb"), scen(1000, 1, 60, 120), ExpectedRoller{}, Options{})
	near(t, "damage", r.Damage, 32)
	near(t, "time", r.Time, 7.0)
}

func TestDotNeedsDirectHit(t *testing.T) {
	r := Run(testSet(), prio("fb"), scen(1000, 1, 30, 120), &countRoller{miss: true}, Options{})
	near(t, "damage", r.Damage, 0)
}

func TestDotCritRule(t *testing.T) {
	c := &countRoller{}
	Run(testSet(), prio("fb"), scen(1000, 1, 30, 120), c, Options{})
	if c.crits != 1 {
		t.Errorf("crits=%d, want 1 (dots can't crit)", c.crits)
	}
	set := testSet()
	set.Rules.DotsCanCrit.Value = true
	c = &countRoller{}
	Run(set, prio("fb"), scen(1000, 1, 30, 120), c, Options{})
	if c.crits != 3 {
		t.Errorf("crits=%d, want 3 with dots_can_crit", c.crits)
	}
}

func TestAoEHitsAll(t *testing.T) {
	r := Run(testSet(), prio("ae"), scen(1000, 3, 75, 120), ExpectedRoller{}, Options{})
	near(t, "damage", r.Damage, 102)
}

func TestAoECappedPerTarget(t *testing.T) {
	r := Run(testSet(), prio("ae"), scen(20, 2, 75, 120), ExpectedRoller{}, Options{})
	if r.End != Killed {
		t.Fatalf("end = %v", r.End)
	}
	near(t, "time", r.Time, 0)
	near(t, "damage", r.Damage, 40)
}

func TestRegenWait(t *testing.T) {
	set := testSet()
	set.Rules.InCombatRegen.Value = 10
	r := Run(set, prio("bolt"), scen(1000, 1, 25, 10), ExpectedRoller{}, Options{Log: true})
	bolts := castTimes(r.Log, "bolt")
	if len(bolts) < 2 {
		t.Fatalf("bolt casts at %v", bolts)
	}
	near(t, "second bolt", bolts[1], 2.5)
}

func TestRegenCappedAtStartMana(t *testing.T) {
	set := testSet()
	set.Rules.InCombatRegen.Value = 100
	// free spell only: mana never spent, so regen must not push it above 30
	// and a 40-mana blast can never be afforded.
	rot := prio("blast", "free")
	r := Run(set, rot, scen(math.Inf(1), 1, 30, 10), ExpectedRoller{}, Options{})
	if r.PerSpell["blast"].Casts != 0 {
		t.Errorf("blast cast %d times; regen exceeded start mana", r.PerSpell["blast"].Casts)
	}
}

func TestHPCondition(t *testing.T) {
	rot := data.Rotation{Name: "t", Then: "repeat", Priority: []data.Entry{
		{Spell: "blast", IfTargetHPBelow: f(0.25)},
		{Spell: "bolt"},
	}}
	r := Run(testSet(), rot, scen(100, 1, 400, 120), ExpectedRoller{}, Options{Log: true})
	last := r.Log[len(r.Log)-1]
	if last.Spell != "blast" || math.Abs(last.T-6) > eps {
		t.Errorf("last cast = %+v, want blast at 6", last)
	}
	if r.End != Killed {
		t.Fatalf("end = %v", r.End)
	}
	near(t, "time", r.Time, 6)
}

func TestDotMissingCondition(t *testing.T) {
	rot := data.Rotation{Name: "t", Then: "repeat", Priority: []data.Entry{
		{Spell: "fb", IfDotMissing: true},
		{Spell: "bolt"},
	}}
	r := Run(testSet(), rot, scen(1000, 1, 400, 8), ExpectedRoller{}, Options{Log: true})
	want := []string{"fb", "bolt", "bolt", "bolt", "fb"}
	if len(r.Log) < len(want) {
		t.Fatalf("log = %+v", r.Log)
	}
	for i, w := range want {
		if r.Log[i].Spell != w {
			t.Fatalf("log = %+v, want order %v", r.Log, want)
		}
	}
}

func TestManaAboveCondition(t *testing.T) {
	rot := data.Rotation{Name: "t", Then: "repeat", Priority: []data.Entry{
		{Spell: "blast", IfManaAbove: f(100)},
		{Spell: "bolt"},
	}}
	r := Run(testSet(), rot, scen(math.Inf(1), 1, 150, 120), ExpectedRoller{}, Options{})
	if r.PerSpell["blast"].Casts != 1 || r.PerSpell["bolt"].Casts != 4 {
		t.Errorf("blast=%d bolt=%d, want 1 and 4", r.PerSpell["blast"].Casts, r.PerSpell["bolt"].Casts)
	}
	if r.End != OOM {
		t.Errorf("end = %v", r.End)
	}
}

func TestRegenTooSlowIsOOM(t *testing.T) {
	set := testSet()
	set.Rules.InCombatRegen.Value = 0.5
	r := Run(set, prio("bolt"), scen(1000, 1, 25, 10), ExpectedRoller{}, Options{})
	if r.End != OOM {
		t.Fatalf("end = %v, want oom (regen can't cover the next cast before the cap)", r.End)
	}
	near(t, "time", r.Time, 1.5)
}

func TestManaAboveWithoutRegenIsOOM(t *testing.T) {
	rot := data.Rotation{Name: "t", Then: "repeat", Priority: []data.Entry{{Spell: "ae", IfManaAbove: f(100)}}}
	r := Run(testSet(), rot, scen(math.Inf(1), 1, 150, 120), ExpectedRoller{}, Options{})
	if r.End != OOM {
		t.Fatalf("end = %v, want oom", r.End)
	}
	near(t, "time", r.Time, 1.5)
}
