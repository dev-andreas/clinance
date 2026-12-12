package output

import (
	"encoding/json"
	"io"
	"math"

	"github.com/dev-andreas/clinance/internal/model"
)

type jsonWriter struct{ precision int }

type jsonSummary struct {
	Contributed float64 `json:"contributed"`
	Withdrawn   float64 `json:"withdrawn"`
	Interest    float64 `json:"interest"`
	Final       float64 `json:"final"`
}

type jsonFinding struct {
	Name  string  `json:"name"`
	Label string  `json:"label"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

type jsonDoc struct {
	Finding *jsonFinding   `json:"finding,omitempty"`
	Periods []model.Period `json:"periods"`
	Summary jsonSummary    `json:"summary"`
}

func (j jsonWriter) Write(w io.Writer, r model.Result) error {
	round := func(v float64) float64 {
		s := math.Pow10(j.precision)
		return math.Round(v*s) / s
	}
	doc := jsonDoc{
		Periods: make([]model.Period, len(r.Periods)),
		Summary: jsonSummary{round(r.TotalContributed()), round(r.TotalWithdrawn()), round(r.TotalInterest()), round(r.Final())},
	}

	if f := r.Finding; f != nil {
		unit := "amount"
		if f.Unit == model.UnitMonths {
			unit = "months"
		} else if f.Unit == model.UnitPercent {
			unit = "percent"
		}
		doc.Finding = &jsonFinding{
			Name:  f.Key,
			Label: f.Label,
			Value: roundFinding(*f, j.precision),
			Unit:  unit,
		}
	}

	for i, p := range r.Periods {
		p.Deposits, p.Withdrawals, p.Interest, p.Contributions, p.Balance =
			round(p.Deposits), round(p.Withdrawals), round(p.Interest), round(p.Contributions), round(p.Balance)
		doc.Periods[i] = p
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}
