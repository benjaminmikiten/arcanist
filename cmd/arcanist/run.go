package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/benjaminmikiten/arcanist/internal/data"
	"github.com/benjaminmikiten/arcanist/internal/report"
	"github.com/benjaminmikiten/arcanist/internal/runner"
	"github.com/benjaminmikiten/arcanist/internal/stats"
)

func runCmd(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("run", flag.ContinueOnError)
	fl.SetOutput(stderr)
	dir := fl.String("data", "./data", "data directory (embedded defaults if missing)")
	scName := fl.String("scenario", "", "scenario name (required)")
	rotList := fl.String("rotations", "", "comma-separated rotation names (default: all)")
	asJSON := fl.Bool("json", false, "print JSON")
	seed := fl.Int64("seed", 0, "override the scenario's seed (0 = keep)")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	set, _, err := loadSet(*dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	var sc data.Scenario
	var names []string
	found := false
	for _, s := range set.Scenarios {
		names = append(names, s.Name)
		if s.Name == *scName {
			sc, found = s, true
		}
	}
	if !found {
		fmt.Fprintf(stderr, "unknown scenario %q; have: %s\n", *scName, strings.Join(names, ", "))
		return 1
	}
	if *seed != 0 {
		sc.Seed = *seed
	}
	rots := set.Rotations
	if *rotList != "" {
		rots = nil
		for _, n := range strings.Split(*rotList, ",") {
			r, ok := set.Rotation(strings.TrimSpace(n))
			if !ok {
				fmt.Fprintf(stderr, "unknown rotation %q\n", n)
				return 1
			}
			rots = append(rots, r)
		}
	}
	b, err := runner.RunScenario(context.Background(), set, sc, rots)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	assumed := set.Rules.AssumedNames()
	if *asJSON {
		return writeJSON(stdout, stderr, b, assumed)
	}
	writeText(stdout, b, assumed)
	return 0
}

func writeText(w io.Writer, b runner.Batch, assumed []string) {
	sc := b.Scenario
	hp := report.Num(sc.TargetHP, 0)
	if math.IsInf(sc.TargetHP, 1) {
		hp = "∞"
	}
	fmt.Fprintf(w, "Scenario: %s — %s HP × %d target(s), %s mana, %d iterations\n\n",
		sc.Name, hp, sc.Targets, report.Num(sc.StartMana, 0), sc.Iterations)
	sums := append([]stats.Summary(nil), b.Summaries...)
	sort.SliceStable(sums, func(i, j int) bool { return p50(sums[i].DPS) > p50(sums[j].DPS) })
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "Rotation\tDPS p50 (p10–p90)\tDPM p50 (p10–p90)\tTTK p50\tOOM%\tEV DPS\tEV DPM")
	for _, s := range sums {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", s.Rotation,
			report.Spread(s.DPS, 1), report.Spread(s.DPM, 2), report.Median(s.TTK, 1),
			report.Pct(s.OOMRate), report.EV(s, stats.DPS, 1), report.EV(s, stats.DPM, 2))
	}
	tw.Flush()
	fmt.Fprintf(w, "\nassumed: %s\n", strings.Join(assumed, ", "))
}

// p50 sorts empty distributions last.
func p50(d stats.Dist) float64 {
	if d.N == 0 {
		return math.Inf(-1)
	}
	return d.P50
}

// finite turns NaN/Inf into null for JSON.
func finite(v float64) *float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return nil
	}
	return &v
}

type jsonDist struct {
	N                           int
	Mean, P10, P50, P90, Lo, Hi *float64
	Hist                        []int
}

func jdist(d stats.Dist) jsonDist {
	if d.N == 0 {
		return jsonDist{}
	}
	return jsonDist{d.N, finite(d.Mean), finite(d.P10), finite(d.P50), finite(d.P90), finite(d.Lo), finite(d.Hi), d.Hist}
}

func writeJSON(stdout, stderr io.Writer, b runner.Batch, assumed []string) int {
	type summary struct {
		Rotation    string   `json:"rotation"`
		DPS         jsonDist `json:"dps"`
		DPM         jsonDist `json:"dpm"`
		TTK         jsonDist `json:"ttk"`
		ManaPerKill *float64 `json:"mana_per_kill"`
		OOMRate     float64  `json:"oom_rate"`
		KillRate    float64  `json:"kill_rate"`
		EVDPS       *float64 `json:"ev_dps"`
		EVDPM       *float64 `json:"ev_dpm"`
		EVApprox    bool     `json:"ev_approx"`
	}
	out := struct {
		Scenario  map[string]any `json:"scenario"`
		Assumed   []string       `json:"assumed"`
		Summaries []summary      `json:"summaries"`
	}{Assumed: assumed}
	sc := b.Scenario
	out.Scenario = map[string]any{
		"name": sc.Name, "target_hp": finite(sc.TargetHP), "targets": sc.Targets,
		"start_mana": sc.StartMana, "max_duration": sc.MaxDuration, "iterations": sc.Iterations,
	}
	for _, s := range b.Summaries {
		evd, okd := stats.Value(s.EV, stats.DPS)
		evm, okm := stats.Value(s.EV, stats.DPM)
		js := summary{Rotation: s.Rotation, DPS: jdist(s.DPS), DPM: jdist(s.DPM), TTK: jdist(s.TTK),
			ManaPerKill: finite(s.ManaPerKill), OOMRate: s.OOMRate, KillRate: s.KillRate, EVApprox: s.EVApprox}
		if okd {
			js.EVDPS = finite(evd)
		}
		if okm {
			js.EVDPM = finite(evm)
		}
		out.Summaries = append(out.Summaries, js)
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
