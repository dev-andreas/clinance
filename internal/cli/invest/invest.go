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
		Usage:              "Calculate capital growth from regular investments and interest",
		CustomHelpTemplate: HelpText,
		ArgValidator:       args.RejectPositionalArgs,
		Flags: []ucli.Flag{
			&ucli.StringFlag{Name: "starting-capital", Usage: "Starting capital"},
			&ucli.StringFlag{Name: "duration", Usage: "Duration (<number>y or <number>m)"},
			&ucli.StringFlag{Name: "interest-rate", Usage: "Annual interest rate"},
			&ucli.StringFlag{Name: "investment", Usage: "Regular investment"},
			&ucli.StringFlag{Name: "investment-increase", Usage: "Investment increase", Value: "0%"},
			&ucli.StringFlag{Name: "stop-at", Usage: "Stop condition", Value: "none"},
			&ucli.StringFlag{Name: "format", Usage: "Output format", Value: "table"},
		},
		Action: run,
	}
}

type ParsedArgs struct {
	StartingCapital      float64
	Duration             int
	Rates                []float64
	RateInterval         int
	Contribution         float64
	ContributionInterval int
	Increase             float64
	IncreaseInterval     int
	StopCriterion        args.StopCriterion
	Format               output.Format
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

	contributionValue, err := args.RequireString(cmd, "investment")
	if err != nil {
		return ParsedArgs{}, err
	}
	contribution, contributionInterval, err := parseContribution(contributionValue)
	if err != nil {
		return ParsedArgs{}, args.FlagError(cmd, "investment", err)
	}

	increase, increaseInterval, err := args.ParseIncrease(cmd.String("investment-increase"))
	if err != nil {
		return ParsedArgs{}, args.FlagError(cmd, "investment-increase", err)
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
		startingCapital,
		duration,
		rates,
		rateInterval,
		contribution,
		contributionInterval,
		increase,
		increaseInterval,
		stopCriterion,
		format,
	}, nil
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

func Calculate(pa ParsedArgs) (simulation.CapitalProjectionResult, error) {
	return simulation.ProjectCapital(
		pa.StartingCapital,
		pa.Duration,
		investTransaction(pa.Contribution, pa.ContributionInterval, pa.Increase, pa.IncreaseInterval),
		args.InterestRateSchedule(pa.Rates, pa.RateInterval),
		pa.RateInterval,
		investStopCriterion(pa.StopCriterion),
	)
}

func investTransaction(amount float64, interval int, increase float64, increaseInterval int) simulation.Transaction {
	if increase == 0 {
		return simulation.FixedTransaction(amount, interval)
	}
	return simulation.FixedTransactionWithExponentialGrowth(amount, interval, increase, increaseInterval)
}

func investStopCriterion(stop args.StopCriterion) simulation.StopCriterion {

	switch v := stop.(type) {
	case args.StopNone:
		return simulation.NoStop()
	case args.StopAtCapital:
		return simulation.StopGreaterEquals(v.Capital)
	}

	return simulation.NoStop()
}
