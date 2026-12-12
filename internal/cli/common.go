// Package cli turns command line arguments into validated, tool-specific configs.
package cli

import (
	"fmt"
	"math"

	"github.com/dev-andreas/clinance/internal/model"
	"github.com/dev-andreas/clinance/internal/output"
)

type OutputConfig struct {
	Format    string
	Precision int
}

// Common is the set of flags every tool understands. A tool registers the
// required part, adds its own flags, then registers the optional part.
type Common struct {
	rate, interestInterval, savingsInterval string
	increase, increaseInterval              string
	capital                                 string
	format                                  string
	precision                               int
}

// RegisterRequired registers the common flags that have no default value.
func (c *Common) RegisterRequired(fs *Flags) {
	fs.RequiredStringVar(&c.rate, "rate",
		"nominal annual interest rate in percent. One value applies to every interest interval, or a comma-separated list gives one rate per interest interval")
	fs.RequiredFloat64Var(&c.capital, "capital",
		"capital at the start of the calculation")
}

// RegisterOptional registers the common flags that have defaults.
func (c *Common) RegisterOptional(fs *Flags) {
	fs.OptionalIntervalVar(&c.interestInterval, "interest-interval", "yearly",
		"interest payment interval")
	fs.OptionalIntervalVar(&c.savingsInterval, "savings-interval", "monthly",
		"interval at which savings are added")
	fs.OptionalStringVar(&c.increase, "savings-increase", "0",
		"increase of the savings amount at each savings-increase-interval: a fixed amount such as 50, or a percentage of the current amount such as 3%")
	fs.OptionalIntervalVar(&c.increaseInterval, "savings-increase-interval", "yearly",
		"interval at which the savings increase is applied")
	fs.OptionalEnumVar(&c.format, "format", "table",
		"output format", output.Formats)
	fs.OptionalIntVar(&c.precision, "precision", 2,
		"number of decimal places shown in the output")
}

// Base builds the parts of model.Params that all tools share. Savings and Duration
// are left zero: each tool decides whether they are an input, an output or a limit.
func (c *Common) Base() (model.Params, OutputConfig, error) {
	var (
		p   model.Params
		err error
	)
	if p.Rate, err = parseAnnualRate(c.rate); err != nil {
		return p, OutputConfig{}, fmt.Errorf("-rate: %w", err)
	}
	if p.InterestInterval, err = parseMonths(c.interestInterval); err != nil {
		return p, OutputConfig{}, fmt.Errorf("-interest-interval: %w", err)
	}
	p.Rate = convertRateToInterval(p.Rate, p.InterestInterval)

	if p.SavingsInterval, err = parseMonths(c.savingsInterval); err != nil {
		return p, OutputConfig{}, fmt.Errorf("-savings-interval: %w", err)
	}

	incInterval, err := parseMonths(c.increaseInterval)
	if err != nil {
		return p, OutputConfig{}, fmt.Errorf("-savings-increase-interval: %w", err)
	}
	if p.Increase, err = parseIncrease(c.increase, incInterval); err != nil {
		return p, OutputConfig{}, fmt.Errorf("-savings-increase: %w", err)
	}

	startCapital, err := parseRequiredFloat("capital", c.capital)
	if err != nil {
		return p, OutputConfig{}, err
	}
	p.StartCapital = startCapital
	if c.precision < 0 {
		return p, OutputConfig{}, fmt.Errorf("-precision must not be negative")
	}
	return p, OutputConfig{Format: c.format, Precision: c.precision}, nil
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
