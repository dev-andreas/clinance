package cli

import (
	"math"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/dev-andreas/clinance/internal/viewmodel"
)

func runCLIViewModel[T any](t *testing.T, args ...string) T {
	t.Helper()

	code, stdout, stderr := runCLI(args...)
	if code != 0 {
		t.Fatalf("CLI returned %d, stderr: %s", code, stderr)
	}

	var vm T
	if err := yaml.Unmarshal([]byte(stdout), &vm); err != nil {
		t.Fatalf("decode CLI output into view model: %v\noutput:\n%s", err, stdout)
	}
	return vm
}

func requireNear(t *testing.T, got, want, tolerance float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Errorf("got %v, want %v (tolerance %v)", got, want, tolerance)
	}
}

func requireWithin(t *testing.T, got, min, max float64) {
	t.Helper()
	if math.IsNaN(got) || math.IsInf(got, 0) || got < min || got > max {
		t.Errorf("got %v, want a finite value within [%v, %v]", got, min, max)
	}
}

func TestProjectEndToEndCalculatesMonthlyWithdrawals(t *testing.T) {
	vm := runCLIViewModel[viewmodel.ProjectCapitalVM](t,
		"project",
		"--starting-capital", "1000",
		"--duration", "2m",
		"--interest-rate", "0%",
		"--transaction", "-100",
	)

	if vm.EndingCapital != 800 || vm.Duration != 2 {
		t.Fatalf("result = %+v, want ending capital 800 and duration 2", vm.ProjectCapitalResult)
	}
	wantMonths := []viewmodel.CapitalProjectionMonth{
		{Month: 0, Capital: 1000, Transaction: 0},
		{Month: 1, Capital: 900, Transaction: -100},
		{Month: 2, Capital: 800, Transaction: -100},
	}
	if len(vm.Months) != len(wantMonths) {
		t.Fatalf("len(months) = %d, want %d", len(vm.Months), len(wantMonths))
	}
	for i, want := range wantMonths {
		if vm.Months[i] != want {
			t.Errorf("month %d = %+v, want %+v", i, vm.Months[i], want)
		}
	}
}

func TestProjectEndToEndAppliesTransactionInterval(t *testing.T) {
	vm := runCLIViewModel[viewmodel.ProjectCapitalVM](t,
		"project",
		"--starting-capital", "100",
		"--duration", "4m",
		"--interest-rate", "0%",
		"--transaction", "100:2m",
	)

	if vm.Duration != 4 || vm.EndingCapital != 300 {
		t.Fatalf("result = %+v, want duration 4 and ending capital 300", vm.ProjectCapitalResult)
	}
	if got := vm.Months[1].Transaction; got != 0 {
		t.Errorf("month 1 transaction = %v, want 0", got)
	}
	if got := vm.Months[2].Transaction; got != 100 {
		t.Errorf("month 2 transaction = %v, want 100", got)
	}
	if got := vm.Months[3].Transaction; got != 0 {
		t.Errorf("month 3 transaction = %v, want 0", got)
	}
	if got := vm.Months[4].Transaction; got != 100 {
		t.Errorf("month 4 transaction = %v, want 100", got)
	}
}

func TestProjectEndToEndAppliesTransactionGrowth(t *testing.T) {
	vm := runCLIViewModel[viewmodel.ProjectCapitalVM](t,
		"project",
		"--starting-capital", "100",
		"--duration", "13m",
		"--interest-rate", "0%",
		"--transaction", "100/10%",
	)

	if vm.Duration != 13 || vm.EndingCapital != 1410 {
		t.Fatalf("result = %+v, want duration 13 and ending capital 1410", vm.ProjectCapitalResult)
	}
	if got := vm.Months[12].Transaction; got != 100 {
		t.Errorf("month 12 transaction = %v, want 100", got)
	}
	requireNear(t, vm.Months[13].Transaction, 110, 1e-9)
}

func TestProjectEndToEndStopsAtRequestedCapital(t *testing.T) {
	vm := runCLIViewModel[viewmodel.ProjectCapitalVM](t,
		"project",
		"--starting-capital", "100",
		"--duration", "12m",
		"--interest-rate", "0%",
		"--transaction", "100",
		"--stop-at", "capital:250",
	)

	if vm.Duration != 2 || vm.EndingCapital != 300 {
		t.Fatalf("result = %+v, want duration 2 and ending capital 300", vm.ProjectCapitalResult)
	}
	if got := len(vm.Months); got != 3 {
		t.Errorf("len(months) = %d, want 3 including initial month", got)
	}
}

func TestFindTargetEndToEndFindsMonthlyContribution(t *testing.T) {
	vm := runCLIViewModel[viewmodel.FindTargetVM](t,
		"find-target",
		"--starting-capital", "1000",
		"--ending-capital", "1300",
		"--duration", "3m",
		"--interest-rate", "0%",
		"--tolerance", "0.000001",
	)

	requireNear(t, vm.StartingTrasaction, 100, 0.001)
	if len(vm.Months) != 4 {
		t.Fatalf("len(months) = %d, want 4", len(vm.Months))
	}
	requireNear(t, vm.Months[3].Capital, 1300, 0.001)
	requireNear(t, vm.Months[3].Transaction, 100, 0.001)
}

func TestFindTargetEndToEndFindsWithdrawal(t *testing.T) {
	vm := runCLIViewModel[viewmodel.FindTargetVM](t,
		"find-target",
		"--starting-capital", "1000",
		"--ending-capital", "500",
		"--duration", "12m",
		"--interest-rate", "0%",
		"--tolerance", "0.000001",
	)

	requireNear(t, vm.StartingTrasaction, -500.0/12.0, 0.0001)
	if vm.StartingTrasaction >= 0 {
		t.Fatalf("starting transaction = %v, want a withdrawal", vm.StartingTrasaction)
	}
	requireNear(t, vm.Months[len(vm.Months)-1].Capital, 500, 0.001)
}

func TestFindTargetEndToEndHonorsTransactionSchedule(t *testing.T) {
	vm := runCLIViewModel[viewmodel.FindTargetVM](t,
		"find-target",
		"--starting-capital", "1000",
		"--ending-capital", "1300",
		"--duration", "4m",
		"--interest-rate", "0%",
		"--transaction", "2m",
		"--tolerance", "0.000001",
	)

	requireNear(t, vm.StartingTrasaction, 150, 0.001)
	if len(vm.Months) != 5 {
		t.Fatalf("len(months) = %d, want 5", len(vm.Months))
	}
	if vm.Months[1].Transaction != 0 || vm.Months[3].Transaction != 0 {
		t.Errorf("transactions outside schedule = month 1: %v, month 3: %v; want 0",
			vm.Months[1].Transaction, vm.Months[3].Transaction)
	}
	requireNear(t, vm.Months[2].Transaction, 150, 0.001)
	requireNear(t, vm.Months[4].Transaction, 150, 0.001)
	requireNear(t, vm.Months[4].Capital, 1300, 0.001)
}

func TestFindTargetEndToEndAccountsForInterest(t *testing.T) {
	vm := runCLIViewModel[viewmodel.FindTargetVM](t,
		"find-target",
		"--starting-capital", "1000",
		"--ending-capital", "1200",
		"--duration", "12m",
		"--interest-rate", "5%",
		"--tolerance", "0.000001",
	)

	if vm.StartingTrasaction <= 0 || vm.StartingTrasaction >= 200.0/12.0 {
		t.Fatalf("starting transaction = %v, want a positive amount below the zero-interest contribution", vm.StartingTrasaction)
	}
	requireNear(t, vm.Months[len(vm.Months)-1].Capital, 1200, 0.001)
	requireNear(t, vm.StartingTrasaction, (200-1000*0.05)/12, 0.001)
}

func TestMonteCarloProjectEndToEndSummarizesDeterministicRuns(t *testing.T) {
	vm := runCLIViewModel[viewmodel.ProjectCapitalMonteCarloVM](t,
		"monte-carlo/project",
		"--starting-capital", "1000",
		"--duration", "2m",
		"--interest-rate", "0%:0%:1m",
		"--transaction", "100",
		"--runs", "4",
		"--seed", "42",
		"--workers", "1",
		"--percentiles", "0,50,100",
		"--verbose",
	)

	for name, summary := range map[string]viewmodel.MonteCarloSummary{
		"ending capital": vm.EndingCapital,
		"duration":       vm.Duration,
	} {
		want := 1200.0
		if name == "duration" {
			want = 2
		}
		requireNear(t, summary.Mean, want, 1e-9)
		requireNear(t, summary.Min, want, 1e-9)
		requireNear(t, summary.Max, want, 1e-9)
		for _, percentile := range []float64{0, 50, 100} {
			requireNear(t, summary.Percentiles[percentile], want, 1e-9)
		}
	}
	if len(vm.Results) != 4 {
		t.Fatalf("len(results) = %d, want 4", len(vm.Results))
	}
	for i, result := range vm.Results {
		if result != (viewmodel.ProjectCapitalResult{EndingCapital: 1200, Duration: 2}) {
			t.Errorf("result %d = %+v, want ending capital 1200 and duration 2", i, result)
		}
	}
}

func TestMonteCarloProjectEndToEndHonorsStopCriterionAndOmitsTrials(t *testing.T) {
	vm := runCLIViewModel[viewmodel.ProjectCapitalMonteCarloVM](t,
		"monte-carlo/project",
		"--starting-capital", "0",
		"--duration", "12m",
		"--interest-rate", "0%:0%:1m",
		"--transaction", "100",
		"--stop-at", "capital:250",
		"--runs", "3",
		"--seed", "7",
		"--workers", "1",
	)

	requireNear(t, vm.EndingCapital.Mean, 300, 1e-9)
	requireNear(t, vm.Duration.Mean, 3, 1e-9)
	if vm.EndingCapital.Min != 300 || vm.EndingCapital.Max != 300 ||
		vm.Duration.Min != 3 || vm.Duration.Max != 3 {
		t.Fatalf("summaries = capital %+v, duration %+v; want constant 300 and 3", vm.EndingCapital, vm.Duration)
	}
	if vm.Results != nil {
		t.Errorf("results = %+v, want omitted when --verbose is absent", vm.Results)
	}
}

func TestMonteCarloProjectEndToEndSummarizesVariableInterestRates(t *testing.T) {
	vm := runCLIViewModel[viewmodel.ProjectCapitalMonteCarloVM](t,
		"monte-carlo/project",
		"--starting-capital", "10000",
		"--duration", "10y",
		"--interest-rate", "5%:15%:1y",
		"--transaction", "100",
		"--runs", "128",
		"--seed", "42",
		"--workers", "1",
		"--percentiles", "5,50,95",
		"--verbose",
	)

	if len(vm.Results) != 128 {
		t.Fatalf("len(results) = %d, want 128", len(vm.Results))
	}
	if vm.EndingCapital.Min >= vm.EndingCapital.Max {
		t.Fatalf("ending capital range = [%v, %v], want non-zero spread with variable rates",
			vm.EndingCapital.Min, vm.EndingCapital.Max)
	}
	if vm.Duration.Min != 120 || vm.Duration.Max != 120 {
		t.Fatalf("duration range = [%v, %v], want [120, 120]", vm.Duration.Min, vm.Duration.Max)
	}
	requireWithin(t, vm.EndingCapital.Mean, vm.EndingCapital.Min, vm.EndingCapital.Max)
	requireWithin(t, vm.EndingCapital.Percentiles[50], vm.EndingCapital.Min, vm.EndingCapital.Max)
	if vm.EndingCapital.Percentiles[5] > vm.EndingCapital.Percentiles[50] ||
		vm.EndingCapital.Percentiles[50] > vm.EndingCapital.Percentiles[95] {
		t.Errorf("ending capital percentiles are not ordered: %v", vm.EndingCapital.Percentiles)
	}
	requireWithin(t, vm.Duration.Mean, vm.Duration.Min, vm.Duration.Max)
}

func TestMonteCarloFindTargetEndToEndSummarizesVerboseResults(t *testing.T) {
	vm := runCLIViewModel[viewmodel.FindTargetMonteCarloVM](t,
		"monte-carlo/find-target",
		"--starting-capital", "1000",
		"--ending-capital", "1200",
		"--duration", "2m",
		"--interest-rate", "0%:0%:1m",
		"--runs", "4",
		"--seed", "42",
		"--workers", "1",
		"--percentiles", "0,50,100",
		"--verbose",
	)

	requireNear(t, vm.Mean, 100, 0.01)
	requireNear(t, vm.Min, 100, 0.01)
	requireNear(t, vm.Max, 100, 0.01)
	for _, percentile := range []float64{0, 50, 100} {
		requireNear(t, vm.Percentiles[percentile], 100, 0.01)
	}
	if len(vm.Results) != 4 {
		t.Fatalf("len(results) = %d, want 4", len(vm.Results))
	}
	for i, result := range vm.Results {
		requireNear(t, result.StartingTrasaction, 100, 0.01)
		if result.StartingTrasaction <= 0 {
			t.Errorf("result %d transaction = %v, want a contribution", i, result.StartingTrasaction)
		}
	}
}

func TestMonteCarloFindTargetEndToEndSummarizesVariableInterestRates(t *testing.T) {
	vm := runCLIViewModel[viewmodel.FindTargetMonteCarloVM](t,
		"monte-carlo/find-target",
		"--starting-capital", "1000",
		"--ending-capital", "100000",
		"--duration", "10y",
		"--interest-rate", "5%:15%:1y",
		"--runs", "128",
		"--seed", "42",
		"--workers", "1",
		"--percentiles", "5,50,95",
		"--verbose",
	)

	if len(vm.Results) != 128 {
		t.Fatalf("len(results) = %d, want 128", len(vm.Results))
	}
	if vm.Min >= vm.Max {
		t.Fatalf("transaction range = [%v, %v], want non-zero spread with variable rates", vm.Min, vm.Max)
	}
	requireWithin(t, vm.Mean, vm.Min, vm.Max)
	requireWithin(t, vm.Percentiles[50], vm.Min, vm.Max)
	if vm.Percentiles[5] > vm.Percentiles[50] || vm.Percentiles[50] > vm.Percentiles[95] {
		t.Errorf("transaction percentiles are not ordered: %v", vm.Percentiles)
	}
}

func TestMonteCarloFindTargetEndToEndFindsWithdrawalsAndOmitsTrials(t *testing.T) {
	vm := runCLIViewModel[viewmodel.FindTargetMonteCarloVM](t,
		"monte-carlo/find-target",
		"--starting-capital", "1000",
		"--ending-capital", "500",
		"--duration", "12m",
		"--interest-rate", "0%:0%:1m",
		"--runs", "3",
		"--seed", "7",
		"--workers", "1",
		"--tolerance", "0.000001",
	)

	requireNear(t, vm.Mean, -500.0/12.0, 0.0001)
	if vm.Mean >= 0 || vm.Min >= 0 || vm.Max >= 0 {
		t.Fatalf("summary = %+v, want all trial transactions to be withdrawals", vm.MonteCarloSummary)
	}
	if vm.Results != nil {
		t.Errorf("results = %+v, want omitted when --verbose is absent", vm.Results)
	}
}
