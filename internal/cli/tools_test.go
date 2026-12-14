package cli

import (
	"math"
	"testing"
)

func almostEq(a, b float64) bool { return math.Abs(a-b) < 0.01 }

func TestRunInvestBasic(t *testing.T) {
	res, format, err := runInvest(map[string]string{
		"starting-capital": "1000",
		"duration":         "6m",
		"interest-rate":    "0%",
		"invest":           "100",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if format != FormatTable {
		t.Fatalf("expected default table format, got %q", format)
	}
	if len(res.Months) != 7 { // month 0 + 6 months
		t.Fatalf("expected 7 months, got %d", len(res.Months))
	}
	last := res.Months[len(res.Months)-1]
	if !almostEq(last.Capital, 1600) || !almostEq(last.DepositSum, 600) {
		t.Fatalf("unexpected result: %+v", last)
	}
}

func TestRunInvestWithIncreaseAndStop(t *testing.T) {
	res, _, err := runInvest(map[string]string{
		"starting-capital": "1000",
		"duration":         "10y",
		"interest-rate":    "0%",
		"invest":           "100",
		"invest-increase":  "10%:1m",
		"stop-at":          "at-capital:1500",
		"format":           "csv",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	last := res.Months[len(res.Months)-1]
	if last.Capital < 1500 {
		t.Fatalf("expected stop at >= 1500, got %v", last.Capital)
	}
	// should stop before full duration (121 months)
	if len(res.Months) >= 121 {
		t.Fatalf("expected early stop, got %d months", len(res.Months))
	}
}

func TestRunInvestInvalidInput(t *testing.T) {
	_, _, err := runInvest(map[string]string{
		"starting-capital": "-1",
		"duration":         "6m",
		"interest-rate":    "0%",
		"invest":           "100",
	})
	if err == nil {
		t.Fatal("expected error for invalid starting capital")
	}
}

func TestRunWithdrawAbs(t *testing.T) {
	res, format, err := runWithdraw(map[string]string{
		"starting-capital": "10000",
		"duration":         "5m",
		"interest-rate":    "0%",
		"withdrawal":       "abs:1000:1m",
		"format":           "yaml",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if format != FormatYAML {
		t.Fatalf("expected yaml, got %q", format)
	}
	last := res.Months[len(res.Months)-1]
	if !almostEq(last.Capital, 5000) || !almostEq(last.WithdrawalSum, 5000) {
		t.Fatalf("unexpected result: %+v", last)
	}
}

func TestRunWithdrawRel(t *testing.T) {
	// 4% per year, paid monthly, reference is start-of-year capital.
	// Starting 100000, 0% interest, 12 months => 12 * (100000*0.04) = 48000 withdrawn.
	res, _, err := runWithdraw(map[string]string{
		"starting-capital": "100000",
		"duration":         "1y",
		"interest-rate":    "0%",
		"withdrawal":       "rel:4%",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	last := res.Months[len(res.Months)-1]
	if !almostEq(last.Capital, 52000) || !almostEq(last.WithdrawalSum, 48000) {
		t.Fatalf("unexpected result: %+v", last)
	}
}

func TestRunWithdrawStopAtCapital(t *testing.T) {
	res, _, err := runWithdraw(map[string]string{
		"starting-capital": "10000",
		"duration":         "5y",
		"interest-rate":    "0%",
		"withdrawal":       "abs:1000:1m",
		"stop-at":          "at-capital:0",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	last := res.Months[len(res.Months)-1]
	if !almostEq(last.Capital, 0) {
		t.Fatalf("expected capital 0, got %v", last.Capital)
	}
	if len(res.Months) != 11 { // start + 10 months
		t.Fatalf("expected 11 rows, got %d", len(res.Months))
	}
}

func TestRunWithdrawInvalidMode(t *testing.T) {
	_, _, err := runWithdraw(map[string]string{
		"starting-capital": "10000",
		"duration":         "1y",
		"interest-rate":    "0%",
		"withdrawal":       "foo:100",
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDefaultRegistryContainsBuiltInTools(t *testing.T) {
	reg := NewDefaultRegistry()
	if _, ok := reg.Lookup("invest"); !ok {
		t.Fatal("missing invest tool")
	}
	if _, ok := reg.Lookup("withdraw"); !ok {
		t.Fatal("missing withdraw tool")
	}
	if len(reg.Tools()) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(reg.Tools()))
	}
}
