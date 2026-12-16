package cli

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/dev-andreas/clinance/internal/simulation"
)

const (
	monthsPerYear              = 12
	defaultInterestInterval    = monthsPerYear
	defaultTransactionInterval = 1
)

// parseInterval converts "6m" or "1y" into a number of months.
func parseInterval(s string) (int, error) {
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

// parseAmount parses a money value. When allowZero is false the value must be
// strictly positive.
func parseAmount(s string, allowZero bool) (float64, error) {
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

// parsePercent converts "2.5%" into 0.025.
func parsePercent(s string) (float64, error) {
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

// parseRates parses the --interest-rate value. It returns the rates and the
// interval they apply to. Without an explicit interval, rates apply yearly.
func parseRates(s string) ([]float64, int, error) {
	ratePart, intervalPart, hasInterval := strings.Cut(s, ":")

	interval := defaultInterestInterval
	if hasInterval {
		parsed, err := parseInterval(intervalPart)
		if err != nil {
			return nil, 0, err
		}
		interval = parsed
	}

	parts := strings.Split(ratePart, ",")
	rates := make([]float64, 0, len(parts))
	for _, part := range parts {
		rate, err := parsePercent(part)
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

// parseContribution parses "<amount>" or "<amount>:<interval>".
func parseContribution(s string) (float64, int, error) {
	amountPart, intervalPart, hasInterval := strings.Cut(s, ":")

	interval := defaultTransactionInterval
	if hasInterval {
		parsed, err := parseInterval(intervalPart)
		if err != nil {
			return 0, 0, err
		}
		interval = parsed
	}

	amount, err := parseAmount(amountPart, false)
	if err != nil {
		return 0, 0, err
	}
	return amount, interval, nil
}

// parseIncrease parses "<percent>" or "<percent>:<interval>".
// Without an explicit interval, the increase applies yearly.
func parseIncrease(s string) (float64, int, error) {
	ratePart, intervalPart, hasInterval := strings.Cut(s, ":")

	interval := defaultInterestInterval
	if hasInterval {
		parsed, err := parseInterval(intervalPart)
		if err != nil {
			return 0, 0, err
		}
		interval = parsed
	}

	rate, err := parsePercent(ratePart)
	if err != nil {
		return 0, 0, err
	}
	return rate, interval, nil
}

type withdrawalSpec struct {
	relative  bool
	amount    float64 // absolute withdrawal per interval
	fraction  float64 // relative withdrawal per interval
	interval  int     // withdrawal interval in months
	reference int     // reference interval in months (relative withdrawals)
}

// parseWithdrawal parses the --withdrawal value:
//
//	abs:<amount>[:<interval>]
//	rel:<percent>%[:<withdrawal-interval>:<reference-interval>]
func parseWithdrawal(s string) (withdrawalSpec, error) {
	parts := strings.Split(s, ":")
	if len(parts) < 2 {
		return withdrawalSpec{}, fmt.Errorf("invalid withdrawal %q: expected abs:<amount> or rel:<percent>%%", s)
	}

	switch parts[0] {
	case "abs":
		if len(parts) > 3 {
			return withdrawalSpec{}, fmt.Errorf("invalid withdrawal %q: expected abs:<amount>[:<interval>]", s)
		}

		amount, err := parseAmount(parts[1], false)
		if err != nil {
			return withdrawalSpec{}, err
		}

		interval := defaultTransactionInterval
		if len(parts) == 3 {
			interval, err = parseInterval(parts[2])
			if err != nil {
				return withdrawalSpec{}, err
			}
		}
		return withdrawalSpec{amount: amount, interval: interval}, nil

	case "rel":
		if len(parts) != 2 && len(parts) != 4 {
			return withdrawalSpec{}, fmt.Errorf(
				"invalid withdrawal %q: expected rel:<percent>%% or rel:<percent>%%:<withdrawal-interval>:<reference-interval>",
				s,
			)
		}

		fraction, err := parsePercent(parts[1])
		if err != nil {
			return withdrawalSpec{}, err
		}
		if fraction <= 0 {
			return withdrawalSpec{}, fmt.Errorf("withdrawal percentage must be greater than zero: %q", parts[1])
		}

		spec := withdrawalSpec{
			relative:  true,
			fraction:  fraction,
			interval:  defaultTransactionInterval,
			reference: defaultInterestInterval,
		}
		if len(parts) == 4 {
			spec.interval, err = parseInterval(parts[2])
			if err != nil {
				return withdrawalSpec{}, err
			}
			spec.reference, err = parseInterval(parts[3])
			if err != nil {
				return withdrawalSpec{}, err
			}
		}
		return spec, nil

	default:
		return withdrawalSpec{}, fmt.Errorf("invalid withdrawal %q: expected abs: or rel:", s)
	}
}

// parseStopAt parses "none" or "capital:<amount>".
func parseStopAt(s string) (float64, bool, error) {
	s = strings.TrimSpace(s)
	if s == "none" {
		return 0, false, nil
	}

	kind, value, ok := strings.Cut(s, ":")
	if !ok || kind != "capital" {
		return 0, false, fmt.Errorf("invalid stop condition %q: expected none or capital:<amount>", s)
	}

	target, err := parseAmount(value, true)
	if err != nil {
		return 0, false, err
	}
	return target, true, nil
}

type outputFormat string

const (
	formatTable outputFormat = "table"
	formatCSV   outputFormat = "csv"
	formatYAML  outputFormat = "yaml"
)

func parseFormat(s string) (outputFormat, error) {
	format := outputFormat(strings.TrimSpace(s))
	switch format {
	case formatTable, formatCSV, formatYAML:
		return format, nil
	default:
		return "", fmt.Errorf("invalid output format %q: expected table, csv or yaml", s)
	}
}

// interestRateSchedule returns the annual rate for a given month.
// Rates are consumed one per interest interval; the last rate is reused once
// the list is exhausted.
func interestRateSchedule(rates []float64, interval int) simulation.InterestRate {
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
