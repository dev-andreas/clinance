package business

import (
	"errors"
	"strings"
	"testing"

	"github.com/dev-andreas/clinance/internal/projection"
	"github.com/dev-andreas/clinance/internal/stochastic"
)

func TestProjectInvestmentMC_ZeroVolatilityMatchesDeterministicProjection(t *testing.T) {
	inv := Investment{InvestmentWithoutQuantity: InvestmentWithoutQuantity{Interval: 1}, Quantity: 100}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0, Stddev: 0}
	cfg := stochastic.MonteCarloConfig{Runs: 10, Seed: 42, Workers: 2}

	results := ProjectInvestmentMC(1000, 12, inv, ir, projection.NoStop(), cfg)
	if len(results) != cfg.Runs {
		t.Fatalf("len(results) = %d, want %d", len(results), cfg.Runs)
	}
	for i, res := range results {
		if res.Duration != 12 {
			t.Fatalf("run %d duration = %d, want 12", i, res.Duration)
		}
		if !almostEqual(res.Capital, 2200, 1e-9) {
			t.Fatalf("run %d capital = %v, want 2200", i, res.Capital)
		}
	}
}

func TestProjectInvestmentMC_UsesInterestRateInterval(t *testing.T) {
	inv := Investment{InvestmentWithoutQuantity: InvestmentWithoutQuantity{Interval: 1}, Quantity: 100}
	cfg := stochastic.MonteCarloConfig{Runs: 4, Seed: 5, Workers: 1}

	for _, interval := range []int{1, 6, 12} {
		ir := NormalDistInterestRate{InterestRateInterval: interval, Mean: 0.06, Stddev: 0}
		results := ProjectInvestmentMC(1000, 12, inv, ir, projection.NoStop(), cfg)

		want, err := ProjectInvestment(
			1000, 12, inv,
			InterestRate{Rates: []float64{ir.Mean}, Interval: interval},
			projection.NoStop(),
		)
		if err != nil {
			t.Fatal(err)
		}
		for i, res := range results {
			if res.Duration != want.Duration || !almostEqual(res.Capital, want.Capital, 1e-9) {
				t.Fatalf("interval %d run %d = %+v, want %+v", interval, i, res, want.CapitalProjectionResultWithoutMonths)
			}
		}
	}
}

func TestProjectInvestmentMC_ReproducibleForSameSeed(t *testing.T) {
	inv := Investment{InvestmentWithoutQuantity: InvestmentWithoutQuantity{Interval: 1}, Quantity: 100}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0.07, Stddev: 0.15}
	cfg := stochastic.MonteCarloConfig{Runs: 50, Seed: 7, Workers: 1}

	a := ProjectInvestmentMC(1000, 24, inv, ir, projection.NoStop(), cfg)
	b := ProjectInvestmentMC(1000, 24, inv, ir, projection.NoStop(), cfg)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("run %d not reproducible: %v != %v", i, a[i], b[i])
		}
	}
	if a[0].Capital == a[1].Capital {
		t.Fatal("different runs produced identical capital")
	}
}

func TestProjectInvestmentMC_RespectsStopCriterion(t *testing.T) {
	inv := Investment{InvestmentWithoutQuantity: InvestmentWithoutQuantity{Interval: 1}, Quantity: 100}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0, Stddev: 0}
	cfg := stochastic.MonteCarloConfig{Runs: 5, Seed: 3, Workers: 1}

	results := ProjectInvestmentMC(0, 120, inv, ir, projection.StopGreaterEquals(250), cfg)
	for i, res := range results {
		if res.Duration != 3 || !almostEqual(res.Capital, 300, 1e-9) {
			t.Fatalf("run %d = %+v, want duration 3 and capital 300", i, res)
		}
	}
}

func TestProjectInvestmentMC_InvalidConfigReturnsNil(t *testing.T) {
	inv := Investment{InvestmentWithoutQuantity: InvestmentWithoutQuantity{Interval: 1}, Quantity: 100}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0.05, Stddev: 0.1}
	if got := ProjectInvestmentMC(1000, 12, inv, ir, projection.NoStop(), stochastic.MonteCarloConfig{Runs: 0}); got != nil {
		t.Fatalf("got %v, want nil", got)
	}
	if got := ProjectInvestmentMC(1000, 0, inv, ir, projection.NoStop(), stochastic.MonteCarloConfig{Runs: 1}); got != nil {
		t.Fatalf("got %v, want nil", got)
	}
	for _, interval := range []int{0, -1} {
		invalidIR := NormalDistInterestRate{InterestRateInterval: interval, Mean: 0.05, Stddev: 0.1}
		if got := ProjectInvestmentMC(1000, 12, inv, invalidIR, projection.NoStop(), stochastic.MonteCarloConfig{Runs: 1}); got != nil {
			t.Fatalf("interval %d: got %v, want nil", interval, got)
		}
	}
}

func TestFindInvestmentTargetMC_ZeroVolatilityMatchesDeterministicTarget(t *testing.T) {
	inv := InvestmentWithoutQuantity{Interval: 1}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0.05, Stddev: 0}
	cfg := stochastic.MonteCarloConfig{Runs: 5, Seed: 42, Workers: 2}

	wantQuantity, wantRes, err := FindInvestmentTarget(
		1000, 100000, 120, inv,
		InterestRate{Rates: []float64{ir.Mean}, Interval: ir.InterestRateInterval},
		10000, 1e-6,
	)
	if err != nil {
		t.Fatal(err)
	}

	results, err := FindInvestmentTargetMC(1000, 100000, 120, inv, ir, 10000, 1e-6, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != cfg.Runs {
		t.Fatalf("len(results) = %d, want %d", len(results), cfg.Runs)
	}
	for i, res := range results {
		if !almostEqual(res.Quantity, wantQuantity, 1e-6) {
			t.Fatalf("run %d quantity = %v, want %v", i, res.Quantity, wantQuantity)
		}
		if res.Duration != wantRes.Duration || !almostEqual(res.Capital, wantRes.Capital, 0.01) {
			t.Fatalf("run %d = %+v, want %+v", i, res.CapitalProjectionResultWithoutMonths, wantRes.CapitalProjectionResultWithoutMonths)
		}
	}
}

func TestFindInvestmentTargetMC_UsesInterestRateInterval(t *testing.T) {
	inv := InvestmentWithoutQuantity{Interval: 1}
	cfg := stochastic.MonteCarloConfig{Runs: 3, Seed: 5, Workers: 1}

	for _, interval := range []int{1, 6, 12} {
		ir := NormalDistInterestRate{InterestRateInterval: interval, Mean: 0.06, Stddev: 0}
		wantQuantity, wantRes, err := FindInvestmentTarget(
			1000, 5000, 12, inv,
			InterestRate{Rates: []float64{ir.Mean}, Interval: interval},
			10000, 1e-6,
		)
		if err != nil {
			t.Fatal(err)
		}

		results, err := FindInvestmentTargetMC(1000, 5000, 12, inv, ir, 10000, 1e-6, cfg)
		if err != nil {
			t.Fatal(err)
		}
		for i, res := range results {
			if !almostEqual(res.Quantity, wantQuantity, 1e-6) {
				t.Fatalf("interval %d run %d quantity = %v, want %v", interval, i, res.Quantity, wantQuantity)
			}
			if res.Duration != wantRes.Duration || !almostEqual(res.Capital, wantRes.Capital, 0.01) {
				t.Fatalf("interval %d run %d = %+v, want %+v", interval, i, res.CapitalProjectionResultWithoutMonths, wantRes.CapitalProjectionResultWithoutMonths)
			}
		}
	}
}

func TestFindInvestmentTargetMC_ZeroQuantityWhenTargetAlreadyMet(t *testing.T) {
	inv := InvestmentWithoutQuantity{Interval: 1}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0.05, Stddev: 0.1}
	cfg := stochastic.MonteCarloConfig{Runs: 5, Seed: 3, Workers: 1}

	results, err := FindInvestmentTargetMC(1000, 500, 12, inv, ir, 10000, 1e-6, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i, res := range results {
		if res.Quantity != 0 || res.Duration != 12 || res.Capital < 500 {
			t.Fatalf("run %d = %+v, want quantity 0, duration 12, capital >= 500", i, res)
		}
	}
}

func TestFindInvestmentTargetMC_ReproducibleForSameSeedAndPerTrialQuantity(t *testing.T) {
	inv := InvestmentWithoutQuantity{Interval: 1}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0.07, Stddev: 0.15}
	cfg := stochastic.MonteCarloConfig{Runs: 20, Seed: 7, Workers: 1}

	a, err := FindInvestmentTargetMC(1000, 100000, 120, inv, ir, 10000, 1e-6, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := FindInvestmentTargetMC(1000, 100000, 120, inv, ir, 10000, 1e-6, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("run %d not reproducible: %+v != %+v", i, a[i], b[i])
		}
		if !almostEqual(a[i].Capital, 100000, 0.01) {
			t.Fatalf("run %d capital = %v, want ~100000", i, a[i].Capital)
		}
	}
	if a[0].Quantity == a[1].Quantity {
		t.Fatal("different trials produced identical quantities")
	}
}

func TestFindInvestmentTargetMC_PropagatesErrors(t *testing.T) {
	inv := InvestmentWithoutQuantity{Interval: 1}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0.05, Stddev: 0.1}
	cfg := stochastic.MonteCarloConfig{Runs: 2, Seed: 1, Workers: 1}

	if _, err := FindInvestmentTargetMC(1000, 5000, 12, inv, ir, 10000, 1e-6, stochastic.MonteCarloConfig{Runs: 0}); !errors.Is(err, stochastic.ErrInvalidConfig) {
		t.Fatalf("invalid config: got %v, want ErrInvalidConfig", err)
	}
	for _, interval := range []int{0, -1} {
		invalidIR := NormalDistInterestRate{InterestRateInterval: interval, Mean: 0.05, Stddev: 0.1}
		_, err := FindInvestmentTargetMC(1000, 5000, 12, inv, invalidIR, 10000, 1e-6, cfg)
		if err == nil || !strings.Contains(err.Error(), "invalid interest rate interval") {
			t.Fatalf("interval %d: got %v, want invalid interest rate interval error", interval, err)
		}
	}
	if _, err := FindInvestmentTargetMC(1000, 5000, 0, inv, ir, 10000, 1e-6, cfg); err == nil || !strings.Contains(err.Error(), "invalid duration") {
		t.Fatalf("invalid duration: got %v, want invalid duration error", err)
	}
}
