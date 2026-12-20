package investtarget

import (
	"context"

	"github.com/dev-andreas/clinance/internal/business"
	"github.com/dev-andreas/clinance/internal/cli/args"
	"github.com/dev-andreas/clinance/internal/cli/output"
	ucli "github.com/urfave/cli/v3"
)

const defaultMaxIterations = "10000"

func Command() *ucli.Command {
	return &ucli.Command{
		Name:               "invest-target",
		Usage:              "Calculate the investment needed to reach a target capital",
		CustomHelpTemplate: HelpText,
		ArgValidator:       args.RejectPositionalArgs,
		Flags: []ucli.Flag{
			&ucli.StringFlag{Name: "starting-capital", Usage: "Starting capital"},
			&ucli.StringFlag{Name: "ending-capital", Usage: "Target ending capital"},
			&ucli.StringFlag{Name: "interest-rate", Usage: "Annual interest rate"},
			&ucli.StringFlag{Name: "duration", Usage: "Time period over which the target should be reached (<number>y or <number>m)"},
			&ucli.StringFlag{Name: "max-iterations", Usage: "Maximum calculation attempts before giving up", Value: defaultMaxIterations},
			&ucli.StringFlag{Name: "investment-interval", Usage: "Investment interval (<number>y or <number>m)", Value: "1m"},
			&ucli.StringFlag{Name: "investment-increase", Usage: "Investment increase", Value: "0%"},
			&ucli.StringFlag{Name: "format", Usage: "Output format", Value: "value"},
		},
		Action: run,
	}
}

type input struct {
	startingCapital float64
	endingCapital   float64
	duration        int
	maxIterations   int
	investment      business.InvestmentWithoutQuantity
	interestRate    business.InterestRate
	format          output.Format
}

func run(_ context.Context, cmd *ucli.Command) error {
	in, err := parseInput(cmd)
	if err != nil {
		return err
	}

	investment, result, err := business.FindInvestmentTarget(
		in.startingCapital,
		in.endingCapital,
		in.duration,
		in.investment,
		in.interestRate,
		in.maxIterations,
		1e-6,
	)
	if err != nil {
		return err
	}

	if in.format == output.FormatValue {
		return output.WriteValue(cmd.Writer, investment)
	}

	return output.Write(cmd.Writer, in.format, *result)
}

func parseInput(cmd *ucli.Command) (input, error) {
	startingCapital, err := args.RequireAmount(cmd, "starting-capital", false)
	if err != nil {
		return input{}, err
	}

	endingCapital, err := args.RequireAmount(cmd, "ending-capital", false)
	if err != nil {
		return input{}, err
	}

	rates, rateInterval, err := args.RequireRates(cmd, "interest-rate")
	if err != nil {
		return input{}, err
	}

	duration, err := args.RequireInterval(cmd, "duration")
	if err != nil {
		return input{}, err
	}

	maxIterations, err := args.ParsePositiveInt(cmd.String("max-iterations"))
	if err != nil {
		return input{}, args.FlagError(cmd, "max-iterations", err)
	}

	investmentInterval, err := args.ParseInterval(cmd.String("investment-interval"))
	if err != nil {
		return input{}, args.FlagError(cmd, "investment-interval", err)
	}

	increase, increaseInterval, err := args.ParseIncrease(cmd.String("investment-increase"))
	if err != nil {
		return input{}, args.FlagError(cmd, "investment-increase", err)
	}

	format, err := output.ParseFormat(cmd.String("format"))
	if err != nil {
		return input{}, args.FlagError(cmd, "format", err)
	}

	return input{
		startingCapital: startingCapital,
		endingCapital:   endingCapital,
		duration:        duration,
		maxIterations:   maxIterations,
		investment: business.InvestmentWithoutQuantity{
			Interval:         investmentInterval,
			Increase:         increase,
			IncreaseInterval: increaseInterval,
		},
		interestRate: business.InterestRate{
			Rates:    rates,
			Interval: rateInterval,
		},
		format: format,
	}, nil
}
