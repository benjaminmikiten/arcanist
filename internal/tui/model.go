// Package tui is the interactive rotation comparison view.
package tui

import (
	"context"
	"fmt"
	"math"
	"sort"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/benjaminmikiten/arcanist/internal/data"
	"github.com/benjaminmikiten/arcanist/internal/runner"
	"github.com/benjaminmikiten/arcanist/internal/stats"
)

type mode int

const (
	modeTable mode = iota
	modeBreakdown
	modeH2H
)

type resultsMsg struct {
	gen   int
	batch runner.Batch
	err   error
}

type Model struct {
	set         *data.Set
	dataDir     string // "" = embedded defaults, nothing to reload
	scIdx       int
	selected    map[string]bool
	cursor      int
	sortBy      stats.Metric
	chartMetric stats.Metric
	mode        mode
	batch       *runner.Batch
	gen         int
	cancel      context.CancelFunc
	running     bool
	status      string
	width       int
	height      int
	initCmd     tea.Cmd
}

// New builds the model with every rotation selected and starts the first run.
func New(set *data.Set, dataDir string) Model {
	m := Model{set: set, dataDir: dataDir, selected: map[string]bool{}, sortBy: stats.DPS, chartMetric: stats.DPS}
	for _, r := range set.Rotations {
		m.selected[r.Name] = true
	}
	m.initCmd = m.launch()
	return m
}

func (m Model) Init() tea.Cmd { return m.initCmd }

func (m Model) scenario() data.Scenario { return m.set.Scenarios[m.scIdx] }

// launch cancels any run in flight and starts a new one tagged with a new
// generation; results from older generations are ignored.
func (m *Model) launch() tea.Cmd {
	if m.cancel != nil {
		m.cancel()
	}
	m.gen++
	m.running = true
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	gen, set, sc, rots := m.gen, m.set, m.scenario(), m.set.Rotations
	return func() tea.Msg {
		b, err := runner.RunScenario(ctx, set, sc, rots)
		return resultsMsg{gen: gen, batch: b, err: err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case resultsMsg:
		if msg.gen != m.gen {
			return m, nil
		}
		m.running = false
		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}
		b := msg.batch
		m.batch = &b
	case tea.KeyMsg:
		return m.key(msg)
	}
	return m, nil
}

func (m Model) key(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.status = ""
	switch k.String() {
	case "q", "ctrl+c":
		if m.cancel != nil {
			m.cancel()
		}
		return m, tea.Quit
	case "up", "k":
		m.cursor = max(0, m.cursor-1)
	case "down", "j":
		m.cursor = min(len(m.set.Rotations)-1, m.cursor+1)
	case " ":
		if name := m.cursorName(); name != "" {
			m.selected[name] = !m.selected[name]
			// The row moves when it's (de)selected; keep the cursor on it.
			for i, n := range m.displayNames() {
				if n == name {
					m.cursor = i
				}
			}
		}
	case "d":
		m.sortBy = stats.DPS
	case "m":
		m.sortBy = stats.DPM
	case "tab":
		if m.chartMetric == stats.DPS {
			m.chartMetric = stats.DPM
		} else {
			m.chartMetric = stats.DPS
		}
	case "s":
		m.scIdx = (m.scIdx + 1) % len(m.set.Scenarios)
		return m, m.launch()
	case "r":
		return m, m.launch()
	case "e":
		return m.reload()
	case "b":
		m.mode = toggle(m.mode, modeBreakdown)
	case "h":
		if m.mode == modeH2H {
			m.mode = modeTable
		} else if len(m.selectedNames()) != 2 {
			m.status = "head-to-head needs exactly two rotations selected"
		} else {
			m.mode = modeH2H
		}
	case "esc":
		m.mode = modeTable
	}
	return m, nil
}

func toggle(cur, want mode) mode {
	if cur == want {
		return modeTable
	}
	return want
}

func (m Model) reload() (tea.Model, tea.Cmd) {
	if m.dataDir == "" {
		m.status = "using built-in data (no data directory) — nothing to reload"
		return m, nil
	}
	set, err := data.Load(m.dataDir)
	if err != nil {
		m.status = fmt.Sprintf("reload failed, keeping old data: %v", err)
		return m, nil
	}
	prev := m.scenario().Name
	m.set = set
	m.scIdx = 0
	for i, s := range set.Scenarios {
		if s.Name == prev {
			m.scIdx = i
		}
	}
	sel := map[string]bool{}
	for _, r := range set.Rotations {
		on, known := m.selected[r.Name]
		sel[r.Name] = on || !known // new rotations start selected
	}
	m.selected = sel
	m.cursor = min(m.cursor, max(0, len(set.Rotations)-1))
	m.status = "reloaded " + m.dataDir
	return m, m.launch()
}

// displayNames is the table order: selected rotations sorted by the sort
// metric (best first), then unselected ones in file order. The cursor
// indexes this list.
func (m Model) displayNames() []string {
	var out []string
	for _, s := range m.rows() {
		out = append(out, s.Rotation)
	}
	shown := map[string]bool{}
	for _, n := range out {
		shown[n] = true
	}
	for _, r := range m.set.Rotations {
		if !shown[r.Name] {
			out = append(out, r.Name)
		}
	}
	return out
}

func (m Model) cursorName() string {
	names := m.displayNames()
	if m.cursor < 0 || m.cursor >= len(names) {
		return ""
	}
	return names[m.cursor]
}

// summary finds the batch summary for a rotation.
func (m Model) summary(name string) *stats.Summary {
	if m.batch == nil {
		return nil
	}
	for i := range m.batch.Summaries {
		if m.batch.Summaries[i].Rotation == name {
			return &m.batch.Summaries[i]
		}
	}
	return nil
}

// selectedNames lists selected rotations in file order.
func (m Model) selectedNames() []string {
	var out []string
	for _, r := range m.set.Rotations {
		if m.selected[r.Name] {
			out = append(out, r.Name)
		}
	}
	return out
}

// rows returns summaries of selected rotations sorted by the sort metric's
// p50, best first, empty distributions last.
func (m Model) rows() []stats.Summary {
	if m.batch == nil {
		return nil
	}
	var out []stats.Summary
	for _, s := range m.batch.Summaries {
		if m.selected[s.Rotation] {
			out = append(out, s)
		}
	}
	key := func(s stats.Summary) float64 {
		d := s.DPS
		if m.sortBy == stats.DPM {
			d = s.DPM
		}
		if d.N == 0 {
			return math.Inf(-1)
		}
		return d.P50
	}
	sort.SliceStable(out, func(i, j int) bool { return key(out[i]) > key(out[j]) })
	return out
}
