package commands

import (
	"io"

	"github.com/dev-andreas/clinance/internal/cli"
	"github.com/dev-andreas/clinance/internal/solve"
)

var withdrawalDurationCmd = Command{
	Name:    "withdrawal-duration",
	Summary: "how long capital lasts with a given withdrawal plan",
	Run: func(args []string, stdout, stderr io.Writer) int {
		cfg, err := cli.ParseWithdrawalDuration(args, stderr)
		if err != nil {
			return usageError(err, stderr)
		}
		res, err := solve.WithdrawalDuration(cfg.Params, cfg.TargetBalance)
		if err != nil {
			return runtimeError(err, stderr)
		}
		return render(res, cfg.Output, stdout, stderr)
	},
}
