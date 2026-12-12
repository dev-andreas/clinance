package commands

import (
	"io"

	"github.com/dev-andreas/clinance/internal/calc"
	"github.com/dev-andreas/clinance/internal/cli"
)

var withdrawCmd = Command{
	Name:    "withdraw",
	Summary: "show how capital depletes for a given withdrawal plan and duration",
	Run: func(args []string, stdout, stderr io.Writer) int {
		cfg, err := cli.ParseWithdraw(args, stderr)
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
