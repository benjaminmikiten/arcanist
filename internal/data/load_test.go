package data

import (
	"math"
	"strings"
	"testing"
	"testing/fstest"

	defaultdata "github.com/benjaminmikiten/arcanist/data"
)

const okSpells = `
[[spell]]
id = "bolt"
mana = 25
cast = 1.5
damage = [20, 20]
`

const okRules = `
gcd = { value = 1.5, assumed = true }
hit_chance = { value = 1 }
crit_chance = { value = 0 }
crit_multiplier = { value = 1.5 }
`

const okRotations = `
[[rotation]]
name = "Bolt spam"
priority = [{ spell = "bolt" }]
`

const okScenarios = `
[[scenario]]
name = "One"
target_hp = 100
start_mana = 400
`

func files(over map[string]string) fstest.MapFS {
	m := map[string]string{
		"spells.toml":    okSpells,
		"rules.toml":     okRules,
		"rotations.toml": okRotations,
		"scenarios.toml": okScenarios,
	}
	for k, v := range over {
		m[k] = v
	}
	fs := fstest.MapFS{}
	for k, v := range m {
		fs[k] = &fstest.MapFile{Data: []byte(v)}
	}
	return fs
}

func wantErr(t *testing.T, over map[string]string, parts ...string) {
	t.Helper()
	_, err := LoadFS(files(over))
	if err == nil {
		t.Fatalf("expected error containing %q, got nil", parts)
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("error %q does not contain %q", err, p)
		}
	}
}

func TestLoadDefaults(t *testing.T) {
	set, err := LoadFS(defaultdata.MustClass("mage"))
	if err != nil {
		t.Fatal(err)
	}
	fb := set.Spells["fireball"]
	if fb.Damage != [2]float64{15, 23} {
		t.Errorf("fireball damage = %v", fb.Damage)
	}
	if fb.Dot == nil || fb.Dot.Total != 2 {
		t.Errorf("fireball dot = %+v", fb.Dot)
	}
	am := set.Spells["arcane_missiles"]
	if am.Channel == nil || am.Channel.PerTick != 25 {
		t.Errorf("arcane missiles channel = %+v", am.Channel)
	}
	if set.Rules.GCD.Value != 1.5 || !set.Rules.GCD.Assumed {
		t.Errorf("gcd = %+v", set.Rules.GCD)
	}
	var found bool
	for _, sc := range set.Scenarios {
		if sc.Name == "Full mana bar" {
			found = true
			if !math.IsInf(sc.TargetHP, 1) {
				t.Errorf("full mana bar hp = %v", sc.TargetHP)
			}
		}
	}
	if !found {
		t.Error("no Full mana bar scenario")
	}
}

func TestUnknownSpellInRotation(t *testing.T) {
	wantErr(t, map[string]string{"rotations.toml": `
[[rotation]]
name = "Typo"
priority = [{ spell = "frostbolth" }]
`}, "rotations.toml", "Typo", "frostbolth")
}

func TestThenUnknownRotation(t *testing.T) {
	wantErr(t, map[string]string{"rotations.toml": `
[[rotation]]
name = "Seq"
sequence = ["bolt"]
then = "priority:Nope"
`}, "Nope")
}

func TestDamageMinGreaterThanMax(t *testing.T) {
	wantErr(t, map[string]string{"spells.toml": `
[[spell]]
id = "bolt"
mana = 25
cast = 1.5
damage = [30, 20]
`}, "bolt")
}

func TestChannelAndCastExclusive(t *testing.T) {
	wantErr(t, map[string]string{"spells.toml": `
[[spell]]
id = "bolt"
mana = 25
cast = 1.5
channel = { duration = 3, ticks = 3, per_tick = 25 }
`}, "bolt")
}

func TestGCDMustBePositive(t *testing.T) {
	wantErr(t, map[string]string{"rules.toml": `
gcd = { value = 0 }
hit_chance = { value = 1 }
crit_chance = { value = 0 }
crit_multiplier = { value = 1.5 }
`}, "gcd")
}

func TestDuplicateSpellID(t *testing.T) {
	wantErr(t, map[string]string{"spells.toml": okSpells + okSpells}, "bolt", "duplicate")
}

func TestRotationNeedsPriorityXorSequence(t *testing.T) {
	wantErr(t, map[string]string{"rotations.toml": `
[[rotation]]
name = "Both"
priority = [{ spell = "bolt" }]
sequence = ["bolt"]
`}, "Both")
	wantErr(t, map[string]string{"rotations.toml": `
[[rotation]]
name = "Neither"
`}, "Neither")
}

func TestTargetsAtLeastOne(t *testing.T) {
	wantErr(t, map[string]string{"scenarios.toml": `
[[scenario]]
name = "Zero"
target_hp = 100
targets = 0
start_mana = 400
`}, "Zero", "targets")
}

func TestSyntaxErrorNamesFile(t *testing.T) {
	wantErr(t, map[string]string{"spells.toml": "[[spell]\nid = "}, "spells.toml")
}

func TestOmittedScenarioDefaults(t *testing.T) {
	set, err := LoadFS(files(nil))
	if err != nil {
		t.Fatal(err)
	}
	sc := set.Scenarios[0]
	if sc.Targets != 1 || sc.MaxDuration != 120 || sc.Iterations != 10000 || sc.Seed != 0 {
		t.Errorf("defaults not applied: %+v", sc)
	}
	if set.Rotations[0].Then != "repeat" {
		t.Errorf("then default = %q", set.Rotations[0].Then)
	}
}

func TestConditional(t *testing.T) {
	x := 0.2
	if (Rotation{Priority: []Entry{{Spell: "a"}}}).Conditional() {
		t.Error("plain rotation reported conditional")
	}
	if !(Rotation{Priority: []Entry{{Spell: "a", IfTargetHPBelow: &x}}}).Conditional() {
		t.Error("hp condition not reported")
	}
}

func TestAssumedNames(t *testing.T) {
	set, err := LoadFS(files(nil))
	if err != nil {
		t.Fatal(err)
	}
	got := set.Rules.AssumedNames()
	if len(got) != 1 || got[0] != "gcd" {
		t.Errorf("assumed = %v", got)
	}
}

func TestNaNRejected(t *testing.T) {
	wantErr(t, map[string]string{"spells.toml": `
[[spell]]
id = "bolt"
mana = 25
cast = nan
damage = [20, 20]
`}, "bolt")
	wantErr(t, map[string]string{"rules.toml": `
gcd = { value = 1.5 }
hit_chance = { value = 1 }
crit_chance = { value = 0 }
crit_multiplier = { value = nan }
`}, "crit_multiplier")
}

func TestUnknownKeyRejected(t *testing.T) {
	wantErr(t, map[string]string{"spells.toml": `
[[spell]]
id = "bolt"
mana = 25
cast = 1.5
cooldwon = 8
damage = [20, 20]
`}, "spells.toml", "cooldwon")
}

func TestEveryClassLoads(t *testing.T) {
	classes := defaultdata.Classes()
	if len(classes) < 2 {
		t.Fatalf("classes = %v", classes)
	}
	for _, c := range classes {
		if _, err := LoadFS(defaultdata.MustClass(c)); err != nil {
			t.Errorf("%s: %v", c, err)
		}
	}
}

func TestLoadWarlockDefaults(t *testing.T) {
	set, err := LoadFS(defaultdata.MustClass("warlock"))
	if err != nil {
		t.Fatal(err)
	}
	sb := set.Spells["shadow_bolt"]
	if sb.Damage != [2]float64{12, 16} || sb.Cast != 1.7 || sb.Mana != 25 {
		t.Errorf("shadow bolt = %+v", sb)
	}
	if c := set.Spells["corruption"]; c.Dot == nil || c.Dot.Total != 40 || c.Dot.Duration != 12 {
		t.Errorf("corruption = %+v", c)
	}
	if ds := set.Spells["drain_soul"]; ds.Channel == nil || ds.Channel.PerTick != 17 || ds.Channel.Duration != 15 {
		t.Errorf("drain soul = %+v", ds)
	}
}
