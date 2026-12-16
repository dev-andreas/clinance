// This file formats simulation results for output.
// It converts SimulationMonth records into user-facing rows (including derived
// per-period and total interest values) and renders them as table, CSV, or YAML.
package cli

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/dev-andreas/clinance/internal/simulation"
)

// OutputRow is a user-facing row for one simulated month (one SimulationMonth).
type OutputRow struct {
	Month                int     `yaml:"month" json:"month"`
	Year                 int     `yaml:"year" json:"year"`
	MonthInYear          int     `yaml:"month_in_year" json:"month_in_year"`
	CapitalEnd           float64 `yaml:"capital_end" json:"capital_end"`
	DepositedThisMonth   float64 `yaml:"deposited_this_month" json:"deposited_this_month"`
	WithdrawnThisMonth   float64 `yaml:"withdrawn_this_month" json:"withdrawn_this_month"`
	InterestEarnedThisMonth float64 `yaml:"interest_earned_this_month" json:"interest_earned_this_month"`
	TotalDeposited       float64 `yaml:"total_deposited" json:"total_deposited"`
	TotalWithdrawn      float64 `yaml:"total_withdrawn" json:"total_withdrawn"`
	TotalInterestEarned  float64 `yaml:"total_interest_earned" json:"total_interest_earned"`
}

func BuildRows(result simulation.CapitalProjectionResult) []OutputRow {
	rows := make([]OutputRow, 0, len(result.Months))
	totalInterest := 0.0
	for i, m := range result.Months {
		row := OutputRow{
			Month:          i,
			Year:           0,
			MonthInYear:    0,
			CapitalEnd:     m.Capital,
			TotalDeposited: m.DepositSum,
			TotalWithdrawn: m.WithdrawalSum,
		}
		// Month 0 is the starting point (before any simulation step).
		// For months > 0, the per-month amount is the delta of the cumulative sums.
		if i > 0 {
			prev := result.Months[i-1]
			row.DepositedThisMonth = m.DepositSum - prev.DepositSum
			row.WithdrawnThisMonth = m.WithdrawalSum - prev.WithdrawalSum
			// Interest is whatever change in capital is not explained by deposits/withdrawals.
			interest := m.Capital - prev.Capital - row.DepositedThisMonth + row.WithdrawnThisMonth
			row.InterestEarnedThisMonth = interest
			totalInterest += interest
			// Represent year/month as the simulated period number (1-based month)
			row.Year = ((i - 1) / 12) + 1
			row.MonthInYear = ((i - 1) % 12) + 1
		}
		row.TotalInterestEarned = totalInterest
		rows = append(rows, row)
	}
	return rows
}

func formatMoney(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func formatInt(v int) string {
	return strconv.Itoa(v)
}

// Render writes rows in the requested format.
func Render(w io.Writer, format Format, result simulation.CapitalProjectionResult) error {
	rows := BuildRows(result)
	switch format {
	case FormatCSV:
		return renderCSV(w, rows)
	case FormatYAML:
		return renderYAML(w, rows)
	case FormatTable:
		fallthrough
	default:
		return renderTable(w, rows)
	}
}

func csvHeaders() []string {
	return []string{
		"month",
		"year",
		"month_in_year",
		"capital_end",
		"deposited_this_month",
		"withdrawn_this_month",
		"interest_earned_this_month",
		"total_deposited",
		"total_withdrawn",
		"total_interest_earned",
	}
}

func rowToStrings(r OutputRow) []string {
	return []string{
		formatInt(r.Month),
		formatInt(r.Year),
		formatInt(r.MonthInYear),
		formatMoney(r.CapitalEnd),
		formatMoney(r.DepositedThisMonth),
		formatMoney(r.WithdrawnThisMonth),
		formatMoney(r.InterestEarnedThisMonth),
		formatMoney(r.TotalDeposited),
		formatMoney(r.TotalWithdrawn),
		formatMoney(r.TotalInterestEarned),
	}
}

func renderCSV(w io.Writer, rows []OutputRow) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(csvHeaders()); err != nil {
		return err
	}
	for _, r := range rows {
		if err := cw.Write(rowToStrings(r)); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

func renderTable(w io.Writer, rows []OutputRow) error {
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	headers := []string{
		"MONTH",
		"YEAR",
		"MONTH_IN_YEAR",
		"CAPITAL_END",
		"DEPOSITED_THIS_MONTH",
		"WITHDRAWN_THIS_MONTH",
		"INTEREST_THIS_MONTH",
		"TOTAL_DEPOSITED",
		"TOTAL_WITHDRAWN",
		"TOTAL_INTEREST_EARNED",
	}
	fmt.Fprintln(tw, strings.Join(headers, "\t"))
	for _, r := range rows {
		fmt.Fprintln(tw, strings.Join(rowToStrings(r), "\t"))
	}
	return tw.Flush()
}

func renderYAML(w io.Writer, rows []OutputRow) error {
	// Hand-rolled YAML to keep output stable and dependency-free.
	for _, r := range rows {
		fmt.Fprintln(w, "- month:", r.Month)
		fmt.Fprintln(w, "  year:", r.Year)
		fmt.Fprintln(w, "  month_in_year:", r.MonthInYear)
		fmt.Fprintln(w, "  capital_end:", formatMoney(r.CapitalEnd))
		fmt.Fprintln(w, "  deposited_this_month:", formatMoney(r.DepositedThisMonth))
		fmt.Fprintln(w, "  withdrawn_this_month:", formatMoney(r.WithdrawnThisMonth))
		fmt.Fprintln(w, "  interest_earned_this_month:", formatMoney(r.InterestEarnedThisMonth))
		fmt.Fprintln(w, "  total_deposited:", formatMoney(r.TotalDeposited))
		fmt.Fprintln(w, "  total_withdrawn:", formatMoney(r.TotalWithdrawn))
		fmt.Fprintln(w, "  total_interest_earned:", formatMoney(r.TotalInterestEarned))
	}
	return nil
}
