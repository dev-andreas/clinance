package viewmodel

import (
	"math"
	"testing"

	"github.com/dev-andreas/clinance/internal/projection"
)

func TestToProjectCapitalVM(t *testing.T) {
	result := ToProjectCapitalVM(projection.CapitalProjectionResult{
		EndingCapital:  120,
		Duration: 2,
		Months: []projection.CapitalProjectionMonth{
			{Capital: 100},
			{Capital: 110, Transaction: 10},
			{Capital: 120, Transaction: 10},
		},
	})

	if result.EndingCapital != 120 || result.Duration != 2 {
		t.Fatalf("summary = %+v, want ending capital 120 and duration 2", result.ProjectCapitalResult)
	}
	if len(result.Months) != 3 {
		t.Fatalf("len(Months) = %d, want 3", len(result.Months))
	}
	for i, month := range result.Months {
		if month.Month != i {
			t.Errorf("month index = %d, want %d", month.Month, i)
		}
	}
	if result.Months[1].Capital != 110 || result.Months[1].Transaction != 10 {
		t.Errorf("month 1 = %+v, want capital 110 and transaction 10", result.Months[1])
	}
}

func TestToFindTargetVM(t *testing.T) {
	result := ToFindTargetVM(15, projection.CapitalProjectionResult{
		EndingCapital:  120,
		Duration: 1,
		Months:   []projection.CapitalProjectionMonth{{Capital: 100}, {Capital: 120}},
	})

	if result.Target != 15 {
		t.Fatalf("target = %v, want 15", result.Target)
	}
	if len(result.Months) != 2 || result.Months[1].Month != 1 || result.Months[1].Capital != 120 {
		t.Fatalf("months = %+v, want converted month history", result.Months)
	}
}

func TestToProjectCapitalMonteCarloVM(t *testing.T) {
	result, err := ToProjectCapitalMonteCarloVM([]projection.CapitalProjectionResult{
		{EndingCapital: 10, Duration: 1},
		{EndingCapital: 20, Duration: 2},
		{EndingCapital: 30, Duration: 3},
	})
	if err != nil {
		t.Fatalf("ToProjectCapitalMonteCarloVM() error = %v", err)
	}
	if result.Mean != 20 || result.Min != 10 || result.Max != 30 {
		t.Errorf("summary = %+v, want mean 20, min 10, max 30", result.MonteCarloSummary)
	}
	if result.Percentiles[5] != 11 || result.Percentiles[50] != 20 || result.Percentiles[95] != 29 {
		t.Errorf("percentiles = %v, want p5=11, p50=20, p95=29", result.Percentiles)
	}
	if len(result.Results) != 3 || result.Results[2] != (ProjectCapitalResult{EndingCapital: 30, Duration: 3}) {
		t.Errorf("results = %+v, want all trial summaries", result.Results)
	}
}

func TestToFindTargetMonteCarloVM(t *testing.T) {
	result, err := ToFindTargetMonteCarloVM([]float64{-10, 0, 10})
	if err != nil {
		t.Fatalf("ToFindTargetMonteCarloVM() error = %v", err)
	}
	if result.Mean != 0 || result.Min != -10 || result.Max != 10 || result.Percentiles[50] != 0 {
		t.Errorf("summary = %+v, want mean/median 0, min -10, max 10", result.MonteCarloSummary)
	}
	if len(result.Results) != 3 || result.Results[0].Target != -10 || result.Results[2].Target != 10 {
		t.Errorf("results = %+v, want all targets", result.Results)
	}
}

func TestMonteCarloConvertersReturnPercentileErrors(t *testing.T) {
	if _, err := ToProjectCapitalMonteCarloVM(nil); err == nil {
		t.Error("ToProjectCapitalMonteCarloVM() expected an error for no results")
	}
	if _, err := ToFindTargetMonteCarloVM([]float64{math.NaN()}); err == nil {
		t.Error("ToFindTargetMonteCarloVM() expected an error for NaN results")
	}
}
