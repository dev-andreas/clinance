package cli

import (
	"fmt"
	"io"

	"github.com/dev-andreas/clinance/internal/model"
)

type TimeToTargetConfig struct {
	Params model.Params // Params.Duration is the upper limit of the search
	Target float64
	Output OutputConfig
}

func ParseTimeToTarget(args []string, stderr io.Writer) (TimeToTargetConfig, error) {
	fs := newFlagSet("time-to-target",
		"Compute how long it takes to reach a target sum with a given savings amount.", stderr)
	var c Common
	c.RegisterRequired(fs)
	savings := fs.RequiredFloat64("savings",
		"amount saved at the end of every savings interval")
	target := fs.RequiredFloat64("target",
		"capital to reach")
	c.RegisterOptional(fs)
	maxDuration := fs.OptionalString("max-duration", "100y",
		"give up if the target is not reached within this time")
	if err := fs.Parse(args); err != nil {
		return TimeToTargetConfig{}, err
	}

	p, out, err := c.Base()
	if err != nil {
		return TimeToTargetConfig{}, err
	}
	if p.Savings, err = parseRequiredFloat("savings", *savings); err != nil {
		return TimeToTargetConfig{}, err
	}
	targetValue, err := parseRequiredFloat("target", *target)
	if err != nil {
		return TimeToTargetConfig{}, err
	}
	if err := requirePositive("target", targetValue); err != nil {
		return TimeToTargetConfig{}, err
	}

	if p.Rate.PerInterval != nil {
		p.Duration = model.Months(len(p.Rate.PerInterval)) * p.InterestInterval
	} else {
		limit, err := parseMonths(*maxDuration)
		if err != nil {
			return TimeToTargetConfig{}, fmt.Errorf("-max-duration: %w", err)
		}
		p.Duration = limit - limit%p.InterestInterval
		if p.Duration == 0 {
			return TimeToTargetConfig{}, fmt.Errorf("-max-duration must be at least one interest interval")
		}
	}
	if err := p.Validate(); err != nil {
		return TimeToTargetConfig{}, err
	}
	return TimeToTargetConfig{Params: p, Target: targetValue, Output: out}, nil
}
