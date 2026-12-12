package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dev-andreas/clinance/internal/model"
)

type intervalAlias struct {
	name   string
	months model.Months
}

// intervalAliasesOrdered is the single source of truth for the named interval
// values. The parse map, help text and error messages are all derived from it.
var intervalAliasesOrdered = []intervalAlias{
	{name: "monthly", months: 1},
	{name: "quarterly", months: 3},
	{name: "semiannually", months: 6},
	{name: "yearly", months: 12},
	{name: "annually", months: 12},
}

var intervalAliases = func() map[string]model.Months {
	aliases := make(map[string]model.Months, len(intervalAliasesOrdered))
	for _, alias := range intervalAliasesOrdered {
		aliases[alias.name] = alias.months
	}
	return aliases
}()

var intervalNames = func() []string {
	names := make([]string, len(intervalAliasesOrdered))
	for i, alias := range intervalAliasesOrdered {
		names[i] = alias.name
	}
	return names
}()

// parseMonths accepts a named interval, "<n>m" or "<n>y".
func parseMonths(s string) (model.Months, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if m, ok := intervalAliases[s]; ok {
		return m, nil
	}
	if len(s) < 2 {
		return 0, fmt.Errorf("invalid time span %q (use %s, <n>m or <n>y)", s, strings.Join(intervalNames, ", "))
	}
	n, err := strconv.Atoi(s[:len(s)-1])
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid time span %q (use %s, <n>m or <n>y)", s, strings.Join(intervalNames, ", "))
	}
	switch s[len(s)-1] {
	case 'm':
		return model.Months(n), nil
	case 'y':
		if n > int(^uint(0)>>1)/12 {
			return 0, fmt.Errorf("time span %q is too large", s)
		}
		return model.Months(n * 12), nil
	}
	return 0, fmt.Errorf("invalid time span %q (use %s, <n>m or <n>y)", s, strings.Join(intervalNames, ", "))
}

func parsePercent(s string) (float64, error) {
	s = strings.TrimSuffix(strings.TrimSpace(s), "%")
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", s)
	}
	return v / 100, nil
}

// parseAnnualRate parses an annual interest rate in percent.
// A single value => fixed rate for all intervals. comma-separated values =>
// one annual rate per interest interval. Values are fractions (5% => 0.05).
func parseAnnualRate(s string) (model.RateSpec, error) {
	if strings.TrimSpace(s) == "" {
		return model.RateSpec{}, fmt.Errorf("rate is required")
	}
	parts := strings.Split(s, ",")
	if len(parts) == 1 {
		v, err := parsePercent(parts[0])
		return model.RateSpec{Fixed: v}, err
	}
	list := make([]float64, 0, len(parts))
	for _, p := range parts {
		v, err := parsePercent(p)
		if err != nil {
			return model.RateSpec{}, err
		}
		list = append(list, v)
	}
	return model.RateSpec{PerInterval: list}, nil
}

// annualToIntervalRate converts a nominal annual rate (fraction) to the rate
// applied over one interest interval of the given length.
func annualToIntervalRate(annual float64, interval model.Months) float64 {
	return annual * float64(interval) / 12
}

func convertRateToInterval(r model.RateSpec, interval model.Months) model.RateSpec {
	if r.PerInterval != nil {
		list := make([]float64, len(r.PerInterval))
		for i, v := range r.PerInterval {
			list[i] = annualToIntervalRate(v, interval)
		}
		return model.RateSpec{PerInterval: list}
	}
	return model.RateSpec{Fixed: annualToIntervalRate(r.Fixed, interval)}
}

// parseIncrease: "" or "0"/"0%" => none. "50" => fixed amount. "3%" => percentage.
func parseIncrease(value string, interval model.Months) (model.Increase, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return model.Increase{}, nil
	}
	if strings.HasSuffix(value, "%") {
		v, err := parsePercent(value)
		if err != nil {
			return model.Increase{}, err
		}
		if v == 0 {
			return model.Increase{}, nil
		}
		return model.Increase{Kind: model.IncreasePercent, Value: v, Interval: interval}, nil
	}
	v, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return model.Increase{}, fmt.Errorf("invalid increase %q", value)
	}
	if v == 0 {
		return model.Increase{}, nil
	}
	return model.Increase{Kind: model.IncreaseFixed, Value: v, Interval: interval}, nil
}

// parseRequiredFloat parses a required numeric flag registered as a string.
func parseRequiredFloat(flagName, value string) (float64, error) {
	if strings.TrimSpace(value) == "" {
		return 0, fmt.Errorf("-%s is required", flagName)
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0, fmt.Errorf("-%s: invalid number %q", flagName, value)
	}
	return v, nil
}
