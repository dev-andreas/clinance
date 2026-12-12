package calc

import (
	"testing"

	"github.com/dev-andreas/clinance/internal/model"
)

func TestWithdrawFixedAmount(t *testing.T) {
	res, err := Run(model.Params{
		Rate: model.RateSpec{Fixed: 0}, InterestInterval: 12, StartCapital: 1200,
		Withdrawal: 100, WithdrawalInterval: 12, Duration: 24,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !near(res.Periods[0].Withdrawals, 100) || !near(res.Final(), 1000) {
		t.Fatalf("periods=%+v final=%v", res.Periods, res.Final())
	}
}

func TestWithdrawPercentInitialStatic(t *testing.T) {
	res, err := Run(model.Params{
		Rate: model.RateSpec{Fixed: 0}, InterestInterval: 12, StartCapital: 500000,
		Withdrawal: 0.04, WithdrawalIsPercent: true, WithdrawalBasis: model.WithdrawalBasisInitial,
		WithdrawalInterval: 12, Duration: 360,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !near(res.Periods[0].Withdrawals, 20000) {
		t.Fatalf("first=%v", res.Periods[0].Withdrawals)
	}
	// 4% of 500000 = 20000/year, capital lasts 25 years, then clamped at 0.
	if !near(res.Final(), 0) {
		t.Fatalf("final=%v", res.Final())
	}
	if !near(res.TotalWithdrawn(), 500000) {
		t.Fatalf("withdrawn=%v", res.TotalWithdrawn())
	}
}

func TestWithdrawPercentInitialDepletes(t *testing.T) {
	res, err := Run(model.Params{
		Rate: model.RateSpec{Fixed: 0}, InterestInterval: 12, StartCapital: 100,
		Withdrawal: 0.25, WithdrawalIsPercent: true, WithdrawalBasis: model.WithdrawalBasisInitial,
		WithdrawalInterval: 12, Duration: 60,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !near(res.Final(), 0) {
		t.Fatalf("final=%v", res.Final())
	}
	if !near(res.TotalWithdrawn(), 100) {
		t.Fatalf("withdrawn=%v", res.TotalWithdrawn())
	}
}

func TestWithdrawPercentCurrentFlexible(t *testing.T) {
	res, err := Run(model.Params{
		Rate: model.RateSpec{Fixed: 0}, InterestInterval: 12, StartCapital: 500000,
		Withdrawal: 0.04, WithdrawalIsPercent: true, WithdrawalBasis: model.WithdrawalBasisCurrent,
		WithdrawalInterval: 12, Duration: 24,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !near(res.Periods[0].Withdrawals, 20000) || !near(res.Periods[1].Withdrawals, 19200) {
		t.Fatalf("w1=%v w2=%v", res.Periods[0].Withdrawals, res.Periods[1].Withdrawals)
	}
	if !near(res.Final(), 460800) {
		t.Fatalf("final=%v", res.Final())
	}
}

func TestWithdrawPercentCurrentWithReturnEndOfInterval(t *testing.T) {
	res, err := Run(model.Params{
		Rate: model.RateSpec{Fixed: 0.05}, InterestInterval: 12, StartCapital: 500000,
		Withdrawal: 0.04, WithdrawalIsPercent: true, WithdrawalBasis: model.WithdrawalBasisCurrent,
		WithdrawalInterval: 12, Duration: 12,
	})
	if err != nil {
		t.Fatal(err)
	}
	// End-of-interval timing: interest on 500000, then withdraw 4% of 500000.
	if !near(res.Periods[0].Interest, 25000) || !near(res.Periods[0].Withdrawals, 20000) || !near(res.Final(), 505000) {
		t.Fatalf("got interest=%v wd=%v final=%v", res.Periods[0].Interest, res.Periods[0].Withdrawals, res.Final())
	}
}

func TestFirstMonthAtOrBelowDepletes(t *testing.T) {
	month, found, err := FirstMonthAtOrBelow(model.Params{
		Rate: model.RateSpec{Fixed: 0}, InterestInterval: 12, StartCapital: 1200,
		Withdrawal: 100, WithdrawalInterval: 1, Duration: 120,
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !found || month != 12 {
		t.Fatalf("month=%d found=%v", month, found)
	}
}

func TestFirstMonthAtOrBelowNotFound(t *testing.T) {
	_, found, err := FirstMonthAtOrBelow(model.Params{
		Rate: model.RateSpec{Fixed: 0.05}, InterestInterval: 12, StartCapital: 500000,
		Withdrawal: 0.04, WithdrawalIsPercent: true, WithdrawalBasis: model.WithdrawalBasisCurrent,
		WithdrawalInterval: 12, Duration: 120,
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if found {
		t.Fatal("expected not found")
	}
}
