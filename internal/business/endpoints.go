package business

import (
	"errors"
	"math"
	"math/rand/v2"

	"github.com/dev-andreas/clinance/internal/numeric"
	"github.com/dev-andreas/clinance/internal/projection"
	"github.com/dev-andreas/clinance/internal/stochastic"
)

// capitalHistory adapts the projection's month history to CapitalProjectionReader.
type capitalHistory []projection.CapitalProjectionMonth

func (h capitalHistory) Len() int { return len(h) }

func (h capitalHistory) Capital(month int) float64 { return h[month].Capital }

// ProjectCapital runs a capital projection using the business interfaces.
func ProjectCapital(
	startingCapital float64,
	duration int,
	transaction TransactionGenerator,
	interestRate InterestRateGenerator,
	stopCriterion Stopper,
) (projection.CapitalProjectionResult, error) {
	return projection.ProjectCapital(
		startingCapital,
		duration,
		func(month int, months []projection.CapitalProjectionMonth) float64 {
			return transaction.Amount(month, capitalHistory(months))
		},
		func(month int, months []projection.CapitalProjectionMonth) float64 {
			return interestRate.AnnualRate(month, capitalHistory(months))
		},
		func(months []projection.CapitalProjectionMonth) bool {
			return stopCriterion.ShouldStop(capitalHistory(months))
		},
	)
}

// FindTarget finds a transaction amount that, combined with startingCapital,
// reaches endingCapital after the given duration in months.
func FindTarget(
	startingCapital float64,
	endingCapital float64,
	duration int,
	transaction TransactionScheduler,
	interestRate InterestRateGenerator,
	maxIterations int,
	tolerance float64,
) (float64, projection.CapitalProjectionResult, error) {
	if startingCapital < 0 || endingCapital < 0 {
		return 0, projection.CapitalProjectionResult{}, errors.New("starting and ending capitals must be greater than 0")
	}

	transactionFunc := func(x float64) (float64, projection.CapitalProjectionResult, error) {
		res, err := ProjectCapital(
			startingCapital,
			duration,
			transaction.Transaction(x),
			interestRate,
			NoStop{},
		)
		if err != nil {
			return 0, projection.CapitalProjectionResult{}, err
		}
		lastCapital := res.Months[len(res.Months)-1].Capital
		return lastCapital - endingCapital, res, nil
	}
	diff, res, err := transactionFunc(0)
	if err != nil {
		return 0, projection.CapitalProjectionResult{}, err
	}
	if diff == 0 {
		return 0, res, nil
	}

	maxCapital := math.Max(endingCapital, startingCapital)

	return numeric.Bisect(transactionFunc, -maxCapital, maxCapital, tolerance, maxIterations)
}

func ProjectMonteCarlo(
	startingCapital float64,
	duration int,
	transaction TransactionGenerator,
	ir NormalDistInterestRate,
	sc Stopper,
	mcc stochastic.MonteCarloConfig,
) []projection.CapitalProjectionResultWithoutMonths {
	if ir.InterestRateInterval <= 0 {
		return nil
	}

	rateGen := stochastic.LogNormalGenerator(ir.Mean, ir.Stddev)
	periods := duration/ir.InterestRateInterval + 1

	results, err := stochastic.RunMonteCarlo(mcc, func(rng *rand.Rand, _ int) (projection.CapitalProjectionResultWithoutMonths, error) {
		rates := rateGen(rng, periods)
		res, err := ProjectCapital(
			startingCapital,
			duration,
			transaction,
			InterestRateArray{Rates: rates, Interval: ir.InterestRateInterval},
			sc,
		)
		if err != nil {
			return projection.CapitalProjectionResultWithoutMonths{}, err
		}
		return res.CapitalProjectionResultWithoutMonths, nil
	})
	if err != nil {
		return nil
	}

	return results
}

type FindTargetMCResult struct {
	projection.CapitalProjectionResultWithoutMonths
	Quantity float64
}

func FindTargetMC(
	startingCapital float64,
	endingCapital float64,
	duration int,
	transaction TransactionScheduler,
	ir NormalDistInterestRate,
	maxIterations int,
	tolerance float64,
	mcc stochastic.MonteCarloConfig,
) ([]FindTargetMCResult, error) {
	if ir.InterestRateInterval <= 0 {
		return nil, errors.New("invalid interest rate interval: must be greater than 0")
	}
	if duration <= 0 {
		return nil, errors.New("invalid duration: must be greater than 0")
	}

	rateGen := stochastic.LogNormalGenerator(ir.Mean, ir.Stddev)
	periods := duration/ir.InterestRateInterval + 1

	return stochastic.RunMonteCarlo(mcc, func(rng *rand.Rand, _ int) (FindTargetMCResult, error) {
		rates := rateGen(rng, periods)
		quantity, res, err := FindTarget(
			startingCapital,
			endingCapital,
			duration,
			transaction,
			InterestRateArray{Rates: rates, Interval: ir.InterestRateInterval},
			maxIterations,
			tolerance,
		)
		if err != nil {
			return FindTargetMCResult{}, err
		}
		return FindTargetMCResult{
			CapitalProjectionResultWithoutMonths: res.CapitalProjectionResultWithoutMonths,
			Quantity:                             quantity,
		}, nil
	})
}
