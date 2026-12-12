package commands

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/dev-andreas/clinance/internal/cli"
	"github.com/dev-andreas/clinance/internal/model"
	"github.com/dev-andreas/clinance/internal/output"
)

type Command struct {
	Name    string
	Summary string
	Run     func(args []string, stdout, stderr io.Writer) int
}

func All() []Command {
	return []Command{compoundCmd, requiredSavingsCmd, timeToTargetCmd, withdrawCmd, withdrawalDurationCmd, requiredWithdrawalCmd}
}

func Dispatch(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	name := args[0]
	if name == "help" || name == "-h" || name == "-help" || name == "--help" {
		printUsage(stdout)
		return 0
	}
	for _, c := range All() {
		if c.Name == name {
			return c.Run(args[1:], stdout, stderr)
		}
	}
	fmt.Fprintf(stderr, "error: unknown tool %q\n\n", name)
	printUsage(stderr)
	return 2
}

func printUsage(w io.Writer) {
	cmds := All()
	sort.Slice(cmds, func(i, j int) bool { return cmds[i].Name < cmds[j].Name })
	fmt.Fprintln(w, "Usage: clinance <tool> [arguments]")
	fmt.Fprintln(w, "\nTools:")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, c := range cmds {
		fmt.Fprintf(tw, "  %s\t%s\n", c.Name, c.Summary)
	}
	tw.Flush()
	fmt.Fprintln(w, "\nRun 'clinance <tool> -h' for the arguments of a tool.")
}

// usageError reports a bad command line (exit 2). -h is not an error (exit 0).
func usageError(err error, stderr io.Writer) int {
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	fmt.Fprintln(stderr, "error:", err)
	return 2
}

// runtimeError reports a failure while calculating (exit 1).
func runtimeError(err error, stderr io.Writer) int {
	fmt.Fprintln(stderr, "error:", strings.TrimSpace(err.Error()))
	return 1
}

func render(res model.Result, out cli.OutputConfig, stdout, stderr io.Writer) int {
	w, err := output.New(out.Format, out.Precision)
	if err != nil {
		return usageError(err, stderr)
	}
	if err := w.Write(stdout, res); err != nil {
		return runtimeError(err, stderr)
	}
	return 0
}
