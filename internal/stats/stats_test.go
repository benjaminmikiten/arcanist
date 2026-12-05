package stats

import (
	"math"
	"testing"

	"github.com/benjaminmikiten/arcanist/internal/sim"
)

func res(dmg, t, mana float64, end sim.EndReason) sim.Result {
	return sim.Result{Damage: dmg, Time: t, ManaSpent: mana, End: end}
}

func TestPercentiles(t *testing.T) {
	var rs []sim.Result
	for i := 1; i <= 100; i++ {
		rs = append(rs, res(float64(i), 1, 1, sim.Killed))
	}
	s := Summarize("x", rs, sim.Result{}, false, 20)
	d := s.DPS
	if d.P10 != 10 || d.P50 != 50 || d.P90 != 90 || d.Mean != 50.5 || d.N != 100 {
		t.Errorf("dist = %+v", d)
	}
	if len(d.Hist) != 20 {
		t.Errorf("hist bins = %d", len(d.Hist))
	}
	total := 0
	for _, c := range d.Hist {
		total += c
	}
	if total != 100 {
		t.Errorf("hist total = %d", total)
	}
}

func TestExcludesZeroTimeAndMana(t *testing.T) {
	rs := []sim.Result{res(10, 0, 5, sim.Killed), res(10, 2, 5, sim.Killed), res(10, 4, 5, sim.OOM)}
	s := Summarize("x", rs, sim.Result{}, false, 20)
	if s.DPS.N != 2 {
		t.Errorf("DPS.N = %d, want 2", s.DPS.N)
	}
	if s.TTK.N != 2 {
		t.Errorf("TTK.N = %d, want 2 (killed only)", s.TTK.N)
	}
	if math.Abs(s.OOMRate-1.0/3) > 1e-9 || math.Abs(s.KillRate-2.0/3) > 1e-9 {
		t.Errorf("rates oom=%v kill=%v", s.OOMRate, s.KillRate)
	}
	free := []sim.Result{res(10, 2, 0, sim.Killed)}
	if s := Summarize("x", free, sim.Result{}, false, 20); s.DPM.N != 0 {
		t.Errorf("DPM.N = %d, want 0", s.DPM.N)
	}
}

func TestNoKillsManaPerKillNaN(t *testing.T) {
	s := Summarize("x", []sim.Result{res(10, 2, 5, sim.OOM)}, sim.Result{}, false, 20)
	if !math.IsNaN(s.ManaPerKill) {
		t.Errorf("ManaPerKill = %v", s.ManaPerKill)
	}
}

func TestCompare(t *testing.T) {
	var a, b []sim.Result
	for i := 0; i < 50; i++ {
		a = append(a, res(10, 1, 1, sim.Killed))
		b = append(b, res(5, 1, 1, sim.Killed))
	}
	h := Compare(a, b, DPS)
	if h.AWins != 1 || h.MeanDiff != 5 || h.CILo != 5 || h.CIHi != 5 {
		t.Errorf("h2h = %+v", h)
	}
}
