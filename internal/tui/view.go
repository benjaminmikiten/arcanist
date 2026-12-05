package tui

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/benjaminmikiten/arcanist/internal/report"
	"github.com/benjaminmikiten/arcanist/internal/stats"
)

var (
	accent   = lipgloss.AdaptiveColor{Light: "#5A3FC0", Dark: "#B69CFF"}
	muted    = lipgloss.AdaptiveColor{Light: "#707070", Dark: "#8A8A8A"}
	warn     = lipgloss.AdaptiveColor{Light: "#A35C00", Dark: "#FFB454"}
	titleSt  = lipgloss.NewStyle().Bold(true).Foreground(accent)
	headSt   = lipgloss.NewStyle().Bold(true)
	mutedSt  = lipgloss.NewStyle().Foreground(muted)
	warnSt   = lipgloss.NewStyle().Foreground(warn)
	cursorSt = lipgloss.NewStyle().Foreground(accent).Bold(true)
	paneSt   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(muted).Padding(0, 1)
)

func (m Model) View() string {
	w := m.width
	if w == 0 {
		w = 100
	}
	inner := w - 4 // pane border + padding
	header := m.header()
	var body string
	switch m.mode {
	case modeBreakdown:
		body = paneSt.Width(inner).Render(m.breakdown())
	case modeH2H:
		body = paneSt.Width(inner).Render(m.headToHead())
	default:
		body = lipgloss.JoinVertical(lipgloss.Left,
			paneSt.Width(inner).Render(m.table()),
			paneSt.Width(inner).Render(m.chart(inner-2)))
	}
	return lipgloss.JoinVertical(lipgloss.Left, header, body, m.statusLine(w))
}

func (m Model) header() string {
	sc := m.scenario()
	hp := report.Num(sc.TargetHP, 0)
	if math.IsInf(sc.TargetHP, 1) {
		hp = "∞"
	}
	return titleSt.Render("arcanist") + mutedSt.Render(" · ") +
		headSt.Render(sc.Name) + mutedSt.Render(fmt.Sprintf(" — %s HP × %d, %s mana, %d runs   [s] next scenario",
		hp, sc.Targets, report.Num(sc.StartMana, 0), sc.Iterations))
}

func (m Model) table() string {
	cols := []string{"  Rotation", "DPS p50 (p10–p90)", "DPM p50 (p10–p90)", "OOM", "EV DPS", "EV DPM"}
	names := m.displayNames()
	var data [][]string
	for i, name := range names {
		box := "[ ]"
		if m.selected[name] {
			box = "[x]"
		}
		row := []string{box + " " + name, "", "", "", "", ""}
		if s := m.summary(name); s != nil && m.selected[name] {
			row = []string{box + " " + name, report.Spread(s.DPS, 1), report.Spread(s.DPM, 2),
				report.Pct(s.OOMRate), report.EV(*s, stats.DPS, 1), report.EV(*s, stats.DPM, 2)}
		}
		if i == m.cursor {
			row[0] = "› " + row[0]
		} else {
			row[0] = "  " + row[0]
		}
		data = append(data, row)
	}
	lines := strings.Split(grid(cols, data), "\n")
	for i, name := range names {
		switch {
		case i == m.cursor:
			lines[i+1] = cursorSt.Render(lines[i+1])
		case !m.selected[name]:
			lines[i+1] = mutedSt.Render(lines[i+1])
		}
	}
	sortName := map[stats.Metric]string{stats.DPS: "DPS", stats.DPM: "DPM"}[m.sortBy]
	foot := "sorted by " + sortName + " · [d] DPS  [m] DPM · space select · ≈ approximate EV"
	if m.batch == nil {
		foot = "running…"
	}
	return strings.Join(lines, "\n") + "\n" + mutedSt.Render(foot)
}

// grid renders a left-aligned text table with a bold header.
func grid(cols []string, rows [][]string) string {
	widths := make([]int, len(cols))
	for i, c := range cols {
		widths[i] = lipgloss.Width(c)
	}
	for _, r := range rows {
		for i, c := range r {
			widths[i] = max(widths[i], lipgloss.Width(c))
		}
	}
	line := func(cells []string) string {
		parts := make([]string, len(cells))
		for i, c := range cells {
			parts[i] = c + strings.Repeat(" ", widths[i]-lipgloss.Width(c))
		}
		return strings.TrimRight(strings.Join(parts, "  "), " ")
	}
	var b strings.Builder
	b.WriteString(headSt.Render(line(cols)))
	for _, r := range rows {
		b.WriteString("\n" + line(r))
	}
	return b.String()
}

func (m Model) chart(inner int) string {
	metric := m.chartMetric
	title := headSt.Render(metric.String()+" distribution") + mutedSt.Render("  [tab] DPS/DPM")
	rows := m.rows()
	if m.batch == nil || len(rows) == 0 {
		return title
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	vals := map[string][]float64{}
	for _, s := range rows {
		v := stats.Values(m.batch.Raw[s.Rotation], metric)
		vals[s.Rotation] = v
		for _, x := range v {
			lo, hi = math.Min(lo, x), math.Max(hi, x)
		}
	}
	labelW := 0
	for _, s := range rows {
		labelW = max(labelW, lipgloss.Width(s.Rotation))
	}
	stacked := inner-labelW-2 < 20 // too narrow for labels beside bars
	indent := labelW + 2
	barW := inner - indent
	if stacked {
		indent, barW = 0, max(10, inner)
	}
	prec := 1
	if metric == stats.DPM {
		prec = 2
	}
	lines := []string{title}
	for _, s := range rows {
		bar := ""
		if v := vals[s.Rotation]; len(v) > 0 && !math.IsInf(lo, 0) {
			bar = cursorSt.Render(Histogram(stats.Histogram(v, lo, hi, barW), barW))
		}
		if stacked {
			lines = append(lines, s.Rotation, bar)
		} else {
			lines = append(lines, s.Rotation+strings.Repeat(" ", indent-lipgloss.Width(s.Rotation))+bar)
		}
	}
	if !math.IsInf(lo, 0) {
		l, h := report.Num(lo, prec), report.Num(hi, prec)
		axis := l + strings.Repeat(" ", max(1, barW-len(l)-len(h))) + h
		lines = append(lines, strings.Repeat(" ", indent)+mutedSt.Render(axis))
	}
	return strings.Join(lines, "\n")
}

func (m Model) breakdown() string {
	if m.batch == nil || len(m.set.Rotations) == 0 {
		return mutedSt.Render("running…")
	}
	name := m.cursorName()
	s := m.summary(name)
	if s == nil {
		return mutedSt.Render("no results for " + name)
	}
	var totalD, totalM float64
	ids := make([]string, 0, len(s.PerSpell))
	for id, st := range s.PerSpell {
		ids = append(ids, id)
		totalD += st.Damage
		totalM += st.Mana
	}
	sort.Slice(ids, func(i, j int) bool { return s.PerSpell[ids[i]].Damage > s.PerSpell[ids[j]].Damage })
	share := func(v, total float64) string {
		if total == 0 {
			return "—"
		}
		return report.Pct(v / total)
	}
	var rows [][]string
	for _, id := range ids {
		st := s.PerSpell[id]
		dpm := "—"
		if st.Mana > 0 {
			dpm = report.Num(st.Damage/st.Mana, 2)
		}
		rows = append(rows, []string{m.set.Spells[id].Name, fmt.Sprint(st.Casts), report.Num(st.Damage, 0),
			share(st.Damage, totalD), share(st.Mana, totalM), dpm})
	}
	return headSt.Render("Breakdown: "+name) + mutedSt.Render("  (per fight, averaged · [b] back)") + "\n\n" +
		grid([]string{"Spell", "Casts", "Damage", "Dmg share", "Mana share", "Dmg/mana"}, rows)
}

func (m Model) headToHead() string {
	names := m.selectedNames()
	if m.batch == nil || len(names) != 2 {
		return mutedSt.Render("select exactly two rotations")
	}
	a, b := names[0], names[1]
	var lines []string
	lines = append(lines, headSt.Render(a+"  vs  "+b)+mutedSt.Render("  (same dice each fight · [h] back)"), "")
	for _, mt := range []stats.Metric{stats.DPS, stats.DPM, stats.TTK} {
		h := stats.Compare(m.batch.Raw[a], m.batch.Raw[b], mt)
		if h.N == 0 {
			lines = append(lines, fmt.Sprintf("%s: no comparable fights", mt))
			continue
		}
		prec := 1
		if mt == stats.DPM {
			prec = 2
		}
		better := "better"
		if mt == stats.TTK {
			better = "faster (s)"
		}
		lines = append(lines, fmt.Sprintf("%-4s %s wins %s of %d fights · %s by %s (95%% CI %s to %s)",
			mt.String()+":", a, report.Pct(h.AWins), h.N, better,
			signed(h.MeanDiff, prec), signed(h.CILo, prec), signed(h.CIHi, prec)))
	}
	return strings.Join(lines, "\n")
}

func signed(v float64, prec int) string {
	s := report.Num(v, prec)
	if v > 0 {
		s = "+" + s
	}
	return s
}

func (m Model) statusLine(w int) string {
	left := m.status
	if m.running {
		left = "running…"
	}
	if left != "" {
		left = warnSt.Render(left) + "  "
	}
	assumed := warnSt.Render("⚠ assumed: " + strings.Join(m.set.Rules.AssumedNames(), ", "))
	keys := mutedSt.Render("space select · [r]erun · [e] reload · [b]reakdown · [h]ead-to-head · [q]uit")
	return lipgloss.NewStyle().MaxWidth(w).Render(left+assumed) + "\n" + keys
}
