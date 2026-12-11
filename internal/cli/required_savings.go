package cli

import (
	"io"

	"github.com/dev-andreas/finance-planner/internal/model"
)

type RequiredSavingsConfig struct {
	Params model.Params // Params.Savings is unused: it is what the tool computes
	Target float64
	Output OutputConfig
}

func ParseRequiredSavings(args []string, stderr io.Writer) (RequiredSavingsConfig, error) {
	fs := newFlagSet("required-savings",
		"Compute the initial savings amount needed to reach a target sum within a given time.", stderr)
	var c Common
	c.Register(fs)
	target := fs.Float64("target", 0, "sum to reach at the end of the duration (required)")
	duration := fs.String("duration", "", "time available, e.g. 10y or 120m; multiple of the interest interval (required)")
	if err := fs.Parse(args); err != nil {
		return RequiredSavingsConfig{}, err
	}

	p, out, err := c.Base()
	if err != nil {
		return RequiredSavingsConfig{}, err
	}
	if err := requirePositive("target", *target); err != nil {
		return RequiredSavingsConfig{}, err
	}
	if p.Duration, err = requireMonths("duration", *duration); err != nil {
		return RequiredSavingsConfig{}, err
	}
	if err := p.Validate(); err != nil {
		return RequiredSavingsConfig{}, err
	}
	return RequiredSavingsConfig{Params: p, Target: *target, Output: out}, nil
}
