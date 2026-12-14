// Command clinance is the command-line entrypoint for the clinance toolbox.
//
// This file wires OS arguments/stdin/stdout to the internal/cli package and
// returns the resulting exit code. The CLI logic itself lives in internal/cli.
package main

import (
	"os"

	"github.com/dev-andreas/clinance/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
