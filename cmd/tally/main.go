// Command tally aggregates open work from trackers and plan files, scores it,
// and serves it to people (CLI, digest) and agents (MCP). Read-only.
package main

import (
	"os"

	"github.com/jfryman/tally/internal/cli"
)

// version is set at build time: -ldflags "-X main.version=v0.1.0".
var version = "dev"

func main() {
	os.Exit(cli.Main(os.Args[1:], version, os.Stdout, os.Stderr))
}
