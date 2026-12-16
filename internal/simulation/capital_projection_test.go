package simulation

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

func constantRate(rate float64) func(int, *CapitalProjectionResult) float64 {
	return func(int, *CapitalProjectionResult) float64 { return rate }
}

func TestSimulate(t *testing.T) {
	tests := []struct {
		name                  string
		startingCapital       float64
		duration              int
		interestRate          func(int, *CapitalProjectionResult) float64
		savingsRate           func(int, *CapitalProjectionResult) float64
		interestRateInterval  int
		expectedCapital       []float64
		expectedDepositSum    float64
		expectedWithdrawalSum float64
		expectError           bool
	}{
		{
			name:                 "monthly interest",
			startingCapital:      1000,
			duration:             1,
			interestRate:         constantRate(0.12),
			savingsRate:          constantRate(0),
			interestRateInterval: 1,
			expectedCapital:      []float64{1000, 1000 * (1 + annualToInterval(0.12, 1))},
		},
		{
			name:                 "quarterly interest paid only at interval end",
			startingCapital:      10000,
			duration:             3,
			interestRate:         constantRate(0.12),
			savingsRate:          constantRate(0),
			interestRateInterval: 3,
			expectedCapital: []float64{
				10000,
				10000,
				10000,
				10000 * (1 + annualToInterval(0.12, 3)),
			},
		},
		{
			name:                 "deposits do not earn interest during interval",
			startingCapital:      10000,
			duration:             3,
			interestRate:         constantRate(0.12),
			savingsRate:          constantRate(1000),
			interestRateInterval: 3,
			expectedCapital: []float64{
				10000,
				11000,
				12000,
				10000*annualToInterval(0.12, 3) + 13000,
			},
			expectedDepositSum: 3000,
		},
		{
			name:                 "withdrawals do not reduce interest base during interval",
			startingCapital:      10000,
			duration:             3,
			interestRate:         constantRate(0.12),
			savingsRate:          constantRate(-1000),
			interestRateInterval: 3,
			expectedCapital: []float64{
				10000,
				9000,
				8000,
				10000*annualToInterval(0.12, 3) + 7000,
			},
			expectedWithdrawalSum: 3000,
		},
		{
			name:                 "multiple interest intervals",
			startingCapital:      10000,
			duration:             6,
			interestRate:         constantRate(0.12),
			savingsRate:          constantRate(0),
			interestRateInterval: 3,
			expectedCapital: []float64{
				10000,
				10000,
				10000,
				10000 * (1 + annualToInterval(0.12, 3)),
				10000 * (1 + annualToInterval(0.12, 3)),
				10000 * (1 + annualToInterval(0.12, 3)),
				10000 * (1 + annualToInterval(0.12, 3)) * (1 + annualToInterval(0.12, 3)),
			},
		},
		{
			name:            "interest rate varies between intervals",
			startingCapital: 10000,
			duration:        6,
			interestRate: func(month int, sr *CapitalProjectionResult) float64 {
				if month < 3 {
					return 0.12
				}
				return 0.06
			},
			savingsRate:          constantRate(0),
			interestRateInterval: 3,
			expectedCapital: []float64{
				10000,
				10000,
				10000,
				10000 * (1 + annualToInterval(0.12, 3)),
				10000 * (1 + annualToInterval(0.12, 3)),
				10000 * (1 + annualToInterval(0.12, 3)),
				10000 * (1 + annualToInterval(0.12, 3)) * (1 + annualToInterval(0.06, 3)),
			},
		},
		{
			name:            "mixed deposits and withdrawals",
			startingCapital: 10000,
			duration:        3,
			interestRate:    constantRate(0.12),
			savingsRate: func(month int, sr *CapitalProjectionResult) float64 {
				switch month {
				case 0:
					return 1000
				case 1:
					return -500
				default:
					return 200
				}
			},
			interestRateInterval: 3,
			expectedCapital: []float64{
				10000,
				11000,
				10500,
				10000*annualToInterval(0.12, 3) + 10700,
			},
			expectedDepositSum:    1200,
			expectedWithdrawalSum: 500,
		},
		{
			name:                 "zero interest rate",
			startingCapital:      10000,
			duration:             3,
			interestRate:         constantRate(0),
			savingsRate:          constantRate(100),
			interestRateInterval: 3,
			expectedCapital: []float64{
				10000,
				10100,
				10200,
				10300,
			},
			expectedDepositSum: 300,
		},
		{
			name:            "zero duration",
			startingCapital: 10000,
			duration:        0,
			expectError:     true,
			expectedCapital: []float64{
				10000,
			},
			expectedDepositSum: 0,
		},
		{
			name:            "negative duration",
			startingCapital: 10000,
			duration:        -1,
			expectError:     true,
		},
		{
			name:                 "zero interval",
			startingCapital:      10000,
			duration:             3,
			interestRateInterval: 0,
			expectError:          true,
		},
		{
			name:                 "negative interval",
			startingCapital:      10000,
			duration:             3,
			interestRateInterval: -1,
			expectError:          true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ProjectCapital(
				tt.startingCapital,
				tt.duration,
				tt.savingsRate,
				tt.interestRate,
				tt.interestRateInterval,
				func(*CapitalProjectionResult) bool { return false },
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

			lastMonth := result.Months[len(result.Months)-1]

			assertAlmostEqual(
				t,
				lastMonth.DepositSum,
				tt.expectedDepositSum,
			)

			assertAlmostEqual(
				t,
				lastMonth.WithdrawalSum,
				tt.expectedWithdrawalSum,
			)
		})
	}
}

func TestSimulateStopsWhenCriterionIsMet(t *testing.T) {
	result, err := ProjectCapital(
		1000,
		5,
		constantRate(100),
		constantRate(0),
		1,
		func(sr *CapitalProjectionResult) bool { return sr.Months[len(sr.Months)-1].Capital >= 1300 },
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Months) != 4 {
		t.Fatalf("got %d months, want 4", len(result.Months))
	}

	lastMonth := result.Months[len(result.Months)-1]
	assertAlmostEqual(t, lastMonth.Capital, 1300)
}
