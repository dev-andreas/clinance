package viewmodel

import (
	"math"
	"testing"

	"github.com/dev-andreas/clinance/internal/business"
)

type testCapitalHistory struct {
	capitals     []float64
	transactions []float64
}

func (h testCapitalHistory) Len() int                      { return len(h.capitals) }
func (h testCapitalHistory) Capital(month int) float64     { return h.capitals[month] }
func (h testCapitalHistory) Transaction(month int) float64 { return h.transactions[month] }

func TestToProjectCapitalVM(t *testing.T) {
	result := ToProjectCapitalVM(testCapitalHistory{
		capitals:     []float64{100, 110, 120},
		transactions: []float64{0, 10, 10},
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
	result := ToFindTargetVM(15, testCapitalHistory{
		capitals:     []float64{100, 120},
		transactions: []float64{0, 20},
	})

	if result.StartingTrasaction != 15 {
		t.Fatalf("target = %v, want 15", result.StartingTrasaction)
	}
	if len(result.Months) != 2 || result.Months[1].Month != 1 || result.Months[1].Capital != 120 {
		t.Fatalf("months = %+v, want converted month history", result.Months)
	}
}

func TestToProjectCapitalMonteCarloVM(t *testing.T) {
	percentiles := []float64{5, 50, 95}
	result, err := ToProjectCapitalMonteCarloVM([]business.ProjectMonteCarloTrial{
		{EndingCapital: 10, Duration: 1},
		{EndingCapital: 20, Duration: 2},
		{EndingCapital: 30, Duration: 3},
	}, true, percentiles)
	if err != nil {
		t.Fatalf("ToProjectCapitalMonteCarloVM() error = %v", err)
	}
	if result.EndingCapital.Mean != 20 || result.EndingCapital.Min != 10 || result.EndingCapital.Max != 30 {
		t.Errorf("ending capital summary = %+v, want mean 20, min 10, max 30", result.EndingCapital)
	}
	if result.EndingCapital.Percentiles[5] != 11 || result.EndingCapital.Percentiles[50] != 20 || result.EndingCapital.Percentiles[95] != 29 {
		t.Errorf("ending capital percentiles = %v, want p5=11, p50=20, p95=29", result.EndingCapital.Percentiles)
	}
	if result.Duration.Mean != 2 || result.Duration.Min != 1 || result.Duration.Max != 3 {
		t.Errorf("duration summary = %+v, want mean 2, min 1, max 3", result.Duration)
	}
	if result.Duration.Percentiles[5] != 1.1 || result.Duration.Percentiles[50] != 2 || result.Duration.Percentiles[95] != 2.9 {
		t.Errorf("duration percentiles = %v, want p5=1.1, p50=2, p95=2.9", result.Duration.Percentiles)
	}
	if len(result.Results) != 3 || result.Results[2] != (ProjectCapitalResult{EndingCapital: 30, Duration: 3}) {
		t.Errorf("results = %+v, want all trial summaries", result.Results)
	}
}

func TestMonteCarloViewModelsOmitResultsWhenNotRequested(t *testing.T) {
	projectResult, err := ToProjectCapitalMonteCarloVM([]business.ProjectMonteCarloTrial{
		{EndingCapital: 10, Duration: 1},
	}, false, []float64{5, 50, 95})
	if err != nil {
		t.Fatalf("ToProjectCapitalMonteCarloVM() error = %v", err)
	}
	if len(projectResult.Results) != 0 {
		t.Errorf("project results = %+v, want omitted", projectResult.Results)
	}

	targetResult, err := ToFindTargetMonteCarloVM([]float64{10}, false, []float64{5, 50, 95})
	if err != nil {
		t.Fatalf("ToFindTargetMonteCarloVM() error = %v", err)
	}
	if len(targetResult.Results) != 0 {
		t.Errorf("target results = %+v, want omitted", targetResult.Results)
	}
}

func TestToFindTargetMonteCarloVM(t *testing.T) {
	result, err := ToFindTargetMonteCarloVM([]float64{-10, 0, 10}, true, []float64{5, 50, 95})
	if err != nil {
		t.Fatalf("ToFindTargetMonteCarloVM() error = %v", err)
	}
	if result.Mean != 0 || result.Min != -10 || result.Max != 10 || result.Percentiles[50] != 0 {
		t.Errorf("summary = %+v, want mean/median 0, min -10, max 10", result.MonteCarloSummary)
	}
	if len(result.Results) != 3 || result.Results[0].StartingTrasaction != -10 || result.Results[2].StartingTrasaction != 10 {
		t.Errorf("results = %+v, want all targets", result.Results)
	}
}

func TestMonteCarloConvertersReturnPercentileErrors(t *testing.T) {
	if _, err := ToProjectCapitalMonteCarloVM(nil, false, []float64{5, 50, 95}); err == nil {
		t.Error("ToProjectCapitalMonteCarloVM() expected an error for no results")
	}
	if _, err := ToFindTargetMonteCarloVM([]float64{math.NaN()}, false, []float64{5, 50, 95}); err == nil {
		t.Error("ToFindTargetMonteCarloVM() expected an error for NaN results")
	}
}
