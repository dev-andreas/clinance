package output

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/dev-andreas/clinance/internal/simulation"
)

type Format string

const (
	FormatTable      Format = "table"
	FormatCSV        Format = "csv"
	FormatYAML       Format = "yaml"
	FormatInvestment Format = "investment"
)

func ParseFormat(s string) (Format, error) {
	format := Format(strings.TrimSpace(s))
	switch format {
	case FormatTable, FormatCSV, FormatYAML, FormatInvestment:
		return format, nil
	default:
		return "", fmt.Errorf("invalid output format %q: expected table, csv, yaml or investment", s)
	}
}

// WriteInvestment writes a single monetary value, e.g. the required
// investment per period returned by a target calculation.
func WriteInvestment(w io.Writer, value float64) error {
	_, err := fmt.Fprintln(w, formatMoney(value))
	return err
}

type outputRow struct {
	Month       int
	Capital     float64
	Transaction float64
}

func Write(w io.Writer, format Format, result simulation.CapitalProjectionResult) error {
	rows := make([]outputRow, len(result.Months))
	for i, month := range result.Months {
		rows[i] = outputRow{
			Month:       i,
			Capital:     month.Capital,
			Transaction: month.Transaction,
		}
	}

	switch format {
	case FormatTable:
		return writeTable(w, rows)
	case FormatCSV:
		return writeCSV(w, rows)
	case FormatYAML:
		return writeYAML(w, rows)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func writeTable(w io.Writer, rows []outputRow) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "Month\tCapital\tTransaction")
	for _, row := range rows {
		fmt.Fprintf(
			tw,
			"%d\t%s\t%s\n",
			row.Month,
			formatMoney(row.Capital),
			formatMoney(row.Transaction),
		)
	}
	return tw.Flush()
}

func writeCSV(w io.Writer, rows []outputRow) error {
	cw := csv.NewWriter(w)

	if err := cw.Write([]string{"month", "capital", "transaction"}); err != nil {
		return err
	}
	for _, row := range rows {
		record := []string{
			strconv.Itoa(row.Month),
			formatMoney(row.Capital),
			formatMoney(row.Transaction),
		}
		if err := cw.Write(record); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}

func writeYAML(w io.Writer, rows []outputRow) error {
	if _, err := fmt.Fprintln(w, "months:"); err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := fmt.Fprintf(
			w,
			"  - month: %d\n    capital: %s\n    transaction: %s\n",
			row.Month,
			formatMoney(row.Capital),
			formatMoney(row.Transaction),
		); err != nil {
			return err
		}
	}
	return nil
}

func formatMoney(value float64) string {
	return strconv.FormatFloat(value, 'f', 2, 64)
}
