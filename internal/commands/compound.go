package commands

import (
	"io"

	"github.com/dev-andreas/finance-planner/internal/calc"
	"github.com/dev-andreas/finance-planner/internal/cli"
)

var compoundCmd = Command{
	Name:    "compound",
	Summary: "show how capital grows for a given savings amount and duration",
	Run: func(args []string, stdout, stderr io.Writer) int {
		cfg, err := cli.ParseCompound(args, stderr)
		if err != nil {
			return usageError(err, stderr)
		}
		res, err := calc.Run(cfg.Params)
		if err != nil {
			return runtimeError(err, stderr)
		}
		return render(res, cfg.Output, stdout, stderr)
	},
}
