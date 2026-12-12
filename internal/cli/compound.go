package cli

import (
	"io"

	"github.com/dev-andreas/clinance/internal/model"
)

type CompoundConfig struct {
	Params model.Params
	Output OutputConfig
}

func ParseCompound(args []string, stderr io.Writer) (CompoundConfig, error) {
	fs := newFlagSet("compound", "Show how capital grows with interest and recurring savings.", stderr)
	var c Common
	c.RegisterRequired(fs)
	duration := fs.RequiredString("duration",
		"length of the calculation in months or years, e.g. 10y or 120m. Must be a multiple of the interest interval")
	c.RegisterOptional(fs)
	savings := fs.RequiredFloat64("savings",
		"amount saved at the end of every savings interval")
	if err := fs.Parse(args); err != nil {
		return CompoundConfig{}, err
	}

	p, out, err := c.Base()
	if err != nil {
		return CompoundConfig{}, err
	}
	savingsValue, err := parseRequiredFloat("savings", *savings)
	if err != nil {
		return CompoundConfig{}, err
	}
	p.Savings = savingsValue
	if p.Duration, err = requireMonths("duration", *duration); err != nil {
		return CompoundConfig{}, err
	}
	if err := p.Validate(); err != nil {
		return CompoundConfig{}, err
	}
	return CompoundConfig{Params: p, Output: out}, nil
}
