package cli

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"text/tabwriter"

	"github.com/dev-andreas/clinance/internal/simulation"
)

type outputRow struct {
	Month       int
	Capital     float64
	Deposits    float64
	Withdrawals float64
}

func writeOutput(w io.Writer, format outputFormat, result simulation.CapitalProjectionResult) error {
	rows := make([]outputRow, len(result.Months))
	for i, month := range result.Months {
		rows[i] = outputRow{
			Month:       i,
			Capital:     month.Capital,
			Deposits:    month.DepositSum,
			Withdrawals: month.WithdrawalSum,
		}
	}

	switch format {
	case formatTable:
		return writeTable(w, rows)
	case formatCSV:
		return writeCSV(w, rows)
	case formatYAML:
		return writeYAML(w, rows)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func writeTable(w io.Writer, rows []outputRow) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "Month\tCapital\tDeposits\tWithdrawals")
	for _, row := range rows {
		fmt.Fprintf(
			tw,
			"%d\t%s\t%s\t%s\n",
			row.Month,
			formatMoney(row.Capital),
			formatMoney(row.Deposits),
			formatMoney(row.Withdrawals),
		)
	}
	return tw.Flush()
}

func writeCSV(w io.Writer, rows []outputRow) error {
	cw := csv.NewWriter(w)

	if err := cw.Write([]string{"month", "capital", "deposits", "withdrawals"}); err != nil {
		return err
	}
	for _, row := range rows {
		record := []string{
			strconv.Itoa(row.Month),
			formatMoney(row.Capital),
			formatMoney(row.Deposits),
			formatMoney(row.Withdrawals),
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
			"  - month: %d\n    capital: %s\n    deposits: %s\n    withdrawals: %s\n",
			row.Month,
			formatMoney(row.Capital),
			formatMoney(row.Deposits),
			formatMoney(row.Withdrawals),
		); err != nil {
			return err
		}
	}
	return nil
}

func formatMoney(value float64) string {
	return strconv.FormatFloat(value, 'f', 2, 64)
}
