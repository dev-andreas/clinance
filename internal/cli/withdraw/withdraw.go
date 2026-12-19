package withdraw

import (
	"context"
	"fmt"
	"strings"

	"github.com/dev-andreas/clinance/internal/cli/args"
	"github.com/dev-andreas/clinance/internal/cli/output"
	"github.com/dev-andreas/clinance/internal/simulation"
	ucli "github.com/urfave/cli/v3"
)

func Command() *ucli.Command {
	return &ucli.Command{
		Name:               "withdraw",
		Usage:              "Calculate capital depletion from regular withdrawals and interest",
		CustomHelpTemplate: HelpText,
		ArgValidator:       args.RejectPositionalArgs,
		Flags: []ucli.Flag{
			&ucli.StringFlag{Name: "starting-capital", Usage: "Starting capital"},
			&ucli.StringFlag{Name: "duration", Usage: "Duration (<number>y or <number>m)"},
			&ucli.StringFlag{Name: "interest-rate", Usage: "Annual interest rate"},
			&ucli.StringFlag{Name: "withdrawal", Usage: "Regular withdrawal"},
			&ucli.StringFlag{Name: "withdrawal-increase", Usage: "Withdrawal increase", Value: "0%"},
			&ucli.StringFlag{Name: "stop-at", Usage: "Stop condition", Value: "none"},
			&ucli.StringFlag{Name: "format", Usage: "Output format", Value: "table"},
		},
		Action: run,
	}
}

type ParsedArgs struct {
	StartingCapital  float64
	Duration         int
	Rates            []float64
	RateInterval     int
	Withdrawal       withdrawalSpec
	Increase         float64
	IncreaseInterval int
	StopCriterion    args.StopCriterion
	Format           output.Format
}

func run(_ context.Context, cmd *ucli.Command) error {
	in, err := parseInput(cmd)
	if err != nil {
		return err
	}

	result, err := Calculate(in)
	if err != nil {
		return err
	}

	return output.Write(cmd.Writer, in.Format, result)
}

func parseInput(cmd *ucli.Command) (ParsedArgs, error) {
	startingCapital, err := args.RequireAmount(cmd, "starting-capital", false)
	if err != nil {
		return ParsedArgs{}, err
	}

	duration, err := args.RequireInterval(cmd, "duration")
	if err != nil {
		return ParsedArgs{}, err
	}

	rates, rateInterval, err := args.RequireRates(cmd, "interest-rate")
	if err != nil {
		return ParsedArgs{}, err
	}

	withdrawalValue, err := args.RequireString(cmd, "withdrawal")
	if err != nil {
		return ParsedArgs{}, err
	}
	withdrawal, err := parseWithdrawal(withdrawalValue)
	if err != nil {
		return ParsedArgs{}, args.FlagError(cmd, "withdrawal", err)
	}

	increase, increaseInterval, err := args.ParseIncrease(cmd.String("withdrawal-increase"))
	if err != nil {
		return ParsedArgs{}, args.FlagError(cmd, "withdrawal-increase", err)
	}

	stopCriterion, err := args.ParseStopAt(cmd.String("stop-at"))
	if err != nil {
		return ParsedArgs{}, args.FlagError(cmd, "stop-at", err)
	}

	format, err := output.ParseFormat(cmd.String("format"))
	if err != nil {
		return ParsedArgs{}, args.FlagError(cmd, "format", err)
	}

	return ParsedArgs{
		StartingCapital:  startingCapital,
		Duration:         duration,
		Rates:            rates,
		RateInterval:     rateInterval,
		Withdrawal:       withdrawal,
		Increase:         increase,
		IncreaseInterval: increaseInterval,
		StopCriterion:    stopCriterion,
		Format:           format,
	}, nil
}

func Calculate(pa ParsedArgs) (simulation.CapitalProjectionResult, error) {
	return simulation.ProjectCapital(
		pa.StartingCapital,
		pa.Duration,
		withdrawTransaction(pa.Withdrawal, pa.Increase, pa.IncreaseInterval),
		args.InterestRateSchedule(pa.Rates, pa.RateInterval),
		pa.RateInterval,
		withdrawStopCriterion(pa.StopCriterion),
	)
}

type withdrawalSpec struct {
	relative  bool
	amount    float64 // absolute withdrawal per interval
	fraction  float64 // relative withdrawal per interval
	interval  int     // withdrawal interval in months
	reference int     // reference interval in months (relative withdrawals)
}

// parseWithdrawal parses the --withdrawal value:
//
//	abs:<amount>[:<interval>]
//	rel:<percent>%[:<withdrawal-interval>:<reference-interval>]
func parseWithdrawal(s string) (withdrawalSpec, error) {
	parts := strings.Split(s, ":")
	if len(parts) < 2 {
		return withdrawalSpec{}, fmt.Errorf("invalid withdrawal %q: expected abs:<amount> or rel:<percent>%%", s)
	}

	switch parts[0] {
	case "abs":
		if len(parts) > 3 {
			return withdrawalSpec{}, fmt.Errorf("invalid withdrawal %q: expected abs:<amount>[:<interval>]", s)
		}

		amount, err := args.ParseAmount(parts[1], false)
		if err != nil {
			return withdrawalSpec{}, err
		}

		interval := args.DefaultTransactionInterval
		if len(parts) == 3 {
			interval, err = args.ParseInterval(parts[2])
			if err != nil {
				return withdrawalSpec{}, err
			}
		}
		return withdrawalSpec{amount: amount, interval: interval}, nil

	case "rel":
		if len(parts) != 2 && len(parts) != 4 {
			return withdrawalSpec{}, fmt.Errorf(
				"invalid withdrawal %q: expected rel:<percent>%% or rel:<percent>%%:<withdrawal-interval>:<reference-interval>",
				s,
			)
		}

		fraction, err := args.ParsePercent(parts[1])
		if err != nil {
			return withdrawalSpec{}, err
		}
		if fraction <= 0 {
			return withdrawalSpec{}, fmt.Errorf("withdrawal percentage must be greater than zero: %q", parts[1])
		}

		spec := withdrawalSpec{
			relative:  true,
			fraction:  fraction,
			interval:  args.DefaultTransactionInterval,
			reference: args.DefaultInterestInterval,
		}
		if len(parts) == 4 {
			spec.interval, err = args.ParseInterval(parts[2])
			if err != nil {
				return withdrawalSpec{}, err
			}
			spec.reference, err = args.ParseInterval(parts[3])
			if err != nil {
				return withdrawalSpec{}, err
			}
		}
		return spec, nil

	default:
		return withdrawalSpec{}, fmt.Errorf("invalid withdrawal %q: expected abs: or rel:", s)
	}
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

func withdrawStopCriterion(stop args.StopCriterion) simulation.StopCriterion {
	switch v := stop.(type) {
	case args.StopNone:
		return simulation.NoStop()
	case args.StopAtCapital:
		return simulation.StopLessEquals(v.Capital)
	}

	return simulation.NoStop()
}
