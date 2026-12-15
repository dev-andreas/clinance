// This file contains parsing and validation logic for CLI argument values.
// It converts user-provided strings (amounts, durations, percentages, interest
// rate specifications, withdrawal specifications, stop conditions, and output
// formats) into typed values used by the simulation engine.
package cli

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/dev-andreas/clinance/internal/simulate"
)

// ParsePositiveFloat parses a decimal number that must be greater than 0.
func ParsePositiveFloat(name, raw string) (float64, error) {
	v, err := parseFloat(raw)
	if err != nil {
		return 0, invalidArg("%s: must be a number (got %q)", name, raw)
	}
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, invalidArg("%s: must be greater than 0 (got %q)", name, raw)
	}
	return v, nil
}

// ParseNonNegativeFloat parses a decimal number that must be 0 or greater.
func ParseNonNegativeFloat(name, raw string) (float64, error) {
	v, err := parseFloat(raw)
	if err != nil {
		return 0, invalidArg("%s: must be a number (got %q)", name, raw)
	}
	if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, invalidArg("%s: must be 0 or greater (got %q)", name, raw)
	}
	return v, nil
}

func parseFloat(raw string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(raw), 64)
}

// ParseDurationMonths parses a duration like "10y" or "120m" into months.
func ParseDurationMonths(name, raw string) (int, error) {
	months, err := parseMonthsSuffix(raw)
	if err != nil {
		return 0, invalidArg("%s: %v (examples: 10y, 120m)", name, err)
	}
	if months <= 0 {
		return 0, invalidArg("%s: must be greater than 0", name)
	}
	return months, nil
}

// parseMonthsSuffix parses "<positive-int><m|y>" into months.
func parseMonthsSuffix(raw string) (int, error) {
	s := strings.TrimSpace(strings.ToLower(raw))
	if len(s) < 2 {
		return 0, fmt.Errorf("use a whole number followed by m (months) or y (years), got %q", raw)
	}
	unit := s[len(s)-1]
	numStr := s[:len(s)-1]
	n, err := strconv.Atoi(numStr)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("the number before the unit must be a whole number greater than 0, got %q", raw)
	}
	switch unit {
	case 'm':
		return n, nil
	case 'y':
		return n * 12, nil
	default:
		return 0, fmt.Errorf("the unit must be m (months) or y (years), got %q", raw)
	}
}

// ParseIntervalMonths parses an interval like "1m" or "2y" into months (must be > 0).
func ParseIntervalMonths(name, raw string) (int, error) {
	months, err := parseMonthsSuffix(raw)
	if err != nil {
		return 0, invalidArg("%s: %v (examples: 1m, 3m, 1y)", name, err)
	}
	return months, nil
}

// PercentSpec is a parsed percentage with an optional interval.
type PercentSpec struct {
	Rate            float64 // as decimal (e.g. 0.02 for 2%)
	IntervalMonths  int     // how often the change applies, in months
	IntervalGiven   bool
}

// ParsePercentSpec parses "2%" or "2%:1y" (interval in months/years).
// Default interval is 12 months (yearly) when not given.
func ParsePercentSpec(name, raw string) (PercentSpec, error) {
	s := strings.TrimSpace(raw)
	parts := strings.Split(s, ":")
	if len(parts) > 2 {
		return PercentSpec{}, invalidArg("%s: use <number>%% or <number>%%:<interval> (examples: 2%%, 2%%:1y)", name)
	}
	rateStr := strings.TrimSpace(parts[0])
	if !strings.HasSuffix(rateStr, "%") {
		return PercentSpec{}, invalidArg("%s: must end with %% (examples: 2%%, 2%%:1y)", name)
	}
	numStr := strings.TrimSuffix(rateStr, "%")
	ratePct, err := parseFloat(numStr)
	if err != nil || ratePct < 0 || math.IsNaN(ratePct) || math.IsInf(ratePct, 0) {
		return PercentSpec{}, invalidArg("%s: percentage must be a number 0 or greater (got %q)", name, raw)
	}
	spec := PercentSpec{Rate: ratePct / 100.0, IntervalMonths: 12, IntervalGiven: false}
	if len(parts) == 2 {
		interval, err := ParseIntervalMonths(name+" interval", parts[1])
		if err != nil {
			return PercentSpec{}, err
		}
		spec.IntervalMonths = interval
		spec.IntervalGiven = true
	}
	return spec, nil
}

// InterestSpec describes the parsed interest argument.
type InterestSpec struct {
	Rates           []float64 // annual rates as decimals, in order
	IntervalMonths  int       // months between interest payments / rate steps
}

// ParseInterestSpec parses the --interest argument.
// Accepted forms:
//   - "5%" (rate, default interval 1 year)
//   - "5%:1m" / "5%:1y" (rate + interest interval)
//   - "2%,2.1%,5.3%" (list; uses default interval 1 year unless form not supported)
//   - "2%,2.1%,5.3%:1y" (list + interval suffix on the whole value)
func ParseInterestSpec(name, raw string, durationMonths int) (InterestSpec, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return InterestSpec{}, invalidArg("%s: a value is required (examples: 5%%, 5%%:1y, 2%%,2.1%%,5.3%%:1y)", name)
	}

	// Determine if there's an interval suffix for the whole spec.
	// For a list like "2%,2.1%,5.3%:1y", the interval is after the last ':' 
	// but only when the part after last ':' looks like an interval (ends with m/y and is not a percent).
	intervalMonths := 12
	ratesPart := s
	if idx := strings.LastIndex(s, ":"); idx != -1 {
		tail := strings.TrimSpace(s[idx+1:])
		if looksLikeInterval(tail) {
			iv, err := ParseIntervalMonths(name+" interval", tail)
			if err != nil {
				return InterestSpec{}, err
			}
			intervalMonths = iv
			ratesPart = strings.TrimSpace(s[:idx])
		}
	}

	// Split rates by comma.
	chunks := strings.Split(ratesPart, ",")
	rates := make([]float64, 0, len(chunks))
	for _, c := range chunks {
		c = strings.TrimSpace(c)
		if c == "" {
			return InterestSpec{}, invalidArg("%s: empty value in interest list %q", name, raw)
		}
		if !strings.HasSuffix(c, "%") {
			return InterestSpec{}, invalidArg("%s: each interest rate must end with %% (got %q)", name, c)
		}
		numStr := strings.TrimSuffix(c, "%")
		v, err := parseFloat(numStr)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return InterestSpec{}, invalidArg("%s: interest rate must be a number (got %q)", name, c)
		}
		// Interest can be 0 or positive (or even negative in principle, but spec states float; allow >= -100)
		if v < -100 {
			return InterestSpec{}, invalidArg("%s: interest rate cannot be less than -100%% (got %q)", name, c)
		}
		rates = append(rates, v/100.0)
	}
	if len(rates) == 0 {
		return InterestSpec{}, invalidArg("%s: at least one interest rate is required", name)
	}

	// Validate list coverage: length of list * interest interval >= duration.
	if len(rates) > 1 {
		covered := len(rates) * intervalMonths
		if covered < durationMonths {
			return InterestSpec{}, invalidArg(
				"%s: %d interest rates with an interval of %d month(s) cover %d month(s), but the duration is %d month(s); provide more rates or a longer interval",
				name, len(rates), intervalMonths, covered, durationMonths,
			)
		}
	}

	return InterestSpec{Rates: rates, IntervalMonths: intervalMonths}, nil
}

func looksLikeInterval(s string) bool {
	s = strings.TrimSpace(strings.ToLower(s))
	if len(s) < 2 {
		return false
	}
	unit := s[len(s)-1]
	if unit != 'm' && unit != 'y' {
		return false
	}
	_, err := strconv.Atoi(s[:len(s)-1])
	return err == nil
}

// BuildInterestRate builds an InterestRate function from a spec.
// For a single rate it returns that rate always. For a list, it picks the rate
// based on which interest interval the month falls into (clamped to last rate).
func BuildInterestRate(spec InterestSpec) simulate.InterestRate {
	if len(spec.Rates) == 1 {
		rate := spec.Rates[0]
		return func(int, *simulate.CapitalProjectionResult) float64 { return rate }
	}
	rates := append([]float64(nil), spec.Rates...)
	interval := spec.IntervalMonths
	if interval <= 0 {
		interval = 1
	}
	return func(month int, _ *simulate.CapitalProjectionResult) float64 {
		idx := month / interval
		if idx < 0 {
			idx = 0
		}
		if idx >= len(rates) {
			idx = len(rates) - 1
		}
		return rates[idx]
	}
}

// SavingsSpec describes a parsed invest argument.
type SavingsSpec struct {
	Amount         float64
	IntervalMonths int
}

// ParseSavingsSpec parses "100" or "100:1m" / "100:1y".
func ParseSavingsSpec(name, raw string) (SavingsSpec, error) {
	s := strings.TrimSpace(raw)
	parts := strings.Split(s, ":")
	if len(parts) > 2 {
		return SavingsSpec{}, invalidArg("%s: use <amount> or <amount>:<interval> (examples: 100, 100:1m, 500:1y)", name)
	}
	amount, err := ParsePositiveFloat(name, parts[0])
	if err != nil {
		return SavingsSpec{}, err
	}
	spec := SavingsSpec{Amount: amount, IntervalMonths: 1}
	if len(parts) == 2 {
		iv, err := ParseIntervalMonths(name+" interval", parts[1])
		if err != nil {
			return SavingsSpec{}, err
		}
		spec.IntervalMonths = iv
	}
	return spec, nil
}

// WithdrawalSpec describes a parsed withdrawal argument.
type WithdrawalSpec struct {
	Mode               string // "abs" or "rel"
	Amount             float64 // absolute amount (abs mode)
	Fraction           float64 // decimal fraction (rel mode), positive; caller applies sign
	TransactionMonths  int     // how often withdrawal happens
	ReferenceMonths    int     // reference period for rel mode
}

// ParseWithdrawalSpec parses the --withdrawal argument.
// abs forms: abs:<amount>  OR  abs:<amount>:<interval>
// rel forms: rel:<percent>%  OR  rel:<percent>%:<transactionInterval>:<referenceInterval>
func ParseWithdrawalSpec(name, raw string) (WithdrawalSpec, error) {
	s := strings.TrimSpace(raw)
	parts := strings.SplitN(s, ":", 2)
	if len(parts) != 2 {
		return WithdrawalSpec{}, invalidArg("%s: must start with abs: or rel: (examples: abs:1000, abs:1000:1m, rel:4%%, rel:4%%:1m:1y)", name)
	}
	mode := strings.ToLower(strings.TrimSpace(parts[0]))
	value := strings.TrimSpace(parts[1])
	switch mode {
	case "abs":
		return parseAbsWithdrawal(name, value)
	case "rel":
		return parseRelWithdrawal(name, value)
	default:
		return WithdrawalSpec{}, invalidArg("%s: mode must be abs (fixed amount) or rel (percentage of capital), got %q", name, parts[0])
	}
}

func parseAbsWithdrawal(name, value string) (WithdrawalSpec, error) {
	// value is <amount> or <amount>:<interval>
	parts := strings.Split(value, ":")
	if len(parts) > 2 {
		return WithdrawalSpec{}, invalidArg("%s: abs format is abs:<amount> or abs:<amount>:<interval> (examples: abs:1000, abs:1000:1m)", name)
	}
	amount, err := ParsePositiveFloat(name+" amount", parts[0])
	if err != nil {
		return WithdrawalSpec{}, err
	}
	spec := WithdrawalSpec{Mode: "abs", Amount: amount, TransactionMonths: 1}
	if len(parts) == 2 {
		iv, err := ParseIntervalMonths(name+" interval", parts[1])
		if err != nil {
			return WithdrawalSpec{}, err
		}
		spec.TransactionMonths = iv
	}
	return spec, nil
}

func parseRelWithdrawal(name, value string) (WithdrawalSpec, error) {
	// value is <percent>%  OR  <percent>%:<transactionInterval>:<referenceInterval>
	// But note: <percent>% alone contains no colon.
	parts := strings.Split(value, ":")
	if len(parts) != 1 && len(parts) != 3 {
		return WithdrawalSpec{}, invalidArg("%s: rel format is rel:<percent>%% or rel:<percent>%%:<withdrawal-interval>:<reference-interval> (examples: rel:4%%, rel:4%%:1m:1y)", name)
	}
	pctStr := strings.TrimSpace(parts[0])
	if !strings.HasSuffix(pctStr, "%") {
		return WithdrawalSpec{}, invalidArg("%s: relative withdrawal must include %% (examples: rel:4%%, rel:4%%:1m:1y)", name)
	}
	numStr := strings.TrimSuffix(pctStr, "%")
	pct, err := parseFloat(numStr)
	if err != nil || pct <= 0 || math.IsNaN(pct) || math.IsInf(pct, 0) {
		return WithdrawalSpec{}, invalidArg("%s: percentage must be a number greater than 0 (got %q)", name, parts[0])
	}
	spec := WithdrawalSpec{
		Mode:              "rel",
		Fraction:          pct / 100.0,
		TransactionMonths: 1,
		ReferenceMonths:   12,
	}
	if len(parts) == 3 {
		tx, err := ParseIntervalMonths(name+" withdrawal interval", parts[1])
		if err != nil {
			return WithdrawalSpec{}, err
		}
		ref, err := ParseIntervalMonths(name+" reference interval", parts[2])
		if err != nil {
			return WithdrawalSpec{}, err
		}
		spec.TransactionMonths = tx
		spec.ReferenceMonths = ref
	}
	return spec, nil
}

// StopSpec describes a parsed stop criterion.
type StopSpec struct {
	Kind  string  // "none" or "at-capital"
	Value float64 // used for at-capital
}

// ParseStopSpec parses "none" or "at-capital:<value>".
func ParseStopSpec(name, raw string) (StopSpec, error) {
	s := strings.TrimSpace(raw)
	if strings.EqualFold(s, "none") || s == "" {
		return StopSpec{Kind: "none"}, nil
	}
	parts := strings.SplitN(s, ":", 2)
	kind := strings.ToLower(strings.TrimSpace(parts[0]))
	switch kind {
	case "at-capital":
		if len(parts) != 2 || strings.TrimSpace(parts[1]) == "" {
			return StopSpec{}, invalidArg("%s: at-capital needs a target amount (example: at-capital:1000000)", name)
		}
		v, err := parseFloat(parts[1])
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return StopSpec{}, invalidArg("%s: the target amount must be a number 0 or greater (got %q)", name, parts[1])
		}
		return StopSpec{Kind: "at-capital", Value: v}, nil
	default:
		return StopSpec{}, invalidArg("%s: unknown stop rule %q (allowed: none, at-capital:<amount>)", name, parts[0])
	}
}

// BuildStopCriterion builds the engine stop criterion for a tool.
// direction: "up" means stop when capital >= target (invest), "down" means <= (withdraw).
func BuildStopCriterion(spec StopSpec, direction string) simulate.StopCriterion {
	switch spec.Kind {
	case "at-capital":
		if direction == "down" {
			return simulate.StopLessEquals(spec.Value)
		}
		return simulate.StopGreaterEquals(spec.Value)
	default:
		return simulate.NoStop()
	}
}

// Format is the output format.
type Format string

const (
	FormatTable Format = "table"
	FormatCSV   Format = "csv"
	FormatYAML  Format = "yaml"
)

func ParseFormat(name, raw string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "table":
		return FormatTable, nil
	case "csv":
		return FormatCSV, nil
	case "yaml":
		return FormatYAML, nil
	default:
		return "", invalidArg("%s: must be one of table, csv, yaml (got %q)", name, raw)
	}
}
