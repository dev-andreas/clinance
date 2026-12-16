package withdrawtarget

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dev-andreas/clinance/internal/cli/args"
	"github.com/dev-andreas/clinance/internal/cli/output"
	ucli "github.com/urfave/cli/v3"
)

func Command() *ucli.Command {
	return &ucli.Command{
		Name:               "withdraw-target",
		Usage:              "Calculate the withdrawal needed to reach a target capital",
		CustomHelpTemplate: HelpText,
		ArgValidator:       args.RejectPositionalArgs,
		Flags: []ucli.Flag{
			&ucli.StringFlag{Name: "starting-capital", Usage: "Starting capital"},
			&ucli.StringFlag{Name: "ending-capital", Usage: "Target ending capital"},
			&ucli.StringFlag{Name: "interest-rate", Usage: "Annual interest rate"},
			&ucli.StringFlag{Name: "withdrawal-mode", Usage: "Withdrawal mode"},
			&ucli.StringFlag{Name: "withdrawal-increase", Usage: "Withdrawal increase", Value: "0%"},
			&ucli.StringFlag{Name: "format", Usage: "Output format", Value: "table"},
		},
		Action: run,
	}
}

type withdrawalMode struct {
	relative  bool
	interval  int // withdrawal interval in months
	reference int // reference interval in months (relative withdrawals)
}

type input struct {
	startingCapital  float64
	endingCapital    float64
	rates            []float64
	rateInterval     int
	withdrawalMode   withdrawalMode
	increase         float64
	increaseInterval int
	format           output.Format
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

	endingCapital, err := args.RequireAmount(cmd, "ending-capital", true)
	if err != nil {
		return input{}, err
	}

	rates, rateInterval, err := args.RequireRates(cmd, "interest-rate")
	if err != nil {
		return input{}, err
	}

	modeValue, err := args.RequireString(cmd, "withdrawal-mode")
	if err != nil {
		return input{}, err
	}
	mode, err := parseWithdrawalMode(modeValue)
	if err != nil {
		return input{}, args.FlagError(cmd, "withdrawal-mode", err)
	}

	increase, increaseInterval, err := args.ParseIncrease(cmd.String("withdrawal-increase"))
	if err != nil {
		return input{}, args.FlagError(cmd, "withdrawal-increase", err)
	}

	format, err := output.ParseFormat(cmd.String("format"))
	if err != nil {
		return input{}, args.FlagError(cmd, "format", err)
	}

	return input{
		startingCapital:  startingCapital,
		endingCapital:    endingCapital,
		rates:            rates,
		rateInterval:     rateInterval,
		withdrawalMode:   mode,
		increase:         increase,
		increaseInterval: increaseInterval,
		format:           format,
	}, nil
}

// parseWithdrawalMode parses the --withdrawal-mode value:
//
//	abs[:<interval>]
//	rel[:<withdrawal-interval>:<reference-interval>]
func parseWithdrawalMode(s string) (withdrawalMode, error) {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, ":")

	switch parts[0] {
	case "abs":
		if len(parts) > 2 {
			return withdrawalMode{}, fmt.Errorf("invalid withdrawal mode %q: expected abs or abs:<interval>", s)
		}

		interval := args.DefaultTransactionInterval
		if len(parts) == 2 {
			parsed, err := args.ParseInterval(parts[1])
			if err != nil {
				return withdrawalMode{}, err
			}
			interval = parsed
		}
		return withdrawalMode{interval: interval}, nil

	case "rel":
		if len(parts) != 1 && len(parts) != 3 {
			return withdrawalMode{}, fmt.Errorf(
				"invalid withdrawal mode %q: expected rel or rel:<withdrawal-interval>:<reference-interval>",
				s,
			)
		}

		mode := withdrawalMode{
			relative:  true,
			interval:  args.DefaultTransactionInterval,
			reference: args.DefaultInterestInterval,
		}
		if len(parts) == 3 {
			var err error
			mode.interval, err = args.ParseInterval(parts[1])
			if err != nil {
				return withdrawalMode{}, err
			}
			mode.reference, err = args.ParseInterval(parts[2])
			if err != nil {
				return withdrawalMode{}, err
			}
		}
		return mode, nil

	default:
		return withdrawalMode{}, fmt.Errorf("invalid withdrawal mode %q: expected abs or rel", s)
	}
}

func calculate(_ input) error {
	return errors.New("withdraw-target: calculation not implemented")
}
