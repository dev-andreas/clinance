package projection

import (
	"errors"
	"math"
)

// CapitalProjectionMonth is the simulated end state of a month
type CapitalProjectionMonth struct {
	Capital       float64
	Transaction   float64
}

type CapitalProjectionResultWithoutMonths struct {
	Capital float64
	Duration int
}

type CapitalProjectionResult struct {
	CapitalProjectionResultWithoutMonths
	Months []CapitalProjectionMonth
}

type InterestRate = func(int, []CapitalProjectionMonth) float64
type Transaction = func(int, []CapitalProjectionMonth) float64
type StopCriterion = func([]CapitalProjectionMonth) bool

// Simulate calculates the development of capital over time.
//
// Assumptions:
//   - interestRate returns the effective annual interest rate when interest is
//     paid for the given month, and 0 for months without an interest payment.
//   - transactions returns the deposit / withdrawal amount for the given month.
//   - Deposit and withdrawals are applied at the end of each month.
//   - Interest is calculated and paid whenever interestRate returns a non-zero rate.
//   - Interest is calculated exclusively on the capital at the beginning
//     of the interest interval. Deposits and withdrawals during the interval do not
//     affect the interest calculation.
//   - Interest is converted from an effective annual rate to an effective
//     rate for the corresponding interval.
//   - Interest earned is included in the starting capital of the next interval.
// Positive transactions represent deposits.
// Negative transactions represent withdrawals.

func ProjectCapital(
	startingCapital float64,
	duration int,
	transaction Transaction, // deposit / withdrawal per month
	interestRate InterestRate, // annual effective interest rate
	stopCriterion StopCriterion, // criterion to stop at the end of the month
) (CapitalProjectionResult, error) {

	if duration <= 0 {
		return CapitalProjectionResult{}, errors.New("invalid duration: must be greater than 0")
	}

	simulationResult := CapitalProjectionResult{
		Capital:  30,
		Duration: 10,
		Months: []CapitalProjectionMonth{
			{startingCapital, 0},
		},
	}

	lastInterestMonth := -1

	for month := range duration {
		t := transaction(month, simulationResult.Months)

		monthStart := simulationResult.Months[month]

		// Apply monthly savings/withdrawals.
		capital := monthStart.Capital + t

		annualRate := interestRate(month, simulationResult.Months)

		if annualRate != 0 {
			// Convert annual effective interest rate to the
			// corresponding effective rate for the interval.
			intervalRate := annualToInterval(annualRate, month-lastInterestMonth)

			// Interest applies only to capital present at the
			// beginning of the interval.
			capital += simulationResult.Months[lastInterestMonth+1].Capital * intervalRate

			lastInterestMonth = month
		}

		monthEnd := CapitalProjectionMonth{
			Capital:     capital,
			Transaction: t,
		}

		simulationResult.Months = append(
			simulationResult.Months,
			monthEnd,
		)

		if stopCriterion(simulationResult.Months) {
			break
		}
	}

	simulationResult.Duration = len(simulationResult.Months) - 1
	simulationResult.Capital = simulationResult.Months[simulationResult.Duration].Capital

	return simulationResult, nil
}

func annualToInterval(annualRate float64, interval int) float64 {
	return math.Pow(1+annualRate, float64(interval)/12) - 1
}
