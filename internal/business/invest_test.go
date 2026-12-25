package business

import (
	"math"
	"strings"
	"testing"

	"github.com/dev-andreas/clinance/internal/projection"
)

func almostEqual(got, want, tol float64) bool {
	return math.Abs(got-want) <= tol
}

func TestProjectInvestment_UsesFixedTransactionWhenIncreaseIsZero(t *testing.T) {
	res, err := ProjectInvestment(
		1000,
		6,
		Investment{
			Interval: 2, Increase: 0, IncreaseInterval: 12,
			Quantity:                  100,
		},
		InterestRate{Rates: []float64{0}, Interval: 12},
		projection.NoStop(),
	)
	if err != nil {
		t.Fatalf("ProjectInvestment() error = %v", err)
	}

	wantTx := []float64{0, 0, 100, 0, 100, 0, 100} // month 0 + 6 simulated months
	if len(res.Months) != len(wantTx) {
		t.Fatalf("len(Months) = %d, want %d", len(res.Months), len(wantTx))
	}
	for i, want := range wantTx {
		if res.Months[i].Transaction != want {
			t.Fatalf("month %d transaction = %v, want %v", i, res.Months[i].Transaction, want)
		}
	}
	if res.Months[6].Capital != 1300 {
		t.Fatalf("final capital = %v, want 1300", res.Months[6].Capital)
	}
	assertResultSummary(t, res, 6, 1300)
}

func assertResultSummary(t *testing.T, res projection.CapitalProjectionResult, wantDuration int, wantCapital float64) {
	t.Helper()

	if res.Duration != wantDuration {
		t.Errorf("duration = %d, want %d", res.Duration, wantDuration)
	}
	if !almostEqual(res.Capital, wantCapital, 1e-4) {
		t.Errorf("capital = %v, want %v", res.Capital, wantCapital)
	}
}

func TestProjectInvestment_UsesGrowingTransactionWhenIncreaseIsSet(t *testing.T) {
	res, err := ProjectInvestment(
		0,
		13,
		Investment{
			Interval: 1, Increase: 0.10, IncreaseInterval: 12,
			Quantity:                  100,
		},
		InterestRate{Rates: []float64{0}, Interval: 12},
		projection.NoStop(),
	)
	if err != nil {
		t.Fatalf("ProjectInvestment() error = %v", err)
	}

	if got := res.Months[1].Transaction; !almostEqual(got, 100, 1e-9) {
		t.Fatalf("month 1 transaction = %v, want 100", got)
	}
	if got := res.Months[12].Transaction; !almostEqual(got, 100, 1e-9) {
		t.Fatalf("month 12 transaction = %v, want 100", got)
	}
	if got := res.Months[13].Transaction; !almostEqual(got, 110, 1e-9) {
		t.Fatalf("month 13 transaction = %v, want 110", got)
	}
	assertResultSummary(t, res, 13, res.Months[13].Capital)
}

func TestProjectInvestment_UsesTieredRates(t *testing.T) {
	res, err := ProjectInvestment(
		100,
		24,
		Investment{Interval: 1, Quantity: 0},
		InterestRate{Rates: []float64{0.10, 0.20}, Interval: 12}, // 10% first year, 20% after
		projection.NoStop(),
	)
	if err != nil {
		t.Fatalf("ProjectInvestment() error = %v", err)
	}

	firstYearGain := res.Months[12].Capital - res.Months[0].Capital
	secondYearGain := res.Months[24].Capital - res.Months[12].Capital
	if firstYearGain <= 0 {
		t.Fatalf("first year gain = %v, want > 0", firstYearGain)
	}
	if secondYearGain <= firstYearGain {
		t.Fatalf("second year gain = %v, want > first year gain = %v (tiered rates not applied)", secondYearGain, firstYearGain)
	}
	assertResultSummary(t, res, 24, res.Months[24].Capital)
}

func TestProjectInvestment_PassesStopCriterion(t *testing.T) {
	res, err := ProjectInvestment(
		0,
		120,
		Investment{Interval: 1, Quantity: 100},
		InterestRate{Rates: []float64{0}, Interval: 12},
		projection.StopGreaterEquals(250),
	)
	if err != nil {
		t.Fatalf("ProjectInvestment() error = %v", err)
	}

	if got := len(res.Months) - 1; got != 3 {
		t.Fatalf("stopped after %d months, want 3", got)
	}
	if res.Months[3].Capital != 300 {
		t.Fatalf("final capital = %v, want 300", res.Months[3].Capital)
	}
	assertResultSummary(t, res, 3, 300)
}

func TestFindInvestmentTarget_ZeroInterest(t *testing.T) {
	amount, res, err := FindInvestmentTarget(
		0, 1200, 12,
		InvestmentWithoutQuantity{Interval: 1},
		InterestRate{Rates: []float64{0}, Interval: 12},
		100, 1e-9,
	)
	if err != nil {
		t.Fatalf("FindInvestmentTarget() error = %v", err)
	}
	if !almostEqual(amount, 100, 1e-6) {
		t.Fatalf("amount = %v, want 100", amount)
	}
	if got := res.Months[len(res.Months)-1].Capital; !almostEqual(got, 1200, 1e-4) {
		t.Fatalf("final capital = %v, want 1200", got)
	}
	assertResultSummary(t, res, 12, 1200)
}

func TestFindInvestmentTarget_ReturnsZeroWhenAlreadyReached(t *testing.T) {
	amount, res, err := FindInvestmentTarget(
		1000, 500, 12,
		InvestmentWithoutQuantity{Interval: 1},
		InterestRate{Rates: []float64{0}, Interval: 12},
		100, 1e-9,
	)
	if err != nil {
		t.Fatalf("FindInvestmentTarget() error = %v", err)
	}
	if amount != 0 {
		t.Fatalf("amount = %v, want 0", amount)
	}
	if got := res.Months[len(res.Months)-1].Capital; got != 1000 {
		t.Fatalf("final capital = %v, want 1000", got)
	}
	assertResultSummary(t, res, 12, 1000)
}

func TestFindInvestmentTarget_WithInterest(t *testing.T) {
	amount, res, err := FindInvestmentTarget(
		1000, 100000, 120,
		InvestmentWithoutQuantity{Interval: 1},
		InterestRate{Rates: []float64{0.05}, Interval: 12},
		10000, 1e-6,
	)
	if err != nil {
		t.Fatalf("FindInvestmentTarget() error = %v", err)
	}
	if !almostEqual(amount, 651.75, 0.1) {
		t.Fatalf("amount = %v, want ~651.75", amount)
	}
	if got := res.Months[len(res.Months)-1].Capital; !almostEqual(got, 100000, 0.01) {
		t.Fatalf("final capital = %v, want 100000", got)
	}
	assertResultSummary(t, res, 120, 100000)
}

func TestFindInvestmentTarget_WithGrowingContributions(t *testing.T) {
	inv := InvestmentWithoutQuantity{Interval: 1, Increase: 0.02, IncreaseInterval: 12}
	ir := InterestRate{Rates: []float64{0.05}, Interval: 12}

	amount, res, err := FindInvestmentTarget(1000, 100000, 120, inv, ir, 10000, 1e-6)
	if err != nil {
		t.Fatalf("FindInvestmentTarget() error = %v", err)
	}
	if amount <= 0 {
		t.Fatalf("amount = %v, want > 0", amount)
	}
	if got := res.Months[len(res.Months)-1].Capital; !almostEqual(got, 100000, 0.01) {
		t.Fatalf("final capital = %v, want 100000", got)
	}
	assertResultSummary(t, res, 120, 100000)

	// Contract check: the returned amount produces the returned/target end capital.
	check, err := ProjectInvestment(1000, 120, Investment{InvestmentWithoutQuantity: inv, Quantity: amount}, ir, projection.NoStop())
	if err != nil {
		t.Fatalf("ProjectInvestment() error = %v", err)
	}
	if got := check.Months[len(check.Months)-1].Capital; !almostEqual(got, 100000, 0.01) {
		t.Fatalf("projection with returned amount ends at %v, want 100000", got)
	}
	assertResultSummary(t, check, 120, 100000)
}

func TestFindInvestmentTarget_PropagatesInvalidDuration(t *testing.T) {
	_, _, err := FindInvestmentTarget(
		0, 1000, 0,
		InvestmentWithoutQuantity{Interval: 1},
		InterestRate{Rates: []float64{0}, Interval: 12},
		100, 1e-9,
	)
	if err == nil || !strings.Contains(err.Error(), "invalid duration") {
		t.Fatalf("error = %v, want invalid duration error", err)
	}
}