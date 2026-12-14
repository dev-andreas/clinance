package simulate

import (
	"errors"
	"fmt"
	"math"
)

var (
	// ErrInvalidDuration indicates that the simulation duration is not valid.
	ErrInvalidDuration = errors.New("invalid duration")
	// ErrInvalidInterestRateInterval indicates that the interest interval is not valid.
	ErrInvalidInterestRateInterval = errors.New("invalid interest rate interval")
)

// SimulationMonth is the simulated end state of a month
type SimulationMonth struct {
	Capital       float64
	DepositSum    float64
	WithdrawalSum float64
}

type SimulationResult struct {
	Months []SimulationMonth
}

type InterestRate = func(int, *SimulationResult) float64
type Transaction = func(int, *SimulationResult) float64
type StopCriterion = func(*SimulationResult) bool

// Simulate calculates the development of capital over time.
//
// Assumptions:
//   - interestRate returns the effective annual interest rate for the given month.
//   - interestRateInterval specifies the number of months between interest payments.
//   - transactions returns the deposit / withdrawal amount for the given month.
//   - Deposit and withdrawals are applied at the end of each month.
//   - Interest is calculated and paid only at the end of each interestRateInterval.
//   - Interest is calculated exclusively on the capital at the beginning
//     of the interestRateInterval. Deposits and withdrawals during the interval do not
//     affect the interest calculation.
//   - Interest is converted from an effective annual rate to an effective
//     rate for the corresponding interval.
//   - Interest earned is included in the starting capital of the next interval.
// Positive transactions represent deposits.
// Negative transactions represent withdrawals.

func Simulate(
	startingCapital float64,
	duration int,
	transaction Transaction, // deposit / withdrawal per month
	interestRate InterestRate, // annual effective interest rate
	interestRateInterval int, // multiple of a month
	stopCriterion StopCriterion, // criterion to stop at the end of the month
) (SimulationResult, error) {

	if duration <= 0 {
		return SimulationResult{}, fmt.Errorf("%w: must be greater than 0", ErrInvalidDuration)
	}

	if interestRateInterval <= 0 {
		return SimulationResult{}, fmt.Errorf("%w: must be greater than 0", ErrInvalidInterestRateInterval)
	}

	simulationResult := SimulationResult{
		Months: []SimulationMonth{
			{startingCapital, 0, 0},
		},
	}

	// Capital at the beginning of the current interest interval.
	intervalStartingCapital := startingCapital

	for month := range duration {
		t := transaction(month, &simulationResult)

		monthStart := simulationResult.Months[month]

		depositSum := monthStart.DepositSum + math.Max(0, t)
		withdrawalSum := monthStart.WithdrawalSum - math.Min(0, t)

		// Apply monthly savings/withdrawals.
		capital := monthStart.Capital + t

		// Pay interest only at the end of the interval.
		if (month+1)%interestRateInterval == 0 {
			annualRate := interestRate(month, &simulationResult)

			// Convert annual effective interest rate to the
			// corresponding effective rate for the interval.
			intervalRate := AnnualToInterval(annualRate, interestRateInterval)

			// Interest applies only to capital present at the
			// beginning of the interval.
			capital += intervalStartingCapital * intervalRate

			// Start the next interval with the resulting capital.
			intervalStartingCapital = capital
		}

		monthEnd := SimulationMonth{
			Capital:       capital,
			DepositSum:    depositSum,
			WithdrawalSum: withdrawalSum,
		}

		simulationResult.Months = append(
			simulationResult.Months,
			monthEnd,
		)

		if stopCriterion(&simulationResult) {
			break
		}
	}

	return simulationResult, nil
}

func AnnualToInterval(annualRate float64, interval int) float64 {
	return math.Pow(1+annualRate, float64(interval)/12) - 1
}
