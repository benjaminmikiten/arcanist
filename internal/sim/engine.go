package sim

import (
	"container/heap"
	"math"
	"strings"

	"github.com/benjaminmikiten/arcanist/internal/data"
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
	dot    *dotApply // set on a direct hit that applies a DoT when it lands
	dotGen int       // set on a DoT tick; stale if the DoT was refreshed
}

type dotApply struct {
	perTick, interval float64
	ticks             int
}

type dotKey struct {
	target int
	spell  string
}

type dotState struct {
	gen   int
	until float64 // time of the last tick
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
	dots    map[dotKey]dotState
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
		dots: map[dotKey]dotState{}, res: Result{PerSpell: map[string]SpellStat{}},
	}
	for i := range f.hp {
		f.hp[i] = sc.TargetHP
	}
	f.run(rot)
	return f.res
}

func (f *fight) run(rot data.Rotation) {
	step := 0 // castsequence cursor; each fight starts at step 1
	for {
		if f.now >= f.sc.MaxDuration-tEps {
			f.end(Timeout, f.sc.MaxDuration)
			return
		}
		current := rot
		if len(rot.Sequence) > 0 {
			// A sequence is stuck on its next step: it's the only candidate.
			current = data.Rotation{Priority: []data.Entry{{Spell: rot.Sequence[step]}}}
		}
		id, wait, manaBlocked := f.choose(current)
		switch {
		case id != "":
			if len(rot.Sequence) > 0 {
				step++
				if step == len(rot.Sequence) {
					step = 0
					if name, ok := strings.CutPrefix(rot.Then, "priority:"); ok {
						rot, _ = f.set.Rotation(name)
					}
				}
			}
			busy := f.cast(f.set.Spells[id])
			if f.advance(f.now + busy) {
				return
			}
		case !math.IsInf(wait, 1):
			if f.advance(wait) {
				return
			}
		case manaBlocked:
			f.drainOOM()
			return
		default:
			// Nothing can ever be cast and mana isn't the reason (a condition
			// that can't come true): stand there until the cap.
			f.advance(math.Inf(1))
			return
		}
	}
}

// choose returns the spell to cast now, or the time to wait until something
// may become castable (+Inf if never), and whether mana is what blocks it.
func (f *fight) choose(rot data.Rotation) (string, float64, bool) {
	wait := math.Inf(1)
	manaBlocked := false
	for _, e := range rot.Priority {
		sp := f.set.Spells[e.Spell]
		at := f.cdUntil[sp.ID]
		if sp.Mana > f.mana+tEps {
			manaBlocked = true
			at = math.Max(at, f.manaAt(sp.Mana))
		}
		cond, condMana := f.conditionAt(e)
		manaBlocked = manaBlocked || condMana
		at = math.Max(at, cond)
		if at <= f.now+tEps {
			return sp.ID, 0, false
		}
		wait = math.Min(wait, at)
	}
	return "", wait, manaBlocked
}

// manaAt returns when mana will reach need through regen; +Inf if never,
// including when that's at or past the fight's time cap.
func (f *fight) manaAt(need float64) float64 {
	regen := f.rules.InCombatRegen.Value
	if need <= f.mana+tEps {
		return f.now
	}
	if regen <= 0 || need > f.sc.StartMana+tEps {
		return math.Inf(1)
	}
	at := f.now + (need-f.mana)/regen
	if at >= f.sc.MaxDuration-tEps {
		return math.Inf(1)
	}
	return at
}

// conditionAt returns the earliest time e's conditions can hold: now if they
// hold, a future time if one is known, +Inf if none is. The bool reports
// that an if_mana_above condition is what's holding it back.
func (f *fight) conditionAt(e data.Entry) (float64, bool) {
	manaBlocked := false
	at := f.now
	primary := f.primary()
	if e.IfTargetHPBelow != nil {
		if primary < 0 || !(f.hp[primary] < *e.IfTargetHPBelow*f.sc.TargetHP) {
			at = math.Max(at, f.nextHit())
		}
	}
	if e.IfDotMissing && primary >= 0 {
		if d, ok := f.dots[dotKey{primary, e.Spell}]; ok && d.until > f.now+tEps {
			at = math.Max(at, d.until)
		}
	}
	if e.IfManaAbove != nil && !(f.mana > *e.IfManaAbove) {
		manaBlocked = true
		at = math.Max(at, f.manaAt(*e.IfManaAbove+tEps))
	}
	return at, manaBlocked
}

func (f *fight) primary() int {
	for i, h := range f.hp {
		if h > tEps {
			return i
		}
	}
	return -1
}

func (f *fight) nextHit() float64 {
	if f.queue.Len() == 0 {
		return math.Inf(1)
	}
	return f.queue[0].t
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
	hitP, critP, critM := f.rules.HitChance.Value, f.rules.CritChance.Value, f.rules.CritMultiplier.Value
	if ch := sp.Channel; ch != nil {
		interval := ch.Duration / float64(ch.Ticks)
		for _, tgt := range f.targetsFor(sp) {
			hitMult := f.roll.Hit(hitP)
			for i := 1; i <= ch.Ticks; i++ {
				if i > 1 && f.rules.ChannelTicksCanMiss.Value {
					hitMult = f.roll.Hit(hitP)
				}
				f.schedule(hit{t: f.now + float64(i)*interval, target: tgt, spell: sp.ID,
					amount: ch.PerTick * hitMult * f.roll.Crit(critP, critM)})
			}
		}
		return math.Max(ch.Duration, gcd)
	}
	land := f.now + sp.Cast
	for _, tgt := range f.targetsFor(sp) {
		hitMult := f.roll.Hit(hitP)
		h := hit{t: land, target: tgt, spell: sp.ID,
			amount: f.roll.Uniform(sp.Damage[0], sp.Damage[1]) * hitMult * f.roll.Crit(critP, critM)}
		if sp.Dot != nil && hitMult > 0 {
			h.dot = &dotApply{
				perTick:  sp.Dot.Total / float64(sp.Dot.Ticks) * hitMult,
				interval: sp.Dot.Duration / float64(sp.Dot.Ticks),
				ticks:    sp.Dot.Ticks,
			}
		}
		f.schedule(h)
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

func (f *fight) schedule(h hit) {
	f.seq++
	h.seq = f.seq
	heap.Push(&f.queue, h)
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
	f.mana = math.Min(f.sc.StartMana, f.mana+f.rules.InCombatRegen.Value*(limit-f.now))
	f.now = limit
	if to > f.sc.MaxDuration+tEps {
		f.end(Timeout, f.sc.MaxDuration)
		return true
	}
	return false
}

func (f *fight) apply(h hit) {
	key := dotKey{h.target, h.spell}
	if h.dotGen > 0 && f.dots[key].gen != h.dotGen {
		return // tick of a DoT that was refreshed
	}
	if h.dot != nil && f.hp[h.target] > tEps {
		gen := f.dots[key].gen + 1
		f.dots[key] = dotState{gen: gen, until: h.t + float64(h.dot.ticks)*h.dot.interval}
		for i := 1; i <= h.dot.ticks; i++ {
			amt := h.dot.perTick
			if f.rules.DotsCanCrit.Value {
				amt *= f.roll.Crit(f.rules.CritChance.Value, f.rules.CritMultiplier.Value)
			}
			f.schedule(hit{t: h.t + float64(i)*h.dot.interval, target: h.target, spell: h.spell, amount: amt, dotGen: gen})
		}
	}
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

// drainOOM lets already-scheduled damage land (including DoTs applied by
// hits landing now), then ends the fight OOM.
func (f *fight) drainOOM() {
	start := f.now
	for f.queue.Len() > 0 {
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
