package cli

import (
	"context"

	ucli "github.com/urfave/cli/v3"
)

const toolListText = `Usage:
  clinance <tool> [arguments]
  clinance help
  clinance help <tool>
  clinance <tool> -h

Available tools:
  invest    Calculate capital growth from regular contributions and interest.
  withdraw  Calculate capital depletion from regular withdrawals and interest.

Notes:
  - clinance (no arguments), clinance help, -h, --help and list all print the tool list.
  - help accepts at most one tool name.
  - All arguments are flags (--name value). Positional arguments are rejected.
  - Missing or invalid arguments print an error plus the tool's help and exit with code 2;
    calculation errors exit with code 1.
  - Interval notation: a number followed by m (months) or y (years), e.g. 1m, 6m, 1y.
`

const investHelpText = `Tool: invest

Calculate capital growth from regular contributions and interest.

Projects capital development over time based on a starting amount, an
interest rate, and recurring contributions.

Usage:
  clinance invest --starting-capital <starting-capital> --duration <duration>
                  --interest-rate <interest-rate> --contribution <regular-contribution>
                  [--contribution-increase <contribution-increase>]
                  [--stop-at <stop-condition>] [--format <output-format>]

Required arguments:
  --starting-capital <starting-capital>
      Capital at the beginning of the calculation, e.g. 10000 or 2500.50.

  --duration <duration>
      Total length of the calculation period: <number>y or <number>m,
      e.g. 10y, 120m, 6m.

  --interest-rate <interest-rate>
      Annual interest rate. Accepted formats:
        <number>%                     single rate, e.g. 5%
        <number>%:<interval>          rate plus crediting interval, e.g. 5%:1m
        <rate>,<rate>,...             multiple rates, applied in order
        <rate>,<rate>,...:<interval>  multiple rates plus interval,
                                      e.g. 2%,2.5%,3%:1y

  --contribution <regular-contribution>
      Amount contributed at regular intervals:
        <amount>             fixed amount every month, e.g. 100
        <amount>:<interval>  fixed amount at a custom interval, e.g. 500:1y

Optional arguments:
  --contribution-increase <contribution-increase>
      Percentage increase of the contribution (default: 0%):
        <number>%             increase once per year, e.g. 2%
        <number>%:<interval>  increase at a custom interval, e.g. 1%:6m

  --stop-at <stop-condition>
      Optional early stop (default: none):
        none                 run for the full duration
        capital:<amount>     stop when capital >= amount, e.g. capital:1000000

  --format <output-format>
      Output format (default: table): table, csv or yaml.

Example:
  clinance invest --starting-capital 1000 --duration 10y --interest-rate 5% --contribution 100
`

const withdrawHelpText = `Tool: withdraw

Calculate capital depletion from regular withdrawals and interest.

Projects capital development over time based on a starting amount, an
interest rate, and recurring withdrawals.

Usage:
  clinance withdraw --starting-capital <starting-capital> --duration <duration>
                    --interest-rate <interest-rate> --withdrawal <regular-withdrawal>
                    [--withdrawal-increase <withdrawal-increase>]
                    [--stop-at <stop-condition>] [--format <output-format>]

Required arguments:
  --starting-capital <starting-capital>
      Capital at the beginning of the calculation, e.g. 10000 or 2500.50.

  --duration <duration>
      Total length of the calculation period: <number>y or <number>m,
      e.g. 10y, 120m, 6m.

  --interest-rate <interest-rate>
      Annual interest rate. Accepted formats:
        <number>%                     single rate, e.g. 5%
        <number>%:<interval>          rate plus crediting interval, e.g. 5%:1m
        <rate>,<rate>,...             multiple rates, applied in order
        <rate>,<rate>,...:<interval>  multiple rates plus interval,
                                      e.g. 2%,2.5%,3%:1y

  --withdrawal <regular-withdrawal>
      Amount withdrawn at regular intervals:
        abs:<amount>[:<interval>]
            fixed amount, e.g. abs:1000 or abs:12000:1y
        rel:<percent>%
            percentage of capital, withdrawn monthly based on capital at the
            start of each year, e.g. rel:4%
        rel:<percent>%:<withdrawal-interval>:<reference-interval>
            percentage with custom timing, e.g. rel:4%:1m:1y

Optional arguments:
  --withdrawal-increase <withdrawal-increase>
      Percentage increase of the withdrawal (default: 0%):
        <number>%             increase once per year, e.g. 2%
        <number>%:<interval>  increase at a custom interval, e.g. 1%:6m

  --stop-at <stop-condition>
      Optional early stop (default: none):
        none                 run for the full duration
        capital:<amount>     stop when capital <= amount, e.g. capital:0

  --format <output-format>
      Output format (default: table): table, csv or yaml.

Example:
  clinance withdraw --starting-capital 100000 --duration 30y --interest-rate 3% --withdrawal abs:1000:1m
`

func helpCommand() *ucli.Command {
	return &ucli.Command{
		Name:               "help",
		Usage:              "Print the tool list or help for one tool",
		ArgsUsage:          "[tool]",
		CustomHelpTemplate: toolListText,
		ArgValidator: func(_ context.Context, cmd *ucli.Command) error {
			if cmd.Args().Len() > 1 {
				return usagef(cmd, "help accepts at most one tool name")
			}
			return nil
		},
		Action: func(ctx context.Context, cmd *ucli.Command) error {
			if cmd.Args().Len() == 0 {
				return ucli.ShowRootCommandHelp(cmd.Root())
			}

			name := cmd.Args().First()
			if name != "invest" && name != "withdraw" {
				return usagef(cmd, "unknown tool %q", name)
			}
			return ucli.ShowCommandHelp(ctx, cmd.Root(), name)
		},
	}
}

func listCommand() *ucli.Command {
	return &ucli.Command{
		Name:               "list",
		Usage:              "Print the tool list",
		CustomHelpTemplate: toolListText,
		ArgValidator:       rejectPositionalArgs,
		Action: func(_ context.Context, cmd *ucli.Command) error {
			return ucli.ShowRootCommandHelp(cmd.Root())
		},
	}
}
