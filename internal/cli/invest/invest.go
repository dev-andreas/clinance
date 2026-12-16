package invest

import (
	"context"
	"strings"

	"github.com/dev-andreas/clinance/internal/cli/args"
	"github.com/dev-andreas/clinance/internal/cli/output"
	"github.com/dev-andreas/clinance/internal/simulation"
	ucli "github.com/urfave/cli/v3"
)

func Command() *ucli.Command {
	return &ucli.Command{
		Name:               "invest",
		Usage:              "Calculate capital growth from regular contributions and interest",
		CustomHelpTemplate: HelpText,
		ArgValidator:       args.RejectPositionalArgs,
		Flags: []ucli.Flag{
			&ucli.StringFlag{Name: "starting-capital", Usage: "Starting capital"},
			&ucli.StringFlag{Name: "duration", Usage: "Duration (<number>y or <number>m)"},
			&ucli.StringFlag{Name: "interest-rate", Usage: "Annual interest rate"},
			&ucli.StringFlag{Name: "contribution", Usage: "Regular contribution"},
			&ucli.StringFlag{Name: "contribution-increase", Usage: "Contribution increase", Value: "0%"},
			&ucli.StringFlag{Name: "stop-at", Usage: "Stop condition", Value: "none"},
			&ucli.StringFlag{Name: "format", Usage: "Output format", Value: "table"},
		},
		Action: run,
	}
}

func run(_ context.Context, cmd *ucli.Command) error {
	startingCapital, err := args.RequireAmount(cmd, "starting-capital", false)
	if err != nil {
		return err
	}

	duration, err := args.RequireInterval(cmd, "duration")
	if err != nil {
		return err
	}

	rates, rateInterval, err := args.RequireRates(cmd, "interest-rate")
	if err != nil {
		return err
	}

	contributionValue, err := args.RequireString(cmd, "contribution")
	if err != nil {
		return err
	}
	contribution, contributionInterval, err := parseContribution(contributionValue)
	if err != nil {
		return args.FlagError(cmd, "contribution", err)
	}

	increase, increaseInterval, err := args.ParseIncrease(cmd.String("contribution-increase"))
	if err != nil {
		return args.FlagError(cmd, "contribution-increase", err)
	}

	stopTarget, stopSet, err := args.ParseStopAt(cmd.String("stop-at"))
	if err != nil {
		return args.FlagError(cmd, "stop-at", err)
	}

	format, err := output.ParseFormat(cmd.String("format"))
	if err != nil {
		return args.FlagError(cmd, "format", err)
	}

	result, err := simulation.ProjectCapital(
		startingCapital,
		duration,
		investTransaction(contribution, contributionInterval, increase, increaseInterval),
		args.InterestRateSchedule(rates, rateInterval),
		rateInterval,
		investStopCriterion(stopTarget, stopSet),
	)
	if err != nil {
		return err
	}

	return output.Write(cmd.Writer, format, result)
}

// parseContribution parses "<amount>" or "<amount>:<interval>".
func parseContribution(s string) (float64, int, error) {
	amountPart, intervalPart, hasInterval := strings.Cut(s, ":")

	interval := args.DefaultTransactionInterval
	if hasInterval {
		parsed, err := args.ParseInterval(intervalPart)
		if err != nil {
			return 0, 0, err
		}
		interval = parsed
	}

	amount, err := args.ParseAmount(amountPart, false)
	if err != nil {
		return 0, 0, err
	}
	return amount, interval, nil
}

func investTransaction(amount float64, interval int, increase float64, increaseInterval int) simulation.Transaction {
	if increase == 0 {
		return simulation.FixedTransaction(amount, interval)
	}
	return simulation.FixedTransactionWithExponentialGrowth(amount, interval, increase, increaseInterval)
}

func investStopCriterion(target float64, set bool) simulation.StopCriterion {
	if !set {
		return simulation.NoStop()
	}
	return simulation.StopGreaterEquals(target)
}
