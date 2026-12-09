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
	if !near(res.Final(), 1266) { // interest = 12% * 100 * 66/12 * ... = 66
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
}