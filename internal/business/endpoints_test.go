package business

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/dev-andreas/clinance/internal/stochastic"
)

func almostEqual(got, want, tol float64) bool {
	return math.Abs(got-want) <= tol
}

func TestProjectCapital_UsesExponentialTransactionWhenIncreaseIsZero(t *testing.T) {
	res, err := ProjectCapital(
		1000,
		6,
		ExponentialTransaction{Transaction: 100, Interval: 2},
		FixedInterestRate{Rate: 0, Interval: 12},
		NoStop{},
	)
	if err != nil {
		t.Fatalf("ProjectCapital() error = %v", err)
	}

	wantTx := []float64{0, 0, 100, 0, 100, 0, 100} // month 0 + 6 simulated months
	if res.Len() != len(wantTx) {
		t.Fatalf("len(history) = %d, want %d", res.Len(), len(wantTx))
	}
	for i, want := range wantTx {
		if res.Transaction(i) != want {
			t.Fatalf("month %d transaction = %v, want %v", i, res.Transaction(i), want)
		}
	}
	if res.Capital(6) != 1300 {
		t.Fatalf("final capital = %v, want 1300", res.Capital(6))
	}
	assertResultSummary(t, res, 6, 1300)
}

func assertResultSummary(t *testing.T, res CapitalHistoryReader, wantDuration int, wantCapital float64) {
	t.Helper()

	if res.Len()-1 != wantDuration {
		t.Errorf("duration = %d, want %d", res.Len()-1, wantDuration)
	}
	if !almostEqual(res.Capital(res.Len()-1), wantCapital, 1e-4) {
		t.Errorf("capital = %v, want %v", res.Capital(res.Len()-1), wantCapital)
	}
}

func TestProjectCapital_UsesGrowingTransactionWhenIncreaseIsSet(t *testing.T) {
	res, err := ProjectCapital(
		0,
		13,
		ExponentialTransaction{Transaction: 100, Interval: 1, Growth: 0.10, GrowthInterval: 12},
		FixedInterestRate{Rate: 0, Interval: 12},
		NoStop{},
	)
	if err != nil {
		t.Fatalf("ProjectCapital() error = %v", err)
	}

	if got := res.Transaction(1); !almostEqual(got, 100, 1e-9) {
		t.Fatalf("month 1 transaction = %v, want 100", got)
	}
	if got := res.Transaction(12); !almostEqual(got, 100, 1e-9) {
		t.Fatalf("month 12 transaction = %v, want 100", got)
	}
	if got := res.Transaction(13); !almostEqual(got, 110, 1e-9) {
		t.Fatalf("month 13 transaction = %v, want 110", got)
	}
	assertResultSummary(t, res, 13, res.Capital(13))
}

func TestProjectCapital_UsesTieredRates(t *testing.T) {
	res, err := ProjectCapital(
		100,
		24,
		ExponentialTransaction{Transaction: 0, Interval: 1},
		InterestRateArray{Rates: []float64{0.10, 0.20}, Interval: 12}, // 10% first year, 20% after
		NoStop{},
	)
	if err != nil {
		t.Fatalf("ProjectCapital() error = %v", err)
	}

	firstYearGain := res.Capital(12) - res.Capital(0)
	secondYearGain := res.Capital(24) - res.Capital(12)
	if firstYearGain <= 0 {
		t.Fatalf("first year gain = %v, want > 0", firstYearGain)
	}
	if secondYearGain <= firstYearGain {
		t.Fatalf("second year gain = %v, want > first year gain = %v (tiered rates not applied)", secondYearGain, firstYearGain)
	}
	assertResultSummary(t, res, 24, res.Capital(24))
}

func TestProjectCapital_PassesStopCriterion(t *testing.T) {
	res, err := ProjectCapital(
		0,
		120,
		ExponentialTransaction{Transaction: 100, Interval: 1},
		FixedInterestRate{Rate: 0, Interval: 12},
		StopGreaterEquals{EndingCapital: 250},
	)
	if err != nil {
		t.Fatalf("ProjectCapital() error = %v", err)
	}

	if got := res.Len() - 1; got != 3 {
		t.Fatalf("stopped after %d months, want 3", got)
	}
	if res.Capital(3) != 300 {
		t.Fatalf("final capital = %v, want 300", res.Capital(3))
	}
	assertResultSummary(t, res, 3, 300)
}

func TestFindTarget_ZeroInterest(t *testing.T) {
	amount, res, err := FindTarget(
		0, 1200, 12,
		ExponentialTransactionSchedule{Interval: 1},
		FixedInterestRate{Rate: 0, Interval: 12},
		100, 1e-9,
	)
	if err != nil {
		t.Fatalf("FindTarget() error = %v", err)
	}
	if !almostEqual(amount, 100, 1e-6) {
		t.Fatalf("amount = %v, want 100", amount)
	}
	if got := res.Capital(res.Len() - 1); !almostEqual(got, 1200, 1e-4) {
		t.Fatalf("final capital = %v, want 1200", got)
	}
	assertResultSummary(t, res, 12, 1200)
}

func TestFindTarget_FindsWithdrawalWhenStartingAboveTarget(t *testing.T) {
	amount, res, err := FindTarget(
		1000, 500, 12,
		ExponentialTransactionSchedule{Interval: 1},
		FixedInterestRate{Rate: 0, Interval: 12},
		100, 1e-9,
	)
	if err != nil {
		t.Fatalf("FindTarget() error = %v", err)
	}
	if amount >= 0 {
		t.Fatalf("amount = %v, want a negative withdrawal", amount)
	}
	if got := res.Capital(res.Len() - 1); !almostEqual(got, 500, 1e-4) {
		t.Fatalf("final capital = %v, want 500", got)
	}
	assertResultSummary(t, res, 12, 500)
}

func TestFindTarget_WithInterest(t *testing.T) {
	amount, res, err := FindTarget(
		1000, 100000, 120,
		ExponentialTransactionSchedule{Interval: 1},
		FixedInterestRate{Rate: 0.05, Interval: 12},
		10000, 1e-6,
	)
	if err != nil {
		t.Fatalf("FindTarget() error = %v", err)
	}
	if !almostEqual(amount, 651.75, 0.1) {
		t.Fatalf("amount = %v, want ~651.75", amount)
	}
	if got := res.Capital(res.Len() - 1); !almostEqual(got, 100000, 0.01) {
		t.Fatalf("final capital = %v, want 100000", got)
	}
	assertResultSummary(t, res, 120, 100000)
}

func TestFindTarget_WithGrowingContributions(t *testing.T) {
	inv := ExponentialTransactionSchedule{
		Interval:       1,
		Growth:         0.02,
		GrowthInterval: 12,
	}
	ir := FixedInterestRate{Rate: 0.05, Interval: 12}

	amount, res, err := FindTarget(1000, 100000, 120, inv, ir, 10000, 1e-6)
	if err != nil {
		t.Fatalf("FindTarget() error = %v", err)
	}
	if amount <= 0 {
		t.Fatalf("amount = %v, want > 0", amount)
	}
	if got := res.Capital(res.Len() - 1); !almostEqual(got, 100000, 0.01) {
		t.Fatalf("final capital = %v, want 100000", got)
	}
	assertResultSummary(t, res, 120, 100000)

	// Contract check: the returned amount produces the returned/target end capital.
	check, err := ProjectCapital(1000, 120, inv.Transaction(amount), ir, NoStop{})
	if err != nil {
		t.Fatalf("ProjectCapital() error = %v", err)
	}
	if got := check.Capital(check.Len() - 1); !almostEqual(got, 100000, 0.01) {
		t.Fatalf("projection with returned amount ends at %v, want 100000", got)
	}
	assertResultSummary(t, check, 120, 100000)
}

func TestFindTarget_PropagatesInvalidDuration(t *testing.T) {
	_, _, err := FindTarget(
		0, 1000, 0,
		ExponentialTransactionSchedule{Interval: 1},
		FixedInterestRate{Rate: 0, Interval: 12},
		100, 1e-9,
	)
	if err == nil || !strings.Contains(err.Error(), "invalid duration") {
		t.Fatalf("error = %v, want invalid duration error", err)
	}
}

func TestProjectMonteCarlo_ZeroVolatilityMatchesDeterministicProjection(t *testing.T) {
	transaction := ExponentialTransaction{Transaction: 100, Interval: 1}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0, Stddev: 0}
	cfg := stochastic.MonteCarloConfig{Runs: 10, Seed: 42, Workers: 2}

	results, err := ProjectMonteCarlo(1000, 12, transaction, ir, NoStop{}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != cfg.Runs {
		t.Fatalf("len(results) = %d, want %d", len(results), cfg.Runs)
	}
	for i, res := range results {
		if res.Duration != 12 {
			t.Fatalf("run %d duration = %d, want 12", i, res.Duration)
		}
		if !almostEqual(res.EndingCapital, 2200, 1e-9) {
			t.Fatalf("run %d capital = %v, want 2200", i, res.EndingCapital)
		}
	}
}

func TestProjectMonteCarlo_WithWithdrawal(t *testing.T) {
	transaction := ExponentialTransaction{Transaction: -100, Interval: 1}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0, Stddev: 0}
	cfg := stochastic.MonteCarloConfig{Runs: 4, Seed: 42, Workers: 2}

	results, err := ProjectMonteCarlo(1000, 12, transaction, ir, NoStop{}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i, res := range results {
		if res.Duration != 12 {
			t.Fatalf("run %d duration = %d, want 12", i, res.Duration)
		}
		if !almostEqual(res.EndingCapital, -200, 1e-9) {
			t.Fatalf("run %d capital = %v, want -200", i, res.EndingCapital)
		}
	}
}

func TestProjectMonteCarlo_UsesInterestRateInterval(t *testing.T) {
	transaction := ExponentialTransaction{Transaction: 100, Interval: 1}
	cfg := stochastic.MonteCarloConfig{Runs: 4, Seed: 5, Workers: 1}

	for _, interval := range []int{1, 6, 12} {
		ir := NormalDistInterestRate{InterestRateInterval: interval, Mean: 0.06, Stddev: 0}
		results, err := ProjectMonteCarlo(1000, 12, transaction, ir, NoStop{}, cfg)
		if err != nil {
			t.Fatal(err)
		}

		want, err := ProjectCapital(
			1000, 12,
			transaction,
			InterestRateArray{Rates: []float64{ir.Mean}, Interval: interval},
			NoStop{},
		)
		if err != nil {
			t.Fatal(err)
		}
		for i, res := range results {
			if res.Duration != want.Len()-1 || !almostEqual(res.EndingCapital, want.Capital(want.Len()-1), 1e-9) {
				t.Fatalf("interval %d run %d = %+v, want %+v", interval, i, res, want)
			}
		}
	}
}

func TestProjectMonteCarlo_ReproducibleForSameSeed(t *testing.T) {
	transaction := ExponentialTransaction{Transaction: 100, Interval: 1}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0.07, Stddev: 0.15}
	cfg := stochastic.MonteCarloConfig{Runs: 50, Seed: 7, Workers: 1}

	a, err := ProjectMonteCarlo(1000, 24, transaction, ir, NoStop{}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := ProjectMonteCarlo(1000, 24, transaction, ir, NoStop{}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i := range a {
		if a[i].EndingCapital != b[i].EndingCapital || a[i].Duration != b[i].Duration {
			t.Fatalf("run %d not reproducible: %v != %v", i, a[i], b[i])
		}
	}
	if a[0].EndingCapital == a[1].EndingCapital {
		t.Fatal("different runs produced identical capital")
	}
}

func TestProjectMonteCarlo_RespectsStopCriterion(t *testing.T) {
	transaction := ExponentialTransaction{Transaction: 100, Interval: 1}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0, Stddev: 0}
	cfg := stochastic.MonteCarloConfig{Runs: 5, Seed: 3, Workers: 1}

	results, err := ProjectMonteCarlo(0, 120, transaction, ir, StopGreaterEquals{EndingCapital: 250}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i, res := range results {
		if res.Duration != 3 || !almostEqual(res.EndingCapital, 300, 1e-9) {
			t.Fatalf("run %d = %+v, want duration 3 and capital 300", i, res)
		}
	}
}

func TestProjectMonteCarlo_InvalidConfigReturnsNil(t *testing.T) {
	transaction := ExponentialTransaction{Transaction: 100, Interval: 1}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0.05, Stddev: 0.1}
	if got, err := ProjectMonteCarlo(1000, 12, transaction, ir, NoStop{}, stochastic.MonteCarloConfig{Runs: 0}); got != nil || err == nil {
		t.Fatalf("got %v, want nil", got)
	}
	if got, err := ProjectMonteCarlo(1000, 0, transaction, ir, NoStop{}, stochastic.MonteCarloConfig{Runs: 1}); got != nil || err == nil {
		t.Fatalf("got %v, want nil", got)
	}
	for _, interval := range []int{0, -1} {
		invalidIR := NormalDistInterestRate{InterestRateInterval: interval, Mean: 0.05, Stddev: 0.1}
		if got, err := ProjectMonteCarlo(1000, 12, transaction, invalidIR, NoStop{}, stochastic.MonteCarloConfig{Runs: 1}); got != nil || err == nil {
			t.Fatalf("interval %d: got %v, want nil", interval, got)
		}
	}
}

func TestFindTargetMC_ZeroVolatilityMatchesDeterministicTarget(t *testing.T) {
	inv := ExponentialTransactionSchedule{Interval: 1}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0.05, Stddev: 0}
	cfg := stochastic.MonteCarloConfig{Runs: 5, Seed: 42, Workers: 2}

	wantQuantity, _, err := FindTarget(
		1000, 100000, 120,
		inv,
		InterestRateArray{Rates: []float64{ir.Mean}, Interval: ir.InterestRateInterval},
		10000, 1e-6,
	)
	if err != nil {
		t.Fatal(err)
	}

	results, err := FindTargetMonteCarlo(1000, 100000, 120, inv, ir, 10000, 1e-6, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != cfg.Runs {
		t.Fatalf("len(results) = %d, want %d", len(results), cfg.Runs)
	}
	for i, res := range results {
		if !almostEqual(res, wantQuantity, 1e-6) {
			t.Fatalf("run %d quantity = %v, want %v", i, res, wantQuantity)
		}
	}
}

func TestFindTargetMC_UsesInterestRateInterval(t *testing.T) {
	inv := ExponentialTransactionSchedule{Interval: 1}
	cfg := stochastic.MonteCarloConfig{Runs: 3, Seed: 5, Workers: 1}

	for _, interval := range []int{1, 6, 12} {
		ir := NormalDistInterestRate{InterestRateInterval: interval, Mean: 0.06, Stddev: 0}
		wantQuantity, _, err := FindTarget(
			1000, 5000, 12,
			inv,
			InterestRateArray{Rates: []float64{ir.Mean}, Interval: interval},
			10000, 1e-6,
		)
		if err != nil {
			t.Fatal(err)
		}

		results, err := FindTargetMonteCarlo(1000, 5000, 12, inv, ir, 10000, 1e-6, cfg)
		if err != nil {
			t.Fatal(err)
		}
		for i, res := range results {
			if !almostEqual(res, wantQuantity, 1e-6) {
				t.Fatalf("interval %d run %d quantity = %v, want %v", interval, i, res, wantQuantity)
			}
		}
	}
}

func TestFindTargetMC_FindsWithdrawalWhenStartingAboveTarget(t *testing.T) {
	inv := ExponentialTransactionSchedule{Interval: 1}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0.05, Stddev: 0.1}
	cfg := stochastic.MonteCarloConfig{Runs: 5, Seed: 3, Workers: 1}

	results, err := FindTargetMonteCarlo(1000, 500, 12, inv, ir, 10000, 1e-6, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i, res := range results {
		if res >= 0 {
			t.Fatalf("run %d quantity = %v, want a negative transaction", i, res)
		}
	}
}

func TestFindTargetMC_ReproducibleForSameSeedAndPerTrialQuantity(t *testing.T) {
	inv := ExponentialTransactionSchedule{Interval: 1}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0.07, Stddev: 0.15}
	cfg := stochastic.MonteCarloConfig{Runs: 20, Seed: 7, Workers: 1}

	a, err := FindTargetMonteCarlo(1000, 100000, 120, inv, ir, 10000, 1e-6, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := FindTargetMonteCarlo(1000, 100000, 120, inv, ir, 10000, 1e-6, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("run %d not reproducible: %+v != %+v", i, a[i], b[i])
		}
	}
	if a[0] == a[1] {
		t.Fatal("different trials produced identical quantities")
	}
}

func TestFindTargetMC_PropagatesErrors(t *testing.T) {
	inv := ExponentialTransactionSchedule{Interval: 1}
	ir := NormalDistInterestRate{InterestRateInterval: 12, Mean: 0.05, Stddev: 0.1}
	cfg := stochastic.MonteCarloConfig{Runs: 2, Seed: 1, Workers: 1}

	if _, err := FindTargetMonteCarlo(1000, 5000, 12, inv, ir, 10000, 1e-6, stochastic.MonteCarloConfig{Runs: 0}); !errors.Is(err, stochastic.ErrInvalidConfig) {
		t.Fatalf("invalid config: got %v, want ErrInvalidConfig", err)
	}
	for _, interval := range []int{0, -1} {
		invalidIR := NormalDistInterestRate{InterestRateInterval: interval, Mean: 0.05, Stddev: 0.1}
		_, err := FindTargetMonteCarlo(1000, 5000, 12, inv, invalidIR, 10000, 1e-6, cfg)
		if err == nil || !strings.Contains(err.Error(), "invalid interest rate interval") {
			t.Fatalf("interval %d: got %v, want invalid interest rate interval error", interval, err)
		}
	}
	if _, err := FindTargetMonteCarlo(1000, 5000, 0, inv, ir, 10000, 1e-6, cfg); err == nil || !strings.Contains(err.Error(), "invalid duration") {
		t.Fatalf("invalid duration: got %v, want invalid duration error", err)
	}
}
