// Package calc contains the business logic. It has no knowledge of CLI or output formats.
package calc

import (
	"errors"
	"math"

	"github.com/dev-andreas/finance-planner/internal/model"
)

// Run computes the accumulated capital for every interest payment interval.
//
// Rules (simulated month by month):
//   - Savings are paid in at the END of every savings-interval month.
//   - Interest is paid at the end of each interest interval on
//     (balance at interval start + deposits made in the interval, each weighted by the
//     fraction of the interval it was invested). A deposit on the last month of the
//     interval therefore earns nothing until the next interval.
//   - The savings amount increases after the month in which an increase interval
//     ends, i.e. the new amount applies from the following month on.
func Run(p model.Params) (model.Result, error) {
	return Simulate(p, nil)
}

// Simulate is Run with an early exit: after every interest interval, stop (if non-nil)
// is called with the finished period, and returning true ends the simulation there.
// p.Duration is therefore an upper limit.
func Simulate(p model.Params, stop func(model.Period) bool) (model.Result, error) {
	res, _, err := simulate(p, stop, nil)
	return res, err
}

// FirstMonthReaching returns the first month at the end of which the balance
// reaches target. Months are 1-based; month 0 means the starting capital already
// reaches the target. found is false if the target is not reached within
// p.Duration.
//
// A month is used rather than an interest interval because deposits alone can
// bring the balance above the target between two interest payments.
func FirstMonthReaching(p model.Params, target float64) (month int, found bool, err error) {
	if err := p.Validate(); err != nil {
		return 0, false, err
	}
	if MeetsTarget(p.StartCapital, target) {
		return 0, true, nil
	}

	_, month, err = simulate(p, nil, func(m int, balance float64) bool {
		return MeetsTarget(balance, target)
	})
	if err != nil {
		return 0, false, err
	}
	return month, month != 0, nil
}

// MeetsTarget reports whether balance has reached target. It allows a small
// relative rounding error so that a value produced by solving for the target is
// not considered "not reached" because of floating-point noise.
func MeetsTarget(balance, target float64) bool {
	if balance >= target {
		return true
	}
	if math.IsNaN(target) || math.IsInf(target, 0) {
		return false
	}
	return target-balance <= 1e-9*math.Max(1, math.Abs(target))
}

// simulate is the shared engine. monthStop, if non-nil, is called at the end of
// every month once that month's balance is final; returning true stops there.
func simulate(p model.Params, stop func(model.Period) bool, monthStop func(int, float64) bool) (model.Result, int, error) {
	if err := p.Validate(); err != nil {
		return model.Result{}, 0, err
	}

	length := int(p.InterestInterval)
	n := p.Periods()

	balance := p.StartCapital
	contributed := p.StartCapital
	deposit := p.Savings

	res := model.Result{StartCapital: p.StartCapital, Periods: make([]model.Period, 0, n)}

	for i := range n {
		var deposits, weighted float64

		for k := 1; k <= length; k++ {
			month := i*length + k
			if month%int(p.SavingsInterval) == 0 {
				deposits += deposit
				weighted += deposit * float64(length-k) / float64(length)
			}
			if p.Increase.Kind != model.IncreaseNone && month%int(p.Increase.Interval) == 0 {
				deposit = p.Increase.Apply(deposit)
			}

			// Interest is only credited at the end of the interest interval.
			// Until then the balance is the opening balance plus deposits so far.
			if k < length && monthStop != nil && monthStop(month, balance+deposits) {
				return res, month, nil
			}
		}

		rate := p.Rate.At(i)
		interest := (balance + weighted) * rate
		balance += deposits + interest
		contributed += deposits
		if math.IsNaN(balance) || math.IsInf(balance, 0) {
			return model.Result{}, 0, errors.New("calculation produced a non-finite balance")
		}

		period := model.Period{
			Index:         i + 1,
			Month:         (i + 1) * length,
			Rate:          rate,
			Deposits:      deposits,
			Interest:      interest,
			Contributions: contributed,
			Balance:       balance,
		}
		res.Periods = append(res.Periods, period)

		endMonth := (i + 1) * length
		if monthStop != nil && monthStop(endMonth, balance) {
			return res, endMonth, nil
		}
		if stop != nil && stop(period) {
			return res, endMonth, nil
		}
	}
	return res, 0, nil
}
