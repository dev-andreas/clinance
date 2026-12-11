package cli

import (
	"io"

	"github.com/dev-andreas/finance-planner/internal/model"
)

type CompoundConfig struct {
	Params model.Params
	Output OutputConfig
}

func ParseCompound(args []string, stderr io.Writer) (CompoundConfig, error) {
	fs := newFlagSet("compound", "Show how capital grows with interest and recurring savings.", stderr)
	var c Common
	c.Register(fs)
	savings := fs.Float64("savings", 0, "amount saved every savings interval")
	duration := fs.String("duration", "", "savings duration, e.g. 10y or 120m; multiple of the interest interval (required)")
	if err := fs.Parse(args); err != nil {
		return CompoundConfig{}, err
	}

	p, out, err := c.Base()
	if err != nil {
		return CompoundConfig{}, err
	}
	p.Savings = *savings
	if p.Duration, err = requireMonths("duration", *duration); err != nil {
		return CompoundConfig{}, err
	}
	if err := p.Validate(); err != nil {
		return CompoundConfig{}, err
	}
	return CompoundConfig{Params: p, Output: out}, nil
}
