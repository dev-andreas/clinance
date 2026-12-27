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
	return &ucli.Command{
		Name: "find-target", CustomHelpTemplate: HelpText,
		ArgValidator: args.RejectPositionalArgs,
		Flags: []ucli.Flag{
			&ucli.StringFlag{Name: "starting-capital"},
			&ucli.StringFlag{Name: "ending-capital"},
			&ucli.StringFlag{Name: "duration"},
			&ucli.StringFlag{Name: "interest-rate"},
			&ucli.StringFlag{Name: "transaction", Value: defaultTransactionSchedule},
			&ucli.StringFlag{Name: "max-iterations", Value: defaultMaxIterations},
			&ucli.StringFlag{Name: "tolerance", Value: defaultTolerance},
		},
		Action: run,
	}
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
	rates, rateInterval, err := args.RequireRates(cmd, "interest-rate")
	if err != nil {
		return err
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

	transaction := business.ExponentialTransactionSchedule{
		Interval: schedule.Interval, Growth: schedule.Growth, GrowthInterval: schedule.GrowthInterval,
	}
	amount, history, err := business.FindTarget(startingCapital, endingCapital, duration, transaction,
		makeInterestRate(rates, rateInterval), maxIterations, tolerance)
	if err != nil {
		return err
	}
	return output.Write(cmd.Writer, viewmodel.ToFindTargetVM(amount, history))
}

func makeInterestRate(rates []float64, interval int) business.InterestRateGenerator {
	if len(rates) == 1 {
		return business.FixedInterestRate{Rate: rates[0], Interval: interval}
	}
	return business.InterestRateArray{Rates: rates, Interval: interval}
}
