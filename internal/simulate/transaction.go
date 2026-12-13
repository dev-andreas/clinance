package simulate

import (
	"math"
)

// FixedTransaction applies a fixed deposit/withdrawal per transactionInterval.
func FixedTransaction(transaction float64, transactionInterval int) Transaction {
	return func(month int, sr *SimulationResult) float64 {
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
	return func(month int, sr *SimulationResult) float64 {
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
	return func(month int, sr *SimulationResult) float64 {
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
	return func(month int, sr *SimulationResult) float64 {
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
