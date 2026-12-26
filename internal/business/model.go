package business

import (
	"errors"
	"math"
)

// CapitalHistoryReader provides read-only access to the capital at the end of each
// simulated month (index 0 holds the starting capital).
type CapitalHistoryReader interface {
	Len() int
	Capital(month int) float64
	Transaction(month int) float64
}

// TransactionGenerator returns the transaction for a
// given month, based on the capital history so far. Validate must succeed
// before Amount is called.
type TransactionGenerator interface {
	Validate() error
	Amount(month int, history CapitalHistoryReader) float64
}

// InterestRateGenerator returns the annual effective interest rate for a given month,
// or 0 for months without an interest payment. Validate must succeed before
// AnnualRate is called. 
type InterestRateGenerator interface {
	Validate() error
	AnnualRate(month int, history CapitalHistoryReader) float64
}

// Stopper decides whether the simulation should end given the capital
// history so far.
type Stopper interface {
	ShouldStop(history CapitalHistoryReader) bool
}

// TransactionScheduler describes how transactions are scheduled.
type TransactionScheduler interface {
	Transaction(amount float64) TransactionGenerator
}

type NormalDistInterestRate struct {
	InterestRateInterval int
	Mean                 float64
	Stddev               float64
}

// ### IMPLEMENTATIONS ###

// Interest rates

// FixedInterestRate applies a fixed interest rate over the entire simulation duration.
type FixedInterestRate struct {
	Rate     float64
	Interval int
}

func (r FixedInterestRate) Validate() error {
	if r.Interval <= 0 {
		return errors.New("interest rate interval must be greater than zero")
	}
	return nil
}

func (r FixedInterestRate) AnnualRate(month int, _ CapitalHistoryReader) float64 {
	if (month+1)%r.Interval == 0 {
		return r.Rate
	}
	return 0
}

// InterestRateArray applies rates in order, repeating the last rate once the
// list is exhausted.
type InterestRateArray struct {
	Rates    []float64
	Interval int
}

func (r InterestRateArray) Validate() error {
	if r.Interval <= 0 {
		return errors.New("interest rate interval must be greater than zero")
	}
	if len(r.Rates) == 0 {
		return errors.New("interest rate array must contain at least one rate")
	}
	return nil
}

func (r InterestRateArray) AnnualRate(month int, _ CapitalHistoryReader) float64 {
	if (month+1)%r.Interval == 0 {
		index := month / r.Interval
		if index >= len(r.Rates) {
			index = len(r.Rates) - 1
		}
		return r.Rates[index]
	}
	return 0
}

// Transactions

// ExponentialTransactionSchedule schedules transactions that grow at a fixed interval.
type ExponentialTransactionSchedule struct {
	Interval       int
	Growth         float64
	GrowthInterval int
}

func (i ExponentialTransactionSchedule) Transaction(amount float64) TransactionGenerator {
	return ExponentialTransaction{
		Transaction:    amount,
		Interval:       i.Interval,
		Growth:         i.Growth,
		GrowthInterval: i.GrowthInterval,
	}
}

// ExponentialTransaction applies a fixed transaction per
// Interval that grows/decays with Growth for each GrowthInterval.
type ExponentialTransaction struct {
	Transaction    float64
	Interval       int
	Growth         float64
	GrowthInterval int
}

func (t ExponentialTransaction) Validate() error {
	if t.Interval <= 0 {
		return errors.New("transaction interval must be greater than zero")
	}
	if t.Growth != 0 && t.GrowthInterval <= 0 {
		return errors.New("transaction growth interval must be greater than zero when growth is enabled")
	}
	return nil
}

func (t ExponentialTransaction) Amount(month int, _ CapitalHistoryReader) float64 {
	if (month+1)%t.Interval != 0 {
		return 0
	}
	if t.Growth == 0 {
		return t.Transaction
	}
	period := month / t.GrowthInterval
	return t.Transaction * math.Pow(1+t.Growth, float64(period))
}

// VariableTransaction applies a variable transaction per Interval
// relative to the capital at the start of each ReferenceInterval.
type VariableTransaction struct {
	Fraction          float64
	Interval          int
	ReferenceInterval int
}

func (t VariableTransaction) Validate() error {
	if t.Interval <= 0 {
		return errors.New("transaction interval must be greater than zero")
	}
	if t.ReferenceInterval <= 0 {
		return errors.New("transaction reference interval must be greater than zero")
	}
	return nil
}

func (t VariableTransaction) Amount(month int, history CapitalHistoryReader) float64 {
	if (month+1)%t.Interval != 0 {
		return 0
	}

	referenceMonth := (month / t.ReferenceInterval) * t.ReferenceInterval
	return history.Capital(referenceMonth) * t.Fraction
}

// VariableTransactionWithExponentialGrowth applies a transaction per
// Interval relative to the starting capital of each ReferenceInterval, growing/
// decaying with Growth for each GrowthInterval.
type VariableTransactionWithExponentialGrowth struct {
	Fraction          float64
	Interval          int
	ReferenceInterval int
	Growth            float64
	GrowthInterval    int
}

func (t VariableTransactionWithExponentialGrowth) Validate() error {
	if t.Interval <= 0 {
		return errors.New("transaction interval must be greater than zero")
	}
	if t.ReferenceInterval <= 0 {
		return errors.New("transaction reference interval must be greater than zero")
	}
	if t.Growth != 0 && t.GrowthInterval <= 0 {
		return errors.New("transaction growth interval must be greater than zero when growth is enabled")
	}
	return nil
}

func (t VariableTransactionWithExponentialGrowth) Amount(month int, history CapitalHistoryReader) float64 {
	if (month+1)%t.Interval != 0 {
		return 0
	}

	transactionFactor := 1.0
	if t.Growth != 0 {
		period := month / t.GrowthInterval
		transactionFactor = math.Pow(1+t.Growth, float64(period))
	}

	referenceMonth := (month / t.ReferenceInterval) * t.ReferenceInterval
	return history.Capital(referenceMonth) * t.Fraction * transactionFactor
}

// Stop criteria

// NoStop never stops the simulation.
type NoStop struct{}

func (NoStop) ShouldStop(_ CapitalHistoryReader) bool { return false }

// StopGreaterEquals stops once capital reaches EndingCapital.
type StopGreaterEquals struct {
	EndingCapital float64
}

func (s StopGreaterEquals) ShouldStop(history CapitalHistoryReader) bool {
	return history.Capital(history.Len()-1) >= s.EndingCapital
}

// StopLessEquals stops once capital falls to EndingCapital or below.
type StopLessEquals struct {
	EndingCapital float64
}

func (s StopLessEquals) ShouldStop(history CapitalHistoryReader) bool {
	return history.Capital(history.Len()-1) <= s.EndingCapital
}
