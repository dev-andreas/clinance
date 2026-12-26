package business

import "math"

// CapitalProjectionReader provides read-only access to the capital at the end of each
// simulated month (index 0 holds the starting capital).
type CapitalProjectionReader interface {
	Len() int
	Capital(month int) float64
}

// TransactionGenerator returns the transaction for a
// given month, based on the capital history so far.
type TransactionGenerator interface {
	Amount(month int, history CapitalProjectionReader) float64
}

// InterestRateGenerator returns the annual effective interest rate for a given month,
// or 0 for months without an interest payment.
type InterestRateGenerator interface {
	AnnualRate(month int, history CapitalProjectionReader) float64
}

// Stopper decides whether the simulation should end given the capital
// history so far.
type Stopper interface {
	ShouldStop(history CapitalProjectionReader) bool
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

func (r FixedInterestRate) AnnualRate(month int, _ CapitalProjectionReader) float64 {
	if r.Interval != 0 && (month+1)%r.Interval == 0 {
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

func (r InterestRateArray) AnnualRate(month int, _ CapitalProjectionReader) float64 {
	if r.Interval <= 0 || len(r.Rates) == 0 {
		return 0
	}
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

// FixedTransactionSchedule schedules Transactions at a fixed interval.
type FixedTransactionSchedule struct {
	Interval int
}

func (i FixedTransactionSchedule) Transaction(amount float64) TransactionGenerator {
	return FixedTransaction{Transaction: amount, Interval: i.Interval}
}

// ExponentialTransactionSchedule schedules transactions that grow at a fixed interval.
type ExponentialTransactionSchedule struct {
	Interval       int
	Growth         float64
	GrowthInterval int
}

func (i ExponentialTransactionSchedule) Transaction(amount float64) TransactionGenerator {
	return FixedTransactionWithExponentialGrowth{
		Transaction:    amount,
		Interval:       i.Interval,
		Growth:         i.Growth,
		GrowthInterval: i.GrowthInterval,
	}
}

// FixedTransaction applies a fixed transaction per Interval.
type FixedTransaction struct {
	Transaction float64
	Interval    int
}

func (t FixedTransaction) Amount(month int, _ CapitalProjectionReader) float64 {
	return scheduledTransaction(month, t.Interval, t.Transaction, 0, 0)
}

// FixedTransactionWithExponentialGrowth applies a fixed transaction per
// Interval that grows/decays with Growth for each GrowthInterval.
type FixedTransactionWithExponentialGrowth struct {
	Transaction    float64
	Interval       int
	Growth         float64
	GrowthInterval int
}

func (t FixedTransactionWithExponentialGrowth) Amount(month int, _ CapitalProjectionReader) float64 {
	return scheduledTransaction(month, t.Interval, t.Transaction, t.Growth, t.GrowthInterval)
}

func scheduledTransaction(month, interval int, amount, growth float64, growthInterval int) float64 {
	if interval <= 0 || (month+1)%interval != 0 {
		return 0
	}
	if growth == 0 {
		return amount
	}
	if growthInterval <= 0 {
		return 0
	}

	period := month / growthInterval
	return amount * math.Pow(1+growth, float64(period))
}

// VariableTransaction applies a variable deposit/withdrawal per Interval
// relative to the capital at the start of each ReferenceInterval.
type VariableTransaction struct {
	Fraction          float64
	Interval          int
	ReferenceInterval int
}

func (t VariableTransaction) Amount(month int, history CapitalProjectionReader) float64 {
	if t.Interval != 0 && (month+1)%t.Interval != 0 {
		return 0
	}

	referenceMonth := (month / t.ReferenceInterval) * t.ReferenceInterval
	return history.Capital(referenceMonth) * t.Fraction
}

// VariableTransactionWithExponentialGrowth applies a deposit/withdrawal per
// Interval relative to the starting capital of each ReferenceInterval, growing/
// decaying with Growth for each GrowthInterval.
type VariableTransactionWithExponentialGrowth struct {
	Fraction          float64
	Interval          int
	ReferenceInterval int
	Growth            float64
	GrowthInterval    int
}

func (t VariableTransactionWithExponentialGrowth) Amount(month int, history CapitalProjectionReader) float64 {
	if (month+1)%t.Interval != 0 {
		return 0
	}

	period := month / t.GrowthInterval
	transactionFactor := math.Pow(1+t.Growth, float64(period))

	referenceMonth := (month / t.ReferenceInterval) * t.ReferenceInterval
	return history.Capital(referenceMonth) * t.Fraction * transactionFactor
}

// Stop criteria

// NoStop never stops the simulation.
type NoStop struct{}

func (NoStop) ShouldStop(_ CapitalProjectionReader) bool { return false }

// StopGreaterEquals stops once capital reaches EndingCapital.
type StopGreaterEquals struct {
	EndingCapital float64
}

func (s StopGreaterEquals) ShouldStop(history CapitalProjectionReader) bool {
	return history.Capital(history.Len()-1) >= s.EndingCapital
}

// StopLessEquals stops once capital falls to EndingCapital or below.
type StopLessEquals struct {
	EndingCapital float64
}

func (s StopLessEquals) ShouldStop(history CapitalProjectionReader) bool {
	return history.Capital(history.Len()-1) <= s.EndingCapital
}
