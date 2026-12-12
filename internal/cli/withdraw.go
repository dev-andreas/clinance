package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/dev-andreas/clinance/internal/model"
)

type WithdrawalConfig struct {
	Params model.Params
	Output OutputConfig
}

type WithdrawalDurationConfig struct {
	Params        model.Params
	TargetBalance float64
	Output        OutputConfig
}

type RequiredWithdrawalConfig struct {
	Params        model.Params
	TargetBalance float64
	Output        OutputConfig
}

var withdrawalBasisNames = []string{"initial", "current"}

const (
	withdrawalUsage                 = "amount withdrawn at the end of every withdrawal interval: a fixed amount such as 1000, or a percentage such as 4%"
	withdrawalModeUsage             = "withdrawal type: provide a percentage such as 4% to solve for a percentage, or an amount such as 0 to solve for a fixed amount"
	withdrawalIntervalUsage         = "interval at which withdrawals are made"
	withdrawalBasisUsage            = "meaning of the withdrawal percentage: initial applies it to the starting capital, current to the current balance"
	withdrawalIncreaseUsage         = "increase of the withdrawal amount at each withdrawal-increase-interval: a fixed amount such as 100, or a percentage of the current amount such as 2%"
	withdrawalIncreaseIntervalUsage = "interval at which the withdrawal increase is applied"
	interestFactorUsage             = "for percentage withdrawals: add this multiple of the annual interest rate to the withdrawal percentage"
	withdrawalDurationUsage         = "withdrawal duration in months or years, e.g. 30y or 360m. Must be a multiple of the interest interval"
)

func parseWithdrawal(s string) (amount float64, isPercent bool, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false, fmt.Errorf("withdrawal is required")
	}
	if strings.HasSuffix(s, "%") {
		v, err := parsePercent(s)
		if err != nil {
			return 0, false, err
		}
		return v, true, nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false, fmt.Errorf("invalid withdrawal %q", s)
	}
	return v, false, nil
}

func parseWithdrawalBasis(s string) (model.WithdrawalBasis, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "initial":
		return model.WithdrawalBasisInitial, nil
	case "current":
		return model.WithdrawalBasisCurrent, nil
	default:
		return model.WithdrawalBasisInitial, fmt.Errorf("invalid withdrawal basis %q (use one of %s)", s, strings.Join(withdrawalBasisNames, ", "))
	}
}

func applyWithdrawalCommon(p *model.Params, withdrawal, withdrawalInterval, basis, increase, increaseInterval, interestFactor string) error {
	var err error
	p.Withdrawal, p.WithdrawalIsPercent, err = parseWithdrawal(withdrawal)
	if err != nil {
		return fmt.Errorf("-withdrawal: %w", err)
	}
	p.WithdrawalInterval, err = parseMonths(withdrawalInterval)
	if err != nil {
		return fmt.Errorf("-withdrawal-interval: %w", err)
	}
	p.WithdrawalBasis, err = parseWithdrawalBasis(basis)
	if err != nil {
		return fmt.Errorf("-withdrawal-basis: %w", err)
	}
	if !p.WithdrawalIsPercent && strings.TrimSpace(basis) != "" {
		if strings.ToLower(strings.TrimSpace(basis)) == "current" {
			return fmt.Errorf("-withdrawal-basis can only be used with a percentage withdrawal")
		}
	}
	incInterval, err := parseMonths(increaseInterval)
	if err != nil {
		return fmt.Errorf("-withdrawal-increase-interval: %w", err)
	}
	p.WithdrawalIncrease, err = parseIncrease(increase, incInterval)
	if err != nil {
		return fmt.Errorf("-withdrawal-increase: %w", err)
	}
	p.WithdrawalInterestFactor = 0
	if strings.TrimSpace(interestFactor) != "" {
		f, err := strconv.ParseFloat(strings.TrimSpace(interestFactor), 64)
		if err != nil {
			return fmt.Errorf("-interest-factor: invalid number %q", interestFactor)
		}
		p.WithdrawalInterestFactor = f
	}
	// Withdrawal mode: no savings.
	p.Savings = 0
	p.Increase = model.Increase{}
	return nil
}

func ParseWithdraw(args []string, stderr io.Writer) (WithdrawalConfig, error) {
	fs := newFlagSet("withdraw", "Show how capital depletes with periodic withdrawals.", stderr)
	var c Common
	c.RegisterRequired(fs)
	withdrawal := fs.RequiredString("withdrawal", withdrawalUsage)
	duration := fs.RequiredString("duration", withdrawalDurationUsage)
	c.RegisterOptional(fs)
	withdrawalInterval := fs.OptionalInterval("withdrawal-interval", "monthly", withdrawalIntervalUsage)
	basis := fs.OptionalEnum("withdrawal-basis", "initial", withdrawalBasisUsage, withdrawalBasisNames)
	increase := fs.OptionalString("withdrawal-increase", "0", withdrawalIncreaseUsage)
	increaseInterval := fs.OptionalInterval("withdrawal-increase-interval", "yearly", withdrawalIncreaseIntervalUsage)
	interestFactor := fs.OptionalString("interest-factor", "0", interestFactorUsage)
	if err := fs.Parse(args); err != nil {
		return WithdrawalConfig{}, err
	}
	p, out, err := c.Base()
	if err != nil {
		return WithdrawalConfig{}, err
	}
	if err := applyWithdrawalCommon(&p, *withdrawal, *withdrawalInterval, *basis, *increase, *increaseInterval, *interestFactor); err != nil {
		return WithdrawalConfig{}, err
	}
	if p.Duration, err = requireMonths("duration", *duration); err != nil {
		return WithdrawalConfig{}, err
	}
	if err := p.Validate(); err != nil {
		return WithdrawalConfig{}, err
	}
	return WithdrawalConfig{Params: p, Output: out}, nil
}

func ParseWithdrawalDuration(args []string, stderr io.Writer) (WithdrawalDurationConfig, error) {
	fs := newFlagSet("withdrawal-duration", "Compute how long capital lasts with a given withdrawal plan.", stderr)
	var c Common
	c.RegisterRequired(fs)
	withdrawal := fs.RequiredString("withdrawal", withdrawalUsage)
	c.RegisterOptional(fs)
	withdrawalInterval := fs.OptionalInterval("withdrawal-interval", "monthly", withdrawalIntervalUsage)
	basis := fs.OptionalEnum("withdrawal-basis", "initial", withdrawalBasisUsage, withdrawalBasisNames)
	increase := fs.OptionalString("withdrawal-increase", "0", withdrawalIncreaseUsage)
	increaseInterval := fs.OptionalInterval("withdrawal-increase-interval", "yearly", withdrawalIncreaseIntervalUsage)
	interestFactor := fs.OptionalString("interest-factor", "0", interestFactorUsage)
	target := fs.OptionalFloat64("target-balance", 0,
		"capital at which to stop the calculation. 0 means continue until the capital is depleted")
	maxDuration := fs.OptionalString("max-duration", "120y",
		"give up if the target is not reached within this time")
	if err := fs.Parse(args); err != nil {
		return WithdrawalDurationConfig{}, err
	}
	p, out, err := c.Base()
	if err != nil {
		return WithdrawalDurationConfig{}, err
	}
	if err := applyWithdrawalCommon(&p, *withdrawal, *withdrawalInterval, *basis, *increase, *increaseInterval, *interestFactor); err != nil {
		return WithdrawalDurationConfig{}, err
	}
	limit, err := parseMonths(*maxDuration)
	if err != nil {
		return WithdrawalDurationConfig{}, fmt.Errorf("-max-duration: %w", err)
	}
	p.Duration = limit - limit%p.InterestInterval
	if p.Duration == 0 {
		return WithdrawalDurationConfig{}, fmt.Errorf("-max-duration must be at least one interest interval")
	}
	if *target < 0 {
		return WithdrawalDurationConfig{}, fmt.Errorf("-target-balance must not be negative")
	}
	if err := p.Validate(); err != nil {
		return WithdrawalDurationConfig{}, err
	}
	return WithdrawalDurationConfig{Params: p, TargetBalance: *target, Output: out}, nil
}

func ParseRequiredWithdrawal(args []string, stderr io.Writer) (RequiredWithdrawalConfig, error) {
	fs := newFlagSet("required-withdrawal", "Compute the initial withdrawal needed to end at a target balance after a given time.", stderr)
	var c Common
	c.RegisterRequired(fs)
	duration := fs.RequiredString("duration", withdrawalDurationUsage)
	c.RegisterOptional(fs)
	withdrawalMode := fs.OptionalString("withdrawal", "0%", withdrawalModeUsage)
	withdrawalInterval := fs.OptionalInterval("withdrawal-interval", "monthly", withdrawalIntervalUsage)
	basis := fs.OptionalEnum("withdrawal-basis", "initial", withdrawalBasisUsage, withdrawalBasisNames)
	increase := fs.OptionalString("withdrawal-increase", "0", withdrawalIncreaseUsage)
	increaseInterval := fs.OptionalInterval("withdrawal-increase-interval", "yearly", withdrawalIncreaseIntervalUsage)
	interestFactor := fs.OptionalString("interest-factor", "0", interestFactorUsage)
	target := fs.OptionalFloat64("target-balance", 0,
		"capital to have at the end of the duration")
	if err := fs.Parse(args); err != nil {
		return RequiredWithdrawalConfig{}, err
	}
	p, out, err := c.Base()
	if err != nil {
		return RequiredWithdrawalConfig{}, err
	}
	// The value of -withdrawal only selects the mode. the value itself is solved for.
	_, isPercent, err := parseWithdrawal(*withdrawalMode)
	if err != nil {
		return RequiredWithdrawalConfig{}, fmt.Errorf("-withdrawal: %w", err)
	}
	modeValue := "0"
	if isPercent {
		modeValue = "0%"
	}
	if err := applyWithdrawalCommon(&p, modeValue, *withdrawalInterval, *basis, *increase, *increaseInterval, *interestFactor); err != nil {
		return RequiredWithdrawalConfig{}, err
	}
	if p.Duration, err = requireMonths("duration", *duration); err != nil {
		return RequiredWithdrawalConfig{}, err
	}
	if *target < 0 {
		return RequiredWithdrawalConfig{}, fmt.Errorf("-target-balance must not be negative")
	}
	if err := p.Validate(); err != nil {
		return RequiredWithdrawalConfig{}, err
	}
	return RequiredWithdrawalConfig{Params: p, TargetBalance: *target, Output: out}, nil
}
