package commands

import (
	"io"

	"github.com/dev-andreas/finance-planner/internal/cli"
	"github.com/dev-andreas/finance-planner/internal/solve"
)

var requiredSavingsCmd = Command{
	Name:    "required-savings",
	Summary: "initial savings amount needed to reach a target sum in a given time",
	Run: func(args []string, stdout, stderr io.Writer) int {
		cfg, err := cli.ParseRequiredSavings(args, stderr)
		if err != nil {
			return usageError(err, stderr)
		}
		res, err := solve.RequiredSavings(cfg.Params, cfg.Target)
		if err != nil {
			return runtimeError(err, stderr)
		}
		return render(res, cfg.Output, stdout, stderr)
	},
}
