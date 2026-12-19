package args

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/dev-andreas/clinance/internal/simulation"
)

const (
	monthsPerYear              = 12
	DefaultInterestInterval    = monthsPerYear
	DefaultTransactionInterval = 1
)

type StopCriterion interface {
	IsStopCriterion()
}

type StopNone struct{}

func (_ StopNone) IsStopCriterion() {}

type StopAtCapital struct {
	Capital float64
}

func (_ StopAtCapital) IsStopCriterion() {}

// ParseInterval converts "6m" or "1y" into a number of months.
func ParseInterval(s string) (int, error) {
	s = strings.TrimSpace(s)
	if len(s) < 2 {
		return 0, fmt.Errorf("invalid interval %q: expected <number>m or <number>y", s)
	}

	unit := s[len(s)-1]
	multiplier := 0
	switch unit {
	case 'm':
		multiplier = 1
	case 'y':
		multiplier = monthsPerYear
	default:
		return 0, fmt.Errorf("invalid interval %q: expected <number>m or <number>y", s)
	}

	n, err := strconv.Atoi(s[:len(s)-1])
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid interval %q: expected a positive number followed by m or y", s)
	}
	if n > math.MaxInt/multiplier {
		return 0, fmt.Errorf("interval %q is too large", s)
	}

	return n * multiplier, nil
}

// ParsePositiveInt parses a strictly positive whole number.
func ParsePositiveInt(s string) (int, error) {
	s = strings.TrimSpace(s)
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid value %q: expected a positive whole number", s)
	}
	return n, nil
}

// ParseAmount parses a money value. When allowZero is false the value must be
// strictly positive.
func ParseAmount(s string, allowZero bool) (float64, error) {
	s = strings.TrimSpace(s)

	value, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("invalid amount %q", s)
	}

	if allowZero {
		if value < 0 {
			return 0, fmt.Errorf("amount must not be negative: %q", s)
		}
		return value, nil
	}

	if value <= 0 {
		return 0, fmt.Errorf("amount must be greater than zero: %q", s)
	}
	return value, nil
}

// ParsePercent converts "2.5%" into 0.025.
func ParsePercent(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if !strings.HasSuffix(s, "%") {
		return 0, fmt.Errorf("invalid percentage %q: expected <number>%%", s)
	}

	value, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, "%")), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("invalid percentage %q", s)
	}

	fraction := value / 100
	if fraction <= -1 {
		return 0, fmt.Errorf("percentage must be greater than -100%%: %q", s)
	}
	return fraction, nil
}

// ParseRates parses the --interest-rate value. It returns the rates and the
// interval they apply to. Without an explicit interval, rates apply yearly.
func ParseRates(s string) ([]float64, int, error) {
	ratePart, intervalPart, hasInterval := strings.Cut(s, ":")

	interval := DefaultInterestInterval
	if hasInterval {
		parsed, err := ParseInterval(intervalPart)
		if err != nil {
			return nil, 0, err
		}
		interval = parsed
	}

	parts := strings.Split(ratePart, ",")
	rates := make([]float64, 0, len(parts))
	for _, part := range parts {
		rate, err := ParsePercent(part)
		if err != nil {
			return nil, 0, err
		}
		rates = append(rates, rate)
	}

	if len(rates) == 0 {
		return nil, 0, fmt.Errorf("no interest rate provided")
	}
	return rates, interval, nil
}

// ParseIncrease parses "<percent>" or "<percent>:<interval>".
// Without an explicit interval, the increase applies yearly.
func ParseIncrease(s string) (float64, int, error) {
	ratePart, intervalPart, hasInterval := strings.Cut(s, ":")

	interval := DefaultInterestInterval
	if hasInterval {
		parsed, err := ParseInterval(intervalPart)
		if err != nil {
			return 0, 0, err
		}
		interval = parsed
	}

	rate, err := ParsePercent(ratePart)
	if err != nil {
		return 0, 0, err
	}
	return rate, interval, nil
}

// ParseStopAt parses "none" or "capital:<amount>".
func ParseStopAt(s string) (StopCriterion, error) {
	s = strings.TrimSpace(s)
	if s == "none" {
		return StopNone{}, nil
	}

	kind, value, ok := strings.Cut(s, ":")
	if !ok || kind == "capital" {
		target, err := ParseAmount(value, true)
		if err != nil {
			return StopNone{}, err
		}
		return StopAtCapital{target}, nil
	}

	return StopNone{}, fmt.Errorf("invalid stop condition: %q", s)
}

// InterestRateSchedule returns the annual rate for a given month.
// Rates are consumed one per interest interval; the last rate is reused once
// the list is exhausted.
func InterestRateSchedule(rates []float64, interval int) simulation.InterestRate {
	if len(rates) == 1 {
		return simulation.FixedInterestRate(rates[0])
	}

	return func(month int, _ *simulation.CapitalProjectionResult) float64 {
		index := month / interval
		if index >= len(rates) {
			index = len(rates) - 1
		}
		return rates[index]
	}
}
