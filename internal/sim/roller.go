// Package sim runs one fight of a rotation against a scenario.
package sim

import "math/rand/v2"

// Roller supplies the random parts of combat. RandRoller samples them;
// ExpectedRoller replaces each with its expectation, which turns a run into
// the analytic expected value.
type Roller interface {
	Hit(p float64) float64          // damage multiplier for a hit check
	Uniform(lo, hi float64) float64 // a damage roll
	Crit(p, mult float64) float64   // damage multiplier for a crit check
}

type randRoller struct{ r *rand.Rand }

// NewRandRoller returns a Roller seeded for reproducible runs.
func NewRandRoller(seed int64) Roller {
	return randRoller{rand.New(rand.NewPCG(uint64(seed), 0x9e3779b97f4a7c15))}
}

func (r randRoller) Hit(p float64) float64 {
	if r.r.Float64() < p {
		return 1
	}
	return 0
}

func (r randRoller) Uniform(lo, hi float64) float64 { return lo + r.r.Float64()*(hi-lo) }

func (r randRoller) Crit(p, mult float64) float64 {
	if r.r.Float64() < p {
		return mult
	}
	return 1
}

// ExpectedRoller returns expectations instead of samples.
type ExpectedRoller struct{}

func (ExpectedRoller) Hit(p float64) float64          { return p }
func (ExpectedRoller) Uniform(lo, hi float64) float64 { return (lo + hi) / 2 }
func (ExpectedRoller) Crit(p, mult float64) float64   { return 1 + p*(mult-1) }
