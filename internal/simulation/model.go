package simulation

import (
	"errors"
	"math"
)

var (
	// ErrInvalidDuration indicates that the simulation duration is not valid.
	ErrInvalidDuration = errors.New("invalid duration")
	// ErrInvalidInterestRateInterval indicates that the interest interval is not valid.
	ErrInvalidInterestRateInterval = errors.New("invalid interest rate interval")
)

type InterestRate = func(int, *CapitalProjectionResult) float64
type Transaction = func(int, *CapitalProjectionResult) float64
type StopCriterion = func(*CapitalProjectionResult) bool

// Interest rate helpers 

// FixedInterestRate applies a fixed interest rate over the entire simulation duration.
func FixedInterestRate(rate float64, interval int) InterestRate {
	return func(month int, _ *CapitalProjectionResult) float64 {
		if (month+1)%interval == 0 {
			return rate
		}
		return 0
	}
}

func InterestRateArray(rates []float64, interval int) InterestRate {
	return func(month int, _ *CapitalProjectionResult) float64 {
		if (month+1)%interval == 0 {
			index := month / interval
			if index >= len(rates) {
				index = len(rates) - 1
			}
			return rates[index]
		}
		return 0
	}
}

// Transaction helpers 

// FixedTransaction applies a fixed deposit/withdrawal per transactionInterval.
func FixedTransaction(transaction float64, transactionInterval int) Transaction {
	return func(month int, _ *CapitalProjectionResult) float64 {
		if (month+1)%transactionInterval == 0 {
			return transaction
		}
		return 0
	}
}

// FixedTransactionWithExponentialGrowth applies a fixed deposit/withdrawal per transactionInterval.
// This transaction grows/decays with the factor transactionGrowth for each transactionGrowthInterval.
func FixedTransactionWithExponentialGrowth(
	initialTransaction float64,
	transactionInterval int,
	transactionGrowth float64,
	transactionGrowthInterval int,
) Transaction {
	return func(month int, _ *CapitalProjectionResult) float64 {
		if (month+1)%transactionInterval != 0 {
			return 0
		}

		t := month / transactionGrowthInterval
		transactionFactor := math.Pow(1+transactionGrowth, float64(t))
		return initialTransaction * transactionFactor
	}
}

// VariableTransaction applies a variable deposit/withdrawal per transactionInterval
// relative to the capital of the month of the current referenceInterval.
func VariableTransaction(
	transactionFraction float64,
	transactionInterval int,
	referenceInterval int,
) Transaction {
	return func(month int, sr *CapitalProjectionResult) float64 {
		if (month+1)%transactionInterval != 0 {
			return 0
		}

		referenceMonth := sr.Months[(month/referenceInterval)*referenceInterval]
		referenceCapital := referenceMonth.Capital
		return referenceCapital * transactionFraction
	}
}

// VariableTransactionWithExponentialGrowth applies a deposit/withdrawal per transactionInterval
// relative to the starting capital of the current referenceInterval.
// This transaction grows/decays with the factor transactionGrowth for each transactionGrowthInterval.
func VariableTransactionWithExponentialGrowth(
	transactionFraction float64,
	transactionInterval int,
	referenceInterval int,
	transactionGrowth float64,
	transactionGrowthInterval int,
) Transaction {
	return func(month int, sr *CapitalProjectionResult) float64 {
		if (month+1)%transactionInterval != 0 {
			return 0
		}

		t := month / transactionGrowthInterval
		transactionFactor := math.Pow(1+transactionGrowth, float64(t))

		referenceMonth := sr.Months[(month/referenceInterval)*referenceInterval]
		referenceCapital := referenceMonth.Capital
		return referenceCapital * transactionFraction * transactionFactor
	}
}

// Stop criterion helpers

// NoStop returns a stop criterion that never stops the simulation.
func NoStop() StopCriterion {
	return func(_ *CapitalProjectionResult) bool { return false }
}

// StopGreaterEquals returns a stop criterion that stops once capital reaches endingCapital.
func StopGreaterEquals(endingCapital float64) StopCriterion {
	return func(sr *CapitalProjectionResult) bool {
		return sr.Months[len(sr.Months)-1].Capital >= endingCapital
	}
}

func StopLessEquals(endingCapital float64) StopCriterion {
	return func(sr *CapitalProjectionResult) bool {
		return sr.Months[len(sr.Months)-1].Capital <= endingCapital
	}
}
