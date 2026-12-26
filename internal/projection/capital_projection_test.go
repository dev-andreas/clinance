package projection

import (
	"math"
	"testing"
)

func assertAlmostEqual(t *testing.T, got, want float64) {
	t.Helper()

	const tolerance = 0.0001

	if math.Abs(got-want) > tolerance {
		t.Errorf("got %.6f, want %.6f", got, want)
	}
}

func assertProjectionSummary(t *testing.T, result CapitalProjectionResult, expectedCapital []float64) {
	t.Helper()

	wantDuration := len(expectedCapital) - 1
	if result.Duration != wantDuration {
		t.Errorf("got duration %d, want %d", result.Duration, wantDuration)
	}
	assertAlmostEqual(t, result.Capital, expectedCapital[wantDuration])
}

func testFixedInterestRate(rate float64, interval int) InterestRate {
	return func(month int, _ []CapitalProjectionMonth) float64 {
		if (month+1)%interval == 0 {
			return rate
		}
		return 0
	}
}

func testInterestRateArray(rates []float64, interval int) InterestRate {
	return func(month int, _ []CapitalProjectionMonth) float64 {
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

func testFixedTransaction(transaction float64, interval int) Transaction {
	return func(month int, _ []CapitalProjectionMonth) float64 {
		if (month+1)%interval == 0 {
			return transaction
		}
		return 0
	}
}

func testNoStop() StopCriterion {
	return func(_ []CapitalProjectionMonth) bool { return false }
}

func TestSimulate(t *testing.T) {
	tests := []struct {
		name                 string
		startingCapital      float64
		duration             int
		interestRate         func(int, []CapitalProjectionMonth) float64
		savingsRate          func(int, []CapitalProjectionMonth) float64
		expectedCapital      []float64
		expectedTransactions []float64
		expectError          bool
	}{
		{
			name:                 "monthly interest",
			startingCapital:      1000,
			duration:             1,
			interestRate:         testFixedInterestRate(0.12, 1),
			savingsRate:          testFixedTransaction(0, 1),
			expectedCapital:      []float64{1000, 1000 * (1 + annualToInterval(0.12, 1))},
			expectedTransactions: []float64{0, 0},
		},
		{
			name:            "quarterly interest paid only at interval end",
			startingCapital: 10000,
			duration:        3,
			interestRate:    testFixedInterestRate(0.12, 3),
			savingsRate:     testFixedTransaction(0, 1),
			expectedCapital: []float64{
				10000,
				10000,
				10000,
				10000 * (1 + annualToInterval(0.12, 3)),
			},
			expectedTransactions: []float64{0, 0, 0, 0},
		},
		{
			name:            "deposits do not earn interest during interval",
			startingCapital: 10000,
			duration:        3,
			interestRate:    testFixedInterestRate(0.12, 3),
			savingsRate:     testFixedTransaction(1000, 1),
			expectedCapital: []float64{
				10000,
				11000,
				12000,
				10000*annualToInterval(0.12, 3) + 13000,
			},
			expectedTransactions: []float64{0, 1000, 1000, 1000},
		},
		{
			name:            "withdrawals do not reduce interest base during interval",
			startingCapital: 10000,
			duration:        3,
			interestRate:    testFixedInterestRate(0.12, 3),
			savingsRate:     testFixedTransaction(-1000, 1),
			expectedCapital: []float64{
				10000,
				9000,
				8000,
				10000*annualToInterval(0.12, 3) + 7000,
			},
			expectedTransactions: []float64{0, -1000, -1000, -1000},
		},
		{
			name:            "multiple interest intervals",
			startingCapital: 10000,
			duration:        6,
			interestRate:    testFixedInterestRate(0.12, 3),
			savingsRate:     testFixedTransaction(0, 1),
			expectedCapital: []float64{
				10000,
				10000,
				10000,
				10000 * (1 + annualToInterval(0.12, 3)),
				10000 * (1 + annualToInterval(0.12, 3)),
				10000 * (1 + annualToInterval(0.12, 3)),
				10000 * (1 + annualToInterval(0.12, 3)) * (1 + annualToInterval(0.12, 3)),
			},
			expectedTransactions: []float64{0, 0, 0, 0, 0, 0, 0},
		},
		{
			name:            "interest rate varies between intervals",
			startingCapital: 10000,
			duration:        6,
			interestRate:    testInterestRateArray([]float64{0.12, 0.06}, 3),
			savingsRate:     testFixedTransaction(0, 1),
			expectedCapital: []float64{
				10000,
				10000,
				10000,
				10000 * (1 + annualToInterval(0.12, 3)),
				10000 * (1 + annualToInterval(0.12, 3)),
				10000 * (1 + annualToInterval(0.12, 3)),
				10000 * (1 + annualToInterval(0.12, 3)) * (1 + annualToInterval(0.06, 3)),
			},
			expectedTransactions: []float64{0, 0, 0, 0, 0, 0, 0},
		},
		{
			name:            "mixed deposits and withdrawals",
			startingCapital: 10000,
			duration:        3,
			interestRate:    testFixedInterestRate(0.12, 3),
			savingsRate: func(month int, _ []CapitalProjectionMonth) float64 {
				switch month {
				case 0:
					return 1000
				case 1:
					return -500
				default:
					return 200
				}
			},
			expectedCapital: []float64{
				10000,
				11000,
				10500,
				10000*annualToInterval(0.12, 3) + 10700,
			},
			expectedTransactions: []float64{0, 1000, -500, 200},
		},
		{
			name:            "zero interest rate",
			startingCapital: 10000,
			duration:        3,
			interestRate:    testFixedInterestRate(0, 3),
			savingsRate:     testFixedTransaction(100, 1),
			expectedCapital: []float64{
				10000,
				10100,
				10200,
				10300,
			},
			expectedTransactions: []float64{0, 100, 100, 100},
		},
		{
			name:            "zero duration",
			startingCapital: 10000,
			duration:        0,
			expectError:     true,
			expectedCapital: []float64{
				10000,
			},
		},
		{
			name:            "negative duration",
			startingCapital: 10000,
			duration:        -1,
			expectError:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ProjectCapital(
				tt.startingCapital,
				tt.duration,
				tt.savingsRate,
				tt.interestRate,
				func([]CapitalProjectionMonth) bool { return false },
			)

			if tt.expectError {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(result.Months) != len(tt.expectedCapital) {
				t.Fatalf(
					"got %d months, want %d",
					len(result.Months),
					len(tt.expectedCapital),
				)
			}

			for i, expected := range tt.expectedCapital {
				assertAlmostEqual(
					t,
					result.Months[i].Capital,
					expected,
				)
			}

			if len(tt.expectedTransactions) != 0 {
				if len(result.Months) != len(tt.expectedTransactions) {
					t.Fatalf(
						"got %d transaction entries, want %d",
						len(result.Months),
						len(tt.expectedTransactions),
					)
				}

				for i, expected := range tt.expectedTransactions {
					assertAlmostEqual(t, result.Months[i].Transaction, expected)
				}
			}

			assertProjectionSummary(t, result, tt.expectedCapital)
		})
	}
}

func TestSimulateStopsWhenCriterionIsMet(t *testing.T) {
	result, err := ProjectCapital(
		1000,
		5,
		testFixedTransaction(100, 1),
		testFixedInterestRate(0, 1),
		func(months []CapitalProjectionMonth) bool { return months[len(months)-1].Capital >= 1300 },
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Months) != 4 {
		t.Fatalf("got %d months, want 4", len(result.Months))
	}

	lastMonth := result.Months[len(result.Months)-1]
	assertAlmostEqual(t, lastMonth.Capital, 1300)
	assertProjectionSummary(t, result, []float64{1000, 1100, 1200, 1300})
}

func TestProjectCapitalPopulatesResultWithoutMonths(t *testing.T) {
	result, err := ProjectCapital(
		1000,
		5,
		testFixedTransaction(100, 1),
		testFixedInterestRate(0, 1),
		testNoStop(),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := CapitalProjectionResultWithoutMonths{Capital: 1500, Duration: 5}
	if got := result.CapitalProjectionResultWithoutMonths; got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
