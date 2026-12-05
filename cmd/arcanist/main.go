// Command arcanist compares WoW Forever mage rotations.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"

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

// loadSet loads dir, or the embedded defaults when dir doesn't exist. It
// returns the directory actually used ("" for embedded).
func loadSet(dir string) (*data.Set, string, error) {
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		set, err := data.LoadFS(defaultdata.FS)
		return set, "", err
	}
	set, err := data.Load(dir)
	if err != nil {
		return nil, dir, fmt.Errorf("%s/%w", dir, err)
	}
	return set, dir, nil
}

func tuiCmd(args []string, stderr io.Writer) int {
	fl := flag.NewFlagSet("arcanist", flag.ContinueOnError)
	fl.SetOutput(stderr)
	dir := fl.String("data", "./data", "data directory (embedded defaults if missing)")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	set, used, err := loadSet(*dir)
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
