package sim

import (
	"math"
	"testing"

	defaultdata "github.com/benjaminmikiten/arcanist/data"
	"github.com/benjaminmikiten/arcanist/internal/data"
)

// Frostbolt rank 1 spam on a full 400-mana bar, no misses or crits: 16 casts
// of 19.8 average damage, last one landing at 24 s. 0.792 damage per mana
// matches the hand estimate (~0.79) from the planning chat.
func TestHandCheckFrostboltSpam(t *testing.T) {
	set, err := data.LoadFS(defaultdata.MustClass("mage"))
	if err != nil {
		t.Fatal(err)
	}
	set.Rules.HitChance.Value = 1
	set.Rules.CritChance.Value = 0
	rot, _ := set.Rotation("Frostbolt spam")
	r := Run(set, rot, scen(math.Inf(1), 1, 400, 120), ExpectedRoller{}, Options{})
	if r.PerSpell["frostbolt"].Casts != 16 {
		t.Errorf("casts = %d", r.PerSpell["frostbolt"].Casts)
	}
	near(t, "damage", r.Damage, 316.8)
	near(t, "time", r.Time, 24.0)
	near(t, "dpm", r.Damage/r.ManaSpent, 0.792)
}
