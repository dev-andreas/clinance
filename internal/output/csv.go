package output

import (
	"encoding/csv"
	"io"
	"strconv"

	"github.com/dev-andreas/finance-planner/internal/model"
)

type csvWriter struct{ precision int }

func (c csvWriter) Write(w io.Writer, r model.Result) error {
	cw := csv.NewWriter(w)
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', c.precision, 64) }
	if err := cw.Write([]string{"period", "month", "rate_percent", "deposits", "interest", "contributions", "balance"}); err != nil {
		return err
	}
	for _, x := range r.Periods {
		rec := []string{strconv.Itoa(x.Index), strconv.Itoa(x.Month), f(x.Rate * 100), f(x.Deposits), f(x.Interest), f(x.Contributions), f(x.Balance)}
		if err := cw.Write(rec); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}