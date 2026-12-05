package sim

import (
	"math"
	"testing"

	"github.com/benjaminmikiten/arcanist/internal/data"
)

func seq(then string, ids ...string) data.Rotation {
	return data.Rotation{Name: "seq", Sequence: ids, Then: then}
}

func TestSequenceWaitsOnCooldown(t *testing.T) {
	r := Run(testSet(), seq("repeat", "fbs", "am", "blast"), scen(math.Inf(1), 1, 10000, 20), ExpectedRoller{}, Options{Log: true})
	sameTimes(t, "blast", castTimes(r.Log, "blast"), []float64{4.5, 12.5})
	sameTimes(t, "fbs", castTimes(r.Log, "fbs"), []float64{0, 6.0, 14.0})
}

func TestSequenceUnaffordableStepIsOOM(t *testing.T) {
	r := Run(testSet(), seq("repeat", "bolt", "am"), scen(1000, 1, 50, 120), ExpectedRoller{}, Options{})
	if r.End != OOM {
		t.Fatalf("end = %v", r.End)
	}
	near(t, "time", r.Time, 1.5)
	if r.PerSpell["bolt"].Casts != 1 {
		t.Errorf("bolt casts = %d, want 1", r.PerSpell["bolt"].Casts)
	}
}

func TestSequenceThenPriority(t *testing.T) {
	set := testSet()
	set.Rotations = []data.Rotation{prio("bolt")}
	set.Rotations[0].Name = "Bolt spam"
	r := Run(set, seq("priority:Bolt spam", "blast"), scen(math.Inf(1), 1, 400, 4), ExpectedRoller{}, Options{Log: true})
	sameTimes(t, "blast", castTimes(r.Log, "blast"), []float64{0})
	sameTimes(t, "bolt", castTimes(r.Log, "bolt"), []float64{1.5, 3.0})
}

func TestSequenceRegenWait(t *testing.T) {
	set := testSet()
	set.Rules.InCombatRegen.Value = 10
	r := Run(set, seq("repeat", "bolt"), scen(1000, 1, 25, 10), ExpectedRoller{}, Options{Log: true})
	bolts := castTimes(r.Log, "bolt")
	if len(bolts) < 2 {
		t.Fatalf("bolts at %v", bolts)
	}
	near(t, "second bolt", bolts[1], 2.5)
}
