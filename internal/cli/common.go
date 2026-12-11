// Package cli turns command line arguments into validated, tool-specific configs.
package cli

import (
	"flag"
	"fmt"
	"io"
	"math"

	"github.com/dev-andreas/finance-planner/internal/model"
)

type OutputConfig struct {
	Format    string
	Precision int
}

// Common is the set of flags every tool understands. A tool registers it on its
// FlagSet, adds its own flags, and calls Base after parsing.
type Common struct {
	rate, interestInterval, savingsInterval string
	increase, increaseInterval              string
	capital                                 float64
	format                                  string
	precision                               int
}

func (c *Common) Register(fs *flag.FlagSet) {
	fs.StringVar(&c.rate, "rate", "", "interest rate in percent per interest interval: one value (fixed) or comma-separated list, one per interval (required)")
	fs.StringVar(&c.interestInterval, "interest-interval", "", "interest payment interval, e.g. monthly, quarterly, yearly, 6m (required)")
	fs.Float64Var(&c.capital, "capital", 0, "starting capital")
	fs.StringVar(&c.savingsInterval, "savings-interval", "", "savings interval, e.g. monthly, 2m, yearly (default: same as interest interval)")
	fs.StringVar(&c.increase, "savings-increase", "", "savings increase: fixed amount (\"50\") or percentage (\"3%\")")
	fs.StringVar(&c.increaseInterval, "savings-increase-interval", "yearly", "how often the savings increase is applied")
	fs.StringVar(&c.format, "format", "table", "output format: table, csv, json")
	fs.IntVar(&c.precision, "precision", 2, "decimal places in the output")
}

// Base builds the parts of model.Params that all tools share. Savings and Duration
// are left zero: each tool decides whether they are an input, an output or a limit.
func (c *Common) Base() (model.Params, OutputConfig, error) {
	var (
		p   model.Params
		err error
	)
	if p.Rate, err = parseRate(c.rate); err != nil {
		return p, OutputConfig{}, fmt.Errorf("-rate: %w", err)
	}
	if p.InterestInterval, err = requireMonths("interest-interval", c.interestInterval); err != nil {
		return p, OutputConfig{}, err
	}

	p.SavingsInterval = p.InterestInterval
	if c.savingsInterval != "" {
		if p.SavingsInterval, err = parseMonths(c.savingsInterval); err != nil {
			return p, OutputConfig{}, fmt.Errorf("-savings-interval: %w", err)
		}
	}

	incInterval, err := parseMonths(c.increaseInterval)
	if err != nil {
		return p, OutputConfig{}, fmt.Errorf("-savings-increase-interval: %w", err)
	}
	if p.Increase, err = parseIncrease(c.increase, incInterval); err != nil {
		return p, OutputConfig{}, fmt.Errorf("-savings-increase: %w", err)
	}

	p.StartCapital = c.capital
	if c.precision < 0 {
		return p, OutputConfig{}, fmt.Errorf("-precision must not be negative")
	}
	return p, OutputConfig{Format: c.format, Precision: c.precision}, nil
}

// newFlagSet creates a quiet FlagSet whose -h output goes to stderr.
func newFlagSet(tool, description string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(tool, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Usage: finance-planner %s [flags]\n\n%s\n\nFlags:\n", tool, description)
		fs.SetOutput(stderr)
		fs.PrintDefaults()
		fs.SetOutput(io.Discard)
	}
	return fs
}

func requireMonths(flagName, value string) (model.Months, error) {
	if value == "" {
		return 0, fmt.Errorf("-%s is required", flagName)
	}
	m, err := parseMonths(value)
	if err != nil {
		return 0, fmt.Errorf("-%s: %w", flagName, err)
	}
	return m, nil
}

func requirePositive(flagName string, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("-%s must be a finite number", flagName)
	}
	if v <= 0 {
		return fmt.Errorf("-%s is required and must be positive", flagName)
	}
	return nil
}
