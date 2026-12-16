package investtarget

import (
	"context"
	"errors"

	"github.com/dev-andreas/clinance/internal/cli/args"
	"github.com/dev-andreas/clinance/internal/cli/output"
	ucli "github.com/urfave/cli/v3"
)

func Command() *ucli.Command {
	return &ucli.Command{
		Name:               "invest-target",
		Usage:              "Calculate the contribution needed to reach a target capital",
		CustomHelpTemplate: HelpText,
		ArgValidator:       args.RejectPositionalArgs,
		Flags: []ucli.Flag{
			&ucli.StringFlag{Name: "starting-capital", Usage: "Starting capital"},
			&ucli.StringFlag{Name: "ending-capital", Usage: "Target ending capital"},
			&ucli.StringFlag{Name: "interest-rate", Usage: "Annual interest rate"},
			&ucli.StringFlag{Name: "contribution-interval", Usage: "Contribution interval (<number>y or <number>m)", Value: "1m"},
			&ucli.StringFlag{Name: "contribution-increase", Usage: "Contribution increase", Value: "0%"},
			&ucli.StringFlag{Name: "format", Usage: "Output format", Value: "table"},
		},
		Action: run,
	}
}

type input struct {
	startingCapital      float64
	endingCapital        float64
	rates                []float64
	rateInterval         int
	contributionInterval int
	increase             float64
	increaseInterval     int
	format               output.Format
}

func run(_ context.Context, cmd *ucli.Command) error {
	in, err := parseInput(cmd)
	if err != nil {
		return err
	}
	return calculate(in)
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

	contributionInterval, err := args.ParseInterval(cmd.String("contribution-interval"))
	if err != nil {
		return input{}, args.FlagError(cmd, "contribution-interval", err)
	}

	increase, increaseInterval, err := args.ParseIncrease(cmd.String("contribution-increase"))
	if err != nil {
		return input{}, args.FlagError(cmd, "contribution-increase", err)
	}

	format, err := output.ParseFormat(cmd.String("format"))
	if err != nil {
		return input{}, args.FlagError(cmd, "format", err)
	}

	return input{
		startingCapital:      startingCapital,
		endingCapital:        endingCapital,
		rates:                rates,
		rateInterval:         rateInterval,
		contributionInterval: contributionInterval,
		increase:             increase,
		increaseInterval:     increaseInterval,
		format:               format,
	}, nil
}

func calculate(_ input) error {
	return errors.New("invest-target: calculation not implemented")
}
