// Command arcanist compares WoW Forever mage rotations.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	defaultdata "github.com/benjaminmikiten/arcanist/data"
	"github.com/benjaminmikiten/arcanist/internal/data"
	"github.com/benjaminmikiten/arcanist/internal/tui"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "run" {
		os.Exit(runCmd(os.Args[2:], os.Stdout, os.Stderr))
	}
	os.Exit(tuiCmd(os.Args[1:], os.Stderr))
}

// loadSet loads dir when given, otherwise the embedded data set for class.
// It returns the directory actually used ("" for embedded).
func loadSet(dir, class string) (*data.Set, string, error) {
	if dir == "" {
		fsys, err := defaultdata.Class(class)
		if err != nil {
			return nil, "", err
		}
		set, err := data.LoadFS(fsys)
		return set, "", err
	}
	if _, err := os.Stat(dir); err != nil {
		return nil, dir, fmt.Errorf("data directory: %w", err)
	}
	set, err := data.Load(dir)
	if err != nil {
		return nil, dir, fmt.Errorf("%s/%w", dir, err)
	}
	return set, dir, nil
}

// dataFlags registers the shared --data and --class flags.
func dataFlags(fl *flag.FlagSet) (dir, class *string) {
	dir = fl.String("data", "", "data directory with spells/rules/rotations/scenarios.toml (overrides --class)")
	class = fl.String("class", "mage", fmt.Sprintf("built-in data set: %s", strings.Join(defaultdata.Classes(), ", ")))
	return dir, class
}

func tuiCmd(args []string, stderr io.Writer) int {
	fl := flag.NewFlagSet("arcanist", flag.ContinueOnError)
	fl.SetOutput(stderr)
	dir, class := dataFlags(fl)
	if err := fl.Parse(args); err != nil {
		return 2
	}
	set, used, err := loadSet(*dir, *class)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if _, err := tea.NewProgram(tui.New(set, used), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
