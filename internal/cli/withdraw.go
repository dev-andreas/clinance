package cli

import (
	"context"

	"github.com/dev-andreas/clinance/internal/simulation"
	ucli "github.com/urfave/cli/v3"
)

func withdrawCommand() *ucli.Command {
	return &ucli.Command{
		Name:               "withdraw",
		Usage:              "Calculate capital depletion from regular withdrawals and interest",
		CustomHelpTemplate: withdrawHelpText,
		ArgValidator:       rejectPositionalArgs,
		Flags: []ucli.Flag{
			&ucli.StringFlag{Name: "starting-capital", Usage: "Starting capital"},
			&ucli.StringFlag{Name: "duration", Usage: "Duration (<number>y or <number>m)"},
			&ucli.StringFlag{Name: "interest-rate", Usage: "Annual interest rate"},
			&ucli.StringFlag{Name: "withdrawal", Usage: "Regular withdrawal"},
			&ucli.StringFlag{Name: "withdrawal-increase", Usage: "Withdrawal increase", Value: "0%"},
			&ucli.StringFlag{Name: "stop-at", Usage: "Stop condition", Value: "none"},
			&ucli.StringFlag{Name: "format", Usage: "Output format", Value: "table"},
		},
		Action: runWithdraw,
	}
}

func runWithdraw(_ context.Context, cmd *ucli.Command) error {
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

	withdrawalValue, err := requireString(cmd, "withdrawal")
	if err != nil {
		return err
	}
	withdrawal, err := parseWithdrawal(withdrawalValue)
	if err != nil {
		return flagError(cmd, "withdrawal", err)
	}

	increaseValue := cmd.String("withdrawal-increase")
	increase, increaseInterval, err := parseIncrease(increaseValue)
	if err != nil {
		return flagError(cmd, "withdrawal-increase", err)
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
		withdrawTransaction(withdrawal, increase, increaseInterval),
		interestRateSchedule(rates, rateInterval),
		rateInterval,
		withdrawStopCriterion(stopTarget, stopSet),
	)
	if err != nil {
		return err
	}

	return writeOutput(cmd.Writer, format, result)
}

func withdrawTransaction(spec withdrawalSpec, increase float64, increaseInterval int) simulation.Transaction {
	if spec.relative {
		// The percentage is per reference period (e.g. 4% per year), while the
		// simulation applies the fraction on every withdrawal. Spread it across
		// the withdrawals made within one reference period.
		fraction := spec.fraction * float64(spec.interval) / float64(spec.reference)

		if increase == 0 {
			return simulation.VariableTransaction(-fraction, spec.interval, spec.reference)
		}
		return simulation.VariableTransactionWithExponentialGrowth(
			-fraction,
			spec.interval,
			spec.reference,
			increase,
			increaseInterval,
		)
	}

	if increase == 0 {
		return simulation.FixedTransaction(-spec.amount, spec.interval)
	}
	return simulation.FixedTransactionWithExponentialGrowth(
		-spec.amount,
		spec.interval,
		increase,
		increaseInterval,
	)
}

func withdrawStopCriterion(target float64, set bool) simulation.StopCriterion {
	if !set {
		return simulation.NoStop()
	}
	return simulation.StopLessEquals(target)
}
