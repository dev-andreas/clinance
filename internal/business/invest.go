package business

import (
	"github.com/dev-andreas/clinance/internal/numeric"
	"github.com/dev-andreas/clinance/internal/projection"
)

// InterestRate describes annual effective interest rates paid every Interval
// months. A single rate is applied repeatedly; with multiple rates, the last
// one is repeated once the list is exhausted.
type InterestRate struct {
	Rates    []float64
	Interval int
}

// InvestmentWithoutQuantity describes a recurring deposit without its amount.
// Deposits are made every Interval months, and the amount grows by Increase
// (as a fraction, e.g. 0.02 for 2%) every IncreaseInterval months.
type InvestmentWithoutQuantity struct {
	Interval         int
	Increase         float64
	IncreaseInterval int
}

// Investment is a recurring deposit with an initial amount of Quantity per
// transaction, grown according to the embedded schedule.
type Investment struct {
	InvestmentWithoutQuantity
	Quantity float64
}

// ProjectInvestment simulates the capital over the given duration in months,
// applying the recurring investment and interest rate until the stop criterion
// is met.
func ProjectInvestment(
	startingCapital float64,
	duration int,
	inv Investment,
	ir InterestRate,
	sc projection.StopCriterion,
) (projection.CapitalProjectionResult, error) {
	return projection.ProjectCapital(
		startingCapital,
		duration,
		getInvestTransaction(inv),
		getInterestRate(ir),
		sc,
	)
}

func getInvestTransaction(i Investment) projection.Transaction {
	if i.Increase == 0 {
		return projection.FixedTransaction(i.Quantity, i.Interval)
	}
	return projection.FixedTransactionWithExponentialGrowth(i.Quantity, i.Interval, i.Increase, i.IncreaseInterval)
}

func getInterestRate(i InterestRate) projection.InterestRate {
	if len(i.Rates) == 1 {
		return projection.FixedInterestRate(i.Rates[0], i.Interval)
	}
	return projection.InterestRateArray(i.Rates, i.Interval)
}

// FindInvestmentTarget finds the deposit amount per transaction that, combined
// with startingCapital, reaches endingCapital after the given duration in
// months. It bisects on the amount with a given tolerance. If no deposits are
// needed to reach the target, it returns 0 and the corresponding projection.
func FindInvestmentTarget(
	startingCapital float64,
	endingCapital float64,
	duration int,
	inv InvestmentWithoutQuantity,
	ir InterestRate,
	maxIterations int,
	tolerance float64,
) (float64, *projection.CapitalProjectionResult, error) {
	investFunc := func(x float64) (float64, *projection.CapitalProjectionResult, error) {
		res, err := ProjectInvestment(
			startingCapital,
			duration,
			Investment{
				Quantity:         x,
				Interval:         inv.Interval,
				Increase:         inv.Increase,
				IncreaseInterval: inv.IncreaseInterval,
			},
			ir,
			projection.NoStop(),
		)
		if err != nil {
			return 0, nil, err
		}
		lastCapital := res.Months[len(res.Months)-1].Capital
		return lastCapital - endingCapital, &res, nil
	}

	diff, res, err := investFunc(0)
	if err != nil {
		return 0, nil, err
	}
	if diff >= 0 {
		return 0, res, nil
	}

	return numeric.Bisect(investFunc, 0, endingCapital-startingCapital, tolerance, maxIterations)
}
