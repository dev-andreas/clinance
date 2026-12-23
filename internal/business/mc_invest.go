package business

import (
	"fmt"
	"math/rand/v2"

	"github.com/dev-andreas/clinance/internal/projection"
	"github.com/dev-andreas/clinance/internal/stochastic"
)

type NormalDistInterestRate struct {
	InterestRateInterval int
	Mean                 float64
	Stddev               float64
}

func ProjectInvestmentMC(
	startingCapital float64,
	duration int,
	inv Investment,
	ir NormalDistInterestRate,
	sc projection.StopCriterion,
	mcc stochastic.MonteCarloConfig,
) []projection.CapitalProjectionResultWithoutMonths {
	if ir.InterestRateInterval <= 0 {
		return nil
	}

	rateGen := stochastic.LogNormalGenerator(ir.Mean, ir.Stddev)
	periods := duration/ir.InterestRateInterval + 1

	results, err := stochastic.RunMonteCarlo(mcc, func(rng *rand.Rand, _ int) (projection.CapitalProjectionResultWithoutMonths, error) {
		rates := rateGen(rng, periods)
		res, err := ProjectInvestment(
			startingCapital,
			duration,
			inv,
			InterestRate{Rates: rates, Interval: ir.InterestRateInterval},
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

type FindInvestmentTargetMCResult struct {
	projection.CapitalProjectionResultWithoutMonths
	Quantity float64
}

func FindInvestmentTargetMC(
	startingCapital float64,
	endingCapital float64,
	duration int,
	inv InvestmentWithoutQuantity,
	ir NormalDistInterestRate,
	maxIterations int,
	tolerance float64,
	mcc stochastic.MonteCarloConfig,
) ([]FindInvestmentTargetMCResult, error) {
	if ir.InterestRateInterval <= 0 {
		return nil, fmt.Errorf("%w: must be greater than 0", projection.ErrInvalidInterestRateInterval)
	}
	if duration <= 0 {
		return nil, fmt.Errorf("%w: must be greater than 0", projection.ErrInvalidDuration)
	}

	rateGen := stochastic.LogNormalGenerator(ir.Mean, ir.Stddev)
	periods := duration/ir.InterestRateInterval + 1

	return stochastic.RunMonteCarlo(mcc, func(rng *rand.Rand, _ int) (FindInvestmentTargetMCResult, error) {
		rates := rateGen(rng, periods)
		quantity, res, err := FindInvestmentTarget(
			startingCapital,
			endingCapital,
			duration,
			inv,
			InterestRate{Rates: rates, Interval: ir.InterestRateInterval},
			maxIterations,
			tolerance,
		)
		if err != nil {
			return FindInvestmentTargetMCResult{}, err
		}
		return FindInvestmentTargetMCResult{
			CapitalProjectionResultWithoutMonths: res.CapitalProjectionResultWithoutMonths,
			Quantity:                             quantity,
		}, nil
	})
}
