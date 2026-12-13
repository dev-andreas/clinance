package simulate

import "testing"

func TestNoStop(t *testing.T) {
	stop := NoStop()

	tests := []struct {
		name string
		sr   SimulationResult
	}{
		{name: "empty result"},
		{name: "zero capital", sr: SimulationResult{Months: []SimulationMonth{{Capital: 0}}}},
		{name: "large capital", sr: SimulationResult{Months: []SimulationMonth{{Capital: 1e12}}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if stop(&tt.sr) {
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
			sr := &SimulationResult{
				Months: []SimulationMonth{{Capital: tt.capital}},
			}

			if got := StopGreaterEquals(tt.endingCapital)(sr); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStopGreaterEuqalsUsesMostRecentMonth(t *testing.T) {
	sr := &SimulationResult{
		Months: []SimulationMonth{
			{Capital: 2000},
			{Capital: 900},
		},
	}

	if StopGreaterEquals(1000)(sr) {
		t.Error("expected the criterion to use the last month")
	}
}

func TestStopGreaterEqualsStopsSimulation(t *testing.T) {
	result, err := Simulate(
		1000,
		12,
		FixedTransaction(100, 1),
		FixedInterestRate(0),
		1,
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
			sr := &SimulationResult{
				Months: []SimulationMonth{{Capital: tt.capital}},
			}

			if got := StopLessEquals(tt.endingCapital)(sr); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStopLessEqualsUsesMostRecentMonth(t *testing.T) {
	sr := &SimulationResult{
		Months: []SimulationMonth{
			{Capital: 800},
			{Capital: 1100},
		},
	}

	if StopLessEquals(1000)(sr) {
		t.Error("expected the criterion to use the last month")
	}
}

func TestStopLessEqualsStopsSimulation(t *testing.T) {
	result, err := Simulate(
		1000,
		12,
		FixedTransaction(-100, 1),
		FixedInterestRate(0),
		1,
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
}
