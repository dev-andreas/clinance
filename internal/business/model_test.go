package business

import (
	"math"
	"strings"
	"testing"

	"github.com/dev-andreas/clinance/internal/projection"
)

func assertAlmostEqual(t *testing.T, got, want float64) {
	t.Helper()

	const tolerance = 0.0001

	if math.Abs(got-want) > tolerance {
		t.Errorf("got %.6f, want %.6f", got, want)
	}
}

func TestFixedInterestRateReturnsRateForEveryMonth(t *testing.T) {
	const rate = 0.0375

	interestRate := FixedInterestRate{Rate: rate, Interval: 1}
	if err := interestRate.Validate(); err != nil {
		t.Fatalf("invalid test interest rate: %v", err)
	}

	for _, month := range []int{0, 1, 11, 12, 120} {
		if got := interestRate.AnnualRate(month, nil); got != rate {
			t.Errorf("month %d: got %v, want %v", month, got, rate)
		}
	}
}

func TestFixedInterestRateReturnsRateForEveryThreeMonths(t *testing.T) {
	const rate = 0.0375

	interestRate := FixedInterestRate{Rate: rate, Interval: 3}
	if err := interestRate.Validate(); err != nil {
		t.Fatalf("invalid test interest rate: %v", err)
	}

	for _, month := range []int{0, 1, 3, 4, 6, 7} {
		if got := interestRate.AnnualRate(month, nil); got != 0 {
			t.Errorf("month %d: got %v, want %v", month, got, rate)
		}
	}

	for _, month := range []int{2, 5, 8} {
		if got := interestRate.AnnualRate(month, nil); got != rate {
			t.Errorf("month %d: got %v, want %v", month, got, rate)
		}
	}
}

func TestProjectCapitalRejectsInvalidGenerators(t *testing.T) {
	tests := []struct {
		name          string
		transaction   TransactionGenerator
		interestRate  InterestRateGenerator
		wantErrorText string
	}{
		{
			name:          "zero transaction interval",
			transaction:   ExponentialTransaction{Transaction: 100},
			interestRate:  FixedInterestRate{Rate: 0, Interval: 1},
			wantErrorText: "transaction interval",
		},
		{
			name:          "zero growth interval with growth",
			transaction:   ExponentialTransaction{Transaction: 100, Interval: 1, Growth: 0.1},
			interestRate:  FixedInterestRate{Rate: 0, Interval: 1},
			wantErrorText: "transaction growth interval",
		},
		{
			name:          "zero reference interval",
			transaction:   VariableTransaction{Fraction: 0.1, Interval: 1},
			interestRate:  FixedInterestRate{Rate: 0, Interval: 1},
			wantErrorText: "transaction reference interval",
		},
		{
			name:          "zero growth interval with variable growth",
			transaction:   VariableTransactionWithExponentialGrowth{Fraction: 0.1, Interval: 1, ReferenceInterval: 1, Growth: 0.1},
			interestRate:  FixedInterestRate{Rate: 0, Interval: 1},
			wantErrorText: "transaction growth interval",
		},
		{
			name:          "zero interest interval",
			transaction:   ExponentialTransaction{Interval: 1},
			interestRate:  FixedInterestRate{Rate: 0.1},
			wantErrorText: "interest rate interval",
		},
		{
			name:          "empty interest rate array",
			transaction:   ExponentialTransaction{Interval: 1},
			interestRate:  InterestRateArray{Interval: 1},
			wantErrorText: "must contain at least one rate",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ProjectCapital(1000, 12, tt.transaction, tt.interestRate, NoStop{})
			if err == nil {
				t.Fatal("expected invalid generator configuration to fail")
			}
			if result != nil {
				t.Fatal("expected no result for invalid generator configuration")
			}
			if !strings.Contains(err.Error(), tt.wantErrorText) {
				t.Errorf("error = %q, want it to contain %q", err, tt.wantErrorText)
			}
		})
	}
}

func TestFixedInterestRateWithSimulation(t *testing.T) {
	result, err := ProjectCapital(
		1000,
		12,
		ExponentialTransaction{Transaction: 0, Interval: 1},
		FixedInterestRate{Rate: 0.06, Interval: 12},
		NoStop{},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Len() != 13 {
		t.Fatalf("got %d months, want 13", result.Len())
	}

	assertAlmostEqual(t, result.Capital(12), 1060)
}

func TestFixedInterestRateWithSimulationTwoYears(t *testing.T) {
	result, err := ProjectCapital(
		1000,
		24,
		ExponentialTransaction{Transaction: 0, Interval: 1},
		FixedInterestRate{Rate: 0.06, Interval: 12},
		NoStop{},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Len() != 25 {
		t.Fatalf("got %d months, want 25", result.Len())
	}

	assertAlmostEqual(t, result.Capital(24), 1123.6)
}

func TestNoStop(t *testing.T) {
	stop := NoStop{}

	tests := []struct {
		name     string
		capitals []float64
	}{
		{name: "empty result"},
		{name: "zero capital", capitals: []float64{0}},
		{name: "large capital", capitals: []float64{1e12}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if stop.ShouldStop(capitalHistoryWithCapitals(tt.capitals...)) {
				t.Error("expected the simulation not to stop")
			}
		})
	}
}

func TestStopGreaterEquals(t *testing.T) {
	tests := []struct {
		name          string
		capital       float64
		endingCapital float64
		want          bool
	}{
		{
			name:          "below target",
			capital:       999.99,
			endingCapital: 1000,
			want:          false,
		},
		{
			name:          "at target",
			capital:       1000,
			endingCapital: 1000,
			want:          true,
		},
		{
			name:          "above target",
			capital:       1000.01,
			endingCapital: 1000,
			want:          true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			history := capitalHistoryWithCapitals(tt.capital)

			if got := (StopGreaterEquals{EndingCapital: tt.endingCapital}).ShouldStop(history); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStopGreaterEqualsUsesMostRecentMonth(t *testing.T) {
	if (StopGreaterEquals{EndingCapital: 1000}).ShouldStop(capitalHistoryWithCapitals(2000, 900)) {
		t.Error("expected the criterion to use the last month")
	}
}

func TestStopGreaterEqualsStopsSimulation(t *testing.T) {
	result, err := ProjectCapital(
		1000,
		12,
		ExponentialTransaction{Transaction: 100, Interval: 1},
		FixedInterestRate{Rate: 0, Interval: 1},
		StopGreaterEquals{EndingCapital: 1300},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Starting capital plus three deposits of 100 reach the target.
	if result.Len() != 4 {
		t.Fatalf("got %d months, want 4", result.Len())
	}

	assertAlmostEqual(t, result.Capital(result.Len()-1), 1300)
}

func TestStopLessEquals(t *testing.T) {
	tests := []struct {
		name          string
		capital       float64
		endingCapital float64
		want          bool
	}{
		{
			name:          "above target",
			capital:       1000.01,
			endingCapital: 1000,
			want:          false,
		},
		{
			name:          "at target",
			capital:       1000,
			endingCapital: 1000,
			want:          true,
		},
		{
			name:          "below target",
			capital:       999.99,
			endingCapital: 1000,
			want:          true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			history := capitalHistoryWithCapitals(tt.capital)

			if got := (StopLessEquals{EndingCapital: tt.endingCapital}).ShouldStop(history); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStopLessEqualsUsesMostRecentMonth(t *testing.T) {
	if (StopLessEquals{EndingCapital: 1000}).ShouldStop(capitalHistoryWithCapitals(800, 1100)) {
		t.Error("expected the criterion to use the last month")
	}
}

func TestStopLessEqualsStopsSimulation(t *testing.T) {
	result, err := ProjectCapital(
		1000,
		12,
		ExponentialTransaction{Transaction: -100, Interval: 1},
		FixedInterestRate{Rate: 0, Interval: 1},
		StopLessEquals{EndingCapital: 700},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Starting capital minus three withdrawals of 100 reach the target.
	if result.Len() != 4 {
		t.Fatalf("got %d months, want 4", result.Len())
	}

	assertAlmostEqual(t, result.Capital(result.Len()-1), 700)
}

func capitalHistoryWithCapitals(capitals ...float64) capitalHistory {
	months := make(capitalHistory, len(capitals))
	for i, capital := range capitals {
		months[i] = projection.CapitalProjectionMonth{Capital: capital}
	}
	return months
}

func assertTransactionAmounts(
	t *testing.T,
	transaction TransactionGenerator,
	history CapitalHistoryReader,
	want []float64,
) {
	t.Helper()

	if err := transaction.Validate(); err != nil {
		t.Fatalf("invalid test transaction: %v", err)
	}

	for month, expected := range want {
		assertAlmostEqual(t, transaction.Amount(month, history), expected)
	}
}

func assertSimulation(
	t *testing.T,
	startingCapital float64,
	duration int,
	transaction TransactionGenerator,
	wantCapital []float64,
	wantTransactions []float64,
) {
	t.Helper()

	result, err := ProjectCapital(
		startingCapital,
		duration,
		transaction,
		FixedInterestRate{Rate: 0, Interval: 1},
		NoStop{},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Len() != len(wantCapital) {
		t.Fatalf(
			"got %d months, want %d",
			result.Len(),
			len(wantCapital),
		)
	}

	for i, expected := range wantCapital {
		assertAlmostEqual(t, result.Capital(i), expected)
	}

	if result.Len() != len(wantTransactions) {
		t.Fatalf(
			"got %d transaction entries, want %d",
			result.Len(),
			len(wantTransactions),
		)
	}

	for i, expected := range wantTransactions {
		assertAlmostEqual(t, result.Transaction(i), expected)
	}
}

func TestExponentialTransactionWithZeroGrowth(t *testing.T) {
	tests := []struct {
		name                string
		transaction         float64
		transactionInterval int
		want                []float64
	}{
		{
			name:                "deposit every month",
			transaction:         100,
			transactionInterval: 1,
			want:                []float64{100, 100, 100, 100, 100, 100},
		},
		{
			name:                "deposit every three months",
			transaction:         100,
			transactionInterval: 3,
			want:                []float64{0, 0, 100, 0, 0, 100},
		},
		{
			name:                "withdrawal every month",
			transaction:         -100,
			transactionInterval: 1,
			want:                []float64{-100, -100, -100, -100, -100, -100},
		},
		{
			name:                "withdrawal every two months",
			transaction:         -100,
			transactionInterval: 2,
			want:                []float64{0, -100, 0, -100, 0, -100},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transaction := ExponentialTransaction{Transaction: tt.transaction, Interval: tt.transactionInterval}
			assertTransactionAmounts(t, transaction, nil, tt.want)
		})
	}
}

func TestExponentialTransactionWithZeroGrowthDepositsAndWithdrawalsInSimulation(t *testing.T) {
	tests := []struct {
		name                string
		transaction         float64
		transactionInterval int
		wantCapital         []float64
		wantTransactions    []float64
	}{
		{
			name:                "monthly deposits",
			transaction:         100,
			transactionInterval: 1,
			wantCapital:         []float64{1000, 1100, 1200, 1300},
			wantTransactions:    []float64{0, 100, 100, 100},
		},
		{
			name:                "monthly withdrawals",
			transaction:         -100,
			transactionInterval: 1,
			wantCapital:         []float64{1000, 900, 800, 700},
			wantTransactions:    []float64{0, -100, -100, -100},
		},
		{
			name:                "deposits every two months",
			transaction:         100,
			transactionInterval: 2,
			wantCapital:         []float64{1000, 1000, 1100, 1100, 1200},
			wantTransactions:    []float64{0, 0, 100, 0, 100},
		},
		{
			name:                "withdrawals every two months",
			transaction:         -100,
			transactionInterval: 2,
			wantCapital:         []float64{1000, 1000, 900, 900, 800},
			wantTransactions:    []float64{0, 0, -100, 0, -100},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertSimulation(
				t,
				1000,
				len(tt.wantCapital)-1,
				ExponentialTransaction{Transaction: tt.transaction, Interval: tt.transactionInterval},
				tt.wantCapital,
				tt.wantTransactions,
			)
		})
	}
}

func TestExponentialTransaction(t *testing.T) {
	tests := []struct {
		name                      string
		initialTransaction        float64
		transactionInterval       int
		transactionGrowth         float64
		transactionGrowthInterval int
		want                      []float64
	}{
		{
			name:                      "growing deposit",
			initialTransaction:        100,
			transactionInterval:       1,
			transactionGrowth:         0.1,
			transactionGrowthInterval: 2,
			want:                      []float64{100, 100, 110, 110, 121, 121},
		},
		{
			name:                      "decaying deposit",
			initialTransaction:        100,
			transactionInterval:       1,
			transactionGrowth:         -0.1,
			transactionGrowthInterval: 1,
			want:                      []float64{100, 90, 81, 72.9, 65.61, 59.049},
		},
		{
			name:                      "growing withdrawal",
			initialTransaction:        -100,
			transactionInterval:       2,
			transactionGrowth:         0.1,
			transactionGrowthInterval: 2,
			want:                      []float64{0, -100, 0, -110, 0, -121},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transaction := ExponentialTransaction{Transaction: tt.initialTransaction, Interval: tt.transactionInterval, Growth: tt.transactionGrowth, GrowthInterval: tt.transactionGrowthInterval}
			assertTransactionAmounts(t, transaction, nil, tt.want)
		})
	}
}

func TestVariableTransaction(t *testing.T) {
	history := capitalHistoryWithCapitals(1000, 1100, 1200, 1300, 1400, 1500)

	tests := []struct {
		name                string
		transactionFraction float64
		transactionInterval int
		referenceInterval   int
		want                []float64
	}{
		{
			name:                "deposit every month relative to quarterly capital",
			transactionFraction: 0.1,
			transactionInterval: 1,
			referenceInterval:   3,
			want:                []float64{100, 100, 100, 130, 130, 130},
		},
		{
			name:                "deposit every two months relative to quarterly capital",
			transactionFraction: 0.1,
			transactionInterval: 2,
			referenceInterval:   3,
			want:                []float64{0, 100, 0, 130, 0, 130},
		},
		{
			name:                "withdrawal every month relative to quarterly capital",
			transactionFraction: -0.05,
			transactionInterval: 1,
			referenceInterval:   3,
			want:                []float64{-50, -50, -50, -65, -65, -65},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transaction := VariableTransaction{Fraction: tt.transactionFraction, Interval: tt.transactionInterval, ReferenceInterval: tt.referenceInterval}
			assertTransactionAmounts(t, transaction, history, tt.want)
		})
	}
}

func TestVariableTransactionDepositsAndWithdrawalsInSimulation(t *testing.T) {
	tests := []struct {
		name                string
		transactionFraction float64
		wantCapital         []float64
		wantTransactions    []float64
	}{
		{
			name:                "monthly deposits",
			transactionFraction: 0.1,
			wantCapital:         []float64{1000, 1100, 1210, 1331},
			wantTransactions:    []float64{0, 100, 110, 121},
		},
		{
			name:                "monthly withdrawals",
			transactionFraction: -0.1,
			wantCapital:         []float64{1000, 900, 810, 729},
			wantTransactions:    []float64{0, -100, -90, -81},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertSimulation(
				t,
				1000,
				len(tt.wantCapital)-1,
				VariableTransaction{Fraction: tt.transactionFraction, Interval: 1, ReferenceInterval: 1},
				tt.wantCapital,
				tt.wantTransactions,
			)
		})
	}
}

func TestVariableTransactionWithExponentialGrowth(t *testing.T) {
	history := capitalHistoryWithCapitals(1000, 1100, 1200, 1300, 1400, 1500)

	tests := []struct {
		name                      string
		transactionFraction       float64
		transactionInterval       int
		referenceInterval         int
		transactionGrowth         float64
		transactionGrowthInterval int
		want                      []float64
	}{
		{
			name:                      "growing deposit every month",
			transactionFraction:       0.1,
			transactionInterval:       1,
			referenceInterval:         3,
			transactionGrowth:         0.1,
			transactionGrowthInterval: 2,
			want:                      []float64{100, 100, 110, 143, 157.3, 157.3},
		},
		{
			name:                      "growing deposit every two months",
			transactionFraction:       0.1,
			transactionInterval:       2,
			referenceInterval:         3,
			transactionGrowth:         0.1,
			transactionGrowthInterval: 2,
			want:                      []float64{0, 100, 0, 143, 0, 157.3},
		},
		{
			name:                      "decaying withdrawal",
			transactionFraction:       -0.05,
			transactionInterval:       1,
			referenceInterval:         3,
			transactionGrowth:         -0.1,
			transactionGrowthInterval: 1,
			want:                      []float64{-50, -45, -40.5, -47.385, -42.6465, -38.38185},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transaction := VariableTransactionWithExponentialGrowth{Fraction: tt.transactionFraction, Interval: tt.transactionInterval, ReferenceInterval: tt.referenceInterval, Growth: tt.transactionGrowth, GrowthInterval: tt.transactionGrowthInterval}
			assertTransactionAmounts(t, transaction, history, tt.want)
		})
	}
}
