// Package solve answers "reverse" questions by driving the calc engine:
// which savings amount, or how much time, is needed to reach a target.
package solve

import (
	"errors"
	"fmt"

	"github.com/dev-andreas/finance-planner/internal/calc"
	"github.com/dev-andreas/finance-planner/internal/model"
)

// RequiredSavings finds the initial savings amount (paid every p.SavingsInterval,
// then grown by p.Increase) that makes the final balance after p.Duration equal target.
//
// p.Savings is ignored. The final balance is an affine function of the initial
// savings amount, so f(s) = f(0) + s*(f(1)-f(0)) and the answer is exact.
// If the start capital alone already reaches the target, the answer is 0.
func RequiredSavings(p model.Params, target float64) (model.Result, error) {
	p.Savings = 0
	base, err := calc.Run(p)
	if err != nil {
		return model.Result{}, err
	}
	need := target - base.Final()

	savings := 0.0
	if !calc.MeetsTarget(base.Final(), target) {
		p.Savings = 1
		unit, err := calc.Run(p)
		if err != nil {
			return model.Result{}, err
		}
		slope := unit.Final() - base.Final()
		if slope <= 0 {
			return model.Result{}, errors.New("savings have no effect with these settings (no deposit is made within the duration)")
		}
		savings = need / slope
	}

	p.Savings = savings
	res, err := calc.Run(p)
	if err != nil {
		return model.Result{}, err
	}
	res.Finding = &model.Finding{
		Key:   "required_savings",
		Label: "Required initial savings per savings interval",
		Value: savings,
		Unit:  model.UnitAmount,
	}
	return res, nil
}

// TimeToTarget finds the first month at the end of which the balance reaches
// target. p.Duration is the upper limit; if the target is not reached by then,
// an error is returned.
//
// The month is determined at month granularity: if the savings interval brings
// the balance above the target between two interest payments, that month is
// reported. The period table still contains the regular interest intervals.
func TimeToTarget(p model.Params, target float64) (model.Result, error) {
	if err := p.Validate(); err != nil {
		return model.Result{}, err
	}

	months, found, err := calc.FirstMonthReaching(p, target)
	if err != nil {
		return model.Result{}, err
	}
	if !found {
		full, err := calc.Run(p)
		if err != nil {
			return model.Result{}, err
		}
		return model.Result{}, fmt.Errorf("target %v is not reached within %d months (balance then: %.2f)",
			target, p.Duration, full.Final())
	}

	var res model.Result
	if months == 0 {
		res = model.Result{StartCapital: p.StartCapital} // already there at month 0
	} else {
		res, err = calc.Simulate(p, func(per model.Period) bool { return per.Month >= months })
		if err != nil {
			return model.Result{}, err
		}
	}

	res.Finding = &model.Finding{
		Key:   "months_to_target",
		Label: "Time to reach target",
		Value: float64(months),
		Unit:  model.UnitMonths,
	}
	return res, nil
}
