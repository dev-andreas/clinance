// Package cli implements the clinance command-line interface.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	ucli "github.com/urfave/cli/v3"
)

// usageError marks an error caused by invalid command-line input.
// Run prints the message and the relevant help, then exits with code 2.
type usageError struct {
	msg string
	cmd *ucli.Command
}

func (e *usageError) Error() string { return e.msg }

func usagef(cmd *ucli.Command, format string, args ...any) error {
	return &usageError{msg: fmt.Sprintf(format, args...), cmd: cmd}
}

func flagError(cmd *ucli.Command, name string, err error) error {
	return usagef(cmd, "--%s: %v", name, err)
}

// Run builds and executes the CLI and returns the process exit code.
// args contains the arguments after the program name.
func Run(args []string, stdout, stderr io.Writer) int {
	cmd := New(stdout, stderr)

	// urfave/cli expects the program name as the first element.
	err := cmd.Run(context.Background(), append([]string{"clinance"}, args...))
	if err == nil {
		return 0
	}

	var usageErr *usageError
	if errors.As(err, &usageErr) {
		fmt.Fprintf(stderr, "error: %s\n\n", usageErr.msg)
		writeHelp(stderr, usageErr.cmd)
		return 2
	}

	fmt.Fprintf(stderr, "error: %s\n", err)
	return 1
}

// New builds the command tree.
func New(stdout, stderr io.Writer) *ucli.Command {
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
			return &usageError{msg: err.Error(), cmd: cmd}
		},
		ArgValidator: rejectPositionalArgs,
		Action: func(_ context.Context, cmd *ucli.Command) error {
			return ucli.ShowRootCommandHelp(cmd)
		},
		Commands: []*ucli.Command{
			investCommand(),
			withdrawCommand(),
			helpCommand(),
			listCommand(),
		},
	}
}

func writeHelp(w io.Writer, cmd *ucli.Command) {
	if cmd == nil {
		fmt.Fprint(w, toolListText)
		return
	}

	switch cmd.Name {
	case "invest":
		fmt.Fprint(w, investHelpText)
	case "withdraw":
		fmt.Fprint(w, withdrawHelpText)
	default:
		fmt.Fprint(w, toolListText)
	}
}

func rejectPositionalArgs(_ context.Context, cmd *ucli.Command) error {
	if cmd.Args().Present() {
		return usagef(cmd, "unexpected argument %q", cmd.Args().First())
	}
	return nil
}

func requireString(cmd *ucli.Command, name string) (string, error) {
	value := cmd.String(name)
	if value == "" {
		return "", usagef(cmd, "missing required flag --%s", name)
	}
	return value, nil
}

func requireAmount(cmd *ucli.Command, name string, allowZero bool) (float64, error) {
	value, err := requireString(cmd, name)
	if err != nil {
		return 0, err
	}

	amount, err := parseAmount(value, allowZero)
	if err != nil {
		return 0, flagError(cmd, name, err)
	}
	return amount, nil
}

func requireInterval(cmd *ucli.Command, name string) (int, error) {
	value, err := requireString(cmd, name)
	if err != nil {
		return 0, err
	}

	interval, err := parseInterval(value)
	if err != nil {
		return 0, flagError(cmd, name, err)
	}
	return interval, nil
}

func requireRates(cmd *ucli.Command, name string) ([]float64, int, error) {
	value, err := requireString(cmd, name)
	if err != nil {
		return nil, 0, err
	}

	rates, interval, err := parseRates(value)
	if err != nil {
		return nil, 0, flagError(cmd, name, err)
	}
	return rates, interval, nil
}
