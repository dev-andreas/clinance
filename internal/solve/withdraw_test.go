package solve

import (
	"testing"

	"github.com/dev-andreas/clinance/internal/model"
)

func TestWithdrawalDurationFixedAmount(t *testing.T) {
	p := model.Params{
		Rate: model.RateSpec{Fixed: 0}, InterestInterval: 12, StartCapital: 1200,
		Withdrawal: 100, WithdrawalInterval: 12, Duration: 1200,
		SavingsInterval: 12,
	}
	res, err := WithdrawalDuration(p, 0)
	if err != nil {
		t.Fatal(err)
	}
	// 100/month over 12 yearly periods: depleted at end of year 12 (month 144).
	if res.Finding == nil || res.Finding.Value != 144 {
		t.Fatalf("got %+v", res.Finding)
	}
}

func TestWithdrawalDurationMonthly(t *testing.T) {
	p := model.Params{
		Rate: model.RateSpec{Fixed: 0}, InterestInterval: 12, StartCapital: 1200,
		Withdrawal: 100, WithdrawalInterval: 1, Duration: 1200,
		SavingsInterval: 12,
	}
	res, err := WithdrawalDuration(p, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Finding == nil || res.Finding.Value != 12 {
		t.Fatalf("got %+v", res.Finding)
	}
}

func TestWithdrawalDurationNotReached(t *testing.T) {
	p := model.Params{
		Rate: model.RateSpec{Fixed: 0.05}, InterestInterval: 12, StartCapital: 500000,
		Withdrawal: 0.04, WithdrawalIsPercent: true, WithdrawalBasis: model.WithdrawalBasisCurrent,
		WithdrawalInterval: 12, Duration: 120, SavingsInterval: 12,
	}
	if _, err := WithdrawalDuration(p, 0); err == nil {
		t.Fatal("expected error")
	}
}

func TestWithdrawalDurationAlreadyDepleted(t *testing.T) {
	p := model.Params{
		Rate: model.RateSpec{Fixed: 0}, InterestInterval: 12, StartCapital: 0,
		Withdrawal: 100, WithdrawalInterval: 12, Duration: 120,
		SavingsInterval: 12,
	}
	res, err := WithdrawalDuration(p, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Finding.Value != 0 {
		t.Fatalf("got %+v", res.Finding)
	}
}

func TestRequiredWithdrawalFixedAmount(t *testing.T) {
	p := model.Params{
		Rate: model.RateSpec{Fixed: 0}, InterestInterval: 12, StartCapital: 1200,
		WithdrawalInterval: 12, Duration: 12, SavingsInterval: 12,
	}
	res, err := RequiredWithdrawal(p, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Finding == nil || !near(res.Finding.Value, 1200) {
		t.Fatalf("got %+v", res.Finding)
	}
	if !near(res.Final(), 0) {
		t.Fatalf("final=%v", res.Final())
	}
}

func TestRequiredWithdrawalPercentInitialNoRate(t *testing.T) {
	p := model.Params{
		Rate: model.RateSpec{Fixed: 0}, InterestInterval: 12, StartCapital: 500000,
		WithdrawalIsPercent: true, WithdrawalBasis: model.WithdrawalBasisInitial,
		WithdrawalInterval: 12, Duration: 360, SavingsInterval: 12,
	}
	res, err := RequiredWithdrawal(p, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !near(res.Finding.Value, 1.0/30.0) {
		t.Fatalf("finding=%v", res.Finding.Value)
	}
	if !near(res.Final(), 0) {
		t.Fatalf("final=%v", res.Final())
	}
}

func TestRequiredWithdrawalPercentInitialWithRate(t *testing.T) {
	p := model.Params{
		Rate: model.RateSpec{Fixed: 0.05}, InterestInterval: 12, StartCapital: 500000,
		WithdrawalIsPercent: true, WithdrawalBasis: model.WithdrawalBasisInitial,
		WithdrawalInterval: 12, Duration: 360, SavingsInterval: 12,
	}
	res, err := RequiredWithdrawal(p, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Finding == nil || res.Finding.Unit != model.UnitPercent {
		t.Fatalf("finding=%+v", res.Finding)
	}
	if res.Finding.Value <= 0.05 || res.Finding.Value >= 0.08 {
		t.Fatalf("unexpected rate: %v", res.Finding.Value)
	}
	// Should be near depletion (small residual due to discrete end-of-interval clamping is acceptable).
	if res.Final() > 1.0 {
		t.Fatalf("final=%v", res.Final())
	}
}

func TestRequiredWithdrawalTargetBalance(t *testing.T) {
	p := model.Params{
		Rate: model.RateSpec{Fixed: 0}, InterestInterval: 12, StartCapital: 1000,
		WithdrawalInterval: 12, Duration: 120, SavingsInterval: 12,
	}
	res, err := RequiredWithdrawal(p, 500)
	if err != nil {
		t.Fatal(err)
	}
	if !near(res.Finding.Value, 50) {
		t.Fatalf("finding=%v", res.Finding.Value)
	}
	if !near(res.Final(), 500) {
		t.Fatalf("final=%v", res.Final())
	}
}

func TestRequiredWithdrawalAndDurationAgree(t *testing.T) {
	p := model.Params{
		Rate: model.RateSpec{Fixed: 0.03}, InterestInterval: 12, StartCapital: 500000,
		WithdrawalIsPercent: true, WithdrawalBasis: model.WithdrawalBasisInitial,
		WithdrawalInterval: 12, Duration: 360, SavingsInterval: 12,
	}
	res, err := RequiredWithdrawal(p, 0)
	if err != nil {
		t.Fatal(err)
	}
	// Use solved withdrawal and confirm depletion happens within duration.
	p2 := p
	p2.Withdrawal = res.Finding.Value
	p2.Duration = 120 * 12
	dur, err := WithdrawalDuration(p2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if dur.Finding.Value > 360 {
		t.Fatalf("months=%v", dur.Finding.Value)
	}
}
