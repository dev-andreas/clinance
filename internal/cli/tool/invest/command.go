package invest

import (
	"context"
	"strings"

	"github.com/dev-andreas/clinance/internal/business"
	"github.com/dev-andreas/clinance/internal/cli/args"
	"github.com/dev-andreas/clinance/internal/cli/output"
	"github.com/dev-andreas/clinance/internal/projection"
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

type input struct {
	startingCapital float64
	duration        int
	investment      business.Investment
	interestRate    business.InterestRate
	stopCriterion   args.StopCriterion
	format          output.Format
}

func run(_ context.Context, cmd *ucli.Command) error {
	in, err := parseInput(cmd)
	if err != nil {
		return err
	}

	result, err := business.ProjectInvestment(
		in.startingCapital,
		in.duration,
		in.investment,
		in.interestRate,
		stopCriterion(in.stopCriterion),
	)
	if err != nil {
		return err
	}

	return output.Write(cmd.Writer, in.format, result)
}

func parseInput(cmd *ucli.Command) (input, error) {
	startingCapital, err := args.RequireAmount(cmd, "starting-capital", false)
	if err != nil {
		return input{}, err
	}

	duration, err := args.RequireInterval(cmd, "duration")
	if err != nil {
		return input{}, err
	}

	rates, rateInterval, err := args.RequireRates(cmd, "interest-rate")
	if err != nil {
		return input{}, err
	}

	investmentValue, err := args.RequireString(cmd, "investment")
	if err != nil {
		return input{}, err
	}
	investment, investmentInterval, err := parseContribution(investmentValue)
	if err != nil {
		return input{}, args.FlagError(cmd, "investment", err)
	}

	increase, increaseInterval, err := args.ParseIncrease(cmd.String("investment-increase"))
	if err != nil {
		return input{}, args.FlagError(cmd, "investment-increase", err)
	}

	stopCriterion, err := args.ParseStopAt(cmd.String("stop-at"))
	if err != nil {
		return input{}, args.FlagError(cmd, "stop-at", err)
	}

	format, err := output.ParseFormat(cmd.String("format"))
	if err != nil {
		return input{}, args.FlagError(cmd, "format", err)
	}

	return input{
		startingCapital: startingCapital,
		duration:        duration,
		investment: business.Investment{
			InvestmentWithoutQuantity: business.InvestmentWithoutQuantity{
				Interval:         investmentInterval,
				Increase:         increase,
				IncreaseInterval: increaseInterval,
			},
			Quantity: investment,
		},
		interestRate: business.InterestRate{
			Rates:    rates,
			Interval: rateInterval,
		},
		stopCriterion: stopCriterion,
		format:        format,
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

func stopCriterion(stop args.StopCriterion) projection.StopCriterion {
	switch v := stop.(type) {
	case args.StopNone:
		return projection.NoStop()
	case args.StopAtCapital:
		return projection.StopGreaterEquals(v.Capital)
	}

	return projection.NoStop()
}
