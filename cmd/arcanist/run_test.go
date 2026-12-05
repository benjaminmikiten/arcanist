package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	defaultdata "github.com/benjaminmikiten/arcanist/data"
)

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := runCmd(args, &out, &errb)
	return code, out.String(), errb.String()
}

// defaults: a --data dir that doesn't exist falls back to embedded data.
var noDir = filepath.Join(os.TempDir(), "arcanist-no-such-dir")

func TestRunText(t *testing.T) {
	code, out, errs := run(t, "--data", noDir, "--scenario", "Single mob", "--seed", "1")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	for _, name := range []string{"Frostbolt spam", "Fireball spam", "Frostbolt + Blast (priority)",
		"Fireball, Missiles, Blast (macro)", "Fireball, Missiles, Blast (priority)", "Nova + Explosion", "assumed:"} {
		if !strings.Contains(out, name) {
			t.Errorf("output missing %q:\n%s", name, out)
		}
	}
}

func TestRunRotationsFilter(t *testing.T) {
	code, out, errs := run(t, "--data", noDir, "--scenario", "Single mob", "--seed", "1", "--rotations", "Frostbolt spam,Fireball spam")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if strings.Contains(out, "Nova + Explosion") {
		t.Error("filtered rotation present")
	}
}

func TestRunJSON(t *testing.T) {
	code, out, errs := run(t, "--data", noDir, "--scenario", "Single mob", "--seed", "1", "--json")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	var got struct {
		Scenario  map[string]any   `json:"scenario"`
		Assumed   []string         `json:"assumed"`
		Summaries []map[string]any `json:"summaries"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("bad json: %v\n%s", err, out)
	}
	if len(got.Summaries) != 6 || len(got.Assumed) == 0 {
		t.Errorf("summaries=%d assumed=%v", len(got.Summaries), got.Assumed)
	}
}

func TestUnknownScenario(t *testing.T) {
	code, _, errs := run(t, "--data", noDir, "--scenario", "Nope")
	if code != 1 || !strings.Contains(errs, "Single mob") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

func TestUnknownRotation(t *testing.T) {
	code, _, errs := run(t, "--data", noDir, "--scenario", "Single mob", "--rotations", "Nope")
	if code != 1 || !strings.Contains(errs, "Nope") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

func TestBadData(t *testing.T) {
	dir := t.TempDir()
	entries, _ := fs.ReadDir(defaultdata.FS, ".")
	for _, e := range entries {
		b, _ := fs.ReadFile(defaultdata.FS, e.Name())
		os.WriteFile(filepath.Join(dir, e.Name()), b, 0o644)
	}
	os.WriteFile(filepath.Join(dir, "spells.toml"), []byte("[[spell]\nid ="), 0o644)
	code, _, errs := run(t, "--data", dir, "--scenario", "Single mob")
	if code != 1 || !strings.Contains(errs, "spells.toml") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}
