package calc

import (
	"math"
	"testing"

	"github.com/dev-andreas/finance-planner/internal/model"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestStartCapitalOnly(t *testing.T) {
	res, err := Run(model.Params{
		Rate:             model.RateSpec{Fixed: 0.05},
		InterestInterval: 12, StartCapital: 1000, SavingsInterval: 12, Duration: 24,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !near(res.Final(), 1102.5) {
		t.Fatalf("got %v", res.Final())
	}
}

func TestDepositAtIntervalEndEarnsNothing(t *testing.T) {
	res, _ := Run(model.Params{
		Rate:             model.RateSpec{Fixed: 0.10},
		InterestInterval: 12, Savings: 100, SavingsInterval: 12, Duration: 24,
	})
	if !near(res.Periods[0].Balance, 100) || !near(res.Periods[1].Balance, 210) {
		t.Fatalf("got %+v", res.Periods)
	}
}

func TestMonthlyDepositsProRata(t *testing.T) {
	res, _ := Run(model.Params{
		Rate:             model.RateSpec{Fixed: 0.12},
		InterestInterval: 12, Savings: 100, SavingsInterval: 1, Duration: 12,
	})
	if !near(res.Final(), 1266) { // interest = 12% * 100 * 66/12 = 66
		t.Fatalf("got %v", res.Final())
	}
}

func TestRateListAndIncrease(t *testing.T) {
	res, err := Run(model.Params{
		Rate:             model.RateSpec{PerInterval: []float64{0.1, 0.0}},
		InterestInterval: 12, Savings: 100, SavingsInterval: 12,
		Increase: model.Increase{Kind: model.IncreaseFixed, Value: 50, Interval: 12},
		Duration: 24,
	})
	if err != nil {
		t.Fatal(err)
	}
	// year 1: deposit 100, no interest. year 2: deposit 150, 10% rate list entry 2 is 0.
	if !near(res.Final(), 250) {
		t.Fatalf("got %v", res.Final())
	}
}

func TestFirstMonthReachingUsesMonths(t *testing.T) {
	// 100 per month at 0% reaches 500 at the end of month 5, even though the
	// interest interval is a year.
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0},
		InterestInterval: 12, Savings: 100, SavingsInterval: 1, Duration: 12,
	}
	month, found, err := FirstMonthReaching(p, 500)
	if err != nil {
		t.Fatal(err)
	}
	if !found || month != 5 {
		t.Fatalf("got month %d, found %v", month, found)
	}
}

func TestFirstMonthReachingAtInterestPayment(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0.10},
		InterestInterval: 12, StartCapital: 1000, Savings: 0, SavingsInterval: 1, Duration: 24,
	}
	month, found, err := FirstMonthReaching(p, 1100)
	if err != nil {
		t.Fatal(err)
	}
	if !found || month != 12 {
		t.Fatalf("got month %d, found %v", month, found)
	}
}

func TestMeetsTargetToleratesRounding(t *testing.T) {
	if !MeetsTarget(1999.9999999999986, 2000) {
		t.Fatal("expected rounding error to count as reached")
	}
	if MeetsTarget(1999.99, 2000) {
		t.Fatal("a real shortfall must not count as reached")
	}
	if MeetsTarget(1000, math.Inf(1)) {
		t.Fatal("an infinite target cannot be reached")
	}
	if MeetsTarget(1000, math.NaN()) {
		t.Fatal("a NaN target cannot be reached")
	}
}

func TestValidation(t *testing.T) {
	_, err := Run(model.Params{InterestInterval: 12, SavingsInterval: 1, Duration: 18})
	if err == nil {
		t.Fatal("expected error for duration not multiple of interval")
	}
	_, err = Run(model.Params{
		Rate:             model.RateSpec{PerInterval: []float64{0.1}},
		InterestInterval: 12, SavingsInterval: 1, Duration: 24,
	})
	if err == nil {
		t.Fatal("expected error for wrong number of rates")
	}
	if _, err := Run(model.Params{
		Rate:             model.RateSpec{Fixed: math.NaN()},
		InterestInterval: 12, SavingsInterval: 1, Duration: 12,
	}); err == nil {
		t.Fatal("expected error for non-finite rate")
	}
}
