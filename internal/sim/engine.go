package sim

import (
	"container/heap"
	"math"

	"arcanist/internal/data"
)

type EndReason int

const (
	Killed EndReason = iota
	OOM
	Timeout
)

func (e EndReason) String() string {
	switch e {
	case Killed:
		return "killed"
	case OOM:
		return "oom"
	default:
		return "timeout"
	}
}

type SpellStat struct {
	Casts        int
	Damage, Mana float64
}

type CastEvent struct {
	T     float64
	Spell string
}

type Result struct {
	Damage, Time, ManaSpent float64
	End                     EndReason
	PerSpell                map[string]SpellStat
	Log                     []CastEvent // only with Options.Log
}

type Options struct{ Log bool }

const tEps = 1e-9

// hit is a pending piece of damage landing on one target at time t.
type hit struct {
	t      float64
	seq    int // insertion order breaks ties
	target int
	spell  string
	amount float64
}

type hitQueue []hit

func (q hitQueue) Len() int { return len(q) }
func (q hitQueue) Less(i, j int) bool {
	if q[i].t != q[j].t {
		return q[i].t < q[j].t
	}
	return q[i].seq < q[j].seq
}
func (q hitQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *hitQueue) Push(x any)   { *q = append(*q, x.(hit)) }
func (q *hitQueue) Pop() any {
	old := *q
	x := old[len(old)-1]
	*q = old[:len(old)-1]
	return x
}

type fight struct {
	set     *data.Set
	rules   data.Rules
	sc      data.Scenario
	roll    Roller
	opt     Options
	now     float64
	mana    float64
	hp      []float64
	cdUntil map[string]float64
	queue   hitQueue
	seq     int
	res     Result
	lastHit float64
}

// Run simulates one fight and returns its result.
func Run(set *data.Set, rot data.Rotation, sc data.Scenario, r Roller, opt Options) Result {
	f := &fight{
		set: set, rules: set.Rules, sc: sc, roll: r, opt: opt,
		mana: sc.StartMana, hp: make([]float64, sc.Targets), cdUntil: map[string]float64{},
		res: Result{PerSpell: map[string]SpellStat{}},
	}
	for i := range f.hp {
		f.hp[i] = sc.TargetHP
	}
	f.run(rot)
	return f.res
}

func (f *fight) run(rot data.Rotation) {
	for {
		if f.now >= f.sc.MaxDuration-tEps {
			f.end(Timeout, f.sc.MaxDuration)
			return
		}
		id, wait := f.choose(rot)
		switch {
		case id != "":
			busy := f.cast(f.set.Spells[id])
			if f.advance(f.now + busy) {
				return
			}
		case !math.IsInf(wait, 1):
			if f.advance(wait) {
				return
			}
		default:
			f.drainOOM()
			return
		}
	}
}

// choose returns the spell to cast now, or the time to wait until something
// may become castable (+Inf if never).
func (f *fight) choose(rot data.Rotation) (string, float64) {
	wait := math.Inf(1)
	for _, e := range rot.Priority {
		sp := f.set.Spells[e.Spell]
		if sp.Mana > f.mana+tEps {
			continue
		}
		ready := f.cdUntil[sp.ID]
		if ready <= f.now+tEps {
			return sp.ID, 0
		}
		wait = math.Min(wait, ready)
	}
	return "", wait
}

// cast starts sp now and returns how long the caster is busy.
func (f *fight) cast(sp data.Spell) float64 {
	f.mana -= sp.Mana
	f.res.ManaSpent += sp.Mana
	if sp.Cooldown > 0 {
		f.cdUntil[sp.ID] = f.now + sp.Cooldown
	}
	st := f.res.PerSpell[sp.ID]
	st.Casts++
	st.Mana += sp.Mana
	f.res.PerSpell[sp.ID] = st
	if f.opt.Log {
		f.res.Log = append(f.res.Log, CastEvent{T: f.now, Spell: sp.ID})
	}
	gcd := f.rules.GCD.Value
	land := f.now + sp.Cast
	hitMult := f.roll.Hit(f.rules.HitChance.Value)
	for _, tgt := range f.targetsFor(sp) {
		amt := f.roll.Uniform(sp.Damage[0], sp.Damage[1]) * hitMult *
			f.roll.Crit(f.rules.CritChance.Value, f.rules.CritMultiplier.Value)
		f.schedule(land, tgt, sp.ID, amt)
	}
	return math.Max(sp.Cast, gcd)
}

func (f *fight) targetsFor(sp data.Spell) []int {
	var out []int
	for i, h := range f.hp {
		if h > 0 {
			out = append(out, i)
			if !sp.AoE {
				break
			}
		}
	}
	return out
}

func (f *fight) schedule(t float64, target int, spell string, amount float64) {
	f.seq++
	heap.Push(&f.queue, hit{t: t, seq: f.seq, target: target, spell: spell, amount: amount})
}

// advance processes hits up to time `to` (capped at max duration) and moves
// the clock there. It reports whether the fight ended.
func (f *fight) advance(to float64) bool {
	limit := math.Min(to, f.sc.MaxDuration)
	for f.queue.Len() > 0 && f.queue[0].t <= limit+tEps {
		h := heap.Pop(&f.queue).(hit)
		f.apply(h)
		if f.allDead() {
			f.end(Killed, h.t)
			return true
		}
	}
	f.now = limit
	if to > f.sc.MaxDuration+tEps {
		f.end(Timeout, f.sc.MaxDuration)
		return true
	}
	return false
}

func (f *fight) apply(h hit) {
	amt := math.Min(h.amount, f.hp[h.target])
	if amt <= 0 {
		return
	}
	f.hp[h.target] -= amt
	f.res.Damage += amt
	st := f.res.PerSpell[h.spell]
	st.Damage += amt
	f.res.PerSpell[h.spell] = st
	f.lastHit = h.t
}

func (f *fight) allDead() bool {
	for _, h := range f.hp {
		if h > tEps {
			return false
		}
	}
	return true
}

// drainOOM lets already-scheduled damage land, then ends the fight OOM.
func (f *fight) drainOOM() {
	start := f.now
	if f.queue.Len() > 0 {
		last := f.queue[0].t
		for _, h := range f.queue {
			last = math.Max(last, h.t)
		}
		if f.advance(last) {
			return // killed (or timed out) while the last hits landed
		}
	}
	f.end(OOM, math.Max(start, f.now))
}

func (f *fight) end(reason EndReason, t float64) {
	f.res.End = reason
	f.res.Time = t
}
