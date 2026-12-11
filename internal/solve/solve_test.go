package solve

import (
	"math"
	"testing"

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
