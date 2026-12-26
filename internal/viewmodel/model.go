package viewmodel

import (
	"github.com/dev-andreas/clinance/internal/projection"
	"github.com/dev-andreas/clinance/internal/stochastic"
)

type CapitalProjectionMonth struct {
	Month       int
	Capital     float64
	Transaction float64
}

type ProjectCapitalResult struct {
	EndingCapital float64
	Duration      int
}

type ProjectCapitalVM struct {
	ProjectCapitalResult
	Months []CapitalProjectionMonth
}

func ToProjectCapitalVM(result projection.CapitalProjectionResult) ProjectCapitalVM {
	return ProjectCapitalVM{
		EndingCapital: result.EndingCapital,
		Duration:      result.Duration,
		Months: toCapitalProjectionMonths(result.Months),
	}
}

type FindTargetResult struct {
	Target float64
}

type FindTargetVM struct {
	FindTargetResult
	Months []CapitalProjectionMonth
}

func ToFindTargetVM(target float64, result projection.CapitalProjectionResult) FindTargetVM {
	return FindTargetVM{
		Target: target,
		Months: toCapitalProjectionMonths(result.Months),
	}
}

type MonteCarloSummary struct {
	Mean        float64
	Max         float64
	Min         float64
	Percentiles map[float64]float64
}

type ProjectCapitalMonteCarloVM struct {
	MonteCarloSummary
	Results []ProjectCapitalResult
}

func ToProjectCapitalMonteCarloVM(results []projection.CapitalProjectionResult) (ProjectCapitalMonteCarloVM, error) {
	values := make([]float64, len(results))
	vmResults := make([]ProjectCapitalResult, len(results))
	for i, result := range results {
		values[i] = result.EndingCapital
		vmResults[i] = ProjectCapitalResult{
			EndingCapital: result.EndingCapital,
			Duration:      result.Duration,
		}
	}

	summary, err := toMonteCarloSummary(values)
	if err != nil {
		return ProjectCapitalMonteCarloVM{}, err
	}
	return ProjectCapitalMonteCarloVM{
		MonteCarloSummary: summary,
		Results:           vmResults,
	}, nil
}

type FindTargetMonteCarloVM struct {
	MonteCarloSummary
	Results []FindTargetResult
}

func ToFindTargetMonteCarloVM(targets []float64) (FindTargetMonteCarloVM, error) {
	vmResults := make([]FindTargetResult, len(targets))
	for i, target := range targets {
		vmResults[i] = FindTargetResult{Target: target}
	}

	summary, err := toMonteCarloSummary(targets)
	if err != nil {
		return FindTargetMonteCarloVM{}, err
	}
	return FindTargetMonteCarloVM{
		MonteCarloSummary: summary,
		Results:           vmResults,
	}, nil
}

var monteCarloPercentiles = []float64{5, 25, 50, 75, 95}

func toCapitalProjectionMonths(months []projection.CapitalProjectionMonth) []CapitalProjectionMonth {
	result := make([]CapitalProjectionMonth, len(months))
	for i, month := range months {
		result[i] = CapitalProjectionMonth{
			Month:       i,
			Capital:     month.Capital,
			Transaction: month.Transaction,
		}
	}
	return result
}

func toMonteCarloSummary(values []float64) (MonteCarloSummary, error) {
	percentiles, err := stochastic.GetPercentiles(values, monteCarloPercentiles)
	if err != nil {
		return MonteCarloSummary{}, err
	}

	summary := MonteCarloSummary{
		Min:         values[0],
		Max:         values[0],
		Percentiles: make(map[float64]float64, len(percentiles)),
	}
	for _, value := range values {
		summary.Mean += value / float64(len(values))
		summary.Min = min(summary.Min, value)
		summary.Max = max(summary.Max, value)
	}
	for _, percentile := range percentiles {
		summary.Percentiles[percentile.Percentile] = percentile.Value
	}
	return summary, nil
}
