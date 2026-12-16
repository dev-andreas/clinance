package cli

import (
	"context"

	"github.com/dev-andreas/clinance/internal/cli/args"
	ucli "github.com/urfave/cli/v3"
)

const toolListText = `Usage:
  clinance <tool> [arguments]
  clinance help
  clinance help <tool>
  clinance <tool> -h

Available tools:
  invest           Calculate capital growth from regular contributions and interest.
  withdraw         Calculate capital depletion from regular withdrawals and interest.
  invest-target    Calculate the contribution needed to reach a target capital.
  withdraw-target  Calculate the withdrawal needed to reach a target capital.

Notes:
  - clinance (no arguments), clinance help, -h and --help all print the tool list.
  - help accepts at most one tool name.
  - All arguments are flags (--name value). Positional arguments are rejected.
`

func helpCommand() *ucli.Command {
	return &ucli.Command{
		Name:               "help",
		Usage:              "Print the tool list or help for one tool",
		ArgsUsage:          "[tool]",
		CustomHelpTemplate: toolListText,
		ArgValidator: func(_ context.Context, cmd *ucli.Command) error {
			if cmd.Args().Len() > 1 {
				return args.Usagef(cmd, "help accepts at most one tool name")
			}
			return nil
		},
		Action: func(ctx context.Context, cmd *ucli.Command) error {
			if cmd.Args().Len() == 0 {
				return ucli.ShowRootCommandHelp(cmd.Root())
			}

			name := cmd.Args().First()
			if !isTool(name) {
				return args.Usagef(cmd, "unknown tool %q", name)
			}
			return ucli.ShowCommandHelp(ctx, cmd.Root(), name)
		},
	}
}

func isTool(name string) bool {
	for _, t := range tools {
		if t.name == name {
			return true
		}
	}
	return false
}
