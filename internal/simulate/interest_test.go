package simulate

import "testing"

func TestFixedInterestRateReturnsRateForEveryMonth(t *testing.T) {
	const rate = 0.0375

	interestRate := FixedInterestRate(rate)
	sr := &SimulationResult{}

	for _, month := range []int{0, 1, 11, 12, 120} {
		if got := interestRate(month, sr); got != rate {
			t.Errorf("month %d: got %v, want %v", month, got, rate)
		}
	}
}

func TestFixedInterestRateWithSimulation(t *testing.T) {
	result, err := Simulate(
		1000,
		12,
		FixedTransaction(0, 1),
		FixedInterestRate(0.06),
		12,
		NoStop(),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Months) != 13 {
		t.Fatalf("got %d months, want 13", len(result.Months))
	}

	assertAlmostEqual(t, result.Months[12].Capital, 1060)
}
