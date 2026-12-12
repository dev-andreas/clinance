package cli

import (
	"io"

	"github.com/dev-andreas/clinance/internal/model"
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
	c.RegisterRequired(fs)
	target := fs.RequiredFloat64("target",
		"capital to have at the end of the duration")
	duration := fs.RequiredString("duration",
		"time available in months or years, e.g. 10y or 120m. Must be a multiple of the interest interval")
	c.RegisterOptional(fs)
	if err := fs.Parse(args); err != nil {
		return RequiredSavingsConfig{}, err
	}

	p, out, err := c.Base()
	if err != nil {
		return RequiredSavingsConfig{}, err
	}
	targetValue, err := parseRequiredFloat("target", *target)
	if err != nil {
		return RequiredSavingsConfig{}, err
	}
	if err := requirePositive("target", targetValue); err != nil {
		return RequiredSavingsConfig{}, err
	}
	if p.Duration, err = requireMonths("duration", *duration); err != nil {
		return RequiredSavingsConfig{}, err
	}
	if err := p.Validate(); err != nil {
		return RequiredSavingsConfig{}, err
	}
	return RequiredSavingsConfig{Params: p, Target: targetValue, Output: out}, nil
}
