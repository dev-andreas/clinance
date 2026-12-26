package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/dev-andreas/clinance/internal/cli/args"
	ucli "github.com/urfave/cli/v3"
)

const toolListText = `Usage:
  clinance <tool> [arguments]
  clinance help
  clinance help <tool> [subcommand]
  clinance <tool> -h

Available tools:
  project                   Project capital with transactions and interest.
  find-target               Find the transaction needed to reach a target capital.
  monte-carlo project       Simulate projections with varying interest rates.
  monte-carlo find-target   Simulate the transaction needed to reach a target.
`

func helpCommand() *ucli.Command {
	return &ucli.Command{
		Name:               "help",
		CustomHelpTemplate: toolListText,
		ArgValidator: func(_ context.Context, cmd *ucli.Command) error {
			if cmd.Args().Len() > 2 {
				return args.Usagef(cmd, "help accepts at most one tool and subcommand")
			}
			return nil
		},
		Action: func(ctx context.Context, cmd *ucli.Command) error {
			if cmd.Args().Len() == 0 {
				return ucli.ShowRootCommandHelp(cmd.Root())
			}

			name := strings.Join(cmd.Args().Slice(), " ")
			if !isTool(name) {
				return args.Usagef(cmd, "unknown tool %q", name)
			}
			for _, tool := range tools {
				if tool.name == name {
					_, err := fmt.Fprint(cmd.Writer, tool.help)
					return err
				}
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
