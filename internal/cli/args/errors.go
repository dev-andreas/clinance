package args

import (
	"context"
	"fmt"

	ucli "github.com/urfave/cli/v3"
)

// UsageError marks an error caused by invalid command-line input.
type UsageError struct {
	Msg string
	Cmd *ucli.Command
}

func (e *UsageError) Error() string { return e.Msg }

func Usagef(cmd *ucli.Command, format string, a ...any) error {
	return &UsageError{Msg: fmt.Sprintf(format, a...), Cmd: cmd}
}

func FlagError(cmd *ucli.Command, name string, err error) error {
	return Usagef(cmd, "--%s: %v", name, err)
}

func RejectPositionalArgs(_ context.Context, cmd *ucli.Command) error {
	if cmd.Args().Present() {
		return Usagef(cmd, "unexpected argument %q", cmd.Args().First())
	}
	return nil
}
