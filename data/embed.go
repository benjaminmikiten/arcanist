// Package defaultdata holds the starter data files, embedded so the binary
// works without a data directory.
package defaultdata

import "embed"

//go:embed *.toml
var FS embed.FS
