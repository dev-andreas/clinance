package findtarget

import (
	"context"

	"github.com/dev-andreas/clinance/internal/business"
	"github.com/dev-andreas/clinance/internal/cli/args"
	"github.com/dev-andreas/clinance/internal/cli/output"
	"github.com/dev-andreas/clinance/internal/viewmodel"
	ucli "github.com/urfave/cli/v3"
)

const defaultMaxIterations = "10000"
const defaultTransactionSchedule = "1m/0%"
const defaultTolerance = "0.01"

func Command() *ucli.Command {
	flags := []ucli.Flag{
		&ucli.StringFlag{Name: "starting-capital"},
		&ucli.StringFlag{Name: "ending-capital"},
		&ucli.StringFlag{Name: "duration"},
		&ucli.StringFlag{Name: "interest-rate"},
		&ucli.StringFlag{Name: "transaction", Value: defaultTransactionSchedule},
		&ucli.StringFlag{Name: "max-iterations", Value: defaultMaxIterations},
		&ucli.StringFlag{Name: "tolerance", Value: defaultTolerance},
		&ucli.BoolFlag{Name: "verbose"},
	}
	flags = append(flags, args.MonteCarloFlags()...)
	return &ucli.Command{Name: "monte-carlo/find-target", CustomHelpTemplate: HelpText,
		ArgValidator: args.RejectPositionalArgs, Flags: flags, Action: run}
}

func run(_ context.Context, cmd *ucli.Command) error {
	startingCapital, err := args.RequireAmount(cmd, "starting-capital", true)
	if err != nil {
		return err
	}
	endingCapital, err := args.RequireAmount(cmd, "ending-capital", true)
	if err != nil {
		return err
	}
	duration, err := args.RequireInterval(cmd, "duration")
	if err != nil {
		return err
	}
	rateText, err := args.RequireString(cmd, "interest-rate")
	if err != nil {
		return err
	}
	rate, err := args.ParseNormalInterestRate(rateText)
	if err != nil {
		return args.FlagError(cmd, "interest-rate", err)
	}
	maxIterations, err := args.ParsePositiveInt(cmd.String("max-iterations"))
	if err != nil {
		return args.FlagError(cmd, "max-iterations", err)
	}
	tolerance, err := args.ParsePositiveFloat(cmd.String("tolerance"))
	if err != nil {
		return args.FlagError(cmd, "tolerance", err)
	}
	schedule, err := args.ParseTransactionSchedule(cmd.String("transaction"))
	if err != nil {
		return args.FlagError(cmd, "transaction", err)
	}
	config, err := args.ParseMonteCarloConfig(cmd)
	if err != nil {
		return err
	}
	percentiles, err := args.ParseMonteCarloPercentiles(cmd)
	if err != nil {
		return err
	}

	transaction := business.ExponentialTransactionSchedule{
		Interval: schedule.Interval, Growth: schedule.Growth, GrowthInterval: schedule.GrowthInterval,
	}
	amounts, err := business.FindTargetMonteCarlo(startingCapital, endingCapital, duration, transaction,
		business.NormalDistInterestRate{Mean: rate.Mean, Stddev: rate.Stddev, InterestRateInterval: rate.Interval},
		maxIterations, tolerance, config)
	if err != nil {
		return err
	}
	vm, err := viewmodel.ToFindTargetMonteCarloVM(amounts, cmd.Bool("verbose"), percentiles)
	if err != nil {
		return err
	}
	return output.Write(cmd.Writer, vm)
}
