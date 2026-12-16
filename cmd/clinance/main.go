// Command clinance is the command-line entrypoint for the clinance toolbox.
package main

import (
	"os"

	"github.com/dev-andreas/clinance/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
