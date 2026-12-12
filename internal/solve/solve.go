// Package solve answers "reverse" questions by driving the calc engine:
// which savings amount, or how much time, is needed to reach a target.
package solve

import (
	"errors"
	"fmt"
	"math"

	"github.com/dev-andreas/clinance/internal/calc"
	"github.com/dev-andreas/clinance/internal/model"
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
// target. p.Duration is the upper limit. if the target is not reached by then,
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

// RequiredWithdrawal finds the initial withdrawal (amount or percent) that makes
// the final balance after p.Duration equal targetBalance.
//
// p.Withdrawal is ignored (treated as the unknown starting withdrawal). The
// withdrawal increase schedule is respected, so the solved value is the
// starting withdrawal. For fixed/percent-of-initial withdrawals the final balance
// is affine in the starting withdrawal. for percent-of-current it is monotonic and
// solved numerically.
func RequiredWithdrawal(p model.Params, targetBalance float64) (model.Result, error) {
	// Validate with withdrawal set to 0 (the unknown). This avoids rejecting percent mode.
	p.Withdrawal = 0
	if err := p.Validate(); err != nil {
		return model.Result{}, err
	}
	if targetBalance < 0 {
		return model.Result{}, errors.New("target balance must not be negative")
	}
	if p.StartCapital < targetBalance {
		return model.Result{}, fmt.Errorf("starting capital (%.2f) is below target balance (%.2f)", p.StartCapital, targetBalance)
	}

	// f(x) = final balance when starting withdrawal is x.
	// Use unclamped simulation so the affine solve works even when withdrawals
	// would overdraw (negative balance means "withdrew too much").
	eval := func(x float64) (float64, error) {
		q := p
		q.Withdrawal = x
		res, err := calc.RunUnclamped(q)
		if err != nil {
			return 0, err
		}
		return res.Final(), nil
	}

	base, err := eval(0)
	if err != nil {
		return model.Result{}, err
	}
	// If no withdrawals already ends up below/equal target (shouldn't given check), clamp.
	if base < targetBalance {
		return model.Result{}, fmt.Errorf("target balance %.2f is not reachable (balance without withdrawals is %.2f)", targetBalance, base)
	}

	// Try affine solve first (exact for fixed / percent-of-initial).
	unit, err := eval(1)
	if err != nil {
		return model.Result{}, err
	}
	slope := unit - base // should be negative
	solution := 0.0
	if math.Abs(slope) < 1e-12 {
		return model.Result{}, errors.New("withdrawals have no effect with these settings")
	}
	solution = (targetBalance - base) / slope
	if solution < 0 {
		solution = 0
	}

	// Verify (handles percent-of-current nonlinearity). If not close enough, bisect on unclamped.
	check, err := eval(solution)
	if err != nil {
		return model.Result{}, err
	}
	if !closeEnough(check, targetBalance) {
		solution, err = bisectWithdrawal(eval, targetBalance, 0, solution, base)
		if err != nil {
			hi := math.Max(1, solution)
			hiVal := check
			for hi < 1e12 && hiVal > targetBalance {
				hi *= 2
				hiVal, err = eval(hi)
				if err != nil {
					return model.Result{}, err
				}
			}
			solution, err = bisectWithdrawal(eval, targetBalance, 0, hi, base)
			if err != nil {
				return model.Result{}, err
			}
		}
	}

	// Refine against clamped simulation so we don't leave a small residual due to
	// end-of-interval clamping (withdrawal can't overdraw in reality).
	solution = refineClampedWithdrawal(p, targetBalance, solution)

	p.Withdrawal = solution
	res, err := calc.Run(p)
	if err != nil {
		return model.Result{}, err
	}
	label := "Required initial withdrawal per withdrawal interval"
	unitKind := model.UnitAmount
	if p.WithdrawalIsPercent {
		label = "Required initial withdrawal rate per withdrawal interval"
		unitKind = model.UnitPercent
	}
	res.Finding = &model.Finding{
		Key:   "required_withdrawal",
		Label: label,
		Value: solution,
		Unit:  unitKind,
	}
	return res, nil
}

func refineClampedWithdrawal(p model.Params, target, start float64) float64 {
	maxX := math.Inf(1)
	if p.WithdrawalIsPercent {
		maxX = 1.0
	}
	evalClamped := func(x float64) float64 {
		if x < 0 {
			x = 0
		}
		if x > maxX {
			x = maxX
		}
		q := p
		q.Withdrawal = x
		res, err := calc.Run(q)
		if err != nil {
			return math.NaN()
		}
		return res.Final()
	}
	if start < 0 {
		start = 0
	}
	if start > maxX {
		start = maxX
	}
	v := evalClamped(start)
	if math.IsNaN(v) {
		return start
	}
	if closeEnough(v, target) {
		// try to nudge up slightly to reduce positive residual to ~0 when target==0
		if target == 0 && v > 1e-6*math.Max(1, p.StartCapital) {
			lo, hi := start, math.Min(start*2, maxX)
			if hi == lo {
				hi = maxX
			}
			for i := 0; i < 80; i++ {
				mid := lo + (hi-lo)/2
				mv := evalClamped(mid)
				if math.IsNaN(mv) {
					hi = mid
					continue
				}
				if mv > 0 {
					lo = mid
				} else {
					hi = mid
				}
			}
			vh := evalClamped(hi)
			if !math.IsNaN(vh) && vh >= -1e-9*math.Max(1, p.StartCapital) && vh <= v+1e-9 {
				return hi
			}
		}
		return start
	}
	// If below target, decrease withdrawal. if above, increase withdrawal.
	lo, hi := 0.0, start
	if v < target {
		lo, hi = 0.0, start
	} else {
		lo, hi = start, start
		for i := 0; i < 80 && evalClamped(hi) > target && hi < maxX; i++ {
			hi = math.Min(hi*2, maxX)
			if hi == maxX {
				break
			}
		}
		if evalClamped(hi) > target {
			hi = maxX
		}
	}
	for i := 0; i < 100; i++ {
		mid := lo + (hi-lo)/2
		mv := evalClamped(mid)
		if math.IsNaN(mv) {
			hi = mid
			continue
		}
		if math.Abs(mv-target) <= 1e-6*math.Max(1, math.Abs(target)) {
			if target == 0 {
				lo = mid
			} else {
				return mid
			}
			continue
		}
		if mv > target {
			lo = mid
		} else {
			hi = mid
		}
	}
	if target == 0 {
		return hi
	}
	return lo + (hi-lo)/2
}

func closeEnough(a, b float64) bool {
	return math.Abs(a-b) <= 1e-6*math.Max(1, math.Abs(b))
}

func bisectWithdrawal(eval func(float64) (float64, error), target, lo, hi, loVal float64) (float64, error) {
	if hi < lo {
		hi = lo
	}
	hiVal, err := eval(hi)
	if err != nil {
		return 0, err
	}
	// ensure bracket: loVal >= target, hiVal <= target
	if loVal < target {
		return 0, fmt.Errorf("target balance %.2f is not reachable", target)
	}
	// expand hi if needed
	for hiVal > target {
		lo, loVal = hi, hiVal
		hi *= 2
		if hi > 1e12 {
			return 0, fmt.Errorf("could not bracket a withdrawal rate reaching target balance %.2f", target)
		}
		hiVal, err = eval(hi)
		if err != nil {
			return 0, err
		}
	}
	for i := 0; i < 120; i++ {
		mid := lo + (hi-lo)/2
		if mid == lo || mid == hi {
			return mid, nil
		}
		v, err := eval(mid)
		if err != nil {
			return 0, err
		}
		if closeEnough(v, target) {
			return mid, nil
		}
		if v > target {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo + (hi-lo)/2, nil
}

// WithdrawalDuration finds the first month at the end of which the balance falls
// to targetBalance or below. p.Duration is the upper limit (use a generous max,
// e.g. 120 years, to cover life expectancy plus buffer).
func WithdrawalDuration(p model.Params, targetBalance float64) (model.Result, error) {
	if err := p.Validate(); err != nil {
		return model.Result{}, err
	}
	if targetBalance < 0 {
		return model.Result{}, errors.New("target balance must not be negative")
	}
	if p.StartCapital <= targetBalance+1e-9*math.Max(1, math.Abs(targetBalance)) {
		return model.Result{StartCapital: p.StartCapital, Finding: &model.Finding{
			Key:   "months_to_depletion",
			Label: "Time until target balance is reached",
			Value: 0,
			Unit:  model.UnitMonths,
		}}, nil
	}

	months, found, err := calc.FirstMonthAtOrBelow(p, targetBalance)
	if err != nil {
		return model.Result{}, err
	}
	if !found {
		full, err := calc.Run(p)
		if err != nil {
			return model.Result{}, err
		}
		return model.Result{}, fmt.Errorf("target balance %.2f is not reached within %d months (balance then: %.2f)", targetBalance, p.Duration, full.Final())
	}

	out, err := calc.Simulate(p, func(per model.Period) bool { return per.Month >= months })
	if err != nil {
		return model.Result{}, err
	}
	out.Finding = &model.Finding{
		Key:   "months_to_depletion",
		Label: "Time until target balance is reached",
		Value: float64(months),
		Unit:  model.UnitMonths,
	}
	return out, nil
}
