package business

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/dev-andreas/clinance/internal/numeric"
	"github.com/dev-andreas/clinance/internal/projection"
	"github.com/dev-andreas/clinance/internal/stochastic"
)

// capitalHistory adapts the projection's month history to CapitalHistoryReader.
type capitalHistory []projection.CapitalProjectionMonth

func (h capitalHistory) Len() int { return len(h) }

func (h capitalHistory) Capital(month int) float64 { return h[month].Capital }

func (h capitalHistory) Transaction(month int) float64 { return h[month].Transaction }

// ProjectCapital runs a capital projection using the business interfaces.
func ProjectCapital(
	startingCapital float64,
	duration int,
	transaction TransactionGenerator,
	interestRate InterestRateGenerator,
	stopCriterion Stopper,
) (CapitalHistoryReader, error) {
	if err := transaction.Validate(); err != nil {
		return nil, fmt.Errorf("invalid transaction generator: %w", err)
	}
	if err := interestRate.Validate(); err != nil {
		return nil, fmt.Errorf("invalid interest rate generator: %w", err)
	}

	res, err := projection.ProjectCapital(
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

	if err != nil {
		return nil, err
	}
	return capitalHistory(res), nil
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
) (float64, CapitalHistoryReader, error) {
	if startingCapital < 0 || endingCapital < 0 {
		return 0, nil, errors.New("starting and ending capitals must be greater than 0")
	}

	transactionFunc := func(x float64) (float64, CapitalHistoryReader, error) {
		res, err := ProjectCapital(
			startingCapital,
			duration,
			transaction.Transaction(x),
			interestRate,
			NoStop{},
		)
		if err != nil {
			return 0, res, err
		}
		lastCapital := res.Capital(res.Len() - 1)
		return lastCapital - endingCapital, res, nil
	}
	diff, res, err := transactionFunc(0)
	if err != nil {
		return 0, nil, err
	}
	if diff == 0 {
		return 0, res, nil
	}

	maxCapital := math.Max(endingCapital, startingCapital)

	return numeric.Bisect(transactionFunc, -maxCapital, maxCapital, tolerance, maxIterations)
}

type ProjectMonteCarloTrial struct {
	Duration      int
	EndingCapital float64
}

func ProjectMonteCarlo(
	startingCapital float64,
	duration int,
	transaction TransactionGenerator,
	ir NormalDistInterestRate,
	sc Stopper,
	mcc stochastic.MonteCarloConfig,
) ([]ProjectMonteCarloTrial, error) {
	if ir.InterestRateInterval <= 0 {
		return nil, errors.New("interest rate interval must be higher than zero")
	}

	rateGen := stochastic.LogNormalGenerator(ir.Mean, ir.Stddev)
	periods := duration/ir.InterestRateInterval + 1

	results, err := stochastic.RunMonteCarlo(mcc, func(rng *rand.Rand, _ int) (ProjectMonteCarloTrial, error) {
		rates := rateGen(rng, periods)
		res, err := ProjectCapital(
			startingCapital,
			duration,
			transaction,
			InterestRateArray{Rates: rates, Interval: ir.InterestRateInterval},
			sc,
		)
		if err != nil {
			return ProjectMonteCarloTrial{}, err
		}
		return ProjectMonteCarloTrial{
			Duration:      res.Len() - 1,
			EndingCapital: res.Capital(res.Len() - 1),
		}, nil
	})
	if err != nil {
		return nil, err
	}

	return results, nil
}

func FindTargetMonteCarlo(
	startingCapital float64,
	endingCapital float64,
	duration int,
	transaction TransactionScheduler,
	ir NormalDistInterestRate,
	maxIterations int,
	tolerance float64,
	mcc stochastic.MonteCarloConfig,
) ([]float64, error) {
	if ir.InterestRateInterval <= 0 {
		return nil, errors.New("invalid interest rate interval: must be greater than 0")
	}
	if duration <= 0 {
		return nil, errors.New("invalid duration: must be greater than 0")
	}

	rateGen := stochastic.LogNormalGenerator(ir.Mean, ir.Stddev)
	periods := duration/ir.InterestRateInterval + 1

	return stochastic.RunMonteCarlo(mcc, func(rng *rand.Rand, _ int) (float64, error) {
		rates := rateGen(rng, periods)
		quantity, _, err := FindTarget(
			startingCapital,
			endingCapital,
			duration,
			transaction,
			InterestRateArray{Rates: rates, Interval: ir.InterestRateInterval},
			maxIterations,
			tolerance,
		)
		if err != nil {
			return 0, err
		}
		return quantity, nil
	})
}
