// Package runner runs every rotation through a scenario many times with
// paired seeds, in parallel.
package runner

import (
	"context"
	"runtime"
	"sync"
	"time"

	"github.com/benjaminmikiten/arcanist/internal/data"
	"github.com/benjaminmikiten/arcanist/internal/sim"
	"github.com/benjaminmikiten/arcanist/internal/stats"
)

const bins = 20

type Batch struct {
	Scenario  data.Scenario
	Summaries []stats.Summary // same order as the rotations passed in
	Raw       map[string][]sim.Result
}

// RunScenario runs each rotation sc.Iterations times. Iteration i of every
// rotation uses the same seed, so comparisons are paired.
func RunScenario(ctx context.Context, set *data.Set, sc data.Scenario, rots []data.Rotation) (Batch, error) {
	base := sc.Seed
	if base == 0 {
		base = time.Now().UnixNano()
	}
	b := Batch{Scenario: sc, Raw: map[string][]sim.Result{}}
	type job struct{ rot, from, to int }
	raw := make([][]sim.Result, len(rots))
	for i := range raw {
		raw[i] = make([]sim.Result, sc.Iterations)
	}
	jobs := make(chan job)
	var wg sync.WaitGroup
	for w := 0; w < runtime.NumCPU(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				for i := j.from; i < j.to; i++ {
					raw[j.rot][i] = sim.Run(set, rots[j.rot], sc, sim.NewRandRoller(base+int64(i)), sim.Options{})
				}
			}
		}()
	}
	const chunk = 500
send:
	for r := range rots {
		for from := 0; from < sc.Iterations; from += chunk {
			select {
			case <-ctx.Done():
				break send
			case jobs <- job{r, from, min(from+chunk, sc.Iterations)}:
			}
		}
	}
	close(jobs)
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return Batch{}, err
	}
	for i, rot := range rots {
		ev := sim.Run(set, rot, sc, sim.ExpectedRoller{}, sim.Options{})
		b.Raw[rot.Name] = raw[i]
		b.Summaries = append(b.Summaries, stats.Summarize(rot.Name, raw[i], ev, rot.Conditional(), bins))
	}
	return b, nil
}
