package viewmodel

import (
	"errors"

	"github.com/dev-andreas/clinance/internal/business"
	"github.com/dev-andreas/clinance/internal/stochastic"
)

type CapitalProjectionMonth struct {
	Month       int     `yaml:"month"`
	Capital     float64 `yaml:"capital"`
	Transaction float64 `yaml:"transaction"`
}

type ProjectCapitalResult struct {
	EndingCapital float64 `yaml:"ending_capital"`
	Duration      int     `yaml:"duration"`
}

type ProjectCapitalVM struct {
	ProjectCapitalResult `yaml:",inline"`
	Months               []CapitalProjectionMonth `yaml:"months"`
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
	StartingTrasaction float64 `yaml:"starting_transaction"`
}

type FindTargetVM struct {
	FindTargetResult `yaml:",inline"`
	Months           []CapitalProjectionMonth `yaml:"months"`
}

func ToFindTargetVM(target float64, result business.CapitalHistoryReader) FindTargetVM {
	return FindTargetVM{
		StartingTrasaction: target,
		Months:             toCapitalProjectionMonths(result),
	}
}

type MonteCarloSummary struct {
	Mean        float64             `yaml:"mean"`
	Max         float64             `yaml:"max"`
	Min         float64             `yaml:"min"`
	Percentiles map[float64]float64 `yaml:"percentiles,omitempty"`
}

type ProjectCapitalMonteCarloVM struct {
	EndingCapital MonteCarloSummary      `yaml:"starting_transaction"`
	Duration      MonteCarloSummary      `yaml:"duration"`
	Results       []ProjectCapitalResult `yaml:"results,omitempty"`
}

func ToProjectCapitalMonteCarloVM(results []business.ProjectMonteCarloTrial, includeResults bool, percentiles []float64) (ProjectCapitalMonteCarloVM, error) {
	endingCapitalValues := make([]float64, len(results))
	durationValues := make([]float64, len(results))
	var vmResults []ProjectCapitalResult
	if includeResults {
		vmResults = make([]ProjectCapitalResult, len(results))
	}
	for i, result := range results {
		endingCapitalValues[i] = result.EndingCapital
		durationValues[i] = float64(result.Duration)
		if includeResults {
			vmResults[i] = ProjectCapitalResult{
				EndingCapital: result.EndingCapital,
				Duration:      result.Duration,
			}
		}
	}

	endingCapitalSummary, err := toMonteCarloSummary(endingCapitalValues, percentiles)
	if err != nil {
		return ProjectCapitalMonteCarloVM{}, err
	}
	durationSummary, err := toMonteCarloSummary(durationValues, percentiles)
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
	MonteCarloSummary `yaml:"starting_transaction"`
	Results           []FindTargetResult `yaml:"results,omitempty"`
}

func ToFindTargetMonteCarloVM(targets []float64, includeResults bool, percentiles []float64) (FindTargetMonteCarloVM, error) {
	var vmResults []FindTargetResult
	if includeResults {
		vmResults = make([]FindTargetResult, len(targets))
		for i, target := range targets {
			vmResults[i] = FindTargetResult{StartingTrasaction: target}
		}
	}

	summary, err := toMonteCarloSummary(targets, percentiles)
	if err != nil {
		return FindTargetMonteCarloVM{}, err
	}
	return FindTargetMonteCarloVM{
		MonteCarloSummary: summary,
		Results:           vmResults,
	}, nil
}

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

func toMonteCarloSummary(values []float64, requestedPercentiles []float64) (MonteCarloSummary, error) {
	if len(values) == 0 {
		return MonteCarloSummary{}, errors.New("cannot summarize no values")
	}
	percentiles, err := stochastic.GetPercentiles(values, requestedPercentiles)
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
