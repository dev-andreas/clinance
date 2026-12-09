// Command compound calculates the compound effect of interest and recurring savings.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/dev-andreas/finance-planner/internal/calc"
	"github.com/dev-andreas/finance-planner/internal/cli"
	"github.com/dev-andreas/finance-planner/internal/output"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	cfg, err := cli.Parse(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}

	result, err := calc.Run(cfg.Params)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	w, err := output.New(cfg.Format, cfg.Precision)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	if err := w.Write(stdout, result); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	return 0
}
