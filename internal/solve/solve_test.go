package solve

import (
	"math"
	"testing"

	"github.com/dev-andreas/finance-planner/internal/calc"
	"github.com/dev-andreas/finance-planner/internal/model"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestRequiredSavings(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0},
		InterestInterval: 12, SavingsInterval: 1, Duration: 12,
	}
	res, err := RequiredSavings(p, 1200)
	if err != nil {
		t.Fatal(err)
	}
	if res.Finding == nil || !near(res.Finding.Value, 100) {
		t.Fatalf("got %+v", res.Finding)
	}
	if !near(res.Final(), 1200) {
		t.Fatalf("final %v", res.Final())
	}
}

func TestRequiredSavingsAlreadyReached(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0.05},
		InterestInterval: 12, StartCapital: 5000, SavingsInterval: 1, Duration: 12,
	}
	res, err := RequiredSavings(p, 4000)
	if err != nil {
		t.Fatal(err)
	}
	if res.Finding == nil || res.Finding.Value != 0 {
		t.Fatalf("got %+v", res.Finding)
	}
}

func TestTimeToTargetUsesMonthResolution(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0},
		InterestInterval: 12, Savings: 100, SavingsInterval: 1, Duration: 12,
	}
	res, err := TimeToTarget(p, 500)
	if err != nil {
		t.Fatal(err)
	}
	if res.Finding == nil || res.Finding.Value != 5 {
		t.Fatalf("got %+v", res.Finding)
	}
}

func TestTimeToTargetAlreadyReached(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0.05},
		InterestInterval: 12, StartCapital: 5000, SavingsInterval: 1, Duration: 12,
	}
	res, err := TimeToTarget(p, 4000)
	if err != nil {
		t.Fatal(err)
	}
	if res.Finding == nil || res.Finding.Value != 0 || len(res.Periods) != 0 {
		t.Fatalf("got %+v", res)
	}
}

func TestTimeToTargetNotReached(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0},
		InterestInterval: 12, Savings: 100, SavingsInterval: 1, Duration: 12,
	}
	if _, err := TimeToTarget(p, 2000); err == nil {
		t.Fatal("expected an error")
	}
}

func TestRequiredSavingsWithFixedIncrease(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0},
		InterestInterval: 12, SavingsInterval: 1, Duration: 24,
		Increase: model.Increase{Kind: model.IncreaseFixed, Value: 50, Interval: 12},
	}
	res, err := RequiredSavings(p, 3000)
	if err != nil {
		t.Fatal(err)
	}
	// 24 months at 100 plus 50 extra in each of the 12 months of year 2.
	if res.Finding == nil || !near(res.Finding.Value, 100) {
		t.Fatalf("got %+v", res.Finding)
	}
}

func TestRequiredSavingsWithPercentIncrease(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0},
		InterestInterval: 12, SavingsInterval: 1, Duration: 24,
		Increase: model.Increase{Kind: model.IncreasePercent, Value: 0.10, Interval: 12},
	}
	res, err := RequiredSavings(p, 2520)
	if err != nil {
		t.Fatal(err)
	}
	// 12 months at 100 plus 12 months at 110.
	if res.Finding == nil || !near(res.Finding.Value, 100) {
		t.Fatalf("got %+v", res.Finding)
	}
}

func TestRequiredSavingsNoDepositWithinDuration(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0.05},
		InterestInterval: 12, SavingsInterval: 24, Duration: 12,
	}
	if _, err := RequiredSavings(p, 2000); err == nil {
		t.Fatal("expected an error when no deposit is made within the duration")
	}
}

func TestRequiredSavingsWithRateList(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{PerInterval: []float64{0.10, 0}},
		InterestInterval: 12, SavingsInterval: 12, Duration: 24,
	}
	res, err := RequiredSavings(p, 200)
	if err != nil {
		t.Fatal(err)
	}
	// Both deposits happen on the last month of an interest interval, so they
	// earn no interest in that interval. 2 * savings = 200.
	if res.Finding == nil || !near(res.Finding.Value, 100) {
		t.Fatalf("got %+v", res.Finding)
	}
}

func TestTimeToTargetWithRateList(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{PerInterval: []float64{0, 0, 0}},
		InterestInterval: 12, Savings: 100, SavingsInterval: 1, Duration: 36,
	}
	res, err := TimeToTarget(p, 500)
	if err != nil {
		t.Fatal(err)
	}
	if res.Finding == nil || res.Finding.Value != 5 {
		t.Fatalf("got %+v", res.Finding)
	}
}

func TestTimeToTargetReachedByInterest(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0.10},
		InterestInterval: 12, StartCapital: 1000, SavingsInterval: 1, Duration: 12,
	}
	res, err := TimeToTarget(p, 1100)
	if err != nil {
		t.Fatal(err)
	}
	if res.Finding == nil || res.Finding.Value != 12 {
		t.Fatalf("got %+v", res.Finding)
	}
}

func TestTimeToTargetNeverReachedWithNegativeRate(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: -0.10},
		InterestInterval: 12, StartCapital: 1000, SavingsInterval: 1, Duration: 12,
	}
	if _, err := TimeToTarget(p, 1100); err == nil {
		t.Fatal("expected an error")
	}
}

func TestRequiredSavingsAndTimeToTargetAcrossIntervals(t *testing.T) {
	cases := []struct {
		name   string
		params model.Params
		target float64
	}{
		{
			name: "monthly deposits yearly interest",
			params: model.Params{
				Rate: model.RateSpec{Fixed: 0.05}, InterestInterval: 12,
				StartCapital: 1000, SavingsInterval: 1, Duration: 120,
			},
			target: 2000,
		},
		{
			name: "quarterly interest",
			params: model.Params{
				Rate: model.RateSpec{Fixed: 0.04}, InterestInterval: 3,
				StartCapital: 500, SavingsInterval: 1, Duration: 24,
			},
			target: 1500,
		},
		{
			name: "yearly deposits",
			params: model.Params{
				Rate: model.RateSpec{Fixed: 0.07}, InterestInterval: 12,
				SavingsInterval: 12, Duration: 60,
			},
			target: 5000,
		},
		{
			name: "monthly interest",
			params: model.Params{
				Rate: model.RateSpec{Fixed: 0.005}, InterestInterval: 1,
				StartCapital: 1000, SavingsInterval: 1, Duration: 60,
			},
			target: 3000,
		},
		{
			name: "percent increase",
			params: model.Params{
				Rate: model.RateSpec{Fixed: 0.05}, InterestInterval: 12,
				StartCapital: 1000, SavingsInterval: 1, Duration: 120,
				Increase: model.Increase{Kind: model.IncreasePercent, Value: 0.03, Interval: 12},
			},
			target: 10000,
		},
		{
			name: "fixed increase",
			params: model.Params{
				Rate: model.RateSpec{Fixed: 0.03}, InterestInterval: 6,
				SavingsInterval: 1, Duration: 60,
				Increase: model.Increase{Kind: model.IncreaseFixed, Value: 25, Interval: 12},
			},
			target: 5000,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			solved, err := RequiredSavings(tc.params, tc.target)
			if err != nil {
				t.Fatal(err)
			}
			if !calc.MeetsTarget(solved.Final(), tc.target) {
				t.Fatalf("solved final = %v, target = %v", solved.Final(), tc.target)
			}

			p := tc.params
			p.Savings = solved.Finding.Value
			p.Duration = 200 * 12
			timed, err := TimeToTarget(p, tc.target)
			if err != nil {
				t.Fatal(err)
			}
			if timed.Finding.Value > float64(tc.params.Duration) {
				t.Fatalf("time = %v months, duration = %v months", timed.Finding.Value, tc.params.Duration)
			}
		})
	}
}

func TestRequiredSavingsAndTimeToTargetAgree(t *testing.T) {
	p := model.Params{
		Rate:             model.RateSpec{Fixed: 0.05},
		InterestInterval: 12, StartCapital: 1000, SavingsInterval: 1, Duration: 120,
	}

	res, err := RequiredSavings(p, 2000)
	if err != nil {
		t.Fatal(err)
	}
	if !near(res.Final(), 2000) {
		t.Fatalf("required savings final %v", res.Final())
	}

	p.Savings = res.Finding.Value
	p.Duration = 50 * 12
	timed, err := TimeToTarget(p, 2000)
	if err != nil {
		t.Fatal(err)
	}
	if timed.Finding.Value > 120 {
		t.Fatalf("time %v is later than the duration used to solve for the savings", timed.Finding.Value)
	}
}
