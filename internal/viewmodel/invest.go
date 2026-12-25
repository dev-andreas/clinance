package viewmodel

import (
	"github.com/dev-andreas/clinance/internal/business"
	"github.com/dev-andreas/clinance/internal/projection"
	"github.com/dev-andreas/clinance/internal/stochastic"
)

type InvestVM struct {
	EndingCapital float64
	Duration float64
	Months []projection.CapitalProjectionMonth
}

type InvestTargetVM struct {
	TargetInvestment float64
	Months []projection.CapitalProjectionMonth
}



type InvestMonteCarloVM struct {
	Percentiles []stochastic.Percentile
	Trials []projection.CapitalProjectionResultWithoutMonths 
}

type InvestTargetMonteCarloVM struct {
	Percentiles []stochastic.Percentile
	Trials []business.FindInvestmentTargetMCResult
}