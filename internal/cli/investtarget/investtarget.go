package investtarget

import (
	"context"

	"github.com/dev-andreas/clinance/internal/cli/args"
	"github.com/dev-andreas/clinance/internal/cli/invest"
	"github.com/dev-andreas/clinance/internal/cli/output"
	"github.com/dev-andreas/clinance/internal/numeric"
	"github.com/dev-andreas/clinance/internal/simulation"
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
			&ucli.StringFlag{Name: "format", Usage: "Output format", Value: "investment"},
		},
		Action: run,
	}
}

type ParsedArgs struct {
	StartingCapital      float64
	EndingCapital        float64
	Duration             int
	MaxIterations        int
	Rates                []float64
	RateInterval         int
	ContributionInterval int
	Increase             float64
	IncreaseInterval     int
	Format               output.Format
}

func run(_ context.Context, cmd *ucli.Command) error {
	in, err := parseInput(cmd)
	if err != nil {
		return err
	}

	investment, result, err := Calculate(in)
	if err != nil {
		return err
	}

	if in.Format == output.FormatInvestment {
		return output.WriteInvestment(cmd.Writer, investment)
	}

	return output.Write(cmd.Writer, in.Format, *result)
}

func parseInput(cmd *ucli.Command) (ParsedArgs, error) {
	startingCapital, err := args.RequireAmount(cmd, "starting-capital", false)
	if err != nil {
		return ParsedArgs{}, err
	}

	endingCapital, err := args.RequireAmount(cmd, "ending-capital", false)
	if err != nil {
		return ParsedArgs{}, err
	}

	rates, rateInterval, err := args.RequireRates(cmd, "interest-rate")
	if err != nil {
		return ParsedArgs{}, err
	}

	duration, err := args.RequireInterval(cmd, "duration")
	if err != nil {
		return ParsedArgs{}, err
	}

	maxIterations, err := args.ParsePositiveInt(cmd.String("max-iterations"))
	if err != nil {
		return ParsedArgs{}, args.FlagError(cmd, "max-iterations", err)
	}

	contributionInterval, err := args.ParseInterval(cmd.String("investment-interval"))
	if err != nil {
		return ParsedArgs{}, args.FlagError(cmd, "investment-interval", err)
	}

	increase, increaseInterval, err := args.ParseIncrease(cmd.String("investment-increase"))
	if err != nil {
		return ParsedArgs{}, args.FlagError(cmd, "investment-increase", err)
	}

	format, err := output.ParseFormat(cmd.String("format"))
	if err != nil {
		return ParsedArgs{}, args.FlagError(cmd, "format", err)
	}

	return ParsedArgs{
		StartingCapital:      startingCapital,
		EndingCapital:        endingCapital,
		Duration:             duration,
		MaxIterations:        maxIterations,
		Rates:                rates,
		RateInterval:         rateInterval,
		ContributionInterval: contributionInterval,
		Increase:             increase,
		IncreaseInterval:     increaseInterval,
		Format:               format,
	}, nil
}

func Calculate(pa ParsedArgs) (float64, *simulation.CapitalProjectionResult, error) {
	investFunc := func(x float64) (float64, *simulation.CapitalProjectionResult, error) {
		ipa := invest.ParsedArgs{
			StartingCapital:      pa.StartingCapital,
			Duration:             pa.Duration,
			Rates:                pa.Rates,
			RateInterval:         pa.RateInterval,
			Contribution:         x,
			ContributionInterval: pa.ContributionInterval,
			Increase:             pa.Increase,
			IncreaseInterval:     pa.IncreaseInterval,
			StopCriterion:        args.StopNone{},
			Format:               pa.Format,
		}
		res, err := invest.Calculate(ipa)
		if err != nil {
			return 0, nil, err
		}
		lastCapital := res.Months[len(res.Months)-1].Capital
		return lastCapital - pa.EndingCapital, &res, nil
	}

	diff, res, err := investFunc(0)
	if err != nil {
		return 0, nil, err
	}
	if diff >= 0 {
		return 0, res, nil
	}

	return numeric.Bisect(investFunc, 0, pa.EndingCapital-pa.StartingCapital, 1e-6, pa.MaxIterations)
}
