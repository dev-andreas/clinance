package simulate

import "testing"

func simulationResultWithCapitals(capitals ...float64) *SimulationResult {
	months := make([]SimulationMonth, len(capitals))
	for i, capital := range capitals {
		months[i] = SimulationMonth{Capital: capital}
	}
	return &SimulationResult{Months: months}
}

func assertTransactionAmounts(
	t *testing.T,
	transaction Transaction,
	sr *SimulationResult,
	want []float64,
) {
	t.Helper()

	for month, expected := range want {
		assertAlmostEqual(t, transaction(month, sr), expected)
	}
}

func assertSimulation(
	t *testing.T,
	startingCapital float64,
	duration int,
	transaction Transaction,
	wantCapital []float64,
	wantDeposits float64,
	wantWithdrawals float64,
) {
	t.Helper()

	result, err := Simulate(
		startingCapital,
		duration,
		transaction,
		FixedInterestRate(0),
		1,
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

	lastMonth := result.Months[len(result.Months)-1]
	assertAlmostEqual(t, lastMonth.DepositSum, wantDeposits)
	assertAlmostEqual(t, lastMonth.WithdrawalSum, wantWithdrawals)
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
			assertTransactionAmounts(t, transaction, &SimulationResult{}, tt.want)
		})
	}
}

func TestFixedTransactionDepositsAndWithdrawalsInSimulation(t *testing.T) {
	tests := []struct {
		name                string
		transaction         float64
		transactionInterval int
		wantCapital         []float64
		wantDeposits        float64
		wantWithdrawals     float64
	}{
		{
			name:                "monthly deposits",
			transaction:         100,
			transactionInterval: 1,
			wantCapital:         []float64{1000, 1100, 1200, 1300},
			wantDeposits:        300,
		},
		{
			name:                "monthly withdrawals",
			transaction:         -100,
			transactionInterval: 1,
			wantCapital:         []float64{1000, 900, 800, 700},
			wantWithdrawals:     300,
		},
		{
			name:                "deposits every two months",
			transaction:         100,
			transactionInterval: 2,
			wantCapital:         []float64{1000, 1000, 1100, 1100, 1200},
			wantDeposits:        200,
		},
		{
			name:                "withdrawals every two months",
			transaction:         -100,
			transactionInterval: 2,
			wantCapital:         []float64{1000, 1000, 900, 900, 800},
			wantWithdrawals:     200,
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
				tt.wantDeposits,
				tt.wantWithdrawals,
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
			assertTransactionAmounts(t, transaction, &SimulationResult{}, tt.want)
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
		wantDeposits        float64
		wantWithdrawals     float64
	}{
		{
			name:                "monthly deposits",
			transactionFraction: 0.1,
			wantCapital:         []float64{1000, 1100, 1210, 1331},
			wantDeposits:        331,
		},
		{
			name:                "monthly withdrawals",
			transactionFraction: -0.1,
			wantCapital:         []float64{1000, 900, 810, 729},
			wantWithdrawals:     271,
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
				tt.wantDeposits,
				tt.wantWithdrawals,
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
