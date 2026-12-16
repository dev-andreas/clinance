package cli

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/dev-andreas/clinance/internal/simulation"
)

func almostEqual(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestParsePositiveFloat(t *testing.T) {
	got, err := ParsePositiveFloat("amount", "12.5")
	if err != nil || got != 12.5 {
		t.Fatalf("expected 12.5, got %v err=%v", got, err)
	}

	for _, in := range []string{"0", "-1", "abc", "NaN", "Inf"} {
		_, err := ParsePositiveFloat("amount", in)
		if err == nil {
			t.Fatalf("expected error for %q", in)
		}
		if !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("expected ErrInvalidArgument for %q, got %v", in, err)
		}
	}
}

func TestParseDurationMonths(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"10y", 120},
		{"120m", 120},
		{"6m", 6},
	}
	for _, tt := range tests {
		got, err := ParseDurationMonths("duration", tt.in)
		if err != nil || got != tt.want {
			t.Fatalf("%s: got %d err=%v want %d", tt.in, got, err, tt.want)
		}
	}
	for _, in := range []string{"0y", "-1m", "10", "10w", "1.5y"} {
		if _, err := ParseDurationMonths("duration", in); err == nil {
			t.Fatalf("expected error for %q", in)
		}
	}
}

func TestParsePercentSpec(t *testing.T) {
	got, err := ParsePercentSpec("increase", "2%")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !almostEqual(got.Rate, 0.02) || got.IntervalMonths != 12 || got.IntervalGiven {
		t.Fatalf("unexpected spec: %+v", got)
	}

	got, err = ParsePercentSpec("increase", "1.5%:6m")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !almostEqual(got.Rate, 0.015) || got.IntervalMonths != 6 || !got.IntervalGiven {
		t.Fatalf("unexpected spec: %+v", got)
	}

	for _, in := range []string{"2", "-1%", "2%:0m", "2%:1x", "2%:1y:2m"} {
		if _, err := ParsePercentSpec("increase", in); err == nil {
			t.Fatalf("expected error for %q", in)
		}
	}
}

func TestParseInterestSpecSingleAndList(t *testing.T) {
	got, err := ParseInterestSpec("interest-rate", "5%", 120)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.Rates) != 1 || !almostEqual(got.Rates[0], 0.05) || got.IntervalMonths != 12 {
		t.Fatalf("unexpected spec: %+v", got)
	}

	got, err = ParseInterestSpec("interest-rate", "3.5%:1m", 12)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.Rates) != 1 || !almostEqual(got.Rates[0], 0.035) || got.IntervalMonths != 1 {
		t.Fatalf("unexpected spec: %+v", got)
	}

	got, err = ParseInterestSpec("interest-rate", "2%,2.5%,3%:1y", 36)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.Rates) != 3 || got.IntervalMonths != 12 {
		t.Fatalf("unexpected spec: %+v", got)
	}
	want := []float64{0.02, 0.025, 0.03}
	for i := range want {
		if !almostEqual(got.Rates[i], want[i]) {
			t.Fatalf("rate %d: got %v want %v", i, got.Rates[i], want[i])
		}
	}
}

func TestParseInterestSpecCoverageValidation(t *testing.T) {
	_, err := ParseInterestSpec("interest-rate", "2%,3%:1y", 36)
	if err == nil {
		t.Fatal("expected coverage error")
	}
	if !strings.Contains(err.Error(), "cover 24 month(s)") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBuildInterestRate(t *testing.T) {
	single := BuildInterestRate(InterestSpec{Rates: []float64{0.05}, IntervalMonths: 12})
	if single(0, nil) != 0.05 || single(99, nil) != 0.05 {
		t.Fatal("single-rate interest should be constant")
	}

	list := BuildInterestRate(InterestSpec{Rates: []float64{0.01, 0.02, 0.03}, IntervalMonths: 12})
	cases := map[int]float64{0: 0.01, 11: 0.01, 12: 0.02, 23: 0.02, 24: 0.03, 99: 0.03}
	for month, want := range cases {
		if got := list(month, nil); !almostEqual(got, want) {
			t.Fatalf("month %d: got %v want %v", month, got, want)
		}
	}
}

func TestParseSavingsSpec(t *testing.T) {
	got, err := ParseSavingsSpec("invest", "100")
	if err != nil || got.Amount != 100 || got.IntervalMonths != 1 {
		t.Fatalf("unexpected result: %+v err=%v", got, err)
	}
	got, err = ParseSavingsSpec("invest", "500:1y")
	if err != nil || got.Amount != 500 || got.IntervalMonths != 12 {
		t.Fatalf("unexpected result: %+v err=%v", got, err)
	}
	for _, in := range []string{"0", "-1:1m", "100:0m", "100:1m:2m"} {
		if _, err := ParseSavingsSpec("invest", in); err == nil {
			t.Fatalf("expected error for %q", in)
		}
	}
}

func TestParseWithdrawalSpec(t *testing.T) {
	abs, err := ParseWithdrawalSpec("withdrawal", "abs:1000:1m")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if abs.Mode != "abs" || abs.Amount != 1000 || abs.TransactionMonths != 1 {
		t.Fatalf("unexpected abs spec: %+v", abs)
	}

	rel, err := ParseWithdrawalSpec("withdrawal", "rel:4%")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rel.Mode != "rel" || !almostEqual(rel.Fraction, 0.04) || rel.TransactionMonths != 1 || rel.ReferenceMonths != 12 {
		t.Fatalf("unexpected rel spec: %+v", rel)
	}

	rel, err = ParseWithdrawalSpec("withdrawal", "rel:4%:1m:1y")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rel.Mode != "rel" || !almostEqual(rel.Fraction, 0.04) || rel.TransactionMonths != 1 || rel.ReferenceMonths != 12 {
		t.Fatalf("unexpected rel spec: %+v", rel)
	}

	for _, in := range []string{"1000", "foo:1", "abs:-1", "rel:4", "rel:4%:1m", "rel:0%"} {
		if _, err := ParseWithdrawalSpec("withdrawal", in); err == nil {
			t.Fatalf("expected error for %q", in)
		}
	}
}

func TestParseStopSpecAndBuild(t *testing.T) {
	none, err := ParseStopSpec("stop-at", "none")
	if err != nil || none.Kind != "none" {
		t.Fatalf("unexpected result: %+v err=%v", none, err)
	}
	at, err := ParseStopSpec("stop-at", "capital:1000")
	if err != nil || at.Kind != "capital" || at.Value != 1000 {
		t.Fatalf("unexpected result: %+v err=%v", at, err)
	}
	if _, err := ParseStopSpec("stop-at", "capital:-1"); err == nil {
		t.Fatal("expected error")
	}

	srHigh := &simulation.CapitalProjectionResult{Months: []simulation.CapitalProjectionMonth{{Capital: 1500}}}
	srLow := &simulation.CapitalProjectionResult{Months: []simulation.CapitalProjectionMonth{{Capital: 500}}}
	if BuildStopCriterion(none, "up")(srHigh) {
		t.Fatal("none should not stop")
	}
	// up: stop when capital >= 1000
	if !BuildStopCriterion(at, "up")(srHigh) || BuildStopCriterion(at, "up")(srLow) {
		t.Fatal("up stop criterion incorrect")
	}
	// down: stop when capital <= 1000
	if !BuildStopCriterion(at, "down")(srLow) || BuildStopCriterion(at, "down")(srHigh) {
		t.Fatal("down stop criterion incorrect")
	}
}

func TestParseFormat(t *testing.T) {
	for in, want := range map[string]Format{"table": FormatTable, "CSV": FormatCSV, "yaml": FormatYAML} {
		got, err := ParseFormat("format", in)
		if err != nil || got != want {
			t.Fatalf("%s: got %v err=%v want %v", in, got, err, want)
		}
	}
	_, err := ParseFormat("format", "json")
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, got %v", err)
	}
}
