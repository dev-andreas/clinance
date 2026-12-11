// Command clinance is a toolbox of savings and interest calculators.
//
//	clinance <tool> [arguments]
package main

import (
	"os"

	"github.com/dev-andreas/clinance/internal/commands"
)

func main() {
	os.Exit(commands.Dispatch(os.Args[1:], os.Stdout, os.Stderr))
}
