package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dev-andreas/clinance/internal/simulation"
)

func TestBuildRows(t *testing.T) {
	result := simulation.CapitalProjectionResult{
		Months: []simulation.CapitalProjectionMonth{
			{Capital: 1000, DepositSum: 0, WithdrawalSum: 0},
			{Capital: 1100, DepositSum: 100, WithdrawalSum: 0}, // +100 deposit
			{Capital: 1210, DepositSum: 200, WithdrawalSum: 0}, // +100 deposit +10 interest
			{Capital: 1205, DepositSum: 200, WithdrawalSum: 5}, // -5 withdrawal
		},
	}

	rows := BuildRows(result)
	if len(rows) != 4 {
		t.Fatalf("expected 4 rows, got %d", len(rows))
	}

	// Month 0: start row
	r0 := rows[0]
	if r0.Month != 0 || r0.Year != 0 || r0.MonthInYear != 0 {
		t.Fatalf("month 0 metadata wrong: %+v", r0)
	}
	if r0.CapitalEnd != 1000 || r0.DepositedThisMonth != 0 || r0.WithdrawnThisMonth != 0 || r0.InterestEarnedThisMonth != 0 {
		t.Fatalf("month 0 values wrong: %+v", r0)
	}

	// Month 1: deposit only
	r1 := rows[1]
	if r1.Month != 1 || r1.Year != 1 || r1.MonthInYear != 1 {
		t.Fatalf("month 1 metadata wrong: %+v", r1)
	}
	if r1.DepositedThisMonth != 100 || r1.WithdrawnThisMonth != 0 || r1.InterestEarnedThisMonth != 0 || r1.TotalInterestEarned != 0 {
		t.Fatalf("month 1 values wrong: %+v", r1)
	}

	// Month 2: deposit + interest
	r2 := rows[2]
	if r2.DepositedThisMonth != 100 || r2.InterestEarnedThisMonth != 10 || r2.TotalInterestEarned != 10 {
		t.Fatalf("month 2 values wrong: %+v", r2)
	}

	// Month 3: withdrawal, no interest
	r3 := rows[3]
	if r3.WithdrawnThisMonth != 5 || r3.InterestEarnedThisMonth != 0 || r3.TotalInterestEarned != 10 {
		t.Fatalf("month 3 values wrong: %+v", r3)
	}
}

func TestRenderCSV(t *testing.T) {
	result := simulation.CapitalProjectionResult{Months: []simulation.CapitalProjectionMonth{{Capital: 1000}, {Capital: 1105, DepositSum: 100}}}
	var buf bytes.Buffer
	if err := Render(&buf, FormatCSV, result); err != nil {
		t.Fatalf("render error: %v", err)
	}
	out := buf.String()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines (header + 2 rows), got %d: %q", len(lines), out)
	}
	if !strings.Contains(lines[0], "month,year,month_in_year,capital_end") {
		t.Fatalf("unexpected header: %s", lines[0])
	}
	if !strings.Contains(lines[0], "total_interest_earned") {
		t.Fatalf("missing interest column in header: %s", lines[0])
	}
	if lines[1] != "0,0,0,1000.00,0.00,0.00,0.00,0.00,0.00,0.00" {
		t.Fatalf("unexpected first row: %s", lines[1])
	}
	// month 1: +100 deposit, +5 interest
	if lines[2] != "1,1,1,1105.00,100.00,0.00,5.00,100.00,0.00,5.00" {
		t.Fatalf("unexpected second row: %s", lines[2])
	}
}

func TestRenderTable(t *testing.T) {
	result := simulation.CapitalProjectionResult{Months: []simulation.CapitalProjectionMonth{{Capital: 1000}, {Capital: 900, WithdrawalSum: 100}}}
	var buf bytes.Buffer
	if err := Render(&buf, FormatTable, result); err != nil {
		t.Fatalf("render error: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"MONTH", "CAPITAL_END", "INTEREST_THIS_MONTH", "TOTAL_INTEREST_EARNED", "1000.00", "900.00"} {
		if !strings.Contains(out, want) {
			t.Fatalf("table output missing %q:\n%s", want, out)
		}
	}
}

func TestRenderYAML(t *testing.T) {
	result := simulation.CapitalProjectionResult{Months: []simulation.CapitalProjectionMonth{{Capital: 1000}, {Capital: 1100, DepositSum: 100}}}
	var buf bytes.Buffer
	if err := Render(&buf, FormatYAML, result); err != nil {
		t.Fatalf("render error: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"- month: 0",
		"  capital_end: 1000.00",
		"  interest_earned_this_month: 0.00",
		"- month: 1",
		"  deposited_this_month: 100.00",
		"  total_interest_earned: 0.00",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("yaml output missing %q:\n%s", want, out)
		}
	}
}
