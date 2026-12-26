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
	return &ucli.Command{
		Name: "project", CustomHelpTemplate: HelpText,
		ArgValidator: args.RejectPositionalArgs,
		Flags: []ucli.Flag{
			&ucli.StringFlag{Name: "starting-capital"},
			&ucli.StringFlag{Name: "duration"},
			&ucli.StringFlag{Name: "interest-rate"},
			&ucli.StringFlag{Name: "transaction"},
			&ucli.StringFlag{Name: "stop-at", Value: "none"},
		},
		Action: run,
	}
}

func run(_ context.Context, cmd *ucli.Command) error {
	startingCapital, err := args.RequireAmount(cmd, "starting-capital", false)
	if err != nil {
		return err
	}
	duration, err := args.RequireInterval(cmd, "duration")
	if err != nil {
		return err
	}
	rates, rateInterval, err := args.RequireRates(cmd, "interest-rate")
	if err != nil {
		return err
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

	history, err := business.ProjectCapital(startingCapital, duration, business.ExponentialTransaction{
		Transaction: transaction.Amount, Interval: transaction.Interval,
		Growth: transaction.Growth, GrowthInterval: transaction.GrowthInterval,
	}, makeInterestRate(rates, rateInterval), makeStopper(stop))
	if err != nil {
		return err
	}
	return output.Write(cmd.Writer, viewmodel.ToProjectCapitalVM(history))
}

func makeInterestRate(rates []float64, interval int) business.InterestRateGenerator {
	if len(rates) == 1 {
		return business.FixedInterestRate{Rate: rates[0], Interval: interval}
	}
	return business.InterestRateArray{Rates: rates, Interval: interval}
}

func makeStopper(stop args.StopCriterion) business.Stopper {
	switch value := stop.(type) {
	case args.StopAtCapital:
		return business.StopGreaterEquals{EndingCapital: value.Capital}
	default:
		return business.NoStop{}
	}
}
