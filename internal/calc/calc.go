// Package calc contains the business logic. It has no knowledge of CLI or output formats.
package calc

import "github.com/dev-andreas/finance-planner/internal/model"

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
	if err := p.Validate(); err != nil {
		return model.Result{}, err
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
		}

		rate := p.Rate.At(i)
		interest := (balance + weighted) * rate
		balance += deposits + interest
		contributed += deposits

		res.Periods = append(res.Periods, model.Period{
			Index:         i + 1,
			Month:         (i + 1) * length,
			Rate:          rate,
			Deposits:      deposits,
			Interest:      interest,
			Contributions: contributed,
			Balance:       balance,
		})
	}
	return res, nil
}