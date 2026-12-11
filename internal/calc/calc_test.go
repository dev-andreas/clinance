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

func TestQuarterlyInterestWithMonthlyDeposits(t *testing.T) {
	res, err := Run(model.Params{
		Rate:             model.RateSpec{Fixed: 0.04},
		InterestInterval: 3, Savings: 100, SavingsInterval: 1, Duration: 6,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Q1: 300 deposited, weighted 100 -> interest 4, balance 304.
	// Q2: 300 deposited, weighted 100 -> interest 16.16, balance 620.16.
	if len(res.Periods) != 2 || !near(res.Periods[0].Balance, 304) || !near(res.Final(), 620.16) {
		t.Fatalf("got %+v", res.Periods)
	}
}

func TestSavingsIntervalLongerThanInterestInterval(t *testing.T) {
	res, err := Run(model.Params{
		Rate:             model.RateSpec{Fixed: 0.10},
		InterestInterval: 1, Savings: 100, SavingsInterval: 2, Duration: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Deposits at the end of months 2 and 4 earn no interest in their own month.
	// Month 3 earns 10% on the 100 deposited in month 2.
	want := []float64{0, 100, 110, 221}
	for i, w := range want {
		if !near(res.Periods[i].Balance, w) {
			t.Fatalf("period %d balance = %v, want %v", i+1, res.Periods[i].Balance, w)
		}
	}
}

func TestSavingsIntervalDoesNotDivideInterestInterval(t *testing.T) {
	res, err := Run(model.Params{
		Rate:             model.RateSpec{Fixed: 0.12},
		InterestInterval: 12, Savings: 100, SavingsInterval: 5, Duration: 24,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Deposits happen in months 5 and 10 of each year.
	// Year 1 interest = 12% * (100*7/12 + 100*2/12) = 9.
	// Year 2 interest = 12% * (209 + 100*9/12 + 100*4/12) = 38.08.
	if len(res.Periods) != 2 || !near(res.Periods[0].Balance, 209) || !near(res.Final(), 447.08) {
		t.Fatalf("got %+v", res.Periods)
	}
}

func TestNonYearlyInterestInterval(t *testing.T) {
	res, err := Run(model.Params{
		Rate:             model.RateSpec{Fixed: 0.05},
		InterestInterval: 5, Savings: 100, SavingsInterval: 1, Duration: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Each 5-month interval receives 500; weighted deposits are 200.
	// Interest: 10 in the first interval, 35.50 in the second.
	if len(res.Periods) != 2 || !near(res.Periods[0].Balance, 510) || !near(res.Final(), 1045.50) {
		t.Fatalf("got %+v", res.Periods)
	}
}

func TestIncreaseIndependentOfDepositMonths(t *testing.T) {
	res, err := Run(model.Params{
		Rate:             model.RateSpec{Fixed: 0},
		InterestInterval: 12, Savings: 100, SavingsInterval: 5,
		Increase: model.Increase{Kind: model.IncreaseFixed, Value: 50, Interval: 12},
		Duration: 24,
	})
	if err != nil {
		t.Fatal(err)
	}
	// The increase happens in month 12, a month without a deposit. The next
	// deposit is in month 15 and already uses 150.
	if !near(res.Periods[0].Deposits, 200) || !near(res.Periods[1].Deposits, 300) {
		t.Fatalf("got deposits %v and %v", res.Periods[0].Deposits, res.Periods[1].Deposits)
	}
	if !near(res.Final(), 500) {
		t.Fatalf("final = %v", res.Final())
	}
}

func TestFixedSavingsIncreaseTiming(t *testing.T) {
	res, err := Run(model.Params{
		Rate:             model.RateSpec{Fixed: 0},
		InterestInterval: 12, Savings: 100, SavingsInterval: 1,
		Increase: model.Increase{Kind: model.IncreaseFixed, Value: 50, Interval: 12},
		Duration: 24,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Year 1 deposits 100 per month. The increase happens after the December
	// deposit, so year 2 deposits 150 per month.
	if !near(res.Periods[0].Deposits, 1200) || !near(res.Periods[1].Deposits, 1800) {
		t.Fatalf("got deposits %v and %v", res.Periods[0].Deposits, res.Periods[1].Deposits)
	}
	if !near(res.Final(), 3000) {
		t.Fatalf("final = %v", res.Final())
	}
}

func TestPercentSavingsIncreaseTiming(t *testing.T) {
	res, err := Run(model.Params{
		Rate:             model.RateSpec{Fixed: 0},
		InterestInterval: 12, Savings: 100, SavingsInterval: 1,
		Increase: model.Increase{Kind: model.IncreasePercent, Value: 0.10, Interval: 12},
		Duration: 24,
	})
	if err != nil {
		t.Fatal(err)
	}
	// 100 per month in year 1, 110 per month in year 2.
	if !near(res.Final(), 2520) {
		t.Fatalf("final = %v", res.Final())
	}
}

func TestNegativeInterestRate(t *testing.T) {
	res, err := Run(model.Params{
		Rate:             model.RateSpec{Fixed: -0.10},
		InterestInterval: 12, StartCapital: 1000, SavingsInterval: 1, Duration: 12,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !near(res.Final(), 900) {
		t.Fatalf("final = %v", res.Final())
	}
}

func TestSimulateStopsAtPeriod(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0.05},
		InterestInterval: 12, StartCapital: 1000, SavingsInterval: 1, Duration: 36,
	}
	full, err := Run(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(full.Periods) != 3 {
		t.Fatalf("full periods = %d", len(full.Periods))
	}

	stopped, err := Simulate(p, func(per model.Period) bool { return per.Index == 2 })
	if err != nil {
		t.Fatal(err)
	}
	if len(stopped.Periods) != 2 || stopped.Periods[1].Month != 24 {
		t.Fatalf("stopped result = %+v", stopped.Periods)
	}
}

func TestFirstMonthReachingAlreadyReached(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0.05},
		InterestInterval: 12, StartCapital: 1000, SavingsInterval: 1, Duration: 12,
	}
	month, found, err := FirstMonthReaching(p, 900)
	if err != nil {
		t.Fatal(err)
	}
	if !found || month != 0 {
		t.Fatalf("got month %d, found %v", month, found)
	}
}

func TestFirstMonthReachingNotFound(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0},
		InterestInterval: 12, Savings: 100, SavingsInterval: 1, Duration: 12,
	}
	month, found, err := FirstMonthReaching(p, 5000)
	if err != nil {
		t.Fatal(err)
	}
	if found || month != 0 {
		t.Fatalf("got month %d, found %v", month, found)
	}
}

func TestFirstMonthReachingDuringQuarter(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0},
		InterestInterval: 3, Savings: 100, SavingsInterval: 1, Duration: 6,
	}
	month, found, err := FirstMonthReaching(p, 150)
	if err != nil {
		t.Fatal(err)
	}
	if !found || month != 2 {
		t.Fatalf("got month %d, found %v", month, found)
	}
}

func TestNonFiniteResultIsAnError(t *testing.T) {
	_, err := Run(model.Params{
		Rate:             model.RateSpec{Fixed: 1e308},
		InterestInterval: 12, StartCapital: 1000, SavingsInterval: 1, Duration: 12,
	})
	if err == nil {
		t.Fatal("expected an error for an overflowing balance")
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
