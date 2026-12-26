package viewmodel

import (
	"errors"

	"github.com/dev-andreas/clinance/internal/business"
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

func ToProjectCapitalVM(result business.CapitalHistoryReader) ProjectCapitalVM {
	if result == nil || result.Len() == 0 {
		return ProjectCapitalVM{}
	}
	return ProjectCapitalVM{
		EndingCapital: result.Capital(result.Len() - 1),
		Duration:      result.Len() - 1,
		Months:        toCapitalProjectionMonths(result),
	}
}

type FindTargetResult struct {
	Target float64
}

type FindTargetVM struct {
	FindTargetResult
	Months []CapitalProjectionMonth
}

func ToFindTargetVM(target float64, result business.CapitalHistoryReader) FindTargetVM {
	return FindTargetVM{
		Target: target,
		Months: toCapitalProjectionMonths(result),
	}
}

type MonteCarloSummary struct {
	Mean        float64
	Max         float64
	Min         float64
	Percentiles map[float64]float64
}

type ProjectCapitalMonteCarloVM struct {
	EndingCapital MonteCarloSummary
	Duration      MonteCarloSummary
	Results       []ProjectCapitalResult
}

func ToProjectCapitalMonteCarloVM(results []business.ProjectMonteCarloTrial) (ProjectCapitalMonteCarloVM, error) {
	endingCapitalValues := make([]float64, len(results))
	durationValues := make([]float64, len(results))
	vmResults := make([]ProjectCapitalResult, len(results))
	for i, result := range results {
		endingCapitalValues[i] = result.EndingCapital
		durationValues[i] = float64(result.Duration)
		vmResults[i] = ProjectCapitalResult{
			EndingCapital: result.EndingCapital,
			Duration:      result.Duration,
		}
	}

	endingCapitalSummary, err := toMonteCarloSummary(endingCapitalValues)
	if err != nil {
		return ProjectCapitalMonteCarloVM{}, err
	}
	durationSummary, err := toMonteCarloSummary(durationValues)
	if err != nil {
		return ProjectCapitalMonteCarloVM{}, err
	}
	return ProjectCapitalMonteCarloVM{
		EndingCapital: endingCapitalSummary,
		Duration:      durationSummary,
		Results:       vmResults,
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

func toCapitalProjectionMonths(history business.CapitalHistoryReader) []CapitalProjectionMonth {
	if history == nil {
		return nil
	}
	result := make([]CapitalProjectionMonth, history.Len())
	for i := range history.Len() {
		result[i] = CapitalProjectionMonth{
			Month:       i,
			Capital:     history.Capital(i),
			Transaction: history.Transaction(i),
		}
	}
	return result
}

func toMonteCarloSummary(values []float64) (MonteCarloSummary, error) {
	if len(values) == 0 {
		return MonteCarloSummary{}, errors.New("cannot summarize no values")
	}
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
