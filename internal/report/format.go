// Package report formats results for the CLI and the TUI.
package report

import (
	"fmt"
	"math"

	"github.com/benjaminmikiten/arcanist/internal/stats"
)

// Num formats v with prec decimals, or "—" when it's not a finite number.
func Num(v float64, prec int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "—"
	}
	return fmt.Sprintf("%.*f", prec, v)
}

// Median formats a distribution's p50, "—" when empty.
func Median(d stats.Dist, prec int) string {
	if d.N == 0 {
		return "—"
	}
	return Num(d.P50, prec)
}

// Spread formats "p50 (p10–p90)", "—" when empty.
func Spread(d stats.Dist, prec int) string {
	if d.N == 0 {
		return "—"
	}
	return fmt.Sprintf("%s (%s–%s)", Num(d.P50, prec), Num(d.P10, prec), Num(d.P90, prec))
}

// EV formats the expected-value DPS or DPM of s, prefixed "≈" when approximate.
func EV(s stats.Summary, m stats.Metric, prec int) string {
	v, ok := stats.Value(s.EV, m)
	if !ok {
		return "—"
	}
	out := Num(v, prec)
	if s.EVApprox {
		out = "≈" + out
	}
	return out
}

// Pct formats a 0..1 rate as a whole percentage.
func Pct(v float64) string { return fmt.Sprintf("%.0f%%", v*100) }
