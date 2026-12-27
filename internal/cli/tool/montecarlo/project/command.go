package project

import (
	"context"

	"github.com/dev-andreas/clinance/internal/business"
	"github.com/dev-andreas/clinance/internal/cli/args"
	"github.com/dev-andreas/clinance/internal/cli/output"
	"github.com/dev-andreas/clinance/internal/viewmodel"
	ucli "github.com/urfave/cli/v3"
)

func Command() *ucli.Command {
	flags := []ucli.Flag{
		&ucli.StringFlag{Name: "starting-capital"},
		&ucli.StringFlag{Name: "duration"},
		&ucli.StringFlag{Name: "interest-rate"},
		&ucli.StringFlag{Name: "transaction"},
		&ucli.StringFlag{Name: "stop-at", Value: "none"},
		&ucli.BoolFlag{Name: "verbose"},
	}
	flags = append(flags, args.MonteCarloFlags()...)
	return &ucli.Command{Name: "monte-carlo/project", CustomHelpTemplate: HelpText,
		ArgValidator: args.RejectPositionalArgs, Flags: flags, Action: run}
}

func run(_ context.Context, cmd *ucli.Command) error {
	startingCapital, err := args.RequireAmount(cmd, "starting-capital", true)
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
	transactionText, err := args.RequireString(cmd, "transaction")
	if err != nil {
		return err
	}
	transaction, err := args.ParseTransaction(transactionText)
	if err != nil {
		return args.FlagError(cmd, "transaction", err)
	}
	stop, err := args.ParseStopAt(cmd.String("stop-at"))
	if err != nil {
		return args.FlagError(cmd, "stop-at", err)
	}
	config, err := args.ParseMonteCarloConfig(cmd)
	if err != nil {
		return err
	}
	percentiles, err := args.ParseMonteCarloPercentiles(cmd)
	if err != nil {
		return err
	}

	results, err := business.ProjectMonteCarlo(startingCapital, duration, business.ExponentialTransaction{
		Transaction: transaction.Amount, Interval: transaction.Interval,
		Growth: transaction.Growth, GrowthInterval: transaction.GrowthInterval,
	}, business.NormalDistInterestRate{Mean: rate.Mean, Stddev: rate.Stddev, InterestRateInterval: rate.Interval}, makeStopper(stop), config)
	if err != nil {
		return err
	}
	vm, err := viewmodel.ToProjectCapitalMonteCarloVM(results, cmd.Bool("verbose"), percentiles)
	if err != nil {
		return err
	}
	return output.Write(cmd.Writer, vm)
}

func makeStopper(stop args.StopCriterion) business.Stopper {
	switch value := stop.(type) {
	case args.StopAtCapital:
		return business.StopGreaterEquals{EndingCapital: value.Capital}
	default:
		return business.NoStop{}
	}
}
