// Package cli turns command line arguments into a validated model.Params.
package cli

import (
	"flag"
	"fmt"
	"io"

	"github.com/dev-andreas/finance-planner/internal/model"
)

// Config is everything the program needs: the calculation input plus output settings.
type Config struct {
	Params    model.Params
	Format    string
	Precision int
}

// Parse parses args (without the program name).
func Parse(args []string, stderr io.Writer) (Config, error) {
	fs := flag.NewFlagSet("compound", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	rate := fs.String("rate", "", "interest rate in percent per interest interval: one value (fixed) or comma-separated list, one per interval (required)")
	interestInterval := fs.String("interest-interval", "", "interest payment interval, e.g. monthly, quarterly, yearly, 6m (required)")
	capital := fs.Float64("capital", 0, "starting capital")
	savings := fs.Float64("savings", 0, "amount saved every savings interval")
	savingsInterval := fs.String("savings-interval", "", "savings interval, e.g. monthly, 2m, yearly (default: same as interest interval)")
	increase := fs.String("savings-increase", "", "savings increase: fixed amount (\"50\") or percentage (\"3%\")")
	increaseInterval := fs.String("savings-increase-interval", "yearly", "how often the savings increase is applied")
	duration := fs.String("duration", "", "savings duration, e.g. 10y or 120m; multiple of the interest interval (required)")
	format := fs.String("format", "table", "output format: table, csv, json")
	precision := fs.Int("precision", 2, "decimal places in the output")

	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: compound [flags]")
		fs.SetOutput(stderr)
		fs.PrintDefaults()
		fs.SetOutput(io.Discard)
	}

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	var (
		p   model.Params
		err error
	)
	if p.Rate, err = parseRate(*rate); err != nil {
		return Config{}, fmt.Errorf("-rate: %w", err)
	}
	if *interestInterval == "" {
		return Config{}, fmt.Errorf("-interest-interval is required")
	}
	if p.InterestInterval, err = parseMonths(*interestInterval); err != nil {
		return Config{}, fmt.Errorf("-interest-interval: %w", err)
	}
	if *duration == "" {
		return Config{}, fmt.Errorf("-duration is required")
	}
	if p.Duration, err = parseMonths(*duration); err != nil {
		return Config{}, fmt.Errorf("-duration: %w", err)
	}

	p.SavingsInterval = p.InterestInterval
	if *savingsInterval != "" {
		if p.SavingsInterval, err = parseMonths(*savingsInterval); err != nil {
			return Config{}, fmt.Errorf("-savings-interval: %w", err)
		}
	}

	incInterval, err := parseMonths(*increaseInterval)
	if err != nil {
		return Config{}, fmt.Errorf("-savings-increase-interval: %w", err)
	}
	if p.Increase, err = parseIncrease(*increase, incInterval); err != nil {
		return Config{}, fmt.Errorf("-savings-increase: %w", err)
	}

	p.StartCapital = *capital
	p.Savings = *savings

	if err := p.Validate(); err != nil {
		return Config{}, err
	}
	if *precision < 0 {
		return Config{}, fmt.Errorf("-precision must not be negative")
	}
	return Config{Params: p, Format: *format, Precision: *precision}, nil
}