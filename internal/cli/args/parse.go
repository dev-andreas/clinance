package args

import (
	"fmt"
	"math"
	"strconv"
	"strings"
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

// ParsePositiveFloat parses a strictly positive finite number.
func ParsePositiveFloat(s string) (float64, error) {
	s = strings.TrimSpace(s)
	value, err := strconv.ParseFloat(s, 64)
	if err != nil || value <= 0 || math.IsInf(value, 0) || math.IsNaN(value) {
		return 0, fmt.Errorf("invalid value %q: expected a positive finite number", s)
	}
	return value, nil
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

// ParseSignedAmount parses a finite amount that can be positive, negative, or zero.
func ParseSignedAmount(s string) (float64, error) {
	s = strings.TrimSpace(s)
	value, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("invalid amount %q", s)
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

type TransactionValue struct {
	Amount         float64
	Interval       int
	Growth         float64
	GrowthInterval int
}

// ParseTransaction parses an amount and its optional schedule and growth.
func ParseTransaction(s string) (TransactionValue, error) {
	parts := strings.Split(s, "/")
	if len(parts) > 2 {
		return TransactionValue{}, fmt.Errorf("invalid transaction %q", s)
	}
	amountPart, intervalPart, hasInterval := strings.Cut(parts[0], ":")
	interval := DefaultTransactionInterval
	if hasInterval {
		parsed, err := ParseInterval(intervalPart)
		if err != nil {
			return TransactionValue{}, err
		}
		interval = parsed
	}
	amount, err := ParseSignedAmount(amountPart)
	if err != nil {
		return TransactionValue{}, err
	}
	result := TransactionValue{Amount: amount, Interval: interval, GrowthInterval: DefaultInterestInterval}
	if len(parts) == 1 {
		return result, nil
	}
	result.Growth, result.GrowthInterval, err = ParseIncrease(parts[1])
	if err != nil {
		return TransactionValue{}, err
	}
	return result, nil
}

type TransactionSchedule struct {
	Interval       int
	Growth         float64
	GrowthInterval int
}

// ParseTransactionSchedule parses an interval and optional growth for a solved transaction.
func ParseTransactionSchedule(s string) (TransactionSchedule, error) {
	parts := strings.Split(s, "/")
	if len(parts) > 2 {
		return TransactionSchedule{}, fmt.Errorf("invalid transaction schedule %q", s)
	}
	interval, err := ParseInterval(parts[0])
	if err != nil {
		return TransactionSchedule{}, err
	}
	result := TransactionSchedule{Interval: interval, GrowthInterval: DefaultInterestInterval}
	if len(parts) == 2 {
		result.Growth, result.GrowthInterval, err = ParseIncrease(parts[1])
		if err != nil {
			return TransactionSchedule{}, err
		}
	}
	return result, nil
}

// ParseNormalInterestRate parses a mean, standard deviation, and optional sampling interval.
func ParseNormalInterestRate(s string) (NormalInterestRate, error) {
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return NormalInterestRate{}, fmt.Errorf("expected <mean>%%:<standard-deviation>%%[:<interval>]")
	}
	mean, err := ParsePercent(parts[0])
	if err != nil {
		return NormalInterestRate{}, err
	}
	stddev, err := ParsePercent(parts[1])
	if err != nil {
		return NormalInterestRate{}, err
	}
	if stddev < 0 {
		return NormalInterestRate{}, fmt.Errorf("standard deviation must not be negative")
	}
	interval := DefaultInterestInterval
	if len(parts) == 3 {
		interval, err = ParseInterval(parts[2])
		if err != nil {
			return NormalInterestRate{}, err
		}
	}
	return NormalInterestRate{Mean: mean, Stddev: stddev, Interval: interval}, nil
}

type NormalInterestRate struct {
	Mean, Stddev float64
	Interval     int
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
