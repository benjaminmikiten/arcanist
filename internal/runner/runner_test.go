package runner

import (
	"context"
	"fmt"
	"testing"
	"time"

	defaultdata "github.com/benjaminmikiten/arcanist/data"
	"github.com/benjaminmikiten/arcanist/internal/data"
	"github.com/benjaminmikiten/arcanist/internal/stats"
)

func load(t *testing.T) *data.Set {
	t.Helper()
	set, err := data.LoadFS(defaultdata.MustClass("mage"))
	if err != nil {
		t.Fatal(err)
	}
	return set
}

func scenario(t *testing.T, set *data.Set, name string) data.Scenario {
	for _, s := range set.Scenarios {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("no scenario %q", name)
	return data.Scenario{}
}

func TestIdenticalRotationsTie(t *testing.T) {
	set := load(t)
	sc := scenario(t, set, "Single mob")
	sc.Seed, sc.Iterations = 42, 1000
	a, _ := set.Rotation("Fireball spam")
	b := a
	b.Name = "Fireball spam 2"
	batch, err := RunScenario(context.Background(), set, sc, []data.Rotation{a, b})
	if err != nil {
		t.Fatal(err)
	}
	h := stats.Compare(batch.Raw[a.Name], batch.Raw[b.Name], stats.DPS)
	if h.AWins != 0.5 || h.MeanDiff != 0 {
		t.Errorf("h2h = %+v", h)
	}
}

func TestFixedSeedReproducible(t *testing.T) {
	set := load(t)
	sc := scenario(t, set, "Single mob")
	sc.Seed, sc.Iterations = 42, 500
	x, _ := RunScenario(context.Background(), set, sc, set.Rotations)
	y, _ := RunScenario(context.Background(), set, sc, set.Rotations)
	if fmt.Sprintf("%+v", x.Summaries) != fmt.Sprintf("%+v", y.Summaries) { // NaN-safe
		t.Error("same seed gave different summaries")
	}
}

func TestEVApproxFlag(t *testing.T) {
	set := load(t)
	x := 0.2
	cond := data.Rotation{Name: "cond", Then: "repeat", Priority: []data.Entry{{Spell: "fire_blast", IfTargetHPBelow: &x}, {Spell: "frostbolt"}}}
	plain, _ := set.Rotation("Frostbolt spam")
	sc := scenario(t, set, "Single mob")
	sc.Iterations = 10
	b, err := RunScenario(context.Background(), set, sc, []data.Rotation{cond, plain})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range b.Summaries {
		if s.EVApprox != (s.Rotation == "cond") {
			t.Errorf("%s EVApprox = %v", s.Rotation, s.EVApprox)
		}
	}
}

func TestCancelled(t *testing.T) {
	set := load(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := RunScenario(ctx, set, set.Scenarios[0], set.Rotations); err == nil {
		t.Error("expected context error")
	}
}

func TestDefaultsRunFast(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	set := load(t)
	start := time.Now()
	if _, err := RunScenario(context.Background(), set, scenario(t, set, "Single mob"), set.Rotations); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("took %v", d)
	}
}
