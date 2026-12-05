package tui

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	defaultdata "github.com/benjaminmikiten/arcanist/data"
	"github.com/benjaminmikiten/arcanist/internal/data"
	"github.com/benjaminmikiten/arcanist/internal/runner"
	"github.com/benjaminmikiten/arcanist/internal/stats"
)

func key(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func press(m Model, keys ...string) Model {
	for _, k := range keys {
		next, _ := m.Update(key(k))
		m = next.(Model)
	}
	return m
}

func defaults(t *testing.T) *data.Set {
	t.Helper()
	set, err := data.LoadFS(defaultdata.MustClass("mage"))
	if err != nil {
		t.Fatal(err)
	}
	return set
}

// fakeBatch gives each rotation fixed p50s: DPS ascending, DPM descending.
func fakeBatch(set *data.Set) runner.Batch {
	b := runner.Batch{Scenario: set.Scenarios[0]}
	n := len(set.Rotations)
	for i, r := range set.Rotations {
		b.Summaries = append(b.Summaries, stats.Summary{
			Rotation: r.Name,
			DPS:      stats.Dist{N: 1, P50: float64(10 + i)},
			DPM:      stats.Dist{N: 1, P50: float64(n - i)},
		})
	}
	return b
}

func TestHistogram(t *testing.T) {
	if got := Histogram([]int{0, 5, 10}, 3); got != "▁▅█" {
		t.Errorf("got %q", got)
	}
	if got := Histogram([]int{0, 0}, 2); got != "  " {
		t.Errorf("zeros: got %q", got)
	}
	if got := Histogram([]int{0, 10}, 4); len([]rune(got)) != 4 {
		t.Errorf("resample width: got %q", got)
	}
}

func TestToggleAndSort(t *testing.T) {
	set := defaults(t)
	m := New(set, "")
	next, _ := m.Update(resultsMsg{gen: m.gen, batch: fakeBatch(set)})
	m = next.(Model)
	rows := m.rows()
	if rows[0].Rotation != set.Rotations[len(set.Rotations)-1].Name {
		t.Errorf("default sort by DPS: first row %q", rows[0].Rotation)
	}
	m = press(m, "m")
	if rows = m.rows(); rows[0].Rotation != set.Rotations[0].Name {
		t.Errorf("sort by DPM: first row %q", rows[0].Rotation)
	}
	m = press(m, " ") // cursor on first rotation in the list: deselect it
	for _, r := range m.rows() {
		if r.Rotation == set.Rotations[0].Name {
			t.Error("deselected rotation still shown")
		}
	}
}

func TestStaleResultsDropped(t *testing.T) {
	set := defaults(t)
	m := New(set, "")
	m.gen = 2
	next, _ := m.Update(resultsMsg{gen: 1, batch: fakeBatch(set)})
	if next.(Model).batch != nil {
		t.Error("stale results were applied")
	}
}

func TestReloadErrorKeepsData(t *testing.T) {
	dir := t.TempDir()
	entries, _ := fs.ReadDir(defaultdata.MustClass("mage"), ".")
	for _, e := range entries {
		b, _ := fs.ReadFile(defaultdata.MustClass("mage"), e.Name())
		os.WriteFile(filepath.Join(dir, e.Name()), b, 0o644)
	}
	set := defaults(t)
	m := New(set, dir)
	os.WriteFile(filepath.Join(dir, "spells.toml"), []byte("[[spell]\nid ="), 0o644)
	m = press(m, "e")
	if len(m.set.Rotations) != len(set.Rotations) {
		t.Error("rotations lost after failed reload")
	}
	if !strings.Contains(m.status, "spells.toml") {
		t.Errorf("status = %q", m.status)
	}
}

func TestHeadToHeadNeedsTwo(t *testing.T) {
	set := defaults(t)
	m := New(set, "")
	next, _ := m.Update(resultsMsg{gen: m.gen, batch: fakeBatch(set)})
	m = press(next.(Model), "h")
	if m.mode == modeH2H {
		t.Error("entered head-to-head with more than two selected")
	}
	if !strings.Contains(m.status, "two") {
		t.Errorf("status = %q", m.status)
	}
}

func TestViewRenders(t *testing.T) {
	set := defaults(t)
	m := New(set, "")
	m.width, m.height = 100, 30
	next, _ := m.Update(resultsMsg{gen: m.gen, batch: fakeBatch(set)})
	v := next.(Model).View()
	for _, s := range []string{"Single mob", "Frostbolt spam", "assumed"} {
		if !strings.Contains(v, s) {
			t.Errorf("view missing %q", s)
		}
	}
}

func TestNarrowViewDoesNotPanic(t *testing.T) {
	set := defaults(t)
	m := New(set, "")
	for _, w := range []int{30, 60, 80} {
		m.width, m.height = w, 24
		next, _ := m.Update(resultsMsg{gen: m.gen, batch: fakeBatch(set)})
		_ = next.(Model).View()
	}
}

func TestCursorFollowsToggledRow(t *testing.T) {
	set := defaults(t)
	m := New(set, "")
	next, _ := m.Update(resultsMsg{gen: m.gen, batch: fakeBatch(set)})
	m = press(next.(Model), " ") // deselect the top row; it moves to the bottom
	if name := m.cursorName(); m.selected[name] {
		t.Errorf("cursor left the toggled row; now on %q", name)
	}
}
