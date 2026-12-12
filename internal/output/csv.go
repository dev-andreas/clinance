package output

import (
	"encoding/csv"
	"io"
	"strconv"

	"github.com/dev-andreas/clinance/internal/model"
)

type csvWriter struct {
	precision int
}

func (c csvWriter) Write(w io.Writer, r model.Result) error {
	cw := csv.NewWriter(w)

	f := func(v float64) string {
		return strconv.FormatFloat(v, 'f', c.precision, 64)
	}

	header := []string{
		"type",
		"finding_name",
		"finding_label",
		"finding_value",
		"finding_unit",
		"period",
		"month",
		"rate_percent",
		"deposits",
		"withdrawals",
		"interest",
		"contributions",
		"balance",
	}

	if err := cw.Write(header); err != nil {
		return err
	}

	// Write solver finding, if present.
	if r.Finding != nil {
		unit := "amount"
		if r.Finding.Unit == model.UnitMonths {
			unit = "months"
		} else if r.Finding.Unit == model.UnitPercent {
			unit = "percent"
		}

		record := []string{
			"finding",
			r.Finding.Key,
			r.Finding.Label,
			f(r.Finding.Value),
			unit,
			"", "", "", "", "", "", "", "",
		}

		if err := cw.Write(record); err != nil {
			return err
		}
	}

	// Write simulation periods.
	for _, p := range r.Periods {
		record := []string{
			"period",
			"", "", "", "",
			strconv.Itoa(p.Index),
			strconv.Itoa(p.Month),
			f(p.Rate * 100),
			f(p.Deposits),
			f(p.Withdrawals),
			f(p.Interest),
			f(p.Contributions),
			f(p.Balance),
		}

		if err := cw.Write(record); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}
