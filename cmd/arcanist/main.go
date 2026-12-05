// Command arcanist compares WoW Forever mage rotations.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	defaultdata "arcanist/data"
	"arcanist/internal/data"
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

func tuiCmd(args []string, stderr *os.File) int {
	fmt.Fprintln(stderr, "TUI not built yet; try: arcanist run --scenario \"Single mob\"")
	return 1
}
