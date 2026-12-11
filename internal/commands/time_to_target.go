package commands

import (
	"io"

	"github.com/dev-andreas/finance-planner/internal/cli"
	"github.com/dev-andreas/finance-planner/internal/solve"
)

var timeToTargetCmd = Command{
	Name:    "time-to-target",
	Summary: "time needed to reach a target sum with a given savings amount",
	Run: func(args []string, stdout, stderr io.Writer) int {
		cfg, err := cli.ParseTimeToTarget(args, stderr)
		if err != nil {
			return usageError(err, stderr)
		}
		res, err := solve.TimeToTarget(cfg.Params, cfg.Target)
		if err != nil {
			return runtimeError(err, stderr)
		}
		return render(res, cfg.Output, stdout, stderr)
	},
}
