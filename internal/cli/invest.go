package cli

import (
	"context"

	"github.com/dev-andreas/clinance/internal/simulation"
	ucli "github.com/urfave/cli/v3"
)

func investCommand() *ucli.Command {
	return &ucli.Command{
		Name:               "invest",
		Usage:              "Calculate capital growth from regular contributions and interest",
		CustomHelpTemplate: investHelpText,
		ArgValidator:       rejectPositionalArgs,
		Flags: []ucli.Flag{
			&ucli.StringFlag{Name: "starting-capital", Usage: "Starting capital"},
			&ucli.StringFlag{Name: "duration", Usage: "Duration (<number>y or <number>m)"},
			&ucli.StringFlag{Name: "interest-rate", Usage: "Annual interest rate"},
			&ucli.StringFlag{Name: "contribution", Usage: "Regular contribution"},
			&ucli.StringFlag{Name: "contribution-increase", Usage: "Contribution increase", Value: "0%"},
			&ucli.StringFlag{Name: "stop-at", Usage: "Stop condition", Value: "none"},
			&ucli.StringFlag{Name: "format", Usage: "Output format", Value: "table"},
		},
		Action: runInvest,
	}
}

func runInvest(_ context.Context, cmd *ucli.Command) error {
	startingCapital, err := requireAmount(cmd, "starting-capital", false)
	if err != nil {
		return err
	}

	duration, err := requireInterval(cmd, "duration")
	if err != nil {
		return err
	}

	rates, rateInterval, err := requireRates(cmd, "interest-rate")
	if err != nil {
		return err
	}

	contributionValue, err := requireString(cmd, "contribution")
	if err != nil {
		return err
	}
	contribution, contributionInterval, err := parseContribution(contributionValue)
	if err != nil {
		return flagError(cmd, "contribution", err)
	}

	increaseValue := cmd.String("contribution-increase")
	increase, increaseInterval, err := parseIncrease(increaseValue)
	if err != nil {
		return flagError(cmd, "contribution-increase", err)
	}

	stopAt := cmd.String("stop-at")
	stopTarget, stopSet, err := parseStopAt(stopAt)
	if err != nil {
		return flagError(cmd, "stop-at", err)
	}

	formatValue := cmd.String("format")
	format, err := parseFormat(formatValue)
	if err != nil {
		return flagError(cmd, "format", err)
	}

	result, err := simulation.ProjectCapital(
		startingCapital,
		duration,
		investTransaction(contribution, contributionInterval, increase, increaseInterval),
		interestRateSchedule(rates, rateInterval),
		rateInterval,
		investStopCriterion(stopTarget, stopSet),
	)
	if err != nil {
		return err
	}

	return writeOutput(cmd.Writer, format, result)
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
