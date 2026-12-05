// Package stats turns batches of fight results into distributions and
// head-to-head comparisons.
package stats

import (
	"math"
	"sort"

	"github.com/benjaminmikiten/arcanist/internal/sim"
)

type Metric int

const (
	DPS Metric = iota
	DPM
	TTK
)

func (m Metric) String() string {
	return [...]string{"DPS", "DPM", "TTK"}[m]
}

// Value returns r's value for m, and false when r is excluded from m: zero
// time for DPS, zero mana for DPM, not killed for TTK.
func Value(r sim.Result, m Metric) (float64, bool) {
	switch m {
	case DPS:
		return r.Damage / r.Time, r.Time > 0
	case DPM:
		return r.Damage / r.ManaSpent, r.ManaSpent > 0
	default:
		return r.Time, r.End == sim.Killed
	}
}

// Values collects the included values of m.
func Values(rs []sim.Result, m Metric) []float64 {
	out := make([]float64, 0, len(rs))
	for _, r := range rs {
		if v, ok := Value(r, m); ok {
			out = append(out, v)
		}
	}
	return out
}

// Dist summarises one metric. N == 0 means no run counted: show "—".
type Dist struct {
	N                           int
	Mean, P10, P50, P90, Lo, Hi float64
	Hist                        []int
}

type Summary struct {
	Rotation          string
	DPS, DPM, TTK     Dist
	ManaPerKill       float64 // mean mana over killed runs; NaN if none
	OOMRate, KillRate float64
	EV                sim.Result
	EVApprox          bool
	PerSpell          map[string]sim.SpellStat // means per fight
}

func Summarize(rot string, rs []sim.Result, ev sim.Result, approx bool, bins int) Summary {
	s := Summary{
		Rotation: rot, EV: ev, EVApprox: approx, PerSpell: map[string]sim.SpellStat{},
		DPS: dist(Values(rs, DPS), bins), DPM: dist(Values(rs, DPM), bins), TTK: dist(Values(rs, TTK), bins),
		ManaPerKill: math.NaN(),
	}
	if len(rs) == 0 {
		return s
	}
	var kills, ooms int
	var killMana float64
	type acc struct{ casts, dmg, mana float64 }
	per := map[string]*acc{}
	for _, r := range rs {
		switch r.End {
		case sim.Killed:
			kills++
			killMana += r.ManaSpent
		case sim.OOM:
			ooms++
		}
		for id, st := range r.PerSpell {
			a := per[id]
			if a == nil {
				a = &acc{}
				per[id] = a
			}
			a.casts += float64(st.Casts)
			a.dmg += st.Damage
			a.mana += st.Mana
		}
	}
	n := float64(len(rs))
	s.KillRate, s.OOMRate = float64(kills)/n, float64(ooms)/n
	if kills > 0 {
		s.ManaPerKill = killMana / float64(kills)
	}
	for id, a := range per {
		// Casts is an int; round the mean so the breakdown reads sensibly.
		s.PerSpell[id] = sim.SpellStat{Casts: int(math.Round(a.casts / n)), Damage: a.dmg / n, Mana: a.mana / n}
	}
	return s
}

func dist(vals []float64, bins int) Dist {
	d := Dist{N: len(vals)}
	if d.N == 0 {
		return d
	}
	sorted := append([]float64(nil), vals...)
	sort.Float64s(sorted)
	var sum float64
	for _, v := range sorted {
		sum += v
	}
	d.Mean = sum / float64(d.N)
	d.P10, d.P50, d.P90 = rank(sorted, 0.1), rank(sorted, 0.5), rank(sorted, 0.9)
	d.Lo, d.Hi = sorted[0], sorted[d.N-1]
	d.Hist = Histogram(sorted, d.Lo, d.Hi, bins)
	return d
}

// rank is the nearest-rank percentile of sorted values.
func rank(sorted []float64, p float64) float64 {
	i := int(math.Ceil(p*float64(len(sorted)))) - 1
	return sorted[max(0, min(i, len(sorted)-1))]
}

// Histogram counts vals into bins equal-width bins over [lo, hi]. Values
// outside the range are clamped into the end bins.
func Histogram(vals []float64, lo, hi float64, bins int) []int {
	h := make([]int, bins)
	if bins == 0 {
		return h
	}
	width := (hi - lo) / float64(bins)
	for _, v := range vals {
		i := 0
		if width > 0 {
			i = int((v - lo) / width)
		}
		h[max(0, min(i, bins-1))]++
	}
	return h
}

type HeadToHead struct {
	AWins, MeanDiff, CILo, CIHi float64
	N                           int
}

// Compare pairs a and b by index (same seed) on m. Ties count half a win.
// The interval is mean ± 1.96·sd/√n over the paired differences.
func Compare(a, b []sim.Result, m Metric) HeadToHead {
	var diffs []float64
	var wins float64
	for i := 0; i < min(len(a), len(b)); i++ {
		va, okA := Value(a[i], m)
		vb, okB := Value(b[i], m)
		if !okA || !okB {
			continue
		}
		d := va - vb
		if m == TTK {
			d = -d // a faster kill is the win
		}
		diffs = append(diffs, d)
		switch {
		case d > 0:
			wins++
		case d == 0:
			wins += 0.5
		}
	}
	h := HeadToHead{N: len(diffs)}
	if h.N == 0 {
		return h
	}
	n := float64(h.N)
	var sum float64
	for _, d := range diffs {
		sum += d
	}
	h.MeanDiff = sum / n
	h.AWins = wins / n
	var ss float64
	for _, d := range diffs {
		ss += (d - h.MeanDiff) * (d - h.MeanDiff)
	}
	half := 0.0
	if h.N > 1 {
		half = 1.96 * math.Sqrt(ss/(n-1)) / math.Sqrt(n)
	}
	h.CILo, h.CIHi = h.MeanDiff-half, h.MeanDiff+half
	return h
}
