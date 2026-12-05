// Package defaultdata holds the starter data sets, one directory per class,
// embedded so the binary works without a data directory.
package defaultdata

import (
	"embed"
	"fmt"
	"io/fs"
	"sort"
)

//go:embed */*.toml
var files embed.FS

// Classes lists the embedded class data sets, sorted.
func Classes() []string {
	entries, _ := fs.ReadDir(files, ".")
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// Class returns the embedded data set for a class.
func Class(name string) (fs.FS, error) {
	for _, c := range Classes() {
		if c == name {
			return fs.Sub(files, name)
		}
	}
	return nil, fmt.Errorf("unknown class %q; have: %v", name, Classes())
}

// MustClass is Class for names known to exist (tests, defaults).
func MustClass(name string) fs.FS {
	f, err := Class(name)
	if err != nil {
		panic(err)
	}
	return f
}
