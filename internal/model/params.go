// Package model holds the internal representation of the calculation's input and output.
package model

import (
	"errors"
	"fmt"
	"math"
)

// Months is a length of time in whole months. All intervals and durations use it.
type Months int

// RateSpec describes the interest rate per interest payment interval (as fractions, 0.05 = 5%).
// Either a single fixed rate for all intervals, or one rate per interval.
type RateSpec struct {
	Fixed       float64
	PerInterval []float64 // non-nil => list mode
}

// At returns the rate for the i-th (0-based) interest interval.
func (r RateSpec) At(i int) float64 {
	if r.PerInterval != nil {
		return r.PerInterval[i]
	}
	return r.Fixed
}

type IncreaseKind int

const (
	IncreaseNone IncreaseKind = iota
	IncreaseFixed
	IncreasePercent
)

// Increase describes how the savings rate grows every Interval months.
// For IncreasePercent, Value is a fraction (0.03 = 3%).
type Increase struct {
	Kind     IncreaseKind
	Value    float64
	Interval Months
}

// Apply returns the new savings amount after one increase step.
func (i Increase) Apply(current float64) float64 {
	switch i.Kind {
	case IncreaseFixed:
		return current + i.Value
	case IncreasePercent:
		return current * (1 + i.Value)
	default:
		return current
	}
}

// Params is the validated-input representation of a calculation.
type Params struct {
	Rate             RateSpec
	InterestInterval Months
	StartCapital     float64
	Savings          float64 // amount saved every SavingsInterval
	SavingsInterval  Months
	Increase         Increase
	Duration         Months
}

// Periods returns the number of interest payment intervals in the duration.
func (p Params) Periods() int {
	return int(p.Duration / p.InterestInterval)
}

// Validate checks all invariants.
func (p Params) Validate() error {
	var errs []error
	if p.InterestInterval <= 0 {
		return errors.New("interest interval must be positive")
	}
	if p.Duration <= 0 {
		errs = append(errs, errors.New("duration must be positive"))
	} else if p.Duration%p.InterestInterval != 0 {
		errs = append(errs, fmt.Errorf("duration (%d months) must be a multiple of the interest interval (%d months)", p.Duration, p.InterestInterval))
	}
	if p.SavingsInterval <= 0 {
		errs = append(errs, errors.New("savings interval must be positive"))
	}
	if p.StartCapital < 0 {
		errs = append(errs, errors.New("starting capital must not be negative"))
	}
	if p.Savings < 0 {
		errs = append(errs, errors.New("savings must not be negative"))
	}
	if p.Increase.Kind != IncreaseNone && p.Increase.Interval <= 0 {
		errs = append(errs, errors.New("savings increase interval must be positive"))
	}
	if p.Increase.Kind == IncreasePercent && p.Increase.Value <= -1 {
		errs = append(errs, errors.New("percentage savings increase must be greater than -100%"))
	}
	if p.Rate.PerInterval != nil && len(p.Rate.PerInterval) != p.Periods() {
		errs = append(errs, fmt.Errorf("got %d interest rates but the duration has %d interest intervals", len(p.Rate.PerInterval), p.Periods()))
	}
	if p.Increase.Kind == IncreaseFixed && p.Increase.Value < 0 {
		errs = append(errs, errors.New("fixed savings increase must not be negative"))
	}
	if !isFinite(p.StartCapital) {
		errs = append(errs, errors.New("starting capital must be finite"))
	}
	if !isFinite(p.Savings) {
		errs = append(errs, errors.New("savings must be finite"))
	}
	if !isFinite(p.Increase.Value) {
		errs = append(errs, errors.New("savings increase must be finite"))
	}

	// Validate interest rates.
	rates := append([]float64{p.Rate.Fixed}, p.Rate.PerInterval...)
	for _, r := range rates {
		if !isFinite(r) {
			errs = append(errs, errors.New("interest rates must be finite"))
			break
		}
		if r <= -1 {
			errs = append(errs, errors.New("interest rates must be greater than -100%"))
			break
		}
	}
	return errors.Join(errs...)
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
