package projection

import "testing"

func TestFixedInterestRateReturnsRateForEveryMonth(t *testing.T) {
	const rate = 0.0375

	interestRate := FixedInterestRate(rate, 1)
	sr := &CapitalProjectionResult{}

	for _, month := range []int{0, 1, 11, 12, 120} {
		if got := interestRate(month, sr.Months); got != rate {
			t.Errorf("month %d: got %v, want %v", month, got, rate)
		}
	}
}

func TestFixedInterestRateReturnsRateForEveryThreeMonths(t *testing.T) {
	const rate = 0.0375

	interestRate := FixedInterestRate(rate, 3)
	sr := &CapitalProjectionResult{}

	for _, month := range []int{0, 1, 3, 4, 6, 7} {
		if got := interestRate(month, sr.Months); got != 0 {
			t.Errorf("month %d: got %v, want %v", month, got, rate)
		}
	}

	for _, month := range []int{2, 5, 8} {
		if got := interestRate(month, sr.Months); got != rate {
			t.Errorf("month %d: got %v, want %v", month, got, rate)
		}
	}
}

func TestFixedInterestRateWithSimulation(t *testing.T) {
	result, err := ProjectCapital(
		1000,
		12,
		FixedTransaction(0, 1),
		FixedInterestRate(0.06, 12),
		NoStop(),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Months) != 13 {
		t.Fatalf("got %d months, want 13", len(result.Months))
	}

	assertAlmostEqual(t, result.Months[12].Capital, 1060)
	if result.Duration != 12 {
		t.Errorf("got duration %d, want 12", result.Duration)
	}
	assertAlmostEqual(t, result.Capital, 1060)
}

func TestFixedInterestRateWithSimulationTwoYears(t *testing.T) {
	result, err := ProjectCapital(
		1000,
		24,
		FixedTransaction(0, 1),
		FixedInterestRate(0.06, 12),
		NoStop(),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Months) != 25 {
		t.Fatalf("got %d months, want 25", len(result.Months))
	}

	assertAlmostEqual(t, result.Months[24].Capital, 1123.6)
	if result.Duration != 24 {
		t.Errorf("got duration %d, want 24", result.Duration)
	}
	assertAlmostEqual(t, result.Capital, 1123.6)
}

func TestNoStop(t *testing.T) {
	stop := NoStop()

	tests := []struct {
		name string
		sr   CapitalProjectionResult
	}{
		{name: "empty result"},
		{name: "zero capital", sr: CapitalProjectionResult{Months: []CapitalProjectionMonth{{Capital: 0}}}},
		{name: "large capital", sr: CapitalProjectionResult{Months: []CapitalProjectionMonth{{Capital: 1e12}}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if stop(tt.sr.Months) {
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
			sr := &CapitalProjectionResult{
				Months: []CapitalProjectionMonth{{Capital: tt.capital}},
			}

			if got := StopGreaterEquals(tt.endingCapital)(sr.Months); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStopGreaterEqualsUsesMostRecentMonth(t *testing.T) {
	sr := &CapitalProjectionResult{
		Months: []CapitalProjectionMonth{
			{Capital: 2000},
			{Capital: 900},
		},
	}

	if StopGreaterEquals(1000)(sr.Months) {
		t.Error("expected the criterion to use the last month")
	}
}

func TestStopGreaterEqualsStopsSimulation(t *testing.T) {
	result, err := ProjectCapital(
		1000,
		12,
		FixedTransaction(100, 1),
		FixedInterestRate(0, 1),
		StopGreaterEquals(1300),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Starting capital plus three deposits of 100 reach the target.
	if len(result.Months) != 4 {
		t.Fatalf("got %d months, want 4", len(result.Months))
	}

	lastMonth := result.Months[len(result.Months)-1]
	assertAlmostEqual(t, lastMonth.Capital, 1300)
	if result.Duration != 3 {
		t.Errorf("got duration %d, want 3", result.Duration)
	}
	assertAlmostEqual(t, result.Capital, 1300)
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
			sr := &CapitalProjectionResult{
				Months: []CapitalProjectionMonth{{Capital: tt.capital}},
			}

			if got := StopLessEquals(tt.endingCapital)(sr.Months); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStopLessEqualsUsesMostRecentMonth(t *testing.T) {
	sr := &CapitalProjectionResult{
		Months: []CapitalProjectionMonth{
			{Capital: 800},
			{Capital: 1100},
		},
	}

	if StopLessEquals(1000)(sr.Months) {
		t.Error("expected the criterion to use the last month")
	}
}

func TestStopLessEqualsStopsSimulation(t *testing.T) {
	result, err := ProjectCapital(
		1000,
		12,
		FixedTransaction(-100, 1),
		FixedInterestRate(0, 1),
		StopLessEquals(700),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Starting capital minus three withdrawals of 100 reach the target.
	if len(result.Months) != 4 {
		t.Fatalf("got %d months, want 4", len(result.Months))
	}

	lastMonth := result.Months[len(result.Months)-1]
	assertAlmostEqual(t, lastMonth.Capital, 700)
	if result.Duration != 3 {
		t.Errorf("got duration %d, want 3", result.Duration)
	}
	assertAlmostEqual(t, result.Capital, 700)
}

func simulationResultWithCapitals(capitals ...float64) *CapitalProjectionResult {
	months := make([]CapitalProjectionMonth, len(capitals))
	for i, capital := range capitals {
		months[i] = CapitalProjectionMonth{Capital: capital}
	}
	return &CapitalProjectionResult{Months: months}
}

func assertTransactionAmounts(
	t *testing.T,
	transaction Transaction,
	sr *CapitalProjectionResult,
	want []float64,
) {
	t.Helper()

	for month, expected := range want {
		assertAlmostEqual(t, transaction(month, sr.Months), expected)
	}
}

func assertSimulation(
	t *testing.T,
	startingCapital float64,
	duration int,
	transaction Transaction,
	wantCapital []float64,
	wantTransactions []float64,
) {
	t.Helper()

	result, err := ProjectCapital(
		startingCapital,
		duration,
		transaction,
		FixedInterestRate(0, 1),
		NoStop(),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Months) != len(wantCapital) {
		t.Fatalf(
			"got %d months, want %d",
			len(result.Months),
			len(wantCapital),
		)
	}

	for i, expected := range wantCapital {
		assertAlmostEqual(t, result.Months[i].Capital, expected)
	}

	if len(result.Months) != len(wantTransactions) {
		t.Fatalf(
			"got %d transaction entries, want %d",
			len(result.Months),
			len(wantTransactions),
		)
	}

	for i, expected := range wantTransactions {
		assertAlmostEqual(t, result.Months[i].Transaction, expected)
	}

	if result.Duration != len(wantCapital)-1 {
		t.Errorf("got duration %d, want %d", result.Duration, len(wantCapital)-1)
	}
	assertAlmostEqual(t, result.Capital, wantCapital[len(wantCapital)-1])
}

func TestFixedTransaction(t *testing.T) {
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
			transaction := FixedTransaction(tt.transaction, tt.transactionInterval)
			assertTransactionAmounts(t, transaction, &CapitalProjectionResult{}, tt.want)
		})
	}
}

func TestFixedTransactionDepositsAndWithdrawalsInSimulation(t *testing.T) {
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
				FixedTransaction(tt.transaction, tt.transactionInterval),
				tt.wantCapital,
				tt.wantTransactions,
			)
		})
	}
}

func TestFixedTransactionWithExponentialGrowth(t *testing.T) {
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
			transaction := FixedTransactionWithExponentialGrowth(
				tt.initialTransaction,
				tt.transactionInterval,
				tt.transactionGrowth,
				tt.transactionGrowthInterval,
			)
			assertTransactionAmounts(t, transaction, &CapitalProjectionResult{}, tt.want)
		})
	}
}

func TestVariableTransaction(t *testing.T) {
	sr := simulationResultWithCapitals(1000, 1100, 1200, 1300, 1400, 1500)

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
			transaction := VariableTransaction(
				tt.transactionFraction,
				tt.transactionInterval,
				tt.referenceInterval,
			)
			assertTransactionAmounts(t, transaction, sr, tt.want)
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
				VariableTransaction(tt.transactionFraction, 1, 1),
				tt.wantCapital,
				tt.wantTransactions,
			)
		})
	}
}

func TestVariableTransactionWithExponentialGrowth(t *testing.T) {
	sr := simulationResultWithCapitals(1000, 1100, 1200, 1300, 1400, 1500)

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
			transaction := VariableTransactionWithExponentialGrowth(
				tt.transactionFraction,
				tt.transactionInterval,
				tt.referenceInterval,
				tt.transactionGrowth,
				tt.transactionGrowthInterval,
			)
			assertTransactionAmounts(t, transaction, sr, tt.want)
		})
	}
}
