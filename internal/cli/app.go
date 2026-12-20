// Package cli implements the clinance command-line interface.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/dev-andreas/clinance/internal/cli/args"
	"github.com/dev-andreas/clinance/internal/cli/tool/invest"
	"github.com/dev-andreas/clinance/internal/cli/tool/investtarget"
	"github.com/dev-andreas/clinance/internal/cli/tool/withdraw"
	"github.com/dev-andreas/clinance/internal/cli/tool/withdrawtarget"
	ucli "github.com/urfave/cli/v3"
)

type tool struct {
	name    string
	help    string
	command func() *ucli.Command
}

var tools = []tool{
	{name: "invest", help: invest.HelpText, command: invest.Command},
	{name: "withdraw", help: withdraw.HelpText, command: withdraw.Command},
	{name: "invest-target", help: investtarget.HelpText, command: investtarget.Command},
	{name: "withdraw-target", help: withdrawtarget.HelpText, command: withdrawtarget.Command},
}

// Run builds and executes the CLI and returns the process exit code.
// cliArgs contains the arguments after the program name.
func Run(cliArgs []string, stdout, stderr io.Writer) int {
	cmd := New(stdout, stderr)

	// urfave/cli expects the program name as the first element.
	err := cmd.Run(context.Background(), append([]string{"clinance"}, cliArgs...))
	if err == nil {
		return 0
	}

	var usageErr *args.UsageError
	if errors.As(err, &usageErr) {
		fmt.Fprintf(stderr, "error: %s\n\n", usageErr.Msg)
		writeHelp(stderr, usageErr.Cmd)
	}

	fmt.Fprintf(stderr, "internal error: %s\n", err)
	return 1
}

// New builds the command tree.
func New(stdout, stderr io.Writer) *ucli.Command {
	commands := make([]*ucli.Command, 0, len(tools)+1)
	for _, t := range tools {
		commands = append(commands, t.command())
	}
	commands = append(commands, helpCommand())

	return &ucli.Command{
		Name:                          "clinance",
		Usage:                         "Command-line toolbox for savings and withdrawal calculations",
		Writer:                        stdout,
		ErrWriter:                     stderr,
		HideVersion:                   true,
		CustomRootCommandHelpTemplate: toolListText,
		// Errors are mapped to exit codes by Run; do not let urfave call os.Exit.
		ExitErrHandler: func(context.Context, *ucli.Command, error) {},
		OnUsageError: func(_ context.Context, cmd *ucli.Command, err error, _ bool) error {
			return &args.UsageError{Msg: err.Error(), Cmd: cmd}
		},
		ArgValidator: args.RejectPositionalArgs,
		Action: func(_ context.Context, cmd *ucli.Command) error {
			return ucli.ShowRootCommandHelp(cmd)
		},
		Commands: commands,
	}
}

func writeHelp(w io.Writer, cmd *ucli.Command) {
	if cmd == nil {
		fmt.Fprint(w, toolListText)
		return
	}

	for _, t := range tools {
		if t.name == cmd.Name {
			fmt.Fprint(w, t.help)
			return
		}
	}
	fmt.Fprint(w, toolListText)
}
