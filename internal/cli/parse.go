package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dev-andreas/finance-planner/internal/model"
)

var intervalAliases = map[string]model.Months{
	"monthly":      1,
	"quarterly":    3,
	"semiannually": 6,
	"yearly":       12,
	"annually":     12,
}

// parseMonths accepts "monthly", "quarterly", "semiannually", "yearly", or "<n>m" / "<n>y".
func parseMonths(s string) (model.Months, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if m, ok := intervalAliases[s]; ok {
		return m, nil
	}
	if len(s) < 2 {
		return 0, fmt.Errorf("invalid time span %q (use e.g. monthly, 3m, 10y)", s)
	}
	n, err := strconv.Atoi(s[:len(s)-1])
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid time span %q (use e.g. monthly, 3m, 10y)", s)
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
	return 0, fmt.Errorf("invalid time span %q (use e.g. monthly, 3m, 10y)", s)
}

func parsePercent(s string) (float64, error) {
	s = strings.TrimSuffix(strings.TrimSpace(s), "%")
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", s)
	}
	return v / 100, nil
}

// parseRate: a single value => fixed rate; comma-separated values => one per interval.
func parseRate(s string) (model.RateSpec, error) {
	if strings.TrimSpace(s) == "" {
		return model.RateSpec{}, fmt.Errorf("-rate is required")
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

// parseIncrease: "" => none; "50" => fixed amount; "3%" => percentage.
func parseIncrease(value string, interval model.Months) (model.Increase, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return model.Increase{}, nil
	}
	if strings.HasSuffix(value, "%") {
		v, err := parsePercent(value)
		return model.Increase{Kind: model.IncreasePercent, Value: v, Interval: interval}, err
	}
	v, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return model.Increase{}, fmt.Errorf("invalid savings increase %q", value)
	}
	return model.Increase{Kind: model.IncreaseFixed, Value: v, Interval: interval}, nil
}
