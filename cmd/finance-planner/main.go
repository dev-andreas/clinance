// Command finance-planner is a toolbox of savings and interest calculators.
//
//	finance-planner <tool> [arguments]
package main

import (
	"os"

	"github.com/dev-andreas/finance-planner/internal/commands"
)

func main() {
	os.Exit(commands.Dispatch(os.Args[1:], os.Stdout, os.Stderr))
}
