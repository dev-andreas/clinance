package commands

import (
	"io"

	"github.com/dev-andreas/clinance/internal/cli"
	"github.com/dev-andreas/clinance/internal/solve"
)

var requiredWithdrawalCmd = Command{
	Name:    "required-withdrawal",
	Summary: "initial withdrawal needed to reach a target balance after a given time",
	Run: func(args []string, stdout, stderr io.Writer) int {
		cfg, err := cli.ParseRequiredWithdrawal(args, stderr)
		if err != nil {
			return usageError(err, stderr)
		}
		res, err := solve.RequiredWithdrawal(cfg.Params, cfg.TargetBalance)
		if err != nil {
			return runtimeError(err, stderr)
		}
		return render(res, cfg.Output, stdout, stderr)
	},
}
